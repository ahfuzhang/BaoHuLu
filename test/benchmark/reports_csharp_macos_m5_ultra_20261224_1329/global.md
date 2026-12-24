# BaoHuLu C# 序列化/反序列化性能对比报告

本报告比较 BaoHuLu C# 生成代码与 C#/.NET 生态中 7 个 JSON/protobuf 库（8 个对比项，System.Text.Json 分反射和源生成两种模式）在 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode 性能，共 8 个核心维度。方法与 Go 版报告（[`test/benchmark/reports/global.md`](../reports/global.md)）一致：同一份 canonical 输入、同一 MB/s 口径。代码位于 [`test/benchmark/csharp/`](../csharp)。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-24T13:46:22+08:00 |
| 操作系统 | macOS 27.2.1 (26B131) [Darwin 27.2.0] |
| CPU | Apple M5 Ultra（36 logical cores） |
| .NET | .NET 10.0.16 (10.0.16, 10.0.1626.57010)，Arm64 RyuJIT，SDK 10.0.405 |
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
- 运行时机器上有其它负载（桌面应用，load average 约 2.05 / 1.80 / 1.72，共 36 logical cores），每个库的 3 次 launch 中位数一致性见 `results.json` 的 `launch_medians_ns`。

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

- **AllTypes JSON decode**：本库 746.95 MB/s，BaoHuLu 568.70 MB/s，快 **1.31×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。此前的独立微基准显示，仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。SpanJson 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

- **ValueTypes JSON decode**：本库 1,470.22 MB/s，BaoHuLu 846.66 MB/s，快 **1.74×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。此前的独立微基准显示，仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。SpanJson 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。ValueTypes 上这一点最明显：SpanJson 的完整解码（158 ns）比 `Utf8JsonReader` 单纯 tokenize（209 ns）还快。

### Utf8Json

- **AllTypes JSON decode**：本库 630.82 MB/s，BaoHuLu 568.70 MB/s，快 **1.11×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。此前的独立微基准显示，仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。Utf8Json 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

- **ValueTypes JSON decode**：本库 909.63 MB/s，BaoHuLu 846.66 MB/s，快 **1.07×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。此前的独立微基准显示，仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。Utf8Json 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

