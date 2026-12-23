# BaoHuLu 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | BaoHuLu |
| 版本 | local workspace (branch feat/benchmark-compare) |
| 语言 | Go |
| 仓库 | https://github.com/ahfuzhang/BaoHuLu |
| 测试目录 | `test/benchmark/baohulu` |
| 调用 API | 生成代码：`ToJSON` / `FromJSON` / `ToProtobuf` / `FromProtobuf`，配合 `Readonly*` + `Reset()` 复用状态 |

## 实现说明

BaoHuLu 是 schema 驱动的 Go 代码生成器。JSON 编码直接向调用方 buffer append，不经过反射；JSON 解码使用内置的 `fastjson` parser/AST，并通过 `Readonly*` 对象复用 parser cache 以及 map/slice 的底层容量（`Reset()` 会释放 `strArena`，下次解码重新创建）。Protobuf 编码根据消息形状选择路径：不含 map/嵌套 message 的消息使用 backward-fill （`ToProtobufVT`），含 map/嵌套 message 的消息使用 forward append（`ToProtobufByAppend`）；Protobuf 解码同样使用 `Readonly*` 复用 parser cache 和 map/slice 容量，并在 `Reset()` 中清空 map。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,538.96 | 12,001 | 83,325.00 | 0 | 0 | 1.00×（基线） |
| AllTypes JSON decode | 128,234 | 575.42 | 4,487 | 222,853.00 | 182,090 | 62 | 1.00×（基线） |
| ValueTypes JSON encode | 232 | 2,604.40 | 11,225,864 | 89.08 | 0 | 0 | 1.00×（基线） |
| ValueTypes JSON decode | 232 | 898.53 | 3,872,967 | 258.20 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf encode | 80,839 | 1,233.83 | 15,263 | 65,519.00 | 0 | 0 | 1.00×（基线） |
| AllTypes Protobuf decode | 80,839 | 924.55 | 11,437 | 87,436.00 | 133,648 | 62 | 1.00×（基线） |
| ValueTypes Protobuf encode | 59 | 3,375.29 | 57,208,238 | 17.48 | 0 | 0 | 1.00×（基线） |
| ValueTypes Protobuf decode | 59 | 1,824.37 | 30,921,459 | 32.34 | 0 | 0 | 1.00×（基线） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

本报告是基准报告。BaoHuLu 的生成代码在所有 8 个维度上均给出了结果；其它库的报告都以此为比较基准。

BaoHuLu 在 JSON 编码、AllTypes Protobuf 编码/解码上表现突出，尤其是 AllTypes Protobuf 解码利用 `Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache，把分配控制在 62 allocs/op（B/op 中约 60%–70% 来自每次 `Reset()` 后重建的字符串 arena），远低于通用生成器的数千次分配。在纯标量 ValueTypes 的 Protobuf 编码/解码上，生成代码的通用安全/兼容检查和逐字节 fixed 字段写入带来了额外开销，因此落后于 vtprotobuf/gogo。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 568.54 | 4,434 | 225,549.00 | 1,005,448 | 27 |
| `AllTypes_ProtobufEncodeAlloc` | 662.12 | 8,191 | 122,091.00 | 408,318 | 24 |
| `AllTypes_ProtobufEncodeVT` | 1,052.32 | 13,017 | 76,820.00 | 0 | 0 |
| `ValueTypes_JSONEncodeAlloc` | 1,354.35 | 5,837,712 | 171.30 | 504 | 6 |
| `ValueTypes_ProtobufEncodeAlloc` | 2,104.89 | 35,676,061 | 28.03 | 64 | 1 |
| `ValueTypes_ProtobufEncodeAppend` | 2,818.92 | 47,778,309 | 20.93 | 0 | 0 |

## 复现方式

```bash
cd test/benchmark
go test ./baohulu -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
