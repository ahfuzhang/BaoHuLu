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

BaoHuLu 是 schema 驱动的 Go 代码生成器。JSON 编码直接向调用方 buffer append，不经过反射。JSON 解码使用内置的单遍读取器 `jsonscan`，不建 AST，游标从头扫到尾、值直接写入字段；按 ToJSON 输出顺序预测下一个字段名，用两次 8 字节比较确认，猜错时按 key 的第一个 8 字节查哈希表。嵌套 message、repeated 和 map 字段各由一个泛型 helper 读取；字符串和 bytes 拷贝进每个对象一块的 `strArena`（`Reset()` 释放，下次解码重新创建），解码结果不引用输入；`Readonly*` 对象复用 map/slice 的底层容量，字段还没有容量时先数一遍元素个数再一次分配。Protobuf 编码根据消息形状选择路径：所有字段均为定长标量的消息在 `ToProtobuf` 中预留最大编码上界后单遍前向写入（`PutVarintNoCheck` / `PutFixed*NoCheck`），含 map/嵌套 message 的消息使用 `ToProtobufByAppend`；`ToProtobufVT` 作为 backward-fill 对照保留在附录。Protobuf 解码同样使用 `Readonly*` 复用 map/slice 容量，并在 `Reset()` 中清空 map。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,561.24 | 12,175 | 82,136.00 | 0 | 0 | 1.00×（基线） |
| AllTypes JSON decode | 128,234 | 763.45 | 5,954 | 167,966.00 | 177,366 | 62 | 1.00×（基线） |
| ValueTypes JSON encode | 232 | 2,722.05 | 11,732,958 | 85.23 | 0 | 0 | 1.00×（基线） |
| ValueTypes JSON decode | 232 | 2,737.14 | 11,798,018 | 84.76 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf encode | 80,839 | 1,309.77 | 16,202 | 61,720.00 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf decode | 80,839 | 1,077.54 | 13,329 | 75,022.00 | 129,807 | 62 | 1.00×（基线） |
| ValueTypes Protobuf encode | 59 | 11,982.13 | 203,086,921 | 4.92 | 0 | 0 | 1.00×（基线） |
| ValueTypes Protobuf decode | 59 | 2,730.22 | 46,274,873 | 21.61 | 0 | 0 | 1.00×（基线） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本报告是基准报告。BaoHuLu (golang) 的生成代码在所有 8 个维度上均给出了结果；其它库（包括 BaoHuLu 的 rust / csharp 实现）的报告都以此为比较基准。

AllTypes Protobuf 解码利用 `Readonly*` + `Reset()` 复用 map/slice 容量，把分配控制在 62 allocs/op（B/op 中约 60%–70% 来自每次 `Reset()` 后重建的字符串 arena），远低于通用生成器的数千次分配。ValueTypes Protobuf 采用单遍预留上界写入：编码为 4.9 ns/op（vtprotobuf 12.6、gogo 12.5 ns/op），解码为 21.6 ns/op（vtprotobuf 19.4、gogo 19.3 ns/op）。JSON 解码走单遍读取器 `jsonscan`：ValueTypes 84.8 ns/op、0 allocs/op；AllTypes 167,966.0 ns/op、62 allocs/op。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 803.40 | 6,265 | 159,615.00 | 1,005,438 | 27 |
| `AllTypes_ProtobufEncodeAlloc` | 891.01 | 11,022 | 90,727.00 | 363,258 | 22 |
| `AllTypes_ProtobufEncodeVT` | 1,065.37 | 13,179 | 75,879.00 | 0 | 0 |
| `ValueTypes_JSONEncodeAlloc` | 1,519.32 | 6,548,788 | 152.70 | 504 | 6 |
| `ValueTypes_ProtobufEncodeAlloc` | 3,275.96 | 55,524,708 | 18.01 | 112 | 1 |
| `ValueTypes_ProtobufEncodeAppend` | 2,859.91 | 48,473,097 | 20.63 | 0 | 0 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test ./baohulu -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
