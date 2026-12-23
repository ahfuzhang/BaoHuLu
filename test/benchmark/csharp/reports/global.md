# BaoHuLu C# 序列化/反序列化性能对比报告

本报告比较 BaoHuLu C# 生成代码与 C#/.NET 生态中 7 个 JSON/protobuf 库（8 个对比项，System.Text.Json 分反射和源生成两种模式）在 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode 性能，共 8 个核心维度。方法与 Go 版报告（[`../../reports/global.md`](../../reports/global.md)）一致：同一份 canonical 输入、同一 MB/s 口径。代码位于 [`test/benchmark/csharp/`](..)。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-23T15:16:41+08:00 |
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
- Decode：BaoHuLu 复用同一个 `Readonly*` 并在每次解码后 `Reset()`（与 Go 版一致），其它库每次新建对象；BaoHuLu 每次新建的对照见附录 `*DecodeFresh`（AllTypes JSON 249 µs、protobuf 93 µs，仍然分别排第 3 和第 1）。
- Newtonsoft.Json 与 Google.Protobuf JSON 基于 UTF-16 `TextWriter`/`TextReader`，benchmark 经 UTF-8 `StreamWriter`/`StreamReader` 处理同一份 UTF-8 字节（转码计入）。
- 输出格式差异（语义均一致，MB/s 统一按 canonical 大小计算）：BaoHuLu C# 把 64 位整数写成带引号的字符串（+3,060 / +10 字节）；Google.Protobuf JSON 是 proto3 JSON 映射（64 位整数加引号、带空格，`child_id` 用 proto 名），解码的是它自己的输出；Google.Protobuf 与 protobuf-net 的二进制输出省略 map entry 中为 0 的 key（−122 字节）。
- 运行时机器上有其它负载（load average 约 3.3 / 10 核），每个库的 3 次 launch 中位数一致性见 `results.json` 的 `launch_medians_ns`。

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

### System.Text.Json

- **AllTypes JSON encode**：本库 1,171.74 MB/s，BaoHuLu 977.51 MB/s，快 **1.20×**。
  - 差距集中在 map 密集的部分，而不是字符串：逐组删除字段的消融实验（同一输入，两边同时删除）显示，删掉 10 个整数 key 的 map（3,030 个 entry）后差距缩小约 7–13 µs，删掉 `values`（303 个嵌套 ValueTypes）后缩小约 4–9 µs（两次运行的范围；总差距约 23–27 µs），只剩标量骨架时两者只差约 0.6 µs；而在字符串（`StringValue`/`Tags`）、`bytes`/`m13` 和字符串 key 的 map 上 BaoHuLu 反而更快。原因是 BaoHuLu 的 `RentedBuffer` 以“小片段追加”为单位：一个整数 key 的 entry 要调用 5 次 `Append`（`"`、key、`":`、value、分隔符），每次都做一次 `Extend` 容量检查并返回一个 `Error` 结构体；嵌套 ValueTypes 每个字段 4–6 次 `Append`，且 64 位整数额外写引号。`Utf8JsonWriter` 每个属性/值只做一次容量检查，并把 `,"name":` 作为一个预编码片段一次写入（源生成器的快速路径直接调用 `WriteNumber(encodedName, value)`）。此外 BaoHuLu 对 `bytes` 使用 `Convert.ToBase64String` 产生临时字符串（约 10.7 KB/op 分配），STJ 用 `Base64.EncodeToUtf8` 直接写入。

- **ValueTypes JSON encode**：本库 1,507.01 MB/s，BaoHuLu 1,333.29 MB/s，快 **1.13×**。
  - ValueTypes 只有 14 个标量字段（232 字节），固定开销占主导。BaoHuLu 每个字段要 4–6 次 `RentedBuffer.Append`（每次 `Extend` 检查 + `Error` 返回值），64 位整数还要多写两个引号（输出 242 字节）；System.Text.Json 每个字段只有一次“预编码属性名 + 数字格式化”的写入，容量检查和调用次数只有 BaoHuLu 的几分之一。

### System.Text.Json (source gen)

