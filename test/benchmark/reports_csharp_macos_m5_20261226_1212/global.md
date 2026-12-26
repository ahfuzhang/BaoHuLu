# BaoHuLu C# 序列化/反序列化性能对比报告

本报告比较 BaoHuLu C# 生成代码与 C#/.NET 生态中 7 个 JSON/protobuf 库（8 个对比项，System.Text.Json 分反射和源生成两种模式）在 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode 性能，共 8 个核心维度。方法与 Go 版报告（[`test/benchmark/reports/global.md`](../reports/global.md)）一致：同一份 canonical 输入、同一 MB/s 口径。代码位于 [`test/benchmark/csharp/`](../csharp)。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-26T12:29:00+08:00 |
| 操作系统 | macOS 27.0.1 (26A434) [Darwin 27.0.0] |
| CPU | Apple M5（10 logical cores） |
| .NET | .NET 10.0.15 (10.0.15, 10.0.1526.53008)，Arm64 RyuJIT，SDK 10.0.404 |
| BenchmarkDotNet | 0.15.8，`[MemoryDiagnoser]` |
| Job | launchCount=3, warmupCount=5, iterationCount=10, iterationTime=250ms；表中 ns/op 取所有实际迭代的中位数 |
| GC | Workstation，非并发（`ServerGarbageCollector=false`、`ConcurrentGarbageCollection=false`），TieredPGO 开启 |

## 数据与口径

| 消息 | JSON 字节 | Protobuf 字节 |
|---|---:|---:|
| AllTypes | 128,234 | 80,839 |
| ValueTypes | 232 | 59 |

- 核心指标 MB/s = canonical payload 字节数 × 10^9 ÷ ns/op ÷ 10^6；ns/op 为 BenchmarkDotNet 所有实际迭代（3 次 launch × 10 次迭代）的中位数。同时给出 ops/sec、B/op（`[MemoryDiagnoser]` 统计的托管堆分配）以及每 1000 次操作的 Gen0/Gen1 GC 次数（.NET 没有 Go 的 allocs/op）。
- 所有库先通过 `verify` 语义校验（见 [README](../csharp/README.md)#verify-校验了什么)），失败则不运行 benchmark。
- 编码主指标使用各库的复用/池化 API（BaoHuLu `RentedBuffer`、STJ 复用 `Utf8JsonWriter`、SpanJson `SerializeToArrayPool`、Utf8Json `SerializeUnsafe`、Google.Protobuf `CalculateSize`+`WriteTo(Span)`、protobuf-net `Serialize(Stream)`、LightProto `Serialize(IBufferWriter)`），size 计算计入计时；分配版 API 在附录。
- Decode：BaoHuLu 复用同一个 `Readonly*` 并在每次解码后 `Reset()`（与 Go 版一致），其它库每次新建对象；BaoHuLu 每次新建的对照见附录 `*DecodeFresh`（AllTypes JSON 233 µs、protobuf 86 µs，仍然分别排第 3 和第 1）。
- Newtonsoft.Json 与 Google.Protobuf JSON 基于 UTF-16 `TextWriter`/`TextReader`，benchmark 经 UTF-8 `StreamWriter`/`StreamReader` 处理同一份 UTF-8 字节（转码计入）。
- 输出格式差异（语义均一致，MB/s 统一按 canonical 大小计算）：BaoHuLu C# 把 64 位整数写成带引号的字符串（+3,060 / +10 字节）；Google.Protobuf JSON 是 proto3 JSON 映射（64 位整数加引号、带空格，`child_id` 用 proto 名），解码的是它自己的输出；Google.Protobuf 与 protobuf-net 的二进制输出省略 map entry 中为 0 的 key（−122 字节）。
- 运行时机器上有其它负载（桌面应用，load average 约 2.54 / 2.50 / 2.41，共 10 logical cores），每个库的 3 次 launch 中位数一致性见 `results.json` 的 `launch_medians_ns`。

### 各库实际输出大小

所有库的编码输出都经过 `verify` 语义校验；下表是实际写出的字节数（MB/s 仍统一按 canonical 大小计算）。

| 库 | AllTypes JSON | ValueTypes JSON | AllTypes Protobuf | ValueTypes Protobuf |
|---|---:|---:|---:|---:|
| BaoHuLu | 131,294 | 242 | 80,839 | 59 |
| System.Text.Json | 128,234 | 232 | — | — |
| System.Text.Json (source gen) | 128,234 | 232 | — | — |
| Newtonsoft.Json | 128,234 | 232 | — | — |
| SpanJson | 128,234 | 232 | — | — |
| Utf8Json | 128,234 | 232 | — | — |
| Google.Protobuf | 149,451 | 271 | 80,717 | 59 |
| protobuf-net | — | — | 80,717 | 59 |
| LightProto | — | — | 80,839 | 59 |
| *canonical* | 128,234 | 232 | 80,839 | 59 |

