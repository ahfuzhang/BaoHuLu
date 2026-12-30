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
| AllTypes JSON encode | 128,234 | 1,151.34 | 8,978 | 111,378.00 | 0 | 0 | 1.00×（基线） |
| AllTypes JSON decode | 128,234 | 451.95 | 3,524 | 283,732.00 | 182,311 | 62 | 1.00×（基线） |
| ValueTypes JSON encode | 232 | 2,292.49 | 9,881,423 | 101.20 | 0 | 0 | 1.00×（基线） |
| ValueTypes JSON decode | 232 | 2,180.45 | 9,398,496 | 106.40 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf encode | 80,839 | 882.18 | 10,913 | 91,635.00 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf decode | 80,839 | 706.67 | 8,742 | 114,394.00 | 133,650 | 62 | 1.00×（基线） |
| ValueTypes Protobuf encode | 59 | 9,838.25 | 166,750,042 | 6.00 | 0 | 0 | 1.00×（基线） |
| ValueTypes Protobuf decode | 59 | 2,450.17 | 41,528,239 | 24.08 | 0 | 0 | 1.00×（基线） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本报告是基准报告。BaoHuLu (golang) 的生成代码在所有 8 个维度上均给出了结果；其它库（包括 BaoHuLu 的 rust / csharp 实现）的报告都以此为比较基准。

BaoHuLu 在 JSON 编码和全部 4 个 Protobuf 维度上表现突出。AllTypes Protobuf 解码利用 `Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache，把分配控制在 62 allocs/op，远低于通用生成器的数千次分配。Protobuf 编码对 fixed32/fixed64/float/double 使用 `binary.LittleEndian.PutUint32/PutUint64`，ValueTypes 编码为 6.0 ns/op（vtprotobuf 23.6、gogo 24.3 ns/op）。`FromProtobuf` 内联了 tag 解析（1/2 字节 tag 快速路径，仅字段号 ≥ 2048 时回退到 `utils.ConsumeTag`）和 varint 解码（单字节快速路径，局部变量累加），fixed 字段直接用 `binary.LittleEndian.Uint64/Uint32` 读取；ValueTypes 解码为 24.1 ns/op（vtprotobuf 30.6、gogo 30.1 ns/op），AllTypes 解码为 114,394.0 ns/op。ValueTypes JSON 解码走单遍读取器 `jsonscan`（106.4 ns/op），AllTypes JSON 解码仍先构建 `fastjson` AST 再遍历。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 529.61 | 4,130 | 242,128.00 | 1,005,442 | 27 |
| `AllTypes_ProtobufEncodeAlloc` | 581.14 | 7,189 | 139,104.00 | 363,260 | 22 |
| `AllTypes_ProtobufEncodeVT` | 726.34 | 8,985 | 111,297.00 | 0 | 0 |
| `ValueTypes_JSONEncodeAlloc` | 1,008.26 | 4,345,937 | 230.10 | 504 | 6 |
| `ValueTypes_ProtobufEncodeAlloc` | 1,730.21 | 29,325,513 | 34.10 | 112 | 1 |
| `ValueTypes_ProtobufEncodeAppend` | 1,680.91 | 28,490,028 | 35.10 | 0 | 0 |

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 go test ./baohulu -run '^$' -bench . -benchmem -benchtime=1s -count=5
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
