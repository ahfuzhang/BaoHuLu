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
| AllTypes JSON encode | 128,234 | 1,134.35 | 8,846 | 113,046.00 | 0 | 0 | 1.00×（基线） |
| AllTypes JSON decode | 128,234 | 409.13 | 3,191 | 313,430.00 | 182,425 | 62 | 1.00×（基线） |
| ValueTypes JSON encode | 232 | 2,299.31 | 9,910,803 | 100.90 | 0 | 0 | 1.00×（基线） |
| ValueTypes JSON decode | 232 | 686.80 | 2,960,332 | 337.80 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf encode | 80,839 | 824.28 | 10,197 | 98,072.00 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf decode | 80,839 | 598.44 | 7,403 | 135,084.00 | 133,652 | 62 | 1.00×（基线） |
| ValueTypes Protobuf encode | 59 | 2,143.12 | 36,324,010 | 27.53 | 0 | 0 | 1.00×（基线） |
| ValueTypes Protobuf decode | 59 | 1,159.59 | 19,654,088 | 50.88 | 0 | 0 | 1.00×（基线） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

本报告是基准报告。BaoHuLu 的生成代码在所有 8 个维度上均给出了结果；其它库的报告都以此为比较基准。

BaoHuLu 在 JSON 编码、AllTypes Protobuf 编码/解码上表现突出，尤其是 AllTypes Protobuf 解码利用 `Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache，把分配控制在 62 allocs/op（B/op 中约 60%–70% 来自每次 `Reset()` 后重建的字符串 arena），远低于通用生成器的数千次分配。在纯标量 ValueTypes 的 Protobuf 编码/解码上，生成代码的通用安全/兼容检查和逐字节 fixed 字段写入带来了额外开销，因此落后于 vtprotobuf/gogo。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 523.28 | 4,081 | 245,060.00 | 1,005,443 | 27 |
| `AllTypes_ProtobufEncodeAlloc` | 538.65 | 6,663 | 150,078.00 | 408,316 | 24 |
| `AllTypes_ProtobufEncodeVT` | 711.27 | 8,799 | 113,654.00 | 0 | 0 |
| `ValueTypes_JSONEncodeAlloc` | 1,009.13 | 4,349,717 | 229.90 | 504 | 6 |
| `ValueTypes_ProtobufEncodeAlloc` | 1,246.57 | 21,128,248 | 47.33 | 64 | 1 |
| `ValueTypes_ProtobufEncodeAppend` | 1,596.75 | 27,063,599 | 36.95 | 0 | 0 |

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 go test ./baohulu -run '^$' -bench . -benchmem -benchtime=1s -count=5
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
