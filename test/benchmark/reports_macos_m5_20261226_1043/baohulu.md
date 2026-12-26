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
| AllTypes JSON encode | 128,234 | 1,515.64 | 11,819 | 84,607.00 | 0 | 0 | 1.00×（基线） |
| AllTypes JSON decode | 128,234 | 583.10 | 4,547 | 219,916.00 | 182,058 | 62 | 1.00×（基线） |
| ValueTypes JSON encode | 232 | 2,722.05 | 11,732,958 | 85.23 | 0 | 0 | 1.00×（基线） |
| ValueTypes JSON decode | 232 | 902.72 | 3,891,051 | 257.00 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf encode | 80,839 | 1,288.85 | 15,943 | 62,722.00 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf decode | 80,839 | 1,110.85 | 13,742 | 72,772.00 | 133,646 | 62 | 1.00×（基线） |
| ValueTypes Protobuf encode | 59 | 12,124.95 | 205,507,604 | 4.87 | 0 | 0 | 1.00×（基线） |
| ValueTypes Protobuf decode | 59 | 2,691.61 | 45,620,438 | 21.92 | 0 | 0 | 1.00×（基线） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

本报告是基准报告。BaoHuLu 的生成代码在所有 8 个维度上均给出了结果；其它库的报告都以此为比较基准。

BaoHuLu 在 JSON 编码、AllTypes Protobuf 编码/解码上表现突出，尤其是 AllTypes Protobuf 解码利用 `Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache，把分配控制在 62 allocs/op（B/op 中约 60%–70% 来自每次 `Reset()` 后重建的字符串 arena），远低于通用生成器的数千次分配。在纯标量 ValueTypes 的 Protobuf 编码/解码上，生成代码的通用安全/兼容检查等固定开销仍使其略落后于 vtprotobuf/gogo。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 804.37 | 6,273 | 159,421.00 | 1,005,438 | 27 |
| `AllTypes_ProtobufEncodeAlloc` | 900.51 | 11,140 | 89,770.00 | 363,258 | 22 |
| `AllTypes_ProtobufEncodeVT` | 1,064.39 | 13,167 | 75,949.00 | 0 | 0 |
| `ValueTypes_JSONEncodeAlloc` | 1,470.22 | 6,337,136 | 157.80 | 504 | 6 |
| `ValueTypes_ProtobufEncodeAlloc` | 3,275.96 | 55,524,708 | 18.01 | 112 | 1 |
| `ValueTypes_ProtobufEncodeAppend` | 2,865.47 | 48,567,266 | 20.59 | 0 | 0 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test ./baohulu -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