- **AllTypes JSON encode**：本库 1,206.58 MB/s，BaoHuLu 977.51 MB/s，快 **1.23×**。
  - 差距集中在 map 密集的部分，而不是字符串：逐组删除字段的消融实验（同一输入，两边同时删除）显示，删掉 10 个整数 key 的 map（3,030 个 entry）后差距缩小约 7–13 µs，删掉 `values`（303 个嵌套 ValueTypes）后缩小约 4–9 µs（两次运行的范围；总差距约 23–27 µs），只剩标量骨架时两者只差约 0.6 µs；而在字符串（`StringValue`/`Tags`）、`bytes`/`m13` 和字符串 key 的 map 上 BaoHuLu 反而更快。原因是 BaoHuLu 的 `RentedBuffer` 以“小片段追加”为单位：一个整数 key 的 entry 要调用 5 次 `Append`（`"`、key、`":`、value、分隔符），每次都做一次 `Extend` 容量检查并返回一个 `Error` 结构体；嵌套 ValueTypes 每个字段 4–6 次 `Append`，且 64 位整数额外写引号。`Utf8JsonWriter` 每个属性/值只做一次容量检查，并把 `,"name":` 作为一个预编码片段一次写入（源生成器的快速路径直接调用 `WriteNumber(encodedName, value)`）。此外 BaoHuLu 对 `bytes` 使用 `Convert.ToBase64String` 产生临时字符串（约 10.7 KB/op 分配），STJ 用 `Base64.EncodeToUtf8` 直接写入。

- **ValueTypes JSON encode**：本库 1,533.36 MB/s，BaoHuLu 1,333.29 MB/s，快 **1.15×**。
  - ValueTypes 只有 14 个标量字段（232 字节），固定开销占主导。BaoHuLu 每个字段要 4–6 次 `RentedBuffer.Append`（每次 `Extend` 检查 + `Error` 返回值），64 位整数还要多写两个引号（输出 242 字节）；源生成的快速路径 每个字段只有一次“预编码属性名 + 数字格式化”的写入，容量检查和调用次数只有 BaoHuLu 的几分之一。

### SpanJson

- **AllTypes JSON decode**：本库 700.09 MB/s，BaoHuLu 541.91 MB/s，快 **1.29×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。SpanJson 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

- **ValueTypes JSON encode**：本库 1,680.10 MB/s，BaoHuLu 1,333.29 MB/s，快 **1.26×**。
  - ValueTypes 只有 14 个标量字段（232 字节），固定开销占主导。BaoHuLu 每个字段要 4–6 次 `RentedBuffer.Append`（每次 `Extend` 检查 + `Error` 返回值），64 位整数还要多写两个引号（输出 242 字节）；SpanJson 为类型编译的 formatter 每个字段只有一次“预编码属性名 + 数字格式化”的写入，容量检查和调用次数只有 BaoHuLu 的几分之一。

- **ValueTypes JSON decode**：本库 1,384.14 MB/s，BaoHuLu 803.88 MB/s，快 **1.72×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。SpanJson 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。ValueTypes 上这一点最明显：SpanJson 的完整解码（168 ns）比 `Utf8JsonReader` 单纯 tokenize（209 ns）还快。

### Utf8Json

- **AllTypes JSON decode**：本库 592.45 MB/s，BaoHuLu 541.91 MB/s，快 **1.09×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。Utf8Json 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

- **ValueTypes JSON encode**：本库 1,467.83 MB/s，BaoHuLu 1,333.29 MB/s，快 **1.10×**。
  - ValueTypes 只有 14 个标量字段（232 字节），固定开销占主导。BaoHuLu 每个字段要 4–6 次 `RentedBuffer.Append`（每次 `Extend` 检查 + `Error` 返回值），64 位整数还要多写两个引号（输出 242 字节）；Utf8Json 的 IL Emit formatter 每个字段只有一次“预编码属性名 + 数字格式化”的写入，容量检查和调用次数只有 BaoHuLu 的几分之一。

- **ValueTypes JSON decode**：本库 869.78 MB/s，BaoHuLu 803.88 MB/s，快 **1.08×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。Utf8Json 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

