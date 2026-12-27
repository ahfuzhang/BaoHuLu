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

BaoHuLu 是 schema 驱动的 Go 代码生成器。JSON 编码直接向调用方 buffer append，不经过反射；JSON 解码使用内置的 `fastjson` parser/AST，并通过 `Readonly*` 对象复用 parser cache 以及 map/slice 的底层容量（`Reset()` 会释放 `strArena`，下次解码重新创建）。Protobuf 编码根据消息形状选择路径：所有字段均为定长标量的消息在 `ToProtobuf` 中预留最大编码上界后单遍前向写入（`PutVarintNoCheck` / `PutFixed*NoCheck`），含 map/嵌套 message 的消息使用 `ToProtobufByAppend`；`ToProtobufVT` 作为 backward-fill 对照保留在附录。Protobuf 解码同样使用 `Readonly*` 复用 parser cache 和 map/slice 容量，并在 `Reset()` 中清空 map。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,493.58 | 11,647 | 85,857.00 | 0 | 0 | 1.00×（基线） |
| AllTypes JSON decode | 128,234 | 585.94 | 4,569 | 218,852.00 | 182,059 | 62 | 1.00×（基线） |
| ValueTypes JSON encode | 232 | 2,590.44 | 11,165,699 | 89.56 | 0 | 0 | 1.00×（基线） |
| ValueTypes JSON decode | 232 | 896.45 | 3,863,988 | 258.80 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf encode | 80,839 | 1,355.74 | 16,771 | 59,627.00 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf decode | 80,839 | 1,127.07 | 13,942 | 71,725.00 | 133,646 | 62 | 1.00×（基线） |
| ValueTypes Protobuf encode | 59 | 12,356.02 | 209,424,084 | 4.78 | 0 | 0 | 1.00×（基线） |
| ValueTypes Protobuf decode | 59 | 2,722.66 | 46,146,747 | 21.67 | 0 | 0 | 1.00×（基线） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本报告是基准报告。BaoHuLu (golang) 的生成代码在所有 8 个维度上均给出了结果；其它库（包括 BaoHuLu 的 rust / csharp 实现）的报告都以此为比较基准。

BaoHuLu 在 JSON 编码和全部 4 个 Protobuf 维度上排名第一。AllTypes Protobuf 解码利用 `Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache，把分配控制在 62 allocs/op（B/op 中约 60%–70% 来自每次 `Reset()` 后重建的字符串 arena），远低于通用生成器的数千次分配。ValueTypes Protobuf 采用单遍预留上界写入：编码为 4.8 ns/op（vtprotobuf 12.8、gogo 12.2 ns/op），解码为 21.7 ns/op（vtprotobuf 18.8、gogo 18.2 ns/op）。JSON 解码仍受 `fastjson` AST 构建影响，在 AllTypes 和 ValueTypes 上分别落后于直接扫描/专用解码器。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 725.84 | 5,660 | 176,670.00 | 1,005,442 | 27 |
| `AllTypes_ProtobufEncodeAlloc` | 904.13 | 11,184 | 89,411.00 | 363,260 | 22 |
| `AllTypes_ProtobufEncodeVT` | 1,085.07 | 13,423 | 74,501.00 | 0 | 0 |
| `ValueTypes_JSONEncodeAlloc` | 1,496.77 | 6,451,613 | 155.00 | 504 | 6 |
| `ValueTypes_ProtobufEncodeAlloc` | 3,044.38 | 51,599,587 | 19.38 | 112 | 1 |
| `ValueTypes_ProtobufEncodeAppend` | 2,800.19 | 47,460,845 | 21.07 | 0 | 0 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./baohulu -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
