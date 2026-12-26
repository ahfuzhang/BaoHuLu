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
| AllTypes JSON encode | 128,234 | 1,541.37 | 12,020 | 83,195.00 | 0 | 0 | 1.00×（基线） |
| AllTypes JSON decode | 128,234 | 586.13 | 4,571 | 218,781.00 | 182,066 | 62 | 1.00×（基线） |
| ValueTypes JSON encode | 232 | 2,729.73 | 11,766,090 | 84.99 | 0 | 0 | 1.00×（基线） |
| ValueTypes JSON decode | 232 | 886.85 | 3,822,630 | 261.60 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf encode | 80,839 | 1,304.40 | 16,136 | 61,974.00 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf decode | 80,839 | 1,129.10 | 13,967 | 71,596.00 | 133,646 | 62 | 1.00×（基线） |
| ValueTypes Protobuf encode | 59 | 12,105.05 | 205,170,291 | 4.87 | 0 | 0 | 1.00×（基线） |
| ValueTypes Protobuf decode | 59 | 3,503.56 | 59,382,423 | 16.84 | 0 | 0 | 1.00×（基线） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本报告是基准报告。BaoHuLu (golang) 的生成代码在所有 8 个维度上均给出了结果；其它库（包括 BaoHuLu 的 rust / csharp 实现）的报告都以此为比较基准。

BaoHuLu 在 JSON 编码和全部 4 个 Protobuf 维度上排名第一。AllTypes Protobuf 解码利用 `Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache，把分配控制在 62 allocs/op（B/op 中约 60%–70% 来自每次 `Reset()` 后重建的字符串 arena），远低于通用生成器的数千次分配。ValueTypes Protobuf 采用单遍预留上界写入：编码为 4.9 ns/op（vtprotobuf 12.6、gogo 12.5 ns/op），解码为 16.8 ns/op（vtprotobuf 19.4、gogo 19.4 ns/op）。JSON 解码仍受 `fastjson` AST 构建影响，在 AllTypes 和 ValueTypes 上分别落后于直接扫描/专用解码器。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 807.11 | 6,294 | 158,880.00 | 1,005,437 | 27 |
| `AllTypes_ProtobufEncodeAlloc` | 881.20 | 10,901 | 91,737.00 | 363,258 | 22 |
| `AllTypes_ProtobufEncodeVT` | 1,058.98 | 13,100 | 76,337.00 | 0 | 0 |
| `ValueTypes_JSONEncodeAlloc` | 1,428.57 | 6,157,635 | 162.40 | 504 | 6 |
| `ValueTypes_ProtobufEncodeAlloc` | 3,263.27 | 55,309,735 | 18.08 | 112 | 1 |
| `ValueTypes_ProtobufEncodeAppend` | 2,821.62 | 47,824,008 | 20.91 | 0 | 0 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test ./baohulu -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
