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

BaoHuLu 是 schema 驱动的 Go 代码生成器。JSON 编码直接向调用方 buffer append，不经过反射。JSON 解码使用内置的单遍读取器 `jsonscan`，不建 AST，游标从头扫到尾、值直接写入字段；按 ToJSON 输出顺序预测下一个字段名，用两次 8 字节比较确认，猜错时按 key 的第一个 8 字节查哈希表。嵌套 message、repeated 和 map 字段各由一个泛型 helper 读取；字符串和 bytes 拷贝进每个对象一块的 `strArena`（`Reset()` 释放，下次解码重新创建），解码结果不引用输入；`Readonly*` 对象复用 map/slice 的底层容量，字段还没有容量时先数一遍元素个数再一次分配。Protobuf 编码根据消息形状选择路径：所有字段均为定长标量的消息在 `ToProtobuf` 中预留最大编码上界后单遍前向写入（`PutVarintNoCheck` / `PutFixed*NoCheck`），含 map/嵌套 message 的消息使用 `ToProtobufByAppend`：tag 在生成时展开为字节常量，`AppendVarint` 只保留可内联的 1 字节快路径；只含定长标量的嵌套 message（如 ValueTypes，最多 112 字节）先写 1 字节长度占位、写完再回填（长度需要 2 字节以上时 memmove 一次），不再先调用 `ProtobufSize()`；其他嵌套 message 仍先算大小再写入。`ToProtobufVT` 作为 backward-fill 对照保留在附录。Protobuf 解码同样使用 `Readonly*` 复用 map/slice 容量，并在 `Reset()` 中清空 map。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,695.21 | 13,220 | 75,645.00 | 0 | 0 | 1.00×（基线） |
| AllTypes JSON decode | 128,234 | 838.23 | 6,537 | 152,982.00 | 177,364 | 62 | 1.00×（基线） |
| ValueTypes JSON encode | 232 | 2,787.79 | 12,016,342 | 83.22 | 0 | 0 | 1.00×（基线） |
| ValueTypes JSON decode | 232 | 2,819.98 | 12,155,099 | 82.27 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf encode | 80,839 | 2,006.03 | 24,815 | 40,298.00 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf decode | 80,839 | 1,135.76 | 14,050 | 71,176.00 | 129,805 | 62 | 1.00×（基线） |
| ValueTypes Protobuf encode | 59 | 12,893.36 | 218,531,469 | 4.58 | 0 | 0 | 1.00×（基线） |
| ValueTypes Protobuf decode | 59 | 2,955.91 | 50,100,200 | 19.96 | 0 | 0 | 1.00×（基线） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本报告是基准报告。BaoHuLu (golang) 的生成代码在所有 8 个维度上均给出了结果；其它库（包括 BaoHuLu 的 rust / csharp 实现）的报告都以此为比较基准。

AllTypes Protobuf 解码利用 `Readonly*` + `Reset()` 复用 map/slice 容量，把分配控制在 62 allocs/op（B/op 中约 60%–70% 来自每次 `Reset()` 后重建的字符串 arena），远低于通用生成器的数千次分配。ValueTypes Protobuf 采用单遍预留上界写入：编码为 4.6 ns/op（vtprotobuf 11.8、gogo 11.8 ns/op），解码为 20.0 ns/op（vtprotobuf 18.1、gogo 17.9 ns/op）。JSON 解码走单遍读取器 `jsonscan`：ValueTypes 82.3 ns/op、0 allocs/op；AllTypes 152,982.0 ns/op、62 allocs/op。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 775.36 | 6,046 | 165,386.00 | 1,005,442 | 27 |
| `AllTypes_ProtobufEncodeAlloc` | 1,134.34 | 14,032 | 71,265.00 | 363,260 | 22 |
| `AllTypes_ProtobufEncodeVT` | 1,138.98 | 14,089 | 70,975.00 | 0 | 0 |
| `ValueTypes_JSONEncodeAlloc` | 1,570.75 | 6,770,481 | 147.70 | 504 | 6 |
| `ValueTypes_ProtobufEncodeAlloc` | 3,196.10 | 54,171,181 | 18.46 | 112 | 1 |
| `ValueTypes_ProtobufEncodeAppend` | 9,272.36 | 157,158,573 | 6.36 | 0 | 0 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./baohulu -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
