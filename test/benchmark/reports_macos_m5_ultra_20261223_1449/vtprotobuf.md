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
| AllTypes Protobuf encode | 80,839 | 1,095.97 | 13,557 | 73,760.00 | 0 | 0 | 0.86× |
| AllTypes Protobuf decode | 80,839 | 575.31 | 7,117 | 140,513.00 | 288,697 | 2,506 | 0.51× |
| ValueTypes Protobuf encode | 59 | 4,872.01 | 82,576,383 | 12.11 | 0 | 0 | 1.16× |
| ValueTypes Protobuf decode | 59 | 3,234.65 | 54,824,561 | 18.24 | 0 | 0 | 1.11× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

### 超过 BaoHuLu 的维度

- **ValueTypes Protobuf encode**：本库 4,872.01 MB/s，BaoHuLu 4,184.40 MB/s，本库快 **1.16×**。
  - 原因：vtprotobuf 的 backward-fill 生成代码对 fixed32/fixed64/float/double 使用 `binary.LittleEndian.PutUint32/PutUint64`（arm64 上可降为单条 store），并对 varint 使用紧凑的 `protohelpers.EncodeVarint`。BaoHuLu 当前也已改用 `binary.LittleEndian`，两者都包含 size 计算并复用 buffer；差距主要来自生成代码的字段布局、varint 辅助调用和额外边界/兼容检查的固定开销，在 59 字节纯标量消息上占比更高。
- **ValueTypes Protobuf decode**：本库 3,234.65 MB/s，BaoHuLu 2,910.71 MB/s，本库快 **1.11×**。
  - 原因：vtprotobuf 的 `UnmarshalVT` 生成一个直接按字段号分派的 switch，fixed 字段直接使用 `binary.LittleEndian.Uint64/Uint32`，每字段只做必要边界检查；BaoHuLu 的 `FromProtobuf` 保留了 varint/fixed 编码的 wire type 兼容分支、截断检查和统一的错误处理。对 14 个标量字段的小消息，这些通用分支带来额外固定开销；在 AllTypes 上，BaoHuLu 的 `Readonly*` + `Reset()` 复用（map/slice 容量与 parser cache）则反过来使它大幅领先。

### 低于 BaoHuLu 的维度

- **AllTypes Protobuf encode**：本库 1,095.97 MB/s，BaoHuLu 1,276.84 MB/s，本库为 BaoHuLu 的 **0.86×**。
- **AllTypes Protobuf decode**：本库 575.31 MB/s，BaoHuLu 1,128.23 MB/s，本库为 BaoHuLu 的 **0.51×**。

vtprotobuf 的 ValueTypes 编解码生成代码非常精简，在纯标量消息上超过 BaoHuLu；但 AllTypes 解码仍为 2,506 allocs/op（没有 BaoHuLu 的 `Readonly*` + `Reset()` 复用），AllTypes 编码也需要两次遍历 map（SizeVT + backward-fill），因此复杂消息上落后于 BaoHuLu。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeAlloc` | 1,033.56 | 12,785 | 78,214.00 | 81,920 | 1 |
| `ValueTypes_ProtobufEncodeAlloc` | 3,055.41 | 51,786,639 | 19.31 | 64 | 1 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./vtprotobuf -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