## 超过 BaoHuLu 的库及原因

没有任何库在任何维度上超过 BaoHuLu。
## 8 个维度的排行榜与柱图

### AllTypes JSON encode

![AllTypes JSON encode](charts/alltypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 1,316.83 | 10,269 | 97,381 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 1,198.47 | 9,346 | 106,998 | 312 | 0.000 | 0.000 | 0.91× |
| 3 | [System.Text.Json](system_text_json.md) | 1,197.35 | 9,337 | 107,098 | 312 | 0.000 | 0.000 | 0.91× |
| 4 | [SpanJson](spanjson.md) | 919.98 | 7,174 | 139,388 | 2,120 | 0.000 | 0.000 | 0.70× |
| 5 | [Utf8Json](utf8json.md) | 751.00 | 5,856 | 170,751 | 141,893 | 40.984 | 40.984 | 0.57× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 491.00 | 3,829 | 261,170 | 293,712 | 34.230 | 0.000 | 0.37× |
| 7 | [Google.Protobuf](google_protobuf.md) | 251.59 | 1,962 | 509,698 | 503,560 | 58.824 | 0.000 | 0.19× |

### AllTypes JSON decode

![AllTypes JSON decode](charts/alltypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 992.06 | 7,736 | 129,261 | 370,040 | 43.905 | 13.430 | 1.00× |
| 2 | [SpanJson](spanjson.md) | 706.78 | 5,512 | 181,435 | 527,424 | 61.328 | 21.645 | 0.71× |
| 3 | [Utf8Json](utf8json.md) | 594.25 | 4,634 | 215,790 | 538,152 | 64.180 | 22.550 | 0.60× |
| 4 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 470.07 | 3,666 | 272,800 | 622,480 | 71.429 | 26.786 | 0.47× |
| 5 | [System.Text.Json](system_text_json.md) | 464.87 | 3,625 | 275,852 | 622,480 | 72.198 | 24.784 | 0.47× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 235.28 | 1,835 | 545,028 | 835,670 | 98.684 | 32.895 | 0.24× |
| 7 | [Google.Protobuf](google_protobuf.md) | 142.93 | 1,115 | 897,203 | 2,576,869 | 267.361 | 97.222 | 0.14× |

### ValueTypes JSON encode

![ValueTypes JSON encode](charts/valuetypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 2,916.11 | 12,569,429 | 79.6 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [SpanJson](spanjson.md) | 1,571.23 | 6,772,536 | 147.7 | 0 | 0.000 | 0.000 | 0.54× |
| 3 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 1,549.32 | 6,678,095 | 149.7 | 0 | 0.000 | 0.000 | 0.53× |
| 4 | [System.Text.Json](system_text_json.md) | 1,535.41 | 6,618,131 | 151.1 | 0 | 0.000 | 0.000 | 0.53× |
| 5 | [Utf8Json](utf8json.md) | 1,515.50 | 6,532,343 | 153.1 | 0 | 0.000 | 0.000 | 0.52× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 584.64 | 2,520,016 | 396.8 | 824 | 0.098 | 0.000 | 0.20× |
| 7 | [Google.Protobuf](google_protobuf.md) | 272.44 | 1,174,312 | 851.6 | 584 | 0.068 | 0.000 | 0.09× |

### ValueTypes JSON decode

![ValueTypes JSON decode](charts/valuetypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 1,882.24 | 8,113,110 | 123.3 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [SpanJson](spanjson.md) | 1,400.52 | 6,036,712 | 165.7 | 96 | 0.011 | 0.000 | 0.74× |
| 3 | [Utf8Json](utf8json.md) | 833.96 | 3,594,674 | 278.2 | 96 | 0.011 | 0.000 | 0.44× |
| 4 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 651.25 | 2,807,108 | 356.2 | 96 | 0.011 | 0.000 | 0.35× |
| 5 | [System.Text.Json](system_text_json.md) | 644.93 | 2,779,862 | 359.7 | 96 | 0.010 | 0.000 | 0.34× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 228.15 | 983,404 | 1,017 | 6,120 | 0.731 | 0.008 | 0.12× |
| 7 | [Google.Protobuf](google_protobuf.md) | 169.12 | 728,955 | 1,372 | 6,360 | 0.759 | 0.006 | 0.09× |

### AllTypes Protobuf encode

![AllTypes Protobuf encode](charts/alltypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 2,103.15 | 26,016 | 38,437 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [protobuf-net](protobuf_net.md) | 725.79 | 8,978 | 111,381 | 1,720 | 0.000 | 0.000 | 0.35× |
| 3 | [LightProto](lightproto.md) | 700.26 | 8,662 | 115,441 | 4,520 | 0.460 | 0.000 | 0.33× |
| 4 | [Google.Protobuf](google_protobuf.md) | 656.55 | 8,122 | 123,128 | 2,288 | 0.000 | 0.000 | 0.31× |

### AllTypes Protobuf decode

![AllTypes Protobuf decode](charts/alltypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 1,017.89 | 12,592 | 79,418 | 394,952 | 46.954 | 1.269 | 1.00× |
| 2 | [LightProto](lightproto.md) | 643.51 | 7,960 | 125,622 | 525,976 | 62.500 | 18.649 | 0.63× |
| 3 | [Google.Protobuf](google_protobuf.md) | 456.88 | 5,652 | 176,935 | 810,288 | 78.125 | 28.125 | 0.45× |
| 4 | [protobuf-net](protobuf_net.md) | 423.18 | 5,235 | 191,030 | 523,816 | 61.738 | 22.866 | 0.42× |

### ValueTypes Protobuf encode

![ValueTypes Protobuf encode](charts/valuetypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 9,009.13 | 152,697,094 | 6.5 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [Google.Protobuf](google_protobuf.md) | 3,366.10 | 57,052,536 | 17.5 | 0 | 0.000 | 0.000 | 0.37× |
| 3 | [LightProto](lightproto.md) | 2,536.78 | 42,996,211 | 23.3 | 0 | 0.000 | 0.000 | 0.28× |
| 4 | [protobuf-net](protobuf_net.md) | 627.19 | 10,630,373 | 94.1 | 0 | 0.000 | 0.000 | 0.07× |

### ValueTypes Protobuf decode

![ValueTypes Protobuf decode](charts/valuetypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 3,401.90 | 57,659,385 | 17.3 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [Google.Protobuf](google_protobuf.md) | 1,617.23 | 27,410,697 | 36.5 | 104 | 0.012 | 0.000 | 0.48× |
| 3 | [LightProto](lightproto.md) | 1,395.47 | 23,652,011 | 42.3 | 96 | 0.011 | 0.000 | 0.41× |
| 4 | [protobuf-net](protobuf_net.md) | 507.10 | 8,594,907 | 116.3 | 104 | 0.012 | 0.000 | 0.15× |

## BaoHuLu：Go 与 C# 对比（同一台机器）

Go 数据由 `go test ./baohulu -bench . -benchmem -benchtime=1s -count=3` 在同一台机器上运行（go version go1.27.0 darwin/arm64），原始输出见 [`raw/go_baohulu.txt`](raw/go_baohulu.txt)。两边的 benchmark 写法一致（复用 buffer 编码、复用 `Readonly*` + `Reset()` 解码）。

| 维度 | Go MB/s | C# MB/s | C# / Go | Go B/op | C# B/op | Go allocs/op |
|---|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 1,510.34 | 1,316.83 | 0.87× | 0 | 0 | 0 |
| AllTypes JSON decode | 567.72 | 992.06 | 1.75× | 182,095 | 370,040 | 62 |
| ValueTypes JSON encode | 2,651.73 | 2,916.11 | 1.10× | 0 | 0 | 0 |
| ValueTypes JSON decode | 886.17 | 1,882.24 | 2.12× | 0 | 0 | 0 |
| AllTypes Protobuf encode | 1,285.65 | 2,103.15 | 1.64× | 0 | 0 | 0 |
| AllTypes Protobuf decode | 1,100.69 | 1,017.89 | 0.92× | 133,646 | 394,952 | 62 |
| ValueTypes Protobuf encode | 12,006.51 | 9,009.13 | 0.75× | 0 | 0 | 0 |
| ValueTypes Protobuf decode | 2,661.25 | 3,401.90 | 1.28× | 0 | 0 | 0 |

C# 版在 8 个维度中的 5 个快于 Go 版、3 个慢于 Go 版。JSON 解码改用流式读取器后，C# 的 AllTypes / ValueTypes 解码分别是 Go 的 1.75× / 2.12×（Go 版仍是 fastjson 先建 AST 再遍历）。Protobuf：AllTypes 编码 C# 是 Go 的 1.64×，ValueTypes 解码 1.28×；ValueTypes 编码 Go 的单遍 `ToProtobuf` 更快（C# 为 Go 的 0.75×），AllTypes 解码 C# 为 Go 的 0.92×。JSON 编码：AllTypes C# 为 Go 的 0.87×，ValueTypes 为 1.10×（C# 还多写了 64 位整数的引号，输出 242 vs 232 字节）。分配方面，C# AllTypes 解码每次 370–395 KB，Go 只有 134–182 KB（62 allocs/op）：Go 版把字符串集中分配在 arena 中，C# 版每个字符串单独分配，`Reset()` 还会丢弃嵌套 wrapper。

## 附录：变体 API

主指标之外的 API 变体（分配版编码、另一种复用 API、不复用对象的解码等），用于理解 API 选择带来的差异。

| 库 | 方法 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op |
|---|---|---:|---:|---:|---:|---:|---:|
| BaoHuLu | `AllTypes_JSONEncodeToArray` | 1,174.66 | 9,160 | 109,167 | 131,348 | 41.521 | 41.521 |
| BaoHuLu | `AllTypes_ProtobufEncodeToArray` | 1,842.86 | 22,797 | 43,866 | 80,864 | 9.602 | 0.000 |
| BaoHuLu | `AllTypes_JSONDecodeFresh` | 936.87 | 7,306 | 136,875 | 502,320 | 59.783 | 1.087 |
| BaoHuLu | `AllTypes_ProtobufDecodeFresh` | 912.73 | 11,291 | 88,569 | 527,232 | 60.811 | 29.139 |
| System.Text.Json | `AllTypes_JSONEncodeToArray` | 1,065.67 | 8,310 | 120,332 | 128,616 | 39.599 | 39.599 |
| System.Text.Json (source gen) | `AllTypes_JSONEncodeToArray` | 1,067.56 | 8,325 | 120,119 | 128,616 | 39.773 | 39.773 |
| Newtonsoft.Json | `AllTypes_JSONEncodeToString` | 398.87 | 3,110 | 321,493 | 824,543 | 76.471 | 76.471 |
| SpanJson | `AllTypes_JSONEncodeToArray` | 833.51 | 6,500 | 153,848 | 130,438 | 39.877 | 39.877 |
| Utf8Json | `AllTypes_JSONEncodeToArray` | 817.14 | 6,372 | 156,931 | 270,221 | 78.947 | 78.947 |
| Google.Protobuf | `AllTypes_ProtobufEncodeToArray` | 631.88 | 7,817 | 127,934 | 83,096 | 9.654 | 0.000 |
| Google.Protobuf | `AllTypes_JSONEncodeToString` | 307.14 | 2,395 | 417,509 | 1,108,989 | 136.513 | 90.461 |
| protobuf-net | `AllTypes_ProtobufEncodeBufferWriter` | 363.94 | 4,502 | 222,124 | 31,320 | 3.552 | 0.000 |
| LightProto | `AllTypes_ProtobufEncodeStream` | 678.02 | 8,387 | 119,227 | 4,584 | 0.470 | 0.000 |
| LightProto | `AllTypes_ProtobufEncodeToArray` | 538.83 | 6,665 | 150,028 | 87,672 | 8.929 | 0.000 |

## 未纳入的库

- **Jil 2.17.0**：可以在 .NET 10 运行，但无法产出 canonical 格式——`byte[]` 被写成数字数组而不是 base64，`Dictionary<string, enum>` 的值只能写成枚举名（`JilDirective` 只能作用于成员），语义校验失败；项目自 2019 年起未更新。
- **ServiceStack.Text**（商业许可，免费版有类型数配额）、**NetJSON**（使用面较小）未纳入；MessagePack-CSharp / MemoryPack 不是 JSON/protobuf 格式。
- **simdjson 的 .NET 绑定**（SimdJsonSharp）多年未维护；C++ simdjson 的数字见 Go 版报告。

## 结论

1. **BaoHuLu C# 在 8 个维度全部是最快的实现。** Protobuf 四项领先第二名 1.58×–2.90×；JSON 编码领先 1.10×（AllTypes）和 1.86×（ValueTypes）；JSON 解码改用 QiWa.Common 的流式读取器后从第 3 升到第 1，领先 SpanJson 1.40×（AllTypes）和 1.34×（ValueTypes）。
2. **流式读取器的关键不是“流式”本身，而是去掉通用层**：`Utf8JsonReader` 也是流式的，但它的 tokenize 状态机、`ValueSpan` 与第二遍数字解析占了原实现一半以上的时间；专用读取器直接在字节上读字段名和值，并且让位置留在局部变量里。
3. **一个库同时覆盖 JSON 和 protobuf**：其它库要么只做一种格式，要么（Google.Protobuf）JSON 很慢；BaoHuLu 两种格式都是第一，AllTypes 解码的分配也是所有库中最少的（JSON 370 KB，SpanJson 527 KB，STJ 622 KB）。
4. **剩余方向**：解码时复用嵌套 wrapper 会改变 `Reset()` 语义，需维护者确认；JSON 编码可尝试局部写入游标。
5. **依赖**：生成代码使用 QiWa.Common 新增的 `QiWa.Common.Json`（分支 `feat/json-reader`），NuGet 上的 0.2.7 还没有这些 API；生成的 csproj 在本地源码不存在时回退到 0.3.0，需要先发布。C# 与 Go 版生成的 JSON 对 64 位整数的表示仍不一致。