### Google.Protobuf

- **ValueTypes Protobuf encode**：本库 3,310.62 MB/s，BaoHuLu 2,231.48 MB/s，快 **1.48×**。
  - protoc 生成的 `WriteTo` 对每个字段调用 `WriteRawTag(常量字节)` 写入预先计算好的 tag，fixed64/double 用一次 8 字节小端写入，`WriteContext` 在 `ref struct` 中持有 span，只在剩余空间不足时才走慢路径。BaoHuLu 的 `ToProtobuf` 每个字段调用两次 helper（`WriteTag` + 值），tag 每次都经过通用 `WriteVarint`（长度计算 + switch），`WriteFixed64` 逐字节写 8 次，且每次 helper 都 `Extend` 检查容量。59 字节、14 个字段的消息上这些固定开销决定了结果；在 AllTypes 上 BaoHuLu 反而快 1.42×。

### LightProto

- **ValueTypes Protobuf encode**：本库 2,409.82 MB/s，BaoHuLu 2,231.48 MB/s，快 **1.08×**。
  - 与 Google.Protobuf 相同的原因：源生成的 writer 使用预计算 tag 和整块写入 fixed 字段，而 BaoHuLu 的 tag 走通用 varint、fixed64 逐字节写入、每个 helper 都检查容量。差距很小（24.5 vs 26.4 ns），在 AllTypes 上 BaoHuLu 快 1.38×。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

