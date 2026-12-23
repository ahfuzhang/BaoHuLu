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
| AllTypes JSON encode | 128,234 | 1,541.85 | 12,024 | 83,169.00 | 0 | 0 | 1.00×（基线） |
| AllTypes JSON decode | 128,234 | 593.67 | 4,630 | 216,002.00 | 182,067 | 62 | 1.00×（基线） |
| ValueTypes JSON encode | 232 | 2,630.09 | 11,336,583 | 88.21 | 0 | 0 | 1.00×（基线） |
| ValueTypes JSON decode | 232 | 902.72 | 3,891,051 | 257.00 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf encode | 80,839 | 1,276.84 | 15,795 | 63,312.00 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf decode | 80,839 | 1,128.23 | 13,957 | 71,651.00 | 133,646 | 62 | 1.00×（基线） |
| ValueTypes Protobuf encode | 59 | 4,184.40 | 70,921,986 | 14.10 | 0 | 0 | 1.00×（基线） |
| ValueTypes Protobuf decode | 59 | 2,910.71 | 49,333,991 | 20.27 | 0 | 0 | 1.00×（基线） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

本报告是基准报告。BaoHuLu 的生成代码在所有 8 个维度上均给出了结果；其它库的报告都以此为比较基准。

BaoHuLu 在 JSON 编码、AllTypes Protobuf 编码/解码上表现突出，尤其是 AllTypes Protobuf 解码利用 `Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache，把分配控制在 62 allocs/op（B/op 中约 60%–70% 来自每次 `Reset()` 后重建的字符串 arena），远低于通用生成器的数千次分配。在纯标量 ValueTypes 的 Protobuf 编码/解码上，生成代码的通用安全/兼容检查等固定开销仍使其略落后于 vtprotobuf/gogo。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 732.30 | 5,711 | 175,112.00 | 1,005,442 | 27 |
| `AllTypes_ProtobufEncodeAlloc` | 838.03 | 10,367 | 96,463.00 | 408,316 | 24 |
| `AllTypes_ProtobufEncodeVT` | 1,082.88 | 13,395 | 74,652.00 | 0 | 0 |
| `ValueTypes_JSONEncodeAlloc` | 1,519.32 | 6,548,788 | 152.70 | 504 | 6 |
| `ValueTypes_ProtobufEncodeAlloc` | 2,612.93 | 44,286,980 | 22.58 | 64 | 1 |
| `ValueTypes_ProtobufEncodeAppend` | 2,939.71 | 49,825,610 | 20.07 | 0 | 0 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./baohulu -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
