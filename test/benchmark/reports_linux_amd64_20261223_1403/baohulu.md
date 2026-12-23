# BaoHuLu 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | BaoHuLu |
| 版本 | local workspace (branch feat/benchmark-compare) |
| 语言 | Go |
| 仓库 | https://github.com/ahfuzhang/BaoHuLu |
| 测试目录 | `test/benchmark/baohulu` |
| 调用 API | 生成代码：`ToJSON` / `FromJSON` / `ToProtobuf` / `FromProtobuf`，配合 `Readonly*` + `Reset()` 复用状态 |

## 实现说明

BaoHuLu 是 schema 驱动的 Go 代码生成器。JSON 编码直接向调用方 buffer append，不经过反射；JSON 解码使用内置的 `fastjson` parser/AST，并通过 `Readonly*` 对象复用 parser cache 以及 map/slice 的底层容量（`Reset()` 会释放 `strArena`，下次解码重新创建）。Protobuf 编码根据消息形状选择路径：不含 map/嵌套 message 的消息使用 backward-fill （`ToProtobufVT`），含 map/嵌套 message 的消息使用 forward append（`ToProtobufByAppend`）；Protobuf 解码同样使用 `Readonly*` 复用 parser cache 和 map/slice 容量，并在 `Reset()` 中清空 map。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,139.94 | 8,890 | 112,492.00 | 0 | 0 | 1.00×（基线） |
| AllTypes JSON decode | 128,234 | 402.40 | 3,138 | 318,672.00 | 182,446 | 62 | 1.00×（基线） |
| ValueTypes JSON encode | 232 | 2,294.76 | 9,891,197 | 101.10 | 0 | 0 | 1.00×（基线） |
| ValueTypes JSON decode | 232 | 687.20 | 2,962,085 | 337.60 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf encode | 80,839 | 838.60 | 10,374 | 96,398.00 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf decode | 80,839 | 601.24 | 7,438 | 134,453.00 | 133,652 | 62 | 1.00×（基线） |
| ValueTypes Protobuf encode | 59 | 2,583.19 | 43,782,837 | 22.84 | 0 | 0 | 1.00×（基线） |
| ValueTypes Protobuf decode | 59 | 1,162.56 | 19,704,433 | 50.75 | 0 | 0 | 1.00×（基线） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

本报告是基准报告。BaoHuLu 的生成代码在所有 8 个维度上均给出了结果；其它库的报告都以此为比较基准。

BaoHuLu 在 JSON 编码、AllTypes Protobuf 编码/解码上表现突出，尤其是 AllTypes Protobuf 解码利用 `Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache，把分配控制在 62 allocs/op，远低于通用生成器的数千次分配。fixed32/fixed64/float/double 字段改用 `binary.LittleEndian.PutUint32/PutUint64` 写入后，纯标量 ValueTypes 的 Protobuf 编码为 22.8 ns/op，已超过 vtprotobuf（23.6 ns/op）和 gogo（24.4 ns/op）。ValueTypes Protobuf 解码仍落后于 vtprotobuf/gogo（BaoHuLu 50.8 ns/op，vtprotobuf 30.5 ns/op），差距来自 `FromProtobuf` 的辅助函数调用、wire type 兼容分支和统一安全检查。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 509.23 | 3,971 | 251,817.00 | 1,005,444 | 27 |
| `AllTypes_ProtobufEncodeAlloc` | 549.75 | 6,801 | 147,048.00 | 408,316 | 24 |
| `AllTypes_ProtobufEncodeVT` | 728.84 | 9,016 | 110,915.00 | 0 | 0 |
| `ValueTypes_JSONEncodeAlloc` | 1,021.58 | 4,403,347 | 227.10 | 504 | 6 |
| `ValueTypes_ProtobufEncodeAlloc` | 1,388.24 | 23,529,412 | 42.50 | 64 | 1 |
| `ValueTypes_ProtobufEncodeAppend` | 1,683.31 | 28,530,670 | 35.05 | 0 | 0 |

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 go test ./baohulu -run '^$' -bench . -benchmem -benchtime=1s -count=5
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
