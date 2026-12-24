# BaoHuLu C# 序列化/反序列化性能对比报告

本报告比较 BaoHuLu C# 生成代码与 C#/.NET 生态中 7 个 JSON/protobuf 库（8 个对比项，System.Text.Json 分反射和源生成两种模式）在 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode 性能，共 8 个核心维度。方法与 Go 版报告（[`test/benchmark/reports/global.md`](../../reports/global.md)）一致：同一份 canonical 输入、同一 MB/s 口径。代码位于 [`test/benchmark/csharp/`](..)。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-24T09:23:35+08:00 |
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
- 所有库先通过 `verify` 语义校验（见 [README](../README.md#verify-校验了什么)），失败则不运行 benchmark。
- 编码主指标使用各库的复用/池化 API（BaoHuLu `RentedBuffer`、STJ 复用 `Utf8JsonWriter`、SpanJson `SerializeToArrayPool`、Utf8Json `SerializeUnsafe`、Google.Protobuf `CalculateSize`+`WriteTo(Span)`、protobuf-net `Serialize(Stream)`、LightProto `Serialize(IBufferWriter)`），size 计算计入计时；分配版 API 在附录。
- Decode：BaoHuLu 复用同一个 `Readonly*` 并在每次解码后 `Reset()`（与 Go 版一致），其它库每次新建对象；BaoHuLu 每次新建的对照见附录 `*DecodeFresh`（AllTypes JSON 253 µs、protobuf 90 µs，仍然分别排第 3 和第 1）。
- Newtonsoft.Json 与 Google.Protobuf JSON 基于 UTF-16 `TextWriter`/`TextReader`，benchmark 经 UTF-8 `StreamWriter`/`StreamReader` 处理同一份 UTF-8 字节（转码计入）。
- 输出格式差异（语义均一致，MB/s 统一按 canonical 大小计算）：BaoHuLu C# 把 64 位整数写成带引号的字符串（+3,060 / +10 字节）；Google.Protobuf JSON 是 proto3 JSON 映射（64 位整数加引号、带空格，`child_id` 用 proto 名），解码的是它自己的输出；Google.Protobuf 与 protobuf-net 的二进制输出省略 map entry 中为 0 的 key（−122 字节）。
- 运行时机器上有其它负载（桌面应用，load average 约 4.8–5.9 / 10 核），每个库的 3 次 launch 中位数一致性见 `results.json` 的 `launch_medians_ns`。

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

### SpanJson

- **AllTypes JSON decode**：本库 700.15 MB/s，BaoHuLu 540.60 MB/s，快 **1.30×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。SpanJson 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

- **ValueTypes JSON decode**：本库 1,304.21 MB/s，BaoHuLu 802.53 MB/s，快 **1.63×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。SpanJson 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。ValueTypes 上这一点最明显：SpanJson 的完整解码（178 ns）比 `Utf8JsonReader` 单纯 tokenize（209 ns）还快。

### Utf8Json

- **AllTypes JSON decode**：本库 598.22 MB/s，BaoHuLu 540.60 MB/s，快 **1.11×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。Utf8Json 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

- **ValueTypes JSON decode**：本库 847.93 MB/s，BaoHuLu 802.53 MB/s，快 **1.06×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。Utf8Json 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

![AllTypes JSON encode](charts/alltypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 1,309.27 | 10,210 | 97,943 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 1,199.96 | 9,358 | 106,865 | 312 | 0.000 | 0.000 | 0.92× |
| 3 | [System.Text.Json](system_text_json.md) | 1,188.63 | 9,269 | 107,884 | 312 | 0.000 | 0.000 | 0.91× |
| 4 | [SpanJson](spanjson.md) | 919.02 | 7,167 | 139,533 | 2,120 | 0.000 | 0.000 | 0.70× |
| 5 | [Utf8Json](utf8json.md) | 909.74 | 7,094 | 140,957 | 141,894 | 41.550 | 41.550 | 0.69× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 419.67 | 3,273 | 305,556 | 293,712 | 34.188 | 0.000 | 0.32× |
| 7 | [Google.Protobuf](google_protobuf.md) | 275.84 | 2,151 | 464,880 | 503,560 | 58.594 | 0.000 | 0.21× |

### AllTypes JSON decode

![AllTypes JSON decode](charts/alltypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [SpanJson](spanjson.md) | 700.15 | 5,460 | 183,151 | 527,424 | 61.622 | 21.841 | 1.30× |
| 2 | [Utf8Json](utf8json.md) | 598.22 | 4,665 | 214,359 | 538,152 | 64.007 | 22.263 | 1.11× |
| 3 | **BaoHuLu** | 540.60 | 4,216 | 237,209 | 394,952 | 46.642 | 16.791 | 1.00× |
| 4 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 468.60 | 3,654 | 273,656 | 622,480 | 71.429 | 26.786 | 0.87× |
| 5 | [System.Text.Json](system_text_json.md) | 458.75 | 3,577 | 279,531 | 622,480 | 71.429 | 26.786 | 0.85× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 234.16 | 1,826 | 547,630 | 835,670 | 98.253 | 32.751 | 0.43× |
| 7 | [Google.Protobuf](google_protobuf.md) | 138.82 | 1,083 | 923,767 | 2,576,868 | 265.625 | 93.750 | 0.26× |

### ValueTypes JSON encode

![ValueTypes JSON encode](charts/valuetypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 2,901.64 | 12,507,065 | 80.0 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [SpanJson](spanjson.md) | 1,648.59 | 7,106,001 | 140.7 | 0 | 0.000 | 0.000 | 0.57× |
| 3 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 1,532.47 | 6,605,460 | 151.4 | 0 | 0.000 | 0.000 | 0.53× |
| 4 | [System.Text.Json](system_text_json.md) | 1,482.05 | 6,388,164 | 156.5 | 0 | 0.000 | 0.000 | 0.51× |
| 5 | [Utf8Json](utf8json.md) | 1,475.68 | 6,360,684 | 157.2 | 0 | 0.000 | 0.000 | 0.51× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 579.92 | 2,499,643 | 400.1 | 824 | 0.097 | 0.000 | 0.20× |
| 7 | [Google.Protobuf](google_protobuf.md) | 271.15 | 1,168,766 | 855.6 | 584 | 0.069 | 0.000 | 0.09× |

### ValueTypes JSON decode

![ValueTypes JSON decode](charts/valuetypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [SpanJson](spanjson.md) | 1,304.21 | 5,621,576 | 177.9 | 96 | 0.011 | 0.000 | 1.63× |
| 2 | [Utf8Json](utf8json.md) | 847.93 | 3,654,871 | 273.6 | 96 | 0.011 | 0.000 | 1.06× |
| 3 | **BaoHuLu** | 802.53 | 3,459,195 | 289.1 | 0 | 0.000 | 0.000 | 1.00× |
| 4 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 654.82 | 2,822,515 | 354.3 | 96 | 0.011 | 0.000 | 0.82× |
| 5 | [System.Text.Json](system_text_json.md) | 643.40 | 2,773,283 | 360.6 | 96 | 0.011 | 0.000 | 0.80× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 220.18 | 949,031 | 1,054 | 6,120 | 0.731 | 0.008 | 0.27× |
| 7 | [Google.Protobuf](google_protobuf.md) | 167.75 | 723,073 | 1,383 | 6,360 | 0.759 | 0.005 | 0.21× |

### AllTypes Protobuf encode

![AllTypes Protobuf encode](charts/alltypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 2,069.47 | 25,600 | 39,063 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [protobuf-net](protobuf_net.md) | 720.91 | 8,918 | 112,135 | 1,731 | 0.000 | 0.000 | 0.35× |
| 3 | [LightProto](lightproto.md) | 656.99 | 8,127 | 123,044 | 4,520 | 0.496 | 0.000 | 0.32× |
| 4 | [Google.Protobuf](google_protobuf.md) | 638.43 | 7,898 | 126,621 | 2,288 | 0.000 | 0.000 | 0.31× |

### AllTypes Protobuf decode

![AllTypes Protobuf decode](charts/alltypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 998.28 | 12,349 | 80,978 | 394,952 | 47.115 | 1.282 | 1.00× |
| 2 | [LightProto](lightproto.md) | 646.12 | 7,993 | 125,115 | 525,976 | 62.500 | 18.500 | 0.65× |
| 3 | [Google.Protobuf](google_protobuf.md) | 447.73 | 5,539 | 180,551 | 810,288 | 78.125 | 28.125 | 0.45× |
| 4 | [protobuf-net](protobuf_net.md) | 431.03 | 5,332 | 187,551 | 523,816 | 62.500 | 23.438 | 0.43× |

### ValueTypes Protobuf encode

![ValueTypes Protobuf encode](charts/valuetypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 8,751.09 | 148,323,560 | 6.7 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [Google.Protobuf](google_protobuf.md) | 3,295.23 | 55,851,380 | 17.9 | 0 | 0.000 | 0.000 | 0.38× |
| 3 | [LightProto](lightproto.md) | 2,415.08 | 40,933,571 | 24.4 | 0 | 0.000 | 0.000 | 0.28× |
| 4 | [protobuf-net](protobuf_net.md) | 651.94 | 11,049,841 | 90.5 | 0 | 0.000 | 0.000 | 0.07× |

### ValueTypes Protobuf decode

![ValueTypes Protobuf decode](charts/valuetypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 3,203.85 | 54,302,625 | 18.4 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [Google.Protobuf](google_protobuf.md) | 1,595.09 | 27,035,441 | 37.0 | 104 | 0.012 | 0.000 | 0.50× |
| 3 | [LightProto](lightproto.md) | 1,383.98 | 23,457,350 | 42.6 | 96 | 0.011 | 0.000 | 0.43× |
| 4 | [protobuf-net](protobuf_net.md) | 505.19 | 8,562,599 | 116.8 | 104 | 0.012 | 0.000 | 0.16× |

## BaoHuLu：Go 与 C# 对比（同一台机器）

Go 数据由 `go test ./baohulu -bench . -benchmem -benchtime=1s -count=3` 在同一台机器上运行（go version go1.27.0 darwin/arm64），原始输出见 [`raw/go_baohulu.txt`](raw/go_baohulu.txt)。两边的 benchmark 写法一致（复用 buffer 编码、复用 `Readonly*` + `Reset()` 解码）。

| 维度 | Go MB/s | C# MB/s | C# / Go | Go B/op | C# B/op | Go allocs/op |
|---|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 1,486.22 | 1,309.27 | 0.88× | 0 | 0 | 0 |
| AllTypes JSON decode | 555.36 | 540.60 | 0.97× | 182,087 | 394,952 | 62 |
| ValueTypes JSON encode | 2,526.41 | 2,901.64 | 1.15× | 0 | 0 | 0 |
| ValueTypes JSON decode | 877.79 | 802.53 | 0.91× | 0 | 0 | 0 |
| AllTypes Protobuf encode | 1,234.22 | 2,069.47 | 1.68× | 0 | 0 | 0 |
| AllTypes Protobuf decode | 1,119.00 | 998.28 | 0.89× | 133,646 | 394,952 | 62 |
| ValueTypes Protobuf encode | 4,046.64 | 8,751.09 | 2.16× | 0 | 0 | 0 |
| ValueTypes Protobuf decode | 3,454.33 | 3,203.85 | 0.93× | 0 | 0 | 0 |

C# 版在 8 个维度中的 5 个慢于 Go 版、3 个快于 Go 版。protobuf 编码在 C# 模板改用局部写入游标后反超 Go 版：AllTypes 是 Go 的 1.68×（之前 0.75–0.82×），ValueTypes 是 2.16×（Go 版代码未改动；Go 侧为什么更慢本次没有分析）。JSON 编码：AllTypes 是 Go 的 0.88×，ValueTypes 是 1.15×（C# 还多写了 64 位整数的引号，输出 242 vs 232 字节）；AllTypes 剩余的差距本次未深入分析。解码 0.89–0.97×（代码未改动；ValueTypes protobuf 解码在不同运行中 C# 与 Go 互有先后，属于运行间波动）。分配方面，C# AllTypes 解码每次 395 KB，Go 只有 134–182 KB：Go 版把字符串集中分配在 arena 中（每次只有 62 次分配），C# 版每个字符串、每个 map key 单独分配，`Reset()` 还会丢弃嵌套 wrapper。

## 附录：变体 API

主指标之外的 API 变体（分配版编码、另一种复用 API、不复用对象的解码等），用于理解 API 选择带来的差异。

| 库 | 方法 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op |
|---|---|---:|---:|---:|---:|---:|---:|
| BaoHuLu | `AllTypes_JSONEncodeToArray` | 1,150.62 | 8,973 | 111,448 | 131,348 | 41.373 | 41.373 |
| BaoHuLu | `AllTypes_ProtobufEncodeToArray` | 1,904.21 | 23,556 | 42,453 | 80,864 | 9.511 | 0.000 |
| BaoHuLu | `AllTypes_JSONDecodeFresh` | 506.90 | 3,953 | 252,975 | 527,232 | 60.484 | 28.226 |
| BaoHuLu | `AllTypes_ProtobufDecodeFresh` | 902.10 | 11,159 | 89,612 | 527,232 | 60.714 | 28.929 |
| System.Text.Json | `AllTypes_JSONEncodeToArray` | 1,054.22 | 8,221 | 121,639 | 128,616 | 39.773 | 39.773 |
| System.Text.Json (source gen) | `AllTypes_JSONEncodeToArray` | 1,065.91 | 8,312 | 120,305 | 128,616 | 39.904 | 39.904 |
| Newtonsoft.Json | `AllTypes_JSONEncodeToString` | 367.31 | 2,864 | 349,121 | 824,543 | 76.602 | 76.602 |
| SpanJson | `AllTypes_JSONEncodeToArray` | 823.27 | 6,420 | 155,761 | 130,437 | 39.698 | 39.698 |
| Utf8Json | `AllTypes_JSONEncodeToArray` | 844.04 | 6,582 | 151,928 | 270,222 | 79.876 | 79.876 |
| Google.Protobuf | `AllTypes_ProtobufEncodeToArray` | 635.06 | 7,856 | 127,293 | 83,096 | 9.500 | 0.000 |
| Google.Protobuf | `AllTypes_JSONEncodeToString` | 301.65 | 2,352 | 425,107 | 1,108,988 | 135.135 | 89.527 |
| protobuf-net | `AllTypes_ProtobufEncodeBufferWriter` | 357.58 | 4,423 | 226,074 | 31,320 | 3.670 | 0.000 |
| LightProto | `AllTypes_ProtobufEncodeStream` | 680.00 | 8,412 | 118,881 | 4,584 | 0.492 | 0.000 |
| LightProto | `AllTypes_ProtobufEncodeToArray` | 565.88 | 7,000 | 142,856 | 87,672 | 10.135 | 1.126 |

## 未纳入的库

- **Jil 2.17.0**：可以在 .NET 10 运行，但无法产出 canonical 格式——`byte[]` 被写成数字数组而不是 base64，`Dictionary<string, enum>` 的值只能写成枚举名（`JilDirective` 只能作用于成员），语义校验失败；项目自 2019 年起未更新。
- **ServiceStack.Text**（商业许可，免费版有类型数配额）、**NetJSON**（使用面较小）未纳入；MessagePack-CSharp / MemoryPack 不是 JSON/protobuf 格式。
- **simdjson 的 .NET 绑定**（SimdJsonSharp）多年未维护；C++ simdjson 的数字见 Go 版报告。

## 结论

1. **Protobuf：BaoHuLu C# 在四个维度都是最快的实现。** AllTypes 编码/解码分别领先第二名 2.87× / 1.55×（对 Google.Protobuf 是 3.24× / 2.23×），ValueTypes 编码/解码领先 Google.Protobuf 2.66× / 2.01×。改用局部写入游标后，AllTypes 编码 81.0 → 39.1 µs，ValueTypes 编码 19.1 → 6.7 ns（之前排第 2）。
2. **JSON 编码：BaoHuLu C# 在两个维度都排第 1。** AllTypes 1,309 MB/s，是 System.Text.Json（源生成）的 1.09×；ValueTypes 80.0 ns，是 SpanJson 的 1.76×、System.Text.Json 的 1.96×；两者都是 0 分配。JSON 编码模板改进前分别排第 3 和第 5（132.8 µs / 171.5 ns）。
3. **JSON 解码仍排第 3。** SpanJson 快 1.30–1.63×，根本原因是 BaoHuLu 建立在 `Utf8JsonReader` 之上，它的 tokenize 成本已占解码时间一半以上。整体上与最常用的 Newtonsoft.Json 相比快 2.3–5.0 倍，与 Google.Protobuf 的 JSON 相比快 3.9–11 倍。
4. **一个库同时覆盖 JSON 和 protobuf**：其它库要么只做一种格式，要么（Google.Protobuf）JSON 很慢；BaoHuLu 两种格式都在第一梯队，AllTypes 解码的分配也是所有库中最少的（395 KB，STJ 622 KB，Google.Protobuf 810 KB）。
5. **优化方向**：protobuf 编码（常量 tag + 整块写 fixed 字段 + 先预留后无检查写入 + 局部写入游标）和 JSON 编码（预编码 `,"key":` 片段 + 先预留后 `AppendNoCheck` + base64 直接写 UTF-8）都已完成；剩下的方向是 JSON 解码改用专用扫描器或至少把字段匹配改为按长度 switch，解码时复用嵌套对象和字符串，以及把局部写入游标用到 JSON 编码上（未测量）。
6. 另外发现两个与性能无关的问题：C# 与 Go 版生成的 JSON 对 64 位整数的表示不一致；NuGet 上的 QiWa.Common 0.2.5 包缺少 DLL，无法使用（0.2.6 已修复）。本次 benchmark 通过 ProjectReference 使用本地 QiWa.Common 源码，因为生成代码用到的 `AppendNoCheck` 等 API 还没有发布到 NuGet。
