# planetscale/vtprotobuf 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | planetscale/vtprotobuf |
| 版本 | v0.6.0 |
| 语言 | Go |
| 仓库 | https://github.com/planetscale/vtprotobuf |
| 测试目录 | `test/benchmark/vtprotobuf` |
| 调用 API | `MarshalToVT`（内部计算 `SizeVT` + backward-fill）/ `UnmarshalVT` |

## 实现说明

protoc-gen-go-vtproto 生成无反射的 `SizeVT`、`MarshalVT`、`MarshalToVT`、`MarshalToSizedBufferVT` 和 `UnmarshalVT`。本 benchmark 的编码主指标调用 `MarshalToVT(buf)`，因此把 `SizeVT` 计算也计入计时，与 BaoHuLu `ToProtobuf` 的安全复用 buffer API 对齐；`MarshalVT` 分配版在附录。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes JSON decode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON encode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON decode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes Protobuf encode | 80,839 | 1,089.34 | 13,475 | 74,209.00 | 0 | 0 | 0.88× |
| AllTypes Protobuf decode | 80,839 | 529.79 | 6,554 | 152,586.00 | 288,698 | 2,506 | 0.57× |
| ValueTypes Protobuf encode | 59 | 4,904.41 | 83,125,520 | 12.03 | 0 | 0 | 1.45× |
| ValueTypes Protobuf decode | 59 | 3,257.87 | 55,218,112 | 18.11 | 0 | 0 | 1.79× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

### 超过 BaoHuLu 的维度

- **ValueTypes Protobuf encode**：本库 4,904.41 MB/s，BaoHuLu 3,375.29 MB/s，本库快 **1.45×**。
  - 原因：vtprotobuf 的 backward-fill 生成代码对 fixed32/fixed64/float/double 使用 `binary.LittleEndian.PutUint32/PutUint64`（arm64 上可降为单条 store），并对 varint 使用紧凑的内联循环；BaoHuLu 的 `ToProtobufVT` 对 fixed 字段逐字节移位写入，且保留更多通用安全/兼容分支。两者都包含 size 计算并复用 buffer，但 59 字节的纯标量消息只有 14 个字段，指令差异在单次调用中占比很高。
- **ValueTypes Protobuf decode**：本库 3,257.87 MB/s，BaoHuLu 1,824.37 MB/s，本库快 **1.79×**。
  - 原因：vtprotobuf 的 `UnmarshalVT` 生成一个直接按字段号分派的 switch，fixed 字段直接使用 `binary.LittleEndian.Uint64/Uint32`，每字段只做必要边界检查；BaoHuLu 的 `FromProtobuf` 通过 `utils.ConsumeTag`/`utils.Read*` 辅助函数逐字段解析，并额外支持 wire type 兼容分支和统一的安全检查。对 14 个标量字段的小消息，这些通用逻辑带来额外开销；在 AllTypes 上，BaoHuLu 的 `Readonly*` + `Reset()` 复用（map/slice 容量与 parser cache）则反过来使它大幅领先。

### 低于 BaoHuLu 的维度

- **AllTypes Protobuf encode**：本库 1,089.34 MB/s，BaoHuLu 1,233.83 MB/s，本库为 BaoHuLu 的 **0.88×**。
- **AllTypes Protobuf decode**：本库 529.79 MB/s，BaoHuLu 924.55 MB/s，本库为 BaoHuLu 的 **0.57×**。

vtprotobuf 的 ValueTypes 编解码生成代码非常精简，在纯标量消息上超过 BaoHuLu；但 AllTypes 解码仍为 2,506 allocs/op（没有 BaoHuLu 的 `Readonly*` + `Reset()` 复用），AllTypes 编码也需要两次遍历 map（SizeVT + backward-fill），因此复杂消息上落后于 BaoHuLu。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeAlloc` | 1,022.18 | 12,645 | 79,085.00 | 81,921 | 1 |
| `ValueTypes_ProtobufEncodeAlloc` | 2,755.72 | 46,707,146 | 21.41 | 64 | 1 |

## 复现方式

```bash
cd test/benchmark
go test ./vtprotobuf -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
