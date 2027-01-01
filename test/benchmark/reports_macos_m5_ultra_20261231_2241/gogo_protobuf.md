# gogo/protobuf (golang) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | gogo/protobuf (golang) |
| 版本 | v1.3.2 (protoc-gen-gofast v1.3.2) |
| 语言 | Go |
| 仓库 | https://github.com/gogo/protobuf |
| 测试目录 | `test/benchmark/gogo_protobuf` |
| 调用 API | `MarshalTo(buf)`（内部计算 `Size` + backward-fill）/ `Unmarshal` |

## 实现说明

已归档的 gogo/protobuf 生成器，使用 `protoc-gen-gofast` 生成 `Size`、`Marshal`、`MarshalTo`、`MarshalToSizedBuffer` 和 `Unmarshal`。本 benchmark 的编码主指标调用 `MarshalTo(buf)`，包含 `Size` 计算；分配版 `Marshal` 在附录。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes JSON decode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON encode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON decode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes Protobuf encode | 80,839 | 1,060.56 | 13,119 | 76,223.00 | 3,072 | 3 | 0.53× |
| AllTypes Protobuf decode | 80,839 | 591.46 | 7,317 | 136,677.00 | 283,849 | 2,506 | 0.51× |
| ValueTypes Protobuf encode | 59 | 5,038.43 | 85,397,096 | 11.71 | 0 | 0 | 0.39× |
| ValueTypes Protobuf decode | 59 | 3,294.25 | 55,834,729 | 17.91 | 0 | 0 | 0.83× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes Protobuf encode**：本库 1,060.56 MB/s，BaoHuLu (golang) 2,004.14 MB/s，本库为 BaoHuLu (golang) 的 **0.53×**。
- **AllTypes Protobuf decode**：本库 591.46 MB/s，BaoHuLu (golang) 1,155.44 MB/s，本库为 BaoHuLu (golang) 的 **0.51×**。
- **ValueTypes Protobuf encode**：本库 5,038.43 MB/s，BaoHuLu (golang) 12,887.72 MB/s，本库为 BaoHuLu (golang) 的 **0.39×**。
- **ValueTypes Protobuf decode**：本库 3,294.25 MB/s，BaoHuLu (golang) 3,951.77 MB/s，本库为 BaoHuLu (golang) 的 **0.83×**。

gogo 的 ValueTypes 编解码生成代码与 vtprotobuf 类似，但本次 BaoHuLu 的单遍 `ToProtobuf` 快路径更快（编码 11.7 vs 4.6 ns/op，解码 17.9 vs 14.9 ns/op）。AllTypes 的 packed repeated `Numbers` 生成代码在每次递归编码时执行 `make([]byte, len(Numbers)*10)`，导致 3 allocs/op、约 3 KB/op，编码落后于 BaoHuLu。AllTypes 解码也缺少 BaoHuLu 的 `Readonly*` + `Reset()` 复用（约 2,506 allocs/op）。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeAlloc` | 1,035.03 | 12,804 | 78,103.00 | 84,992 | 4 |
| `ValueTypes_ProtobufEncodeAlloc` | 3,061.75 | 51,894,136 | 19.27 | 64 | 1 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./gogo_protobuf -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
