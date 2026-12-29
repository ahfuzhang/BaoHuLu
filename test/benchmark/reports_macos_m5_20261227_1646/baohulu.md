# BaoHuLu (golang) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | BaoHuLu (golang) |
| 版本 | local workspace (current checkout) |
| 语言 | Go |
| 仓库 | https://github.com/ahfuzhang/BaoHuLu |
| 测试目录 | `test/benchmark/baohulu` |
| 调用 API | 生成代码：`ToJSON` / `FromJSON` / `ToProtobuf` / `FromProtobuf`，配合 `Readonly*` + `Reset()` 复用状态 |

## 实现说明

BaoHuLu 是 schema 驱动的 Go 代码生成器。JSON 编码直接向调用方 buffer append，不经过反射。JSON 解码分两种：值类型 message（字段只有数字、bool、枚举，如 ValueTypes）的 `FromJSON` 使用内置的单遍读取器 `jsonscan`，不建 AST，游标从头扫到尾、值直接写入字段；按 ToJSON 输出顺序预测下一个字段名，用两次 8 字节比较确认，猜错时按 key 的第一个 8 字节查哈希表。其它 message（如 AllTypes）使用内置的 `fastjson` parser/AST，并通过 `Readonly*` 对象复用 parser cache 以及 map/slice 的底层容量（`Reset()` 会释放 `strArena`，下次解码重新创建）。Protobuf 编码根据消息形状选择路径：所有字段均为定长标量的消息在 `ToProtobuf` 中预留最大编码上界后单遍前向写入（`PutVarintNoCheck` / `PutFixed*NoCheck`），含 map/嵌套 message 的消息使用 `ToProtobufByAppend`；`ToProtobufVT` 作为 backward-fill 对照保留在附录。Protobuf 解码同样使用 `Readonly*` 复用 parser cache 和 map/slice 容量，并在 `Reset()` 中清空 map。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,488.31 | 11,606 | 86,161.00 | 0 | 0 | 1.00×（基线） |
| AllTypes JSON decode | 128,234 | 588.28 | 4,588 | 217,980.00 | 182,052 | 62 | 1.00×（基线） |
| ValueTypes JSON encode | 232 | 2,732.95 | 11,779,951 | 84.89 | 0 | 0 | 1.00×（基线） |
| ValueTypes JSON decode | 232 | 2,803.96 | 12,086,053 | 82.74 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf encode | 80,839 | 1,248.96 | 15,450 | 64,725.00 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf decode | 80,839 | 1,049.75 | 12,986 | 77,008.00 | 133,646 | 62 | 1.00×（基线） |
| ValueTypes Protobuf encode | 59 | 11,849.77 | 200,843,543 | 4.98 | 0 | 0 | 1.00×（基线） |
| ValueTypes Protobuf decode | 59 | 3,250.69 | 55,096,419 | 18.15 | 0 | 0 | 1.00×（基线） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本报告是基准报告。BaoHuLu (golang) 的生成代码在所有 8 个维度上均给出了结果；其它库（包括 BaoHuLu 的 rust / csharp 实现）的报告都以此为比较基准。

AllTypes Protobuf 解码利用 `Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache，把分配控制在 62 allocs/op（B/op 中约 60%–70% 来自每次 `Reset()` 后重建的字符串 arena），远低于通用生成器的数千次分配。ValueTypes Protobuf 采用单遍预留上界写入：编码为 5.0 ns/op（vtprotobuf 12.7、gogo 12.6 ns/op），解码为 18.1 ns/op（vtprotobuf 19.4、gogo 19.6 ns/op）。ValueTypes JSON 解码走单遍读取器 `jsonscan`：82.7 ns/op、0 allocs/op；AllTypes JSON 解码仍先构建 `fastjson` AST 再遍历（217,980.0 ns/op）。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 788.05 | 6,145 | 162,724.00 | 1,005,436 | 27 |
| `AllTypes_ProtobufEncodeAlloc` | 872.50 | 10,793 | 92,652.00 | 363,258 | 22 |
| `AllTypes_ProtobufEncodeVT` | 1,051.13 | 13,003 | 76,907.00 | 0 | 0 |
| `ValueTypes_JSONEncodeAlloc` | 1,516.34 | 6,535,948 | 153.00 | 504 | 6 |
| `ValueTypes_ProtobufEncodeAlloc` | 3,217.01 | 54,525,627 | 18.34 | 112 | 1 |
| `ValueTypes_ProtobufEncodeAppend` | 2,676.95 | 45,372,051 | 22.04 | 0 | 0 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test ./baohulu -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
