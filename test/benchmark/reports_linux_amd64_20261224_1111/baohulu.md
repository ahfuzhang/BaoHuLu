# BaoHuLu 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | BaoHuLu |
| 版本 | local workspace (current checkout) |
| 语言 | Go |
| 仓库 | https://github.com/ahfuzhang/BaoHuLu |
| 测试目录 | `test/benchmark/baohulu` |
| 调用 API | 生成代码：`ToJSON` / `FromJSON` / `ToProtobuf` / `FromProtobuf`，配合 `Readonly*` + `Reset()` 复用状态 |

## 实现说明

BaoHuLu 是 schema 驱动的 Go 代码生成器。JSON 编码直接向调用方 buffer append，不经过反射；JSON 解码使用内置的 `fastjson` parser/AST，并通过 `Readonly*` 对象复用 parser cache 以及 map/slice 的底层容量（`Reset()` 会释放 `strArena`，下次解码重新创建）。Protobuf 编码根据消息形状选择路径：不含 map/嵌套 message 的消息使用 backward-fill （`ToProtobufVT`），含 map/嵌套 message 的消息使用 forward append（`ToProtobufByAppend`）；Protobuf 解码同样使用 `Readonly*` 复用 parser cache 和 map/slice 容量，并在 `Reset()` 中清空 map。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,143.95 | 8,921 | 112,098.00 | 0 | 0 | 1.00×（基线） |
| AllTypes JSON decode | 128,234 | 411.71 | 3,211 | 311,464.00 | 182,406 | 62 | 1.00×（基线） |
| ValueTypes JSON encode | 232 | 2,294.76 | 9,891,197 | 101.10 | 0 | 0 | 1.00×（基线） |
| ValueTypes JSON decode | 232 | 678.56 | 2,924,832 | 341.90 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf encode | 80,839 | 877.93 | 10,860 | 92,079.00 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf decode | 80,839 | 704.13 | 8,710 | 114,807.00 | 133,651 | 62 | 1.00×（基线） |
| ValueTypes Protobuf encode | 59 | 9,818.61 | 166,417,041 | 6.01 | 0 | 0 | 1.00×（基线） |
| ValueTypes Protobuf decode | 59 | 2,447.12 | 41,476,566 | 24.11 | 0 | 0 | 1.00×（基线） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

本报告是基准报告。BaoHuLu 的生成代码在所有 8 个维度上均给出了结果；其它库的报告都以此为比较基准。

BaoHuLu 在 JSON 编码和全部 4 个 Protobuf 维度上表现突出。AllTypes Protobuf 解码利用 `Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache，把分配控制在 62 allocs/op，远低于通用生成器的数千次分配。Protobuf 编码对 fixed32/fixed64/float/double 使用 `binary.LittleEndian.PutUint32/PutUint64`，ValueTypes 编码为 6.0 ns/op（vtprotobuf 23.6、gogo 24.3 ns/op）。`FromProtobuf` 内联了 tag 解析（1/2 字节 tag 快速路径，仅字段号 ≥ 2048 时回退到 `utils.ConsumeTag`）和 varint 解码（单字节快速路径，局部变量累加），fixed 字段直接用 `binary.LittleEndian.Uint64/Uint32` 读取；ValueTypes 解码为 24.1 ns/op（vtprotobuf 30.6、gogo 29.4 ns/op），AllTypes 解码为 114,807.0 ns/op。JSON 解码仍需先构建 `fastjson` AST，在 ValueTypes 这类小消息上落后于直接扫描写字段的库。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 523.30 | 4,081 | 245,048.00 | 1,005,443 | 27 |
| `AllTypes_ProtobufEncodeAlloc` | 586.52 | 7,255 | 137,829.00 | 363,260 | 22 |
| `AllTypes_ProtobufEncodeVT` | 724.53 | 8,963 | 111,574.00 | 0 | 0 |
| `ValueTypes_JSONEncodeAlloc` | 1,008.26 | 4,345,937 | 230.10 | 504 | 6 |
| `ValueTypes_ProtobufEncodeAlloc` | 1,747.11 | 29,612,082 | 33.77 | 112 | 1 |
| `ValueTypes_ProtobufEncodeAppend` | 1,619.99 | 27,457,441 | 36.42 | 0 | 0 |

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 go test ./baohulu -run '^$' -bench . -benchmem -benchtime=1s -count=5
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
