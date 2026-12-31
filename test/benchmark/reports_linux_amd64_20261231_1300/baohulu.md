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

BaoHuLu 是 schema 驱动的 Go 代码生成器。JSON 编码直接向调用方 buffer append，不经过反射。JSON 解码使用内置的单遍读取器 `jsonscan`，不建 AST，游标从头扫到尾、值直接写入字段；按 ToJSON 输出顺序预测下一个字段名，用两次 8 字节比较确认，猜错时按 key 的第一个 8 字节查哈希表。嵌套 message、repeated 和 map 字段各由一个泛型 helper 读取；字符串和 bytes 拷贝进每个对象一块的 `strArena`（`Reset()` 释放，下次解码重新创建），解码结果不引用输入；`Readonly*` 对象复用 map/slice 的底层容量，字段还没有容量时先数一遍元素个数再一次分配。Protobuf 编码根据消息形状选择路径：所有字段均为定长标量的消息在 `ToProtobuf` 中预留最大编码上界后单遍前向写入（`PutVarintNoCheck` / `PutFixed*NoCheck`），含 map/嵌套 message 的消息使用 `ToProtobufByAppend`；`ToProtobufVT` 作为 backward-fill 对照保留在附录。Protobuf 解码同样使用 `Readonly*` 复用 parser cache 和 map/slice 容量，并在 `Reset()` 中清空 map。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,174.72 | 9,161 | 109,161.00 | 0 | 0 | 1.00×（基线） |
| AllTypes JSON decode | 128,234 | 523.20 | 4,080 | 245,094.00 | 177,372 | 62 | 1.00×（基线） |
| ValueTypes JSON encode | 232 | 2,355.09 | 10,151,254 | 98.51 | 0 | 0 | 1.00×（基线） |
| ValueTypes JSON decode | 232 | 2,008.66 | 8,658,009 | 115.50 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf encode | 80,839 | 883.64 | 10,931 | 91,484.00 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf decode | 80,839 | 708.52 | 8,765 | 114,096.00 | 129,810 | 62 | 1.00×（基线） |
| ValueTypes Protobuf encode | 59 | 9,828.42 | 166,583,375 | 6.00 | 0 | 0 | 1.00×（基线） |
| ValueTypes Protobuf decode | 59 | 2,526.77 | 42,826,552 | 23.35 | 0 | 0 | 1.00×（基线） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本报告是基准报告。BaoHuLu (golang) 的生成代码在所有 8 个维度上均给出了结果；其它库（包括 BaoHuLu 的 rust / csharp 实现）的报告都以此为比较基准。

BaoHuLu 在 JSON 编码和全部 4 个 Protobuf 维度上表现突出。AllTypes Protobuf 解码利用 `Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache，把分配控制在 62 allocs/op，远低于通用生成器的数千次分配。Protobuf 编码对 fixed32/fixed64/float/double 使用 `binary.LittleEndian.PutUint32/PutUint64`，ValueTypes 编码为 6.0 ns/op（vtprotobuf 23.7、gogo 24.4 ns/op）。`FromProtobuf` 内联了 tag 解析（1/2 字节 tag 快速路径，仅字段号 ≥ 2048 时回退到 `utils.ConsumeTag`）和 varint 解码（单字节快速路径，局部变量累加），fixed 字段直接用 `binary.LittleEndian.Uint64/Uint32` 读取；ValueTypes 解码为 23.4 ns/op（vtprotobuf 30.3、gogo 30.4 ns/op），AllTypes 解码为 114,096.0 ns/op。JSON 解码走单遍读取器 `jsonscan`：ValueTypes 115.5 ns/op，AllTypes 245,094.0 ns/op。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 542.12 | 4,228 | 236,541.00 | 1,005,444 | 27 |
| `AllTypes_ProtobufEncodeAlloc` | 588.30 | 7,277 | 137,412.00 | 363,260 | 22 |
| `AllTypes_ProtobufEncodeVT` | 729.89 | 9,029 | 110,755.00 | 0 | 0 |
| `ValueTypes_JSONEncodeAlloc` | 1,026.55 | 4,424,779 | 226.00 | 504 | 6 |
| `ValueTypes_ProtobufEncodeAlloc` | 1,753.34 | 29,717,682 | 33.65 | 112 | 1 |
| `ValueTypes_ProtobufEncodeAppend` | 1,643.45 | 27,855,153 | 35.90 | 0 | 0 |

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 go test ./baohulu -run '^$' -bench . -benchmem -benchtime=1s -count=5
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