![AllTypes JSON encode](charts/alltypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 1,206.58 | 9,409 | 106,279 | 312 | 0.000 | 0.000 | 1.23× |
| 2 | [System.Text.Json](system_text_json.md) | 1,171.74 | 9,137 | 109,439 | 312 | 0.000 | 0.000 | 1.20× |
| 3 | **BaoHuLu** | 977.51 | 7,623 | 131,185 | 10,728 | 1.059 | 0.000 | 1.00× |
| 4 | [SpanJson](spanjson.md) | 906.28 | 7,067 | 141,495 | 2,120 | 0.000 | 0.000 | 0.93× |
| 5 | [Utf8Json](utf8json.md) | 833.96 | 6,503 | 153,765 | 141,893 | 41.141 | 41.141 | 0.85× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 413.25 | 3,223 | 310,309 | 293,712 | 34.868 | 0.000 | 0.42× |
| 7 | [Google.Protobuf](google_protobuf.md) | 249.48 | 1,946 | 513,999 | 503,560 | 58.824 | 0.000 | 0.26× |

### AllTypes JSON decode

![AllTypes JSON decode](charts/alltypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [SpanJson](spanjson.md) | 700.09 | 5,459 | 183,167 | 527,424 | 60.806 | 21.978 | 1.29× |
| 2 | [Utf8Json](utf8json.md) | 592.45 | 4,620 | 216,448 | 538,152 | 64.236 | 22.569 | 1.09× |
| 3 | **BaoHuLu** | 541.91 | 4,226 | 236,632 | 394,952 | 46.642 | 16.791 | 1.00× |
| 4 | [System.Text.Json](system_text_json.md) | 462.62 | 3,608 | 277,192 | 622,480 | 71.429 | 26.786 | 0.85× |
| 5 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 462.27 | 3,605 | 277,398 | 622,480 | 71.429 | 26.786 | 0.85× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 235.25 | 1,835 | 545,098 | 835,670 | 98.039 | 32.680 | 0.43× |
| 7 | [Google.Protobuf](google_protobuf.md) | 137.36 | 1,071 | 933,548 | 2,576,870 | 262.500 | 87.500 | 0.25× |

### ValueTypes JSON encode

![ValueTypes JSON encode](charts/valuetypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [SpanJson](spanjson.md) | 1,680.10 | 7,241,806 | 138.1 | 0 | 0.000 | 0.000 | 1.26× |
| 2 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 1,533.36 | 6,609,302 | 151.3 | 0 | 0.000 | 0.000 | 1.15× |
| 3 | [System.Text.Json](system_text_json.md) | 1,507.01 | 6,495,752 | 153.9 | 0 | 0.000 | 0.000 | 1.13× |
| 4 | [Utf8Json](utf8json.md) | 1,467.83 | 6,326,868 | 158.1 | 0 | 0.000 | 0.000 | 1.10× |
| 5 | **BaoHuLu** | 1,333.29 | 5,746,937 | 174.0 | 0 | 0.000 | 0.000 | 1.00× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 571.93 | 2,465,236 | 405.6 | 824 | 0.097 | 0.000 | 0.43× |
| 7 | [Google.Protobuf](google_protobuf.md) | 272.48 | 1,174,482 | 851.4 | 584 | 0.069 | 0.000 | 0.20× |

### ValueTypes JSON decode

![ValueTypes JSON decode](charts/valuetypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [SpanJson](spanjson.md) | 1,384.14 | 5,966,100 | 167.6 | 96 | 0.011 | 0.000 | 1.72× |
| 2 | [Utf8Json](utf8json.md) | 869.78 | 3,749,042 | 266.7 | 96 | 0.011 | 0.000 | 1.08× |
| 3 | **BaoHuLu** | 803.88 | 3,465,001 | 288.6 | 0 | 0.000 | 0.000 | 1.00× |
| 4 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 655.01 | 2,823,323 | 354.2 | 96 | 0.011 | 0.000 | 0.81× |
| 5 | [System.Text.Json](system_text_json.md) | 644.81 | 2,779,336 | 359.8 | 96 | 0.010 | 0.000 | 0.80× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 223.79 | 964,607 | 1,037 | 6,120 | 0.728 | 0.008 | 0.28× |
| 7 | [Google.Protobuf](google_protobuf.md) | 168.75 | 727,365 | 1,375 | 6,360 | 0.756 | 0.005 | 0.21× |

### AllTypes Protobuf encode

![AllTypes Protobuf encode](charts/alltypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 927.14 | 11,469 | 87,192 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [protobuf-net](protobuf_net.md) | 707.00 | 8,746 | 114,341 | 1,720 | 0.000 | 0.000 | 0.76× |
| 3 | [LightProto](lightproto.md) | 671.58 | 8,308 | 120,372 | 4,520 | 0.484 | 0.000 | 0.72× |
| 4 | [Google.Protobuf](google_protobuf.md) | 651.74 | 8,062 | 124,036 | 2,288 | 0.000 | 0.000 | 0.70× |

### AllTypes Protobuf decode

![AllTypes Protobuf decode](charts/alltypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 977.64 | 12,094 | 82,688 | 394,952 | 46.958 | 1.323 | 1.00× |
| 2 | [LightProto](lightproto.md) | 638.56 | 7,899 | 126,596 | 525,976 | 62.500 | 18.955 | 0.65× |
| 3 | [Google.Protobuf](google_protobuf.md) | 444.03 | 5,493 | 182,056 | 810,288 | 81.178 | 33.764 | 0.45× |
| 4 | [protobuf-net](protobuf_net.md) | 426.27 | 5,273 | 189,642 | 523,816 | 61.756 | 23.065 | 0.44× |

### ValueTypes Protobuf encode

![ValueTypes Protobuf encode](charts/valuetypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [Google.Protobuf](google_protobuf.md) | 3,310.62 | 56,112,197 | 17.8 | 0 | 0.000 | 0.000 | 1.48× |
| 2 | [LightProto](lightproto.md) | 2,409.82 | 40,844,340 | 24.5 | 0 | 0.000 | 0.000 | 1.08× |
| 3 | **BaoHuLu** | 2,231.48 | 37,821,720 | 26.4 | 0 | 0.000 | 0.000 | 1.00× |
| 4 | [protobuf-net](protobuf_net.md) | 642.95 | 10,897,405 | 91.8 | 0 | 0.000 | 0.000 | 0.29× |

### ValueTypes Protobuf decode

![ValueTypes Protobuf decode](charts/valuetypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 2,953.44 | 50,058,282 | 20.0 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [Google.Protobuf](google_protobuf.md) | 1,551.61 | 26,298,521 | 38.0 | 104 | 0.012 | 0.000 | 0.53× |
| 3 | [LightProto](lightproto.md) | 1,325.49 | 22,465,873 | 44.5 | 96 | 0.011 | 0.000 | 0.45× |
| 4 | [protobuf-net](protobuf_net.md) | 501.44 | 8,498,999 | 117.7 | 104 | 0.012 | 0.000 | 0.17× |

## BaoHuLu：Go 与 C# 对比（同一台机器）

Go 数据由 `go test ./baohulu -bench . -benchmem -benchtime=1s -count=3` 在同一台机器上运行（go version go1.27.0 darwin/arm64），原始输出见 [`raw/go_baohulu.txt`](raw/go_baohulu.txt)。两边的 benchmark 写法一致（复用 buffer 编码、复用 `Readonly*` + `Reset()` 解码）。

| 维度 | Go MB/s | C# MB/s | C# / Go | Go B/op | C# B/op | Go allocs/op |
|---|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 1,485.91 | 977.51 | 0.66× | 0 | 10,728 | 0 |
| AllTypes JSON decode | 572.81 | 541.91 | 0.95× | 182,088 | 394,952 | 62 |
| ValueTypes JSON encode | 2,647.50 | 1,333.29 | 0.50× | 0 | 0 | 0 |
| ValueTypes JSON decode | 869.89 | 803.88 | 0.92× | 0 | 0 | 0 |
| AllTypes Protobuf encode | 1,261.73 | 927.14 | 0.73× | 0 | 0 | 0 |
| AllTypes Protobuf decode | 1,087.80 | 977.64 | 0.90× | 133,646 | 394,952 | 62 |
| ValueTypes Protobuf encode | 4,097.22 | 2,231.48 | 0.54× | 0 | 0 | 0 |
| ValueTypes Protobuf decode | 2,588.85 | 2,953.44 | 1.14× | 0 | 0 | 0 |

C# 版在 8 个维度中的 7 个慢于 Go 版，差距主要在编码：JSON 编码只有 Go 的 0.50–0.66×，protobuf 编码 0.54–0.73×。Go 版向 `[]byte` 直接 append，内联后几乎没有额外检查；C# 版每次 `RentedBuffer.Append`/`Write*` 都要 `Extend` 检查容量并经过数组边界检查，fixed64 逐字节写入，`bytes` 还要经过 base64 临时字符串。解码差距较小（0.90–0.95×），ValueTypes protobuf 解码 C# 反而快 1.14×（两边都是 0 分配的按字段号 switch 解码循环，具体原因本次未深入分析）。分配方面，C# AllTypes 解码每次 395 KB，Go 只有 134–182 KB：Go 版把字符串集中分配在 arena 中（每次只有 62 次分配），C# 版每个字符串、每个 map key 单独分配，`Reset()` 还会丢弃嵌套 wrapper。

## 附录：变体 API

主指标之外的 API 变体（分配版编码、另一种复用 API、不复用对象的解码等），用于理解 API 选择带来的差异。

| 库 | 方法 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op |
|---|---|---:|---:|---:|---:|---:|---:|
| BaoHuLu | `AllTypes_JSONEncodeToArray` | 871.64 | 6,797 | 147,118 | 142,076 | 41.088 | 41.088 |
| BaoHuLu | `AllTypes_ProtobufEncodeToArray` | 861.48 | 10,657 | 93,837 | 80,864 | 9.413 | 0.000 |
| BaoHuLu | `AllTypes_JSONDecodeFresh` | 515.80 | 4,022 | 248,613 | 527,232 | 60.516 | 26.786 |
| BaoHuLu | `AllTypes_ProtobufDecodeFresh` | 869.03 | 10,750 | 93,023 | 527,232 | 61.012 | 30.134 |
| System.Text.Json | `AllTypes_JSONEncodeToArray` | 1,058.81 | 8,257 | 121,112 | 128,615 | 38.603 | 38.603 |
| System.Text.Json (source gen) | `AllTypes_JSONEncodeToArray` | 1,063.87 | 8,296 | 120,535 | 128,616 | 39.729 | 39.729 |
| Newtonsoft.Json | `AllTypes_JSONEncodeToString` | 387.18 | 3,019 | 331,200 | 824,542 | 75.697 | 75.697 |
| SpanJson | `AllTypes_JSONEncodeToArray` | 810.46 | 6,320 | 158,224 | 130,438 | 39.823 | 39.823 |
| Utf8Json | `AllTypes_JSONEncodeToArray` | 785.38 | 6,125 | 163,277 | 270,221 | 79.376 | 79.376 |
| Google.Protobuf | `AllTypes_ProtobufEncodeToArray` | 622.40 | 7,699 | 129,883 | 83,096 | 9.734 | 0.000 |
| Google.Protobuf | `AllTypes_JSONEncodeToString` | 270.17 | 2,107 | 474,646 | 1,108,988 | 134.470 | 89.015 |
| protobuf-net | `AllTypes_ProtobufEncodeBufferWriter` | 355.98 | 4,404 | 227,090 | 31,320 | 3.587 | 0.000 |
| LightProto | `AllTypes_ProtobufEncodeStream` | 676.17 | 8,364 | 119,554 | 4,584 | 0.481 | 0.000 |
| LightProto | `AllTypes_ProtobufEncodeToArray` | 542.21 | 6,707 | 149,091 | 87,672 | 10.024 | 1.179 |

## 未纳入的库

- **Jil 2.17.0**：可以在 .NET 10 运行，但无法产出 canonical 格式——`byte[]` 被写成数字数组而不是 base64，`Dictionary<string, enum>` 的值只能写成枚举名（`JilDirective` 只能作用于成员），语义校验失败；项目自 2019 年起未更新。
- **ServiceStack.Text**（商业许可，免费版有类型数配额）、**NetJSON**（使用面较小）未纳入；MessagePack-CSharp / MemoryPack 不是 JSON/protobuf 格式。
- **simdjson 的 .NET 绑定**（SimdJsonSharp）多年未维护；C++ simdjson 的数字见 Go 版报告。

## 结论

1. **Protobuf：BaoHuLu C# 是最快的实现。** AllTypes 编码/解码分别领先第二名 1.31× / 1.53×（对 Google.Protobuf 是 1.42× / 2.20×），ValueTypes 解码领先 1.90×；唯一落后的是 ValueTypes 编码（Google.Protobuf 快 1.48×，LightProto 快 1.08×），原因是小消息上的逐字段固定开销。
2. **JSON：BaoHuLu C# 处于第一梯队但不是最快。** 编码落后 System.Text.Json 约 20%（差距在 map entry 的追加粒度和 base64 临时字符串），解码上 SpanJson 快 1.29–1.72×（根本原因是建立在 `Utf8JsonReader` 之上，它的 tokenize 成本已占解码时间一半以上）。与最常用的 Newtonsoft.Json 相比快 2.3–3.6 倍，与 Google.Protobuf 的 JSON 相比快 3.9–4.9 倍。
3. **一个库同时覆盖 JSON 和 protobuf**：其它库要么只做一种格式，要么（Google.Protobuf）JSON 很慢；BaoHuLu 两种格式都在第一梯队，AllTypes 解码的分配也是所有库中最少的（395 KB，STJ 622 KB，Google.Protobuf 810 KB）。
4. **优化方向**（均由本次测量定位）：小消息 protobuf 编码的 tag 预计算 + 整块写 fixed 字段 + 一次性 `Extend`；JSON 编码合并追加片段、base64 直接写 UTF-8；JSON 解码改用专用扫描器或至少把字段匹配改为按长度 switch；解码复用嵌套对象和字符串。其中 fixed 字段整块写入与 Go 版模板最近的优化（commit `1fa9ff9`，改用 `binary.LittleEndian.PutUint64/32`）是同一思路，可以直接移植到 C# 模板/QiWa.Common。
5. 另外发现两个与性能无关的问题：C# 与 Go 版生成的 JSON 对 64 位整数的表示不一致；NuGet 上的 QiWa.Common 0.2.5 包缺少 DLL，无法使用。
