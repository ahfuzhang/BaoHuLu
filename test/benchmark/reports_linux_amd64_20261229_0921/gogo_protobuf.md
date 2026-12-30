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
| AllTypes Protobuf encode | 80,839 | 635.26 | 7,858 | 127,253.00 | 3,072 | 3 | 0.72× |
| AllTypes Protobuf decode | 80,839 | 339.57 | 4,201 | 238,065.00 | 283,850 | 2,506 | 0.48× |
| ValueTypes Protobuf encode | 59 | 2,425.99 | 41,118,421 | 24.32 | 0 | 0 | 0.25× |
| ValueTypes Protobuf decode | 59 | 1,962.09 | 33,255,737 | 30.07 | 0 | 0 | 0.80× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes Protobuf encode**：本库 635.26 MB/s，BaoHuLu (golang) 882.18 MB/s，本库为 BaoHuLu (golang) 的 **0.72×**。
- **AllTypes Protobuf decode**：本库 339.57 MB/s，BaoHuLu (golang) 706.67 MB/s，本库为 BaoHuLu (golang) 的 **0.48×**。
- **ValueTypes Protobuf encode**：本库 2,425.99 MB/s，BaoHuLu (golang) 9,838.25 MB/s，本库为 BaoHuLu (golang) 的 **0.25×**。
- **ValueTypes Protobuf decode**：本库 1,962.09 MB/s，BaoHuLu (golang) 2,450.17 MB/s，本库为 BaoHuLu (golang) 的 **0.80×**。

gogo 的生成代码与 vtprotobuf 类似：ValueTypes 编码为 BaoHuLu 的 0.25×、解码为 0.80×（`Unmarshal` 同样对 tag/varint 使用通用移位循环，没有 BaoHuLu `FromProtobuf` 的单字节快速路径）。AllTypes 的 packed repeated `Numbers` 生成代码在每次递归编码时执行 `make([]byte, len(Numbers)*10)`，导致 3 allocs/op，编码为 BaoHuLu 的 0.72×；AllTypes 解码缺少 BaoHuLu 的 `Readonly*` + `Reset()` 复用（2,506 allocs/op），为 BaoHuLu 的 0.48×。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeAlloc` | 578.04 | 7,151 | 139,850.00 | 84,992 | 4 |
| `ValueTypes_ProtobufEncodeAlloc` | 1,460.76 | 24,758,604 | 40.39 | 64 | 1 |

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 go test ./gogo_protobuf -run '^$' -bench . -benchmem -benchtime=1s -count=5
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