![AllTypes JSON encode](charts/alltypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 1,360.34 | 10,608 | 94,266 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [System.Text.Json](system_text_json.md) | 1,309.11 | 10,209 | 97,955 | 312 | 0.000 | 0.000 | 0.96× |
| 3 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 1,284.15 | 10,014 | 99,859 | 312 | 0.000 | 0.000 | 0.94× |
| 4 | [SpanJson](spanjson.md) | 972.73 | 7,586 | 131,830 | 2,120 | 0.000 | 0.000 | 0.72× |
| 5 | [Utf8Json](utf8json.md) | 971.24 | 7,574 | 132,031 | 141,893 | 41.248 | 41.248 | 0.71× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 500.44 | 3,903 | 256,240 | 293,712 | 35.015 | 0.000 | 0.37× |
| 7 | [Google.Protobuf](google_protobuf.md) | 268.85 | 2,097 | 476,978 | 503,560 | 58.824 | 0.000 | 0.20× |

### AllTypes JSON decode

![AllTypes JSON decode](charts/alltypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [SpanJson](spanjson.md) | 746.95 | 5,825 | 171,676 | 527,424 | 61.253 | 22.023 | 1.31× |
| 2 | [Utf8Json](utf8json.md) | 630.82 | 4,919 | 203,280 | 538,152 | 63.673 | 22.857 | 1.11× |
| 3 | **BaoHuLu** | 568.70 | 4,435 | 225,488 | 394,952 | 46.655 | 16.725 | 1.00× |
| 4 | [System.Text.Json](system_text_json.md) | 503.19 | 3,924 | 254,843 | 622,480 | 72.581 | 26.210 | 0.88× |
| 5 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 495.21 | 3,862 | 258,950 | 622,480 | 70.312 | 23.438 | 0.87× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 243.77 | 1,901 | 526,042 | 835,670 | 98.947 | 33.684 | 0.43× |
| 7 | [Google.Protobuf](google_protobuf.md) | 148.31 | 1,157 | 864,652 | 2,576,868 | 250.000 | 109.375 | 0.26× |

### ValueTypes JSON encode

![ValueTypes JSON encode](charts/valuetypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 3,177.57 | 13,696,417 | 73.0 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [SpanJson](spanjson.md) | 1,907.32 | 8,221,218 | 121.6 | 0 | 0.000 | 0.000 | 0.60× |
| 3 | [System.Text.Json](system_text_json.md) | 1,604.10 | 6,914,230 | 144.6 | 0 | 0.000 | 0.000 | 0.50× |
| 4 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 1,601.30 | 6,902,160 | 144.9 | 0 | 0.000 | 0.000 | 0.50× |
| 5 | [Utf8Json](utf8json.md) | 1,571.47 | 6,773,571 | 147.6 | 0 | 0.000 | 0.000 | 0.49× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 600.07 | 2,586,524 | 386.6 | 824 | 0.098 | 0.000 | 0.19× |
| 7 | [Google.Protobuf](google_protobuf.md) | 292.70 | 1,261,625 | 792.6 | 584 | 0.068 | 0.000 | 0.09× |

### ValueTypes JSON decode

![ValueTypes JSON decode](charts/valuetypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [SpanJson](spanjson.md) | 1,470.22 | 6,337,170 | 157.8 | 96 | 0.011 | 0.000 | 1.74× |
| 2 | [Utf8Json](utf8json.md) | 909.63 | 3,920,801 | 255.0 | 96 | 0.011 | 0.000 | 1.07× |
| 3 | **BaoHuLu** | 846.66 | 3,649,388 | 274.0 | 0 | 0.000 | 0.000 | 1.00× |
| 4 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 728.21 | 3,138,846 | 318.6 | 96 | 0.011 | 0.000 | 0.86× |
| 5 | [System.Text.Json](system_text_json.md) | 727.02 | 3,133,722 | 319.1 | 96 | 0.010 | 0.000 | 0.86× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 237.09 | 1,021,921 | 978.5 | 6,120 | 0.728 | 0.008 | 0.28× |
| 7 | [Google.Protobuf](google_protobuf.md) | 174.57 | 752,466 | 1,329 | 6,360 | 0.756 | 0.005 | 0.21× |

### AllTypes Protobuf encode

![AllTypes Protobuf encode](charts/alltypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 2,248.55 | 27,815 | 35,952 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [protobuf-net](protobuf_net.md) | 753.89 | 9,326 | 107,229 | 1,720 | 0.000 | 0.000 | 0.34× |
| 3 | [LightProto](lightproto.md) | 714.44 | 8,838 | 113,150 | 4,520 | 0.460 | 0.000 | 0.32× |
| 4 | [Google.Protobuf](google_protobuf.md) | 705.76 | 8,730 | 114,542 | 2,288 | 0.000 | 0.000 | 0.31× |

### AllTypes Protobuf decode

![AllTypes Protobuf decode](charts/alltypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 1,048.57 | 12,971 | 77,095 | 394,952 | 47.181 | 1.225 | 1.00× |
| 2 | [LightProto](lightproto.md) | 669.30 | 8,279 | 120,782 | 525,976 | 62.500 | 18.411 | 0.64× |
| 3 | [Google.Protobuf](google_protobuf.md) | 486.37 | 6,017 | 166,207 | 810,288 | 79.545 | 28.409 | 0.46× |
| 4 | [protobuf-net](protobuf_net.md) | 447.18 | 5,532 | 180,775 | 523,816 | 62.500 | 24.038 | 0.43× |

### ValueTypes Protobuf encode

![ValueTypes Protobuf encode](charts/valuetypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 9,374.84 | 158,895,560 | 6.3 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [Google.Protobuf](google_protobuf.md) | 3,583.86 | 60,743,362 | 16.5 | 0 | 0.000 | 0.000 | 0.38× |
| 3 | [LightProto](lightproto.md) | 2,625.41 | 44,498,448 | 22.5 | 0 | 0.000 | 0.000 | 0.28× |
| 4 | [protobuf-net](protobuf_net.md) | 675.11 | 11,442,474 | 87.4 | 0 | 0.000 | 0.000 | 0.07× |

### ValueTypes Protobuf decode

![ValueTypes Protobuf decode](charts/valuetypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 3,614.99 | 61,271,006 | 16.3 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [Google.Protobuf](google_protobuf.md) | 1,581.89 | 26,811,763 | 37.3 | 104 | 0.012 | 0.000 | 0.44× |
| 3 | [LightProto](lightproto.md) | 1,390.62 | 23,569,864 | 42.4 | 96 | 0.011 | 0.000 | 0.38× |
| 4 | [protobuf-net](protobuf_net.md) | 517.76 | 8,775,574 | 114.0 | 104 | 0.012 | 0.000 | 0.14× |

## BaoHuLu：Go 与 C# 对比（同一台机器）

Go 数据由 `go test ./baohulu -bench . -benchmem -benchtime=1s -count=3` 在同一台机器上运行（go version go1.27.5 darwin/arm64），原始输出见 [`raw/go_baohulu.txt`](raw/go_baohulu.txt)。两边的 benchmark 写法一致（复用 buffer 编码、复用 `Readonly*` + `Reset()` 解码）。

| 维度 | Go MB/s | C# MB/s | C# / Go | Go B/op | C# B/op | Go allocs/op |
|---|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 1,600.50 | 1,360.34 | 0.85× | 0 | 0 | 0 |
| AllTypes JSON decode | 593.62 | 568.70 | 0.96× | 182,071 | 394,952 | 62 |
| ValueTypes JSON encode | 2,643.27 | 3,177.57 | 1.20× | 0 | 0 | 0 |
| ValueTypes JSON decode | 921.73 | 846.66 | 0.92× | 0 | 0 | 0 |
| AllTypes Protobuf encode | 1,368.09 | 2,248.55 | 1.64× | 0 | 0 | 0 |
| AllTypes Protobuf decode | 1,119.81 | 1,048.57 | 0.94× | 133,646 | 394,952 | 62 |
| ValueTypes Protobuf encode | 12,770.56 | 9,374.84 | 0.73× | 0 | 0 | 0 |
| ValueTypes Protobuf decode | 2,721.40 | 3,614.99 | 1.33× | 0 | 0 | 0 |

C# 版在 8 个维度中的 5 个慢于 Go 版、3 个快于 Go 版。Protobuf：AllTypes 编码 C# 是 Go 的 1.64×；ValueTypes 编码 Go 新版单遍 `ToProtobuf` 快 1.36×（C# 为 Go 的 0.73×）；AllTypes 解码 C# 为 Go 的 0.94×；ValueTypes 解码 C# 为 Go 的 1.33×。JSON 编码：AllTypes C# 为 Go 的 0.85×，ValueTypes 为 Go 的 1.20×（C# 还多写了 64 位整数的引号，输出 242 vs 232 字节）；JSON 解码 C# 为 Go 的 0.92–0.96×。分配方面，C# AllTypes 解码每次 395 KB，Go 只有 134–182 KB（62 allocs/op）：Go 版把字符串集中分配在 arena 中，C# 版每个字符串、每个 map key 单独分配，`Reset()` 还会丢弃嵌套 wrapper。

## 附录：变体 API

主指标之外的 API 变体（分配版编码、另一种复用 API、不复用对象的解码等），用于理解 API 选择带来的差异。

| 库 | 方法 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op |
|---|---|---:|---:|---:|---:|---:|---:|
| BaoHuLu | `AllTypes_JSONEncodeToArray` | 1,214.05 | 9,467 | 105,625 | 131,348 | 41.527 | 41.527 |
| BaoHuLu | `AllTypes_ProtobufEncodeToArray` | 1,995.83 | 24,689 | 40,504 | 80,864 | 9.553 | 0.000 |
| BaoHuLu | `AllTypes_JSONDecodeFresh` | 550.48 | 4,293 | 232,951 | 527,232 | 60.662 | 27.574 |
| BaoHuLu | `AllTypes_ProtobufDecodeFresh` | 939.31 | 11,619 | 86,062 | 527,232 | 60.783 | 29.190 |
| System.Text.Json | `AllTypes_JSONEncodeToArray` | 1,116.84 | 8,709 | 114,819 | 128,616 | 39.690 | 39.690 |
| System.Text.Json (source gen) | `AllTypes_JSONEncodeToArray` | 1,123.21 | 8,759 | 114,168 | 128,616 | 39.815 | 39.815 |
| Newtonsoft.Json | `AllTypes_JSONEncodeToString` | 421.89 | 3,290 | 303,951 | 824,542 | 76.261 | 76.261 |
| SpanJson | `AllTypes_JSONEncodeToArray` | 889.51 | 6,937 | 144,163 | 130,438 | 39.954 | 39.954 |
| Utf8Json | `AllTypes_JSONEncodeToArray` | 924.06 | 7,206 | 138,773 | 270,222 | 79.911 | 79.911 |
| Google.Protobuf | `AllTypes_ProtobufEncodeToArray` | 699.66 | 8,655 | 115,541 | 83,096 | 9.722 | 0.000 |
| Google.Protobuf | `AllTypes_JSONEncodeToString` | 294.22 | 2,294 | 435,850 | 1,108,989 | 135.417 | 90.278 |
| protobuf-net | `AllTypes_ProtobufEncodeBufferWriter` | 377.95 | 4,675 | 213,886 | 31,320 | 3.425 | 0.000 |
| LightProto | `AllTypes_ProtobufEncodeStream` | 697.77 | 8,632 | 115,853 | 4,584 | 0.463 | 0.000 |
| LightProto | `AllTypes_ProtobufEncodeToArray` | 599.99 | 7,422 | 134,734 | 87,672 | 10.237 | 1.078 |

## 未纳入的库

- **Jil 2.17.0**：可以在 .NET 10 运行，但无法产出 canonical 格式——`byte[]` 被写成数字数组而不是 base64，`Dictionary<string, enum>` 的值只能写成枚举名（`JilDirective` 只能作用于成员），语义校验失败；项目自 2019 年起未更新。
- **ServiceStack.Text**（商业许可，免费版有类型数配额）、**NetJSON**（使用面较小）未纳入；MessagePack-CSharp / MemoryPack 不是 JSON/protobuf 格式。
- **simdjson 的 .NET 绑定**（SimdJsonSharp）多年未维护；C++ simdjson 的数字见 Go 版报告。

## 结论

1. **Protobuf：BaoHuLu C# 在四个维度都是最快的实现。** AllTypes 编码/解码分别领先第二名 2.98× / 1.57×（对 Google.Protobuf 是 3.19× / 2.16×），ValueTypes 编码/解码领先 Google.Protobuf 2.62× / 2.29×。改用局部写入游标后，AllTypes 编码 81.0 → 36.0 µs，ValueTypes 编码 19.1 → 6.29 ns（之前排第 2）。
2. **JSON 编码：BaoHuLu C# 在两个维度都排第 1。** AllTypes 1,360 MB/s，是 System.Text.Json（反射版）的 1.04×、源生成版的 1.06×；ValueTypes 73.0 ns，是 SpanJson 的 1.67×、System.Text.Json 的 1.98×；两者都是 0 分配。JSON 编码模板改进前分别排第 3 和第 5（132.8 µs / 171.5 ns）。
3. **JSON 解码仍排第 3。** SpanJson 快 1.31–1.74×，Utf8Json 快 1.07–1.11×，根本原因是 BaoHuLu 建立在 `Utf8JsonReader` 之上，它的 tokenize 成本已占解码时间一半以上。整体上与最常用的 Newtonsoft.Json 相比快 2.3–5.3 倍，与 Google.Protobuf 的 JSON 相比快 3.8–10.9 倍。
4. **一个库同时覆盖 JSON 和 protobuf**：其它库要么只做一种格式，要么（Google.Protobuf）JSON 很慢；BaoHuLu 两种格式都在第一梯队，AllTypes 解码的分配也是所有库中最少的（395 KB，STJ 622 KB，Google.Protobuf 810 KB）。
5. **优化方向**：protobuf 编码（常量 tag + 整块写 fixed 字段 + 先预留后无检查写入 + 局部写入游标）和 JSON 编码（预编码 `,"key":` 片段 + 先预留后 `AppendNoCheck` + base64 直接写 UTF-8）都已完成；剩下的方向是 JSON 解码改用专用扫描器或至少把字段匹配改为按长度 switch，解码时复用嵌套对象和字符串，以及把局部写入游标用到 JSON 编码上（未测量）。
6. 另外发现两个与性能无关的问题：C# 与 Go 版生成的 JSON 对 64 位整数的表示不一致；NuGet 上的 QiWa.Common 0.2.6 仍缺少生成代码使用的 `RentedBuffer.AppendNoCheck` 等 API。本次 benchmark 通过 `-p:QiWaCommonProject=...` 使用本地 QiWa.Common 源码。
