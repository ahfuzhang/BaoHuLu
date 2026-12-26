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
| AllTypes Protobuf encode | 80,839 | 984.04 | 12,173 | 82,150.00 | 0 | 0 | 0.76× |
| AllTypes Protobuf decode | 80,839 | 572.10 | 7,077 | 141,303.00 | 288,697 | 2,506 | 0.52× |
| ValueTypes Protobuf encode | 59 | 4,664.03 | 79,051,383 | 12.65 | 0 | 0 | 0.38× |
| ValueTypes Protobuf decode | 59 | 3,060.17 | 51,867,220 | 19.28 | 0 | 0 | 1.14× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

### 超过 BaoHuLu 的维度

- **ValueTypes Protobuf decode**：本库 3,060.17 MB/s，BaoHuLu 2,691.61 MB/s，本库快 **1.14×**。
  - 原因：vtprotobuf 的 `UnmarshalVT` 生成一个直接按字段号分派的 switch，fixed 字段直接使用 `binary.LittleEndian.Uint64/Uint32`，每字段只做必要边界检查；BaoHuLu 的 `FromProtobuf` 保留了 varint/fixed 编码的 wire type 兼容分支、截断检查和统一的错误处理。对 14 个标量字段的小消息，这些通用分支带来额外固定开销；在 AllTypes 上，BaoHuLu 的 `Readonly*` + `Reset()` 复用（map/slice 容量与 parser cache）则反过来使它大幅领先。

### 低于 BaoHuLu 的维度

- **AllTypes Protobuf encode**：本库 984.04 MB/s，BaoHuLu 1,288.85 MB/s，本库为 BaoHuLu 的 **0.76×**。
- **AllTypes Protobuf decode**：本库 572.10 MB/s，BaoHuLu 1,110.85 MB/s，本库为 BaoHuLu 的 **0.52×**。
- **ValueTypes Protobuf encode**：本库 4,664.03 MB/s，BaoHuLu 12,124.95 MB/s，本库为 BaoHuLu 的 **0.38×**。

vtprotobuf 的 ValueTypes 编解码生成代码非常精简，在纯标量消息上超过 BaoHuLu；但 AllTypes 解码仍为 2,506 allocs/op（没有 BaoHuLu 的 `Readonly*` + `Reset()` 复用），AllTypes 编码也需要两次遍历 map（SizeVT + backward-fill），因此复杂消息上落后于 BaoHuLu。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeAlloc` | 963.79 | 11,922 | 83,876.00 | 81,920 | 1 |
| `ValueTypes_ProtobufEncodeAlloc` | 3,001.02 | 50,864,700 | 19.66 | 64 | 1 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test ./vtprotobuf -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
