# BaoHuLu C# 序列化/反序列化性能对比报告

本报告比较 BaoHuLu C# 生成代码与 C#/.NET 生态中 7 个 JSON/protobuf 库（8 个对比项，System.Text.Json 分反射和源生成两种模式）在 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode 性能，共 8 个核心维度。方法与 Go 版报告（[`test/benchmark/reports/global.md`](../reports/global.md)）一致：同一份 canonical 输入、同一 MB/s 口径。代码位于 [`test/benchmark/csharp/`](../csharp)。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-23T22:26:33+08:00 |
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
- 所有库先通过 `verify` 语义校验（见 [README](../csharp/README.md#verify-校验了什么)），失败则不运行 benchmark。
- 编码主指标使用各库的复用/池化 API（BaoHuLu `RentedBuffer`、STJ 复用 `Utf8JsonWriter`、SpanJson `SerializeToArrayPool`、Utf8Json `SerializeUnsafe`、Google.Protobuf `CalculateSize`+`WriteTo(Span)`、protobuf-net `Serialize(Stream)`、LightProto `Serialize(IBufferWriter)`），size 计算计入计时；分配版 API 在附录。
- Decode：BaoHuLu 复用同一个 `Readonly*` 并在每次解码后 `Reset()`（与 Go 版一致），其它库每次新建对象；BaoHuLu 每次新建的对照见附录 `*DecodeFresh`（AllTypes JSON 248 µs、protobuf 89 µs，仍然分别排第 3 和第 1）。
- Newtonsoft.Json 与 Google.Protobuf JSON 基于 UTF-16 `TextWriter`/`TextReader`，benchmark 经 UTF-8 `StreamWriter`/`StreamReader` 处理同一份 UTF-8 字节（转码计入）。
- 输出格式差异（语义均一致，MB/s 统一按 canonical 大小计算）：BaoHuLu C# 把 64 位整数写成带引号的字符串（+3,060 / +10 字节）；Google.Protobuf JSON 是 proto3 JSON 映射（64 位整数加引号、带空格，`child_id` 用 proto 名），解码的是它自己的输出；Google.Protobuf 与 protobuf-net 的二进制输出省略 map entry 中为 0 的 key（−122 字节）。
- 运行时机器上有其它负载（桌面应用，load average 约 3.7–4.5 / 10 核），每个库的 3 次 launch 中位数一致性见 `results.json` 的 `launch_medians_ns`。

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

- **AllTypes JSON decode**：本库 707.99 MB/s，BaoHuLu 541.66 MB/s，快 **1.31×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。SpanJson 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

- **ValueTypes JSON decode**：本库 1,396.62 MB/s，BaoHuLu 805.25 MB/s，快 **1.73×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。SpanJson 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。ValueTypes 上这一点最明显：SpanJson 的完整解码（166 ns）比 `Utf8JsonReader` 单纯 tokenize（209 ns）还快。

### Utf8Json

- **AllTypes JSON decode**：本库 602.85 MB/s，BaoHuLu 541.66 MB/s，快 **1.11×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。Utf8Json 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

- **ValueTypes JSON decode**：本库 849.92 MB/s，BaoHuLu 805.25 MB/s，快 **1.06×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。Utf8Json 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

### Google.Protobuf

- **ValueTypes Protobuf encode**：本库 3,669.27 MB/s，BaoHuLu 3,096.65 MB/s，快 **1.18×**。
  - 差距约 3 ns（16.1 vs 19.1 ns；上一次运行 18.0 vs 19.9 ns，两边代码都没有改动）。改进 protobuf 编码模板前 BaoHuLu 慢 48%：tag 每次都经过通用 `WriteVarint`、`WriteFixed64` 逐字节写 8 次、每个 helper 都 `Extend` 检查容量；现在 BaoHuLu 与 protoc 生成的 `WriteTo` 做法相同（常量 tag 字节、fixed 字段一次小端写入、容量只检查一次）。剩下的差距原因本次没有测量。一个推测（未验证）：Google.Protobuf 的 `WriteContext` 是 `ref struct`，span 和写入位置可以留在寄存器中；BaoHuLu 通过 `ref RentedBuffer` 写入，每次写入都要读写 `buf.Data`/`buf.Length` 并做数组边界检查。在 AllTypes 上 BaoHuLu 快 1.52×。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

![AllTypes JSON encode](charts/alltypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 1,296.12 | 10,107 | 98,937 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [System.Text.Json](system_text_json.md) | 1,216.78 | 9,489 | 105,388 | 312 | 0.000 | 0.000 | 0.94× |
| 3 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 1,208.59 | 9,425 | 106,102 | 312 | 0.000 | 0.000 | 0.93× |
| 4 | [SpanJson](spanjson.md) | 908.39 | 7,084 | 141,167 | 2,120 | 0.000 | 0.000 | 0.70× |
| 5 | [Utf8Json](utf8json.md) | 878.38 | 6,850 | 145,989 | 141,893 | 41.295 | 41.295 | 0.68× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 483.65 | 3,772 | 265,138 | 293,712 | 35.069 | 0.000 | 0.37× |
| 7 | [Google.Protobuf](google_protobuf.md) | 279.40 | 2,179 | 458,956 | 503,560 | 58.468 | 0.000 | 0.22× |

### AllTypes JSON decode

![AllTypes JSON decode](charts/alltypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [SpanJson](spanjson.md) | 707.99 | 5,521 | 181,124 | 527,424 | 60.958 | 21.771 | 1.31× |
| 2 | [Utf8Json](utf8json.md) | 602.85 | 4,701 | 212,714 | 538,152 | 63.758 | 22.651 | 1.11× |
| 3 | **BaoHuLu** | 541.66 | 4,224 | 236,743 | 394,952 | 46.402 | 16.098 | 1.00× |
| 4 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 467.62 | 3,647 | 274,229 | 622,480 | 71.429 | 26.786 | 0.86× |
| 5 | [System.Text.Json](system_text_json.md) | 463.76 | 3,616 | 276,511 | 622,480 | 72.368 | 25.219 | 0.86× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 237.53 | 1,852 | 539,858 | 835,670 | 99.352 | 32.397 | 0.44× |
| 7 | [Google.Protobuf](google_protobuf.md) | 140.96 | 1,099 | 909,729 | 2,576,868 | 263.889 | 100.694 | 0.26× |

### ValueTypes JSON encode

![ValueTypes JSON encode](charts/valuetypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 2,918.28 | 12,578,776 | 79.5 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [SpanJson](spanjson.md) | 1,801.77 | 7,766,255 | 128.8 | 0 | 0.000 | 0.000 | 0.62× |
| 3 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 1,546.04 | 6,663,979 | 150.1 | 0 | 0.000 | 0.000 | 0.53× |
| 4 | [System.Text.Json](system_text_json.md) | 1,516.38 | 6,536,115 | 153.0 | 0 | 0.000 | 0.000 | 0.52× |
| 5 | [Utf8Json](utf8json.md) | 1,453.53 | 6,265,199 | 159.6 | 0 | 0.000 | 0.000 | 0.50× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 589.27 | 2,539,948 | 393.7 | 824 | 0.098 | 0.000 | 0.20× |
| 7 | [Google.Protobuf](google_protobuf.md) | 265.41 | 1,144,007 | 874.1 | 584 | 0.068 | 0.000 | 0.09× |

### ValueTypes JSON decode

![ValueTypes JSON decode](charts/valuetypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [SpanJson](spanjson.md) | 1,396.62 | 6,019,922 | 166.1 | 96 | 0.011 | 0.000 | 1.73× |
| 2 | [Utf8Json](utf8json.md) | 849.92 | 3,663,442 | 273.0 | 96 | 0.011 | 0.000 | 1.06× |
| 3 | **BaoHuLu** | 805.25 | 3,470,908 | 288.1 | 0 | 0.000 | 0.000 | 1.00× |
| 4 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 659.42 | 2,842,310 | 351.8 | 96 | 0.011 | 0.000 | 0.82× |
| 5 | [System.Text.Json](system_text_json.md) | 649.71 | 2,800,461 | 357.1 | 96 | 0.010 | 0.000 | 0.81× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 225.06 | 970,071 | 1,031 | 6,120 | 0.730 | 0.008 | 0.28× |
| 7 | [Google.Protobuf](google_protobuf.md) | 170.10 | 733,188 | 1,364 | 6,360 | 0.756 | 0.005 | 0.21× |

### AllTypes Protobuf encode

![AllTypes Protobuf encode](charts/alltypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 998.19 | 12,348 | 80,986 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [protobuf-net](protobuf_net.md) | 718.43 | 8,887 | 112,522 | 1,720 | 0.000 | 0.000 | 0.72× |
| 3 | [LightProto](lightproto.md) | 687.09 | 8,499 | 117,654 | 4,520 | 0.463 | 0.000 | 0.69× |
| 4 | [Google.Protobuf](google_protobuf.md) | 654.72 | 8,099 | 123,471 | 2,288 | 0.000 | 0.000 | 0.66× |

### AllTypes Protobuf decode

![AllTypes Protobuf decode](charts/alltypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 1,010.92 | 12,505 | 79,966 | 394,952 | 47.036 | 1.289 | 1.00× |
| 2 | [LightProto](lightproto.md) | 620.04 | 7,670 | 130,377 | 525,976 | 62.500 | 18.801 | 0.61× |
| 3 | [Google.Protobuf](google_protobuf.md) | 454.22 | 5,619 | 177,974 | 810,288 | 76.389 | 27.778 | 0.45× |
| 4 | [protobuf-net](protobuf_net.md) | 436.05 | 5,394 | 185,391 | 523,816 | 61.756 | 23.065 | 0.43× |

### ValueTypes Protobuf encode

![ValueTypes Protobuf encode](charts/valuetypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [Google.Protobuf](google_protobuf.md) | 3,669.27 | 62,190,964 | 16.1 | 0 | 0.000 | 0.000 | 1.18× |
| 2 | **BaoHuLu** | 3,096.65 | 52,485,528 | 19.1 | 0 | 0.000 | 0.000 | 1.00× |
| 3 | [LightProto](lightproto.md) | 2,536.05 | 42,983,866 | 23.3 | 0 | 0.000 | 0.000 | 0.82× |
| 4 | [protobuf-net](protobuf_net.md) | 649.74 | 11,012,516 | 90.8 | 0 | 0.000 | 0.000 | 0.21× |

### ValueTypes Protobuf decode

![ValueTypes Protobuf decode](charts/valuetypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 3,441.32 | 58,327,536 | 17.1 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [Google.Protobuf](google_protobuf.md) | 1,628.52 | 27,602,008 | 36.2 | 104 | 0.012 | 0.000 | 0.47× |
| 3 | [LightProto](lightproto.md) | 1,382.11 | 23,425,630 | 42.7 | 96 | 0.011 | 0.000 | 0.40× |
| 4 | [protobuf-net](protobuf_net.md) | 500.07 | 8,475,727 | 118.0 | 104 | 0.012 | 0.000 | 0.15× |

## BaoHuLu：Go 与 C# 对比（同一台机器）

Go 数据由 `go test ./baohulu -bench . -benchmem -benchtime=1s -count=3` 在同一台机器上运行（go version go1.27.0 darwin/arm64），原始输出见 [`raw/go_baohulu.txt`](raw/go_baohulu.txt)。两边的 benchmark 写法一致（复用 buffer 编码、复用 `Readonly*` + `Reset()` 解码）。

| 维度 | Go MB/s | C# MB/s | C# / Go | Go B/op | C# B/op | Go allocs/op |
|---|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 1,472.23 | 1,296.12 | 0.88× | 0 | 0 | 0 |
| AllTypes JSON decode | 573.55 | 541.66 | 0.94× | 182,077 | 394,952 | 62 |
| ValueTypes JSON encode | 2,660.25 | 2,918.28 | 1.10× | 0 | 0 | 0 |
| ValueTypes JSON decode | 888.21 | 805.25 | 0.91× | 0 | 0 | 0 |
| AllTypes Protobuf encode | 1,211.85 | 998.19 | 0.82× | 0 | 0 | 0 |
| AllTypes Protobuf decode | 1,118.37 | 1,010.92 | 0.90× | 133,646 | 394,952 | 62 |
| ValueTypes Protobuf encode | 4,120.11 | 3,096.65 | 0.75× | 0 | 0 | 0 |
| ValueTypes Protobuf decode | 3,307.17 | 3,441.32 | 1.04× | 0 | 0 | 0 |

C# 版在 8 个维度中的 6 个慢于 Go 版。JSON 编码的差距在改进 JSON 编码模板后基本消除：AllTypes 是 Go 的 0.88×（之前 0.64×），ValueTypes 是 1.10×，C# 反而更快（之前 0.50×；C# 还多写了 64 位整数的引号，输出 242 vs 232 字节）。现在两边做法相近：Go 版向 `[]byte` 直接 append，C# 版先按上界 `Extend` 一次、再用 `AppendNoCheck` 写入。AllTypes 剩余的差距本次未深入分析。protobuf 编码 0.75–0.82×，解码 0.90–1.04×（ValueTypes protobuf 解码 C# 快 1.04×，上一次运行是 1.28×：C# 两次都是 17.1–17.2 ns，变化来自 Go 侧 22.0 → 17.8 ns 的运行间波动）。分配方面，C# AllTypes 解码每次 395 KB，Go 只有 134–182 KB：Go 版把字符串集中分配在 arena 中（每次只有 62 次分配），C# 版每个字符串、每个 map key 单独分配，`Reset()` 还会丢弃嵌套 wrapper。

## 附录：变体 API

主指标之外的 API 变体（分配版编码、另一种复用 API、不复用对象的解码等），用于理解 API 选择带来的差异。

| 库 | 方法 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op |
|---|---|---:|---:|---:|---:|---:|---:|
| BaoHuLu | `AllTypes_JSONEncodeToArray` | 1,179.93 | 9,201 | 108,679 | 131,348 | 41.233 | 41.233 |
| BaoHuLu | `AllTypes_ProtobufEncodeToArray` | 954.22 | 11,804 | 84,717 | 80,864 | 9.409 | 0.000 |
| BaoHuLu | `AllTypes_JSONDecodeFresh` | 517.57 | 4,036 | 247,763 | 527,232 | 60.516 | 27.778 |
| BaoHuLu | `AllTypes_ProtobufDecodeFresh` | 905.94 | 11,207 | 89,233 | 527,232 | 61.080 | 30.185 |
| System.Text.Json | `AllTypes_JSONEncodeToArray` | 1,062.16 | 8,283 | 120,729 | 128,616 | 39.904 | 39.904 |
| System.Text.Json (source gen) | `AllTypes_JSONEncodeToArray` | 1,070.51 | 8,348 | 119,788 | 128,615 | 38.306 | 38.306 |
| Newtonsoft.Json | `AllTypes_JSONEncodeToString` | 355.09 | 2,769 | 361,129 | 824,543 | 76.700 | 76.700 |
| SpanJson | `AllTypes_JSONEncodeToArray` | 822.38 | 6,413 | 155,931 | 130,438 | 39.902 | 39.902 |
| Utf8Json | `AllTypes_JSONEncodeToArray` | 824.35 | 6,428 | 155,558 | 270,222 | 79.705 | 79.705 |
| Google.Protobuf | `AllTypes_ProtobufEncodeToArray` | 642.26 | 7,945 | 125,867 | 83,096 | 9.500 | 0.000 |
| Google.Protobuf | `AllTypes_JSONEncodeToString` | 275.07 | 2,145 | 466,190 | 1,108,989 | 136.029 | 90.074 |
| protobuf-net | `AllTypes_ProtobufEncodeBufferWriter` | 355.05 | 4,392 | 227,685 | 31,320 | 3.623 | 0.000 |
| LightProto | `AllTypes_ProtobufEncodeStream` | 677.19 | 8,377 | 119,374 | 4,584 | 0.460 | 0.000 |
| LightProto | `AllTypes_ProtobufEncodeToArray` | 552.77 | 6,838 | 146,243 | 87,672 | 8.929 | 0.000 |

## 未纳入的库

- **Jil 2.17.0**：可以在 .NET 10 运行，但无法产出 canonical 格式——`byte[]` 被写成数字数组而不是 base64，`Dictionary<string, enum>` 的值只能写成枚举名（`JilDirective` 只能作用于成员），语义校验失败；项目自 2019 年起未更新。
- **ServiceStack.Text**（商业许可，免费版有类型数配额）、**NetJSON**（使用面较小）未纳入；MessagePack-CSharp / MemoryPack 不是 JSON/protobuf 格式。
- **simdjson 的 .NET 绑定**（SimdJsonSharp）多年未维护；C++ simdjson 的数字见 Go 版报告。

## 结论

1. **Protobuf：BaoHuLu C# 是最快的实现。** AllTypes 编码/解码分别领先第二名 1.39× / 1.63×（对 Google.Protobuf 是 1.52× / 2.23×），ValueTypes 解码领先 2.11×；唯一落后的是 ValueTypes 编码，排第 2，比 Google.Protobuf 慢约 18%（16.1 vs 19.1 ns）。
2. **JSON 编码：改进模板后 BaoHuLu C# 在两个维度都排第 1。** AllTypes 1,296 MB/s，是 System.Text.Json 的 1.07×；ValueTypes 79.5 ns，是 SpanJson 的 1.62×、System.Text.Json 的 1.92×；两者都是 0 分配。改进前分别排第 3 和第 5（132.8 µs / 171.5 ns）。
3. **JSON 解码仍排第 3。** SpanJson 快 1.31–1.73×，根本原因是 BaoHuLu 建立在 `Utf8JsonReader` 之上，它的 tokenize 成本已占解码时间一半以上。整体上与最常用的 Newtonsoft.Json 相比快 2.3–5.0 倍，与 Google.Protobuf 的 JSON 相比快 3.8–11 倍。
4. **一个库同时覆盖 JSON 和 protobuf**：其它库要么只做一种格式，要么（Google.Protobuf）JSON 很慢；BaoHuLu 两种格式都在第一梯队，AllTypes 解码的分配也是所有库中最少的（395 KB，STJ 622 KB，Google.Protobuf 810 KB）。
5. **优化方向**：小消息 protobuf 编码（常量 tag + 整块写 fixed 字段 + 先预留后无检查写入）和 JSON 编码（预编码 `,"key":` 片段 + 先预留后 `AppendNoCheck` + base64 直接写 UTF-8）都已完成；剩下的方向是 JSON 解码改用专用扫描器或至少把字段匹配改为按长度 switch，以及解码时复用嵌套对象和字符串。
6. 另外发现两个与性能无关的问题：C# 与 Go 版生成的 JSON 对 64 位整数的表示不一致；NuGet 上的 QiWa.Common 0.2.5 包缺少 DLL，无法使用（0.2.6 已修复）。本次 benchmark 通过 ProjectReference 使用本地 QiWa.Common 源码，因为生成代码用到的 `AppendNoCheck` 等 API 还没有发布到 NuGet。
