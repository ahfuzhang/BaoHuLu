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

BaoHuLu 是 schema 驱动的 Go 代码生成器。JSON 编码直接向调用方 buffer append，不经过反射；JSON 解码使用内置的 `fastjson` parser/AST，并通过 `Readonly*` 对象复用 parser cache、map 容量和字符串 arena。Protobuf 编码根据消息形状选择路径：不含 map/嵌套 message 的消息使用 backward-fill（`ToProtobufVT`），含 map/嵌套 message 的消息使用 forward append（`ToProtobufByAppend`）；Protobuf 解码同样使用 `Readonly*` + arena，并在 `Reset()` 中清空 map 但保留底层容量。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,524.09 | 11,885 | 84,138.00 | 0 | 0 | 1.00×（基线） |
| AllTypes JSON decode | 128,234 | 575.12 | 4,485 | 222,970.00 | 182,065 | 62 | 1.00×（基线） |
| ValueTypes JSON encode | 232 | 2,566.66 | 11,063,171 | 90.39 | 0 | 0 | 1.00×（基线） |
| ValueTypes JSON decode | 232 | 906.25 | 3,906,250 | 256.00 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf encode | 80,839 | 1,262.75 | 15,621 | 64,018.00 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf decode | 80,839 | 922.69 | 11,414 | 87,612.00 | 133,648 | 62 | 1.00×（基线） |
| ValueTypes Protobuf encode | 59 | 3,379.15 | 57,273,769 | 17.46 | 0 | 0 | 1.00×（基线） |
| ValueTypes Protobuf decode | 59 | 1,785.17 | 30,257,186 | 33.05 | 0 | 0 | 1.00×（基线） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

本报告是基准报告。BaoHuLu 的生成代码在所有 8 个维度上均给出了结果；其它库的报告都以此为比较基准。

BaoHuLu 在 JSON 编码、AllTypes Protobuf 编码/解码上表现突出，尤其是 AllTypes Protobuf 解码利用 map/arena 复用把分配控制在 62 allocs/op，远低于通用生成器的数千次分配。在纯标量 ValueTypes 的 Protobuf 编码/解码上，生成代码的通用安全/兼容检查和逐字节 fixed 字段写入带来了额外开销，因此落后于 vtprotobuf/gogo。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 561.54 | 4,379 | 228,363.00 | 1,005,448 | 27 |
| `AllTypes_ProtobufEncodeAlloc` | 670.35 | 8,292 | 120,593.00 | 408,318 | 24 |
| `AllTypes_ProtobufEncodeVT` | 1,043.23 | 12,905 | 77,489.00 | 0 | 0 |
| `ValueTypes_JSONEncodeAlloc` | 1,340.27 | 5,777,008 | 173.10 | 504 | 6 |
| `ValueTypes_ProtobufEncodeAlloc` | 2,118.49 | 35,906,643 | 27.85 | 64 | 1 |
| `ValueTypes_ProtobufEncodeAppend` | 2,821.62 | 47,824,008 | 20.91 | 0 | 0 |

## 复现方式

```bash
cd test/benchmark
go test ./baohulu -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
