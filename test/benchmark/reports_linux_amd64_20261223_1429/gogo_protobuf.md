# gogo/protobuf 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | gogo/protobuf |
| 版本 | v1.3.2 (protoc-gen-gofast v1.3.2) |
| 语言 | Go |
| 仓库 | https://github.com/gogo/protobuf |
| 测试目录 | `test/benchmark/gogo_protobuf` |
| 调用 API | `MarshalTo(buf)`（内部计算 `Size` + backward-fill）/ `Unmarshal` |

## 实现说明

已归档的 gogo/protobuf 生成器，使用 `protoc-gen-gofast` 生成 `Size`、`Marshal`、`MarshalTo`、`MarshalToSizedBuffer` 和 `Unmarshal`。本 benchmark 的编码主指标调用 `MarshalTo(buf)`，包含 `Size` 计算；分配版 `Marshal` 在附录。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes JSON decode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON encode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON decode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes Protobuf encode | 80,839 | 633.89 | 7,841 | 127,529.00 | 3,072 | 3 | 0.76× |
| AllTypes Protobuf decode | 80,839 | 340.41 | 4,211 | 237,473.00 | 283,851 | 2,506 | 0.48× |
| ValueTypes Protobuf encode | 59 | 2,424.99 | 41,101,521 | 24.33 | 0 | 0 | 0.94× |
| ValueTypes Protobuf decode | 59 | 1,938.88 | 32,862,307 | 30.43 | 0 | 0 | 0.81× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

本库在所有已测维度上都没有超过 BaoHuLu。

### 低于 BaoHuLu 的维度

- **AllTypes Protobuf encode**：本库 633.89 MB/s，BaoHuLu 834.57 MB/s，本库为 BaoHuLu 的 **0.76×**。
- **AllTypes Protobuf decode**：本库 340.41 MB/s，BaoHuLu 702.49 MB/s，本库为 BaoHuLu 的 **0.48×**。
- **ValueTypes Protobuf encode**：本库 2,424.99 MB/s，BaoHuLu 2,584.32 MB/s，本库为 BaoHuLu 的 **0.94×**。
- **ValueTypes Protobuf decode**：本库 1,938.88 MB/s，BaoHuLu 2,380.95 MB/s，本库为 BaoHuLu 的 **0.81×**。

gogo 的生成代码与 vtprotobuf 类似：ValueTypes 编码为 BaoHuLu 的 0.94×、解码为 0.81×（`Unmarshal` 同样对 tag/varint 使用通用移位循环，没有 BaoHuLu `FromProtobuf` 的单字节快速路径）。AllTypes 的 packed repeated `Numbers` 生成代码在每次递归编码时执行 `make([]byte, len(Numbers)*10)`，导致 3 allocs/op，编码为 BaoHuLu 的 0.76×；AllTypes 解码缺少 BaoHuLu 的 `Readonly*` + `Reset()` 复用（2,506 allocs/op），为 BaoHuLu 的 0.48×。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeAlloc` | 580.14 | 7,176 | 139,344.00 | 84,992 | 4 |
| `ValueTypes_ProtobufEncodeAlloc` | 1,479.81 | 25,081,515 | 39.87 | 64 | 1 |

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 go test ./gogo_protobuf -run '^$' -bench . -benchmem -benchtime=1s -count=5
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
