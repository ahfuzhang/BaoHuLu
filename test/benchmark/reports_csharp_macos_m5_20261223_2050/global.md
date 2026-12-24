# BaoHuLu C# 序列化/反序列化性能对比报告

本报告比较 BaoHuLu C# 生成代码与 C#/.NET 生态中 7 个 JSON/protobuf 库（8 个对比项，System.Text.Json 分反射和源生成两种模式）在 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode 性能，共 8 个核心维度。方法与 Go 版报告（[`test/benchmark/reports/global.md`](../reports/global.md)）一致：同一份 canonical 输入、同一 MB/s 口径。代码位于 [`test/benchmark/csharp/`](../csharp)。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-23T21:07:47+08:00 |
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
- Decode：BaoHuLu 复用同一个 `Readonly*` 并在每次解码后 `Reset()`（与 Go 版一致），其它库每次新建对象；BaoHuLu 每次新建的对照见附录 `*DecodeFresh`（AllTypes JSON 249 µs、protobuf 89 µs，仍然分别排第 3 和第 1）。
- Newtonsoft.Json 与 Google.Protobuf JSON 基于 UTF-16 `TextWriter`/`TextReader`，benchmark 经 UTF-8 `StreamWriter`/`StreamReader` 处理同一份 UTF-8 字节（转码计入）。
- 输出格式差异（语义均一致，MB/s 统一按 canonical 大小计算）：BaoHuLu C# 把 64 位整数写成带引号的字符串（+3,060 / +10 字节）；Google.Protobuf JSON 是 proto3 JSON 映射（64 位整数加引号、带空格，`child_id` 用 proto 名），解码的是它自己的输出；Google.Protobuf 与 protobuf-net 的二进制输出省略 map entry 中为 0 的 key（−122 字节）。
- 运行时机器上有其它负载（桌面应用，load average 约 5.5–6.4 / 10 核），每个库的 3 次 launch 中位数一致性见 `results.json` 的 `launch_medians_ns`。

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

- **AllTypes JSON encode**：本库 1,190.62 MB/s，BaoHuLu 965.56 MB/s，快 **1.23×**。
  - 差距集中在 map 密集的部分，而不是字符串：逐组删除字段的消融实验（同一输入，两边同时删除）显示，删掉 10 个整数 key 的 map（3,030 个 entry）后差距缩小约 7–13 µs，删掉 `values`（303 个嵌套 ValueTypes）后缩小约 4–9 µs（两次运行的范围；总差距约 23–27 µs），只剩标量骨架时两者只差约 0.6 µs；而在字符串（`StringValue`/`Tags`）、`bytes`/`m13` 和字符串 key 的 map 上 BaoHuLu 反而更快。原因是 BaoHuLu 的 `RentedBuffer` 以“小片段追加”为单位：一个整数 key 的 entry 要调用 5 次 `Append`（`"`、key、`":`、value、分隔符），每次都做一次 `Extend` 容量检查并返回一个 `Error` 结构体；嵌套 ValueTypes 每个字段 4–6 次 `Append`，且 64 位整数额外写引号。`Utf8JsonWriter` 每个属性/值只做一次容量检查，并把 `,"name":` 作为一个预编码片段一次写入（源生成器的快速路径直接调用 `WriteNumber(encodedName, value)`）。此外 BaoHuLu 对 `bytes` 使用 `Convert.ToBase64String` 产生临时字符串（约 10.7 KB/op 分配），STJ 用 `Base64.EncodeToUtf8` 直接写入。

- **ValueTypes JSON encode**：本库 1,500.84 MB/s，BaoHuLu 1,352.51 MB/s，快 **1.11×**。
  - ValueTypes 只有 14 个标量字段（232 字节），固定开销占主导。BaoHuLu 每个字段要 4–6 次 `RentedBuffer.Append`（每次 `Extend` 检查 + `Error` 返回值），64 位整数还要多写两个引号（输出 242 字节）；System.Text.Json 每个字段只有一次“预编码属性名 + 数字格式化”的写入，容量检查和调用次数只有 BaoHuLu 的几分之一。

### System.Text.Json (source gen)

- **AllTypes JSON encode**：本库 1,175.73 MB/s，BaoHuLu 965.56 MB/s，快 **1.22×**。
  - 差距集中在 map 密集的部分，而不是字符串：逐组删除字段的消融实验（同一输入，两边同时删除）显示，删掉 10 个整数 key 的 map（3,030 个 entry）后差距缩小约 7–13 µs，删掉 `values`（303 个嵌套 ValueTypes）后缩小约 4–9 µs（两次运行的范围；总差距约 23–27 µs），只剩标量骨架时两者只差约 0.6 µs；而在字符串（`StringValue`/`Tags`）、`bytes`/`m13` 和字符串 key 的 map 上 BaoHuLu 反而更快。原因是 BaoHuLu 的 `RentedBuffer` 以“小片段追加”为单位：一个整数 key 的 entry 要调用 5 次 `Append`（`"`、key、`":`、value、分隔符），每次都做一次 `Extend` 容量检查并返回一个 `Error` 结构体；嵌套 ValueTypes 每个字段 4–6 次 `Append`，且 64 位整数额外写引号。`Utf8JsonWriter` 每个属性/值只做一次容量检查，并把 `,"name":` 作为一个预编码片段一次写入（源生成器的快速路径直接调用 `WriteNumber(encodedName, value)`）。此外 BaoHuLu 对 `bytes` 使用 `Convert.ToBase64String` 产生临时字符串（约 10.7 KB/op 分配），STJ 用 `Base64.EncodeToUtf8` 直接写入。

- **ValueTypes JSON encode**：本库 1,526.62 MB/s，BaoHuLu 1,352.51 MB/s，快 **1.13×**。
  - ValueTypes 只有 14 个标量字段（232 字节），固定开销占主导。BaoHuLu 每个字段要 4–6 次 `RentedBuffer.Append`（每次 `Extend` 检查 + `Error` 返回值），64 位整数还要多写两个引号（输出 242 字节）；源生成的快速路径 每个字段只有一次“预编码属性名 + 数字格式化”的写入，容量检查和调用次数只有 BaoHuLu 的几分之一。

### SpanJson

- **AllTypes JSON decode**：本库 689.55 MB/s，BaoHuLu 542.42 MB/s，快 **1.27×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。SpanJson 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

- **ValueTypes JSON encode**：本库 1,570.68 MB/s，BaoHuLu 1,352.51 MB/s，快 **1.16×**。
  - ValueTypes 只有 14 个标量字段（232 字节），固定开销占主导。BaoHuLu 每个字段要 4–6 次 `RentedBuffer.Append`（每次 `Extend` 检查 + `Error` 返回值），64 位整数还要多写两个引号（输出 242 字节）；SpanJson 为类型编译的 formatter 每个字段只有一次“预编码属性名 + 数字格式化”的写入，容量检查和调用次数只有 BaoHuLu 的几分之一。

- **ValueTypes JSON decode**：本库 1,370.60 MB/s，BaoHuLu 801.37 MB/s，快 **1.71×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。SpanJson 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。ValueTypes 上这一点最明显：SpanJson 的完整解码（169 ns）比 `Utf8JsonReader` 单纯 tokenize（209 ns）还快。

### Utf8Json

- **AllTypes JSON decode**：本库 593.45 MB/s，BaoHuLu 542.42 MB/s，快 **1.09×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。Utf8Json 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

- **ValueTypes JSON encode**：本库 1,456.25 MB/s，BaoHuLu 1,352.51 MB/s，快 **1.08×**。
  - ValueTypes 只有 14 个标量字段（232 字节），固定开销占主导。BaoHuLu 每个字段要 4–6 次 `RentedBuffer.Append`（每次 `Extend` 检查 + `Error` 返回值），64 位整数还要多写两个引号（输出 242 字节）；Utf8Json 的 IL Emit formatter 每个字段只有一次“预编码属性名 + 数字格式化”的写入，容量检查和调用次数只有 BaoHuLu 的几分之一。

- **ValueTypes JSON decode**：本库 851.34 MB/s，BaoHuLu 801.37 MB/s，快 **1.06×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。Utf8Json 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

### Google.Protobuf

- **ValueTypes Protobuf encode**：本库 3,277.32 MB/s，BaoHuLu 2,965.18 MB/s，快 **1.11×**。
  - 差距已经很小（18.0 vs 19.9 ns）。改进前 BaoHuLu 慢 48%：tag 每次都经过通用 `WriteVarint`、`WriteFixed64` 逐字节写 8 次、每个 helper 都 `Extend` 检查容量；现在 BaoHuLu 与 protoc 生成的 `WriteTo` 做法相同（常量 tag 字节、fixed 字段一次小端写入、容量只检查一次）。剩下约 2 ns 的原因本次没有测量。一个推测（未验证）：Google.Protobuf 的 `WriteContext` 是 `ref struct`，span 和写入位置可以留在寄存器中；BaoHuLu 通过 `ref RentedBuffer` 写入，每次写入都要读写 `buf.Data`/`buf.Length` 并做数组边界检查。在 AllTypes 上 BaoHuLu 快 1.54×。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

![AllTypes JSON encode](charts/alltypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [System.Text.Json](system_text_json.md) | 1,190.62 | 9,285 | 107,704 | 312 | 0.000 | 0.000 | 1.23× |
| 2 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 1,175.73 | 9,169 | 109,067 | 312 | 0.000 | 0.000 | 1.22× |
| 3 | **BaoHuLu** | 965.56 | 7,530 | 132,808 | 10,728 | 1.068 | 0.000 | 1.00× |
| 4 | [SpanJson](spanjson.md) | 897.77 | 7,001 | 142,836 | 2,120 | 0.000 | 0.000 | 0.93× |
| 5 | [Utf8Json](utf8json.md) | 856.64 | 6,680 | 149,694 | 141,893 | 41.096 | 41.096 | 0.89× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 477.09 | 3,720 | 268,783 | 293,712 | 35.069 | 0.000 | 0.49× |
| 7 | [Google.Protobuf](google_protobuf.md) | 250.26 | 1,952 | 512,394 | 503,560 | 58.333 | 0.000 | 0.26× |

### AllTypes JSON decode

![AllTypes JSON decode](charts/alltypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [SpanJson](spanjson.md) | 689.55 | 5,377 | 185,969 | 527,424 | 61.314 | 21.898 | 1.27× |
| 2 | [Utf8Json](utf8json.md) | 593.45 | 4,628 | 216,083 | 538,152 | 63.900 | 22.407 | 1.09× |
| 3 | **BaoHuLu** | 542.42 | 4,230 | 236,410 | 394,952 | 46.642 | 16.791 | 1.00× |
| 4 | [System.Text.Json](system_text_json.md) | 465.44 | 3,630 | 275,510 | 622,480 | 72.545 | 24.554 | 0.86× |
| 5 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 465.20 | 3,628 | 275,653 | 622,480 | 71.429 | 26.786 | 0.86× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 229.96 | 1,793 | 557,633 | 835,670 | 99.352 | 32.397 | 0.42× |
| 7 | [Google.Protobuf](google_protobuf.md) | 140.78 | 1,098 | 910,912 | 2,576,868 | 265.625 | 93.750 | 0.26× |

### ValueTypes JSON encode

![ValueTypes JSON encode](charts/valuetypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [SpanJson](spanjson.md) | 1,570.68 | 6,770,191 | 147.7 | 0 | 0.000 | 0.000 | 1.16× |
| 2 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 1,526.62 | 6,580,275 | 152.0 | 0 | 0.000 | 0.000 | 1.13× |
| 3 | [System.Text.Json](system_text_json.md) | 1,500.84 | 6,469,150 | 154.6 | 0 | 0.000 | 0.000 | 1.11× |
| 4 | [Utf8Json](utf8json.md) | 1,456.25 | 6,276,947 | 159.3 | 0 | 0.000 | 0.000 | 1.08× |
| 5 | **BaoHuLu** | 1,352.51 | 5,829,773 | 171.5 | 0 | 0.000 | 0.000 | 1.00× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 586.19 | 2,526,673 | 395.8 | 824 | 0.098 | 0.000 | 0.43× |
| 7 | [Google.Protobuf](google_protobuf.md) | 271.83 | 1,171,700 | 853.5 | 584 | 0.068 | 0.000 | 0.20× |

### ValueTypes JSON decode

![ValueTypes JSON decode](charts/valuetypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [SpanJson](spanjson.md) | 1,370.60 | 5,907,777 | 169.3 | 96 | 0.011 | 0.000 | 1.71× |
| 2 | [Utf8Json](utf8json.md) | 851.34 | 3,669,561 | 272.5 | 96 | 0.011 | 0.000 | 1.06× |
| 3 | **BaoHuLu** | 801.37 | 3,454,178 | 289.5 | 0 | 0.000 | 0.000 | 1.00× |
| 4 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 665.11 | 2,866,861 | 348.8 | 96 | 0.011 | 0.000 | 0.83× |
| 5 | [System.Text.Json](system_text_json.md) | 642.78 | 2,770,586 | 360.9 | 96 | 0.010 | 0.000 | 0.80× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 214.76 | 925,669 | 1,080 | 6,120 | 0.729 | 0.008 | 0.27× |
| 7 | [Google.Protobuf](google_protobuf.md) | 166.06 | 715,757 | 1,397 | 6,360 | 0.755 | 0.006 | 0.21× |

### AllTypes Protobuf encode

![AllTypes Protobuf encode](charts/alltypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 993.76 | 12,293 | 81,346 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [protobuf-net](protobuf_net.md) | 717.32 | 8,873 | 112,695 | 1,720 | 0.000 | 0.000 | 0.72× |
| 3 | [LightProto](lightproto.md) | 693.46 | 8,578 | 116,573 | 4,520 | 0.456 | 0.000 | 0.70× |
| 4 | [Google.Protobuf](google_protobuf.md) | 644.64 | 7,974 | 125,402 | 2,288 | 0.000 | 0.000 | 0.65× |

### AllTypes Protobuf decode

![AllTypes Protobuf decode](charts/alltypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 1,000.91 | 12,382 | 80,765 | 394,952 | 47.036 | 1.289 | 1.00× |
| 2 | [LightProto](lightproto.md) | 630.93 | 7,805 | 128,127 | 525,976 | 62.500 | 18.649 | 0.63× |
| 3 | [Google.Protobuf](google_protobuf.md) | 447.71 | 5,538 | 180,561 | 810,288 | 80.966 | 29.830 | 0.45× |
| 4 | [protobuf-net](protobuf_net.md) | 431.29 | 5,335 | 187,437 | 523,816 | 60.994 | 21.837 | 0.43× |

### ValueTypes Protobuf encode

![ValueTypes Protobuf encode](charts/valuetypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [Google.Protobuf](google_protobuf.md) | 3,277.32 | 55,547,726 | 18.0 | 0 | 0.000 | 0.000 | 1.11× |
| 2 | **BaoHuLu** | 2,965.18 | 50,257,299 | 19.9 | 0 | 0.000 | 0.000 | 1.00× |
| 3 | [LightProto](lightproto.md) | 2,539.20 | 43,037,204 | 23.2 | 0 | 0.000 | 0.000 | 0.86× |
| 4 | [protobuf-net](protobuf_net.md) | 649.90 | 11,015,177 | 90.8 | 0 | 0.000 | 0.000 | 0.22× |

### ValueTypes Protobuf decode

![ValueTypes Protobuf decode](charts/valuetypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 3,433.73 | 58,198,872 | 17.2 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [Google.Protobuf](google_protobuf.md) | 1,540.45 | 26,109,330 | 38.3 | 104 | 0.012 | 0.000 | 0.45× |
| 3 | [LightProto](lightproto.md) | 1,336.70 | 22,655,977 | 44.1 | 96 | 0.011 | 0.000 | 0.39× |
| 4 | [protobuf-net](protobuf_net.md) | 505.40 | 8,566,028 | 116.7 | 104 | 0.012 | 0.000 | 0.15× |

## BaoHuLu：Go 与 C# 对比（同一台机器）

Go 数据由 `go test ./baohulu -bench . -benchmem -benchtime=1s -count=3` 在同一台机器上运行（go version go1.27.0 darwin/arm64），原始输出见 [`raw/go_baohulu.txt`](raw/go_baohulu.txt)。两边的 benchmark 写法一致（复用 buffer 编码、复用 `Readonly*` + `Reset()` 解码）。

| 维度 | Go MB/s | C# MB/s | C# / Go | Go B/op | C# B/op | Go allocs/op |
|---|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 1,498.50 | 965.56 | 0.64× | 0 | 10,728 | 0 |
| AllTypes JSON decode | 566.73 | 542.42 | 0.96× | 182,092 | 394,952 | 62 |
| ValueTypes JSON encode | 2,693.60 | 1,352.51 | 0.50× | 0 | 0 | 0 |
| ValueTypes JSON decode | 885.83 | 801.37 | 0.90× | 0 | 0 | 0 |
| AllTypes Protobuf encode | 1,263.92 | 993.76 | 0.79× | 0 | 0 | 0 |
| AllTypes Protobuf decode | 1,074.56 | 1,000.91 | 0.93× | 133,646 | 394,952 | 62 |
| ValueTypes Protobuf encode | 4,027.30 | 2,965.18 | 0.74× | 0 | 0 | 0 |
| ValueTypes Protobuf decode | 2,686.70 | 3,433.73 | 1.28× | 0 | 0 | 0 |

C# 版在 8 个维度中的 7 个慢于 Go 版，差距主要在编码：JSON 编码只有 Go 的 0.50–0.64×，protobuf 编码 0.74–0.79×（改进 protobuf 编码模板之前是 0.54–0.73×）。Go 版向 `[]byte` 直接 append，内联后几乎没有额外检查；C# 版 JSON 编码每次 `RentedBuffer.Append` 都要 `Extend` 检查容量，`bytes` 还要经过 base64 临时字符串。protobuf 编码已改为先预留容量、再用 `AppendNoCheck` 写入，剩余差距（含数组边界检查等）本次未深入分析。解码差距较小（0.90–0.96×），ValueTypes protobuf 解码 C# 反而快 1.28×（两边都是 0 分配的按字段号 switch 解码循环，具体原因本次未深入分析）。分配方面，C# AllTypes 解码每次 395 KB，Go 只有 134–182 KB：Go 版把字符串集中分配在 arena 中（每次只有 62 次分配），C# 版每个字符串、每个 map key 单独分配，`Reset()` 还会丢弃嵌套 wrapper。

## 附录：变体 API

主指标之外的 API 变体（分配版编码、另一种复用 API、不复用对象的解码等），用于理解 API 选择带来的差异。

| 库 | 方法 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op |
|---|---|---:|---:|---:|---:|---:|---:|
| BaoHuLu | `AllTypes_JSONEncodeToArray` | 875.97 | 6,831 | 146,390 | 142,076 | 41.472 | 41.472 |
| BaoHuLu | `AllTypes_ProtobufEncodeToArray` | 961.89 | 11,899 | 84,042 | 80,864 | 9.358 | 0.000 |
| BaoHuLu | `AllTypes_JSONDecodeFresh` | 515.98 | 4,024 | 248,524 | 527,232 | 60.516 | 26.786 |
| BaoHuLu | `AllTypes_ProtobufDecodeFresh` | 905.80 | 11,205 | 89,246 | 527,236 | 60.724 | 29.119 |
| System.Text.Json | `AllTypes_JSONEncodeToArray` | 1,062.42 | 8,285 | 120,700 | 128,616 | 39.773 | 39.773 |
| System.Text.Json (source gen) | `AllTypes_JSONEncodeToArray` | 1,017.54 | 7,935 | 126,024 | 128,616 | 39.916 | 39.916 |
| Newtonsoft.Json | `AllTypes_JSONEncodeToString` | 370.22 | 2,887 | 346,370 | 824,542 | 76.115 | 76.115 |
| SpanJson | `AllTypes_JSONEncodeToArray` | 815.61 | 6,360 | 157,224 | 130,437 | 39.474 | 39.474 |
| Utf8Json | `AllTypes_JSONEncodeToArray` | 833.32 | 6,498 | 153,883 | 270,222 | 79.594 | 79.594 |
| Google.Protobuf | `AllTypes_ProtobufEncodeToArray` | 626.14 | 7,746 | 129,106 | 83,096 | 9.577 | 0.000 |
| Google.Protobuf | `AllTypes_JSONEncodeToString` | 268.69 | 2,095 | 477,250 | 1,108,988 | 135.417 | 89.583 |
| protobuf-net | `AllTypes_ProtobufEncodeBufferWriter` | 352.21 | 4,357 | 229,522 | 31,320 | 2.830 | 0.000 |
| LightProto | `AllTypes_ProtobufEncodeStream` | 693.97 | 8,585 | 116,488 | 4,584 | 0.492 | 0.000 |
| LightProto | `AllTypes_ProtobufEncodeToArray` | 562.49 | 6,958 | 143,717 | 87,672 | 10.024 | 1.179 |

## 未纳入的库

- **Jil 2.17.0**：可以在 .NET 10 运行，但无法产出 canonical 格式——`byte[]` 被写成数字数组而不是 base64，`Dictionary<string, enum>` 的值只能写成枚举名（`JilDirective` 只能作用于成员），语义校验失败；项目自 2019 年起未更新。
- **ServiceStack.Text**（商业许可，免费版有类型数配额）、**NetJSON**（使用面较小）未纳入；MessagePack-CSharp / MemoryPack 不是 JSON/protobuf 格式。
- **simdjson 的 .NET 绑定**（SimdJsonSharp）多年未维护；C++ simdjson 的数字见 Go 版报告。

## 结论

1. **Protobuf：BaoHuLu C# 是最快的实现。** AllTypes 编码/解码分别领先第二名 1.39× / 1.59×（对 Google.Protobuf 是 1.54× / 2.24×），ValueTypes 解码领先 2.23×；唯一落后的是 ValueTypes 编码，排第 2，比 Google.Protobuf 慢约 10%（改进编码模板前慢 48%，并且落后于 LightProto）。
2. **JSON：BaoHuLu C# 处于第一梯队但不是最快。** 编码落后 System.Text.Json 约 19%（差距在 map entry 的追加粒度和 base64 临时字符串），解码上 SpanJson 快 1.27–1.71×（根本原因是建立在 `Utf8JsonReader` 之上，它的 tokenize 成本已占解码时间一半以上）。与最常用的 Newtonsoft.Json 相比快 2.0–3.7 倍，与 Google.Protobuf 的 JSON 相比快 3.9–5.0 倍。
3. **一个库同时覆盖 JSON 和 protobuf**：其它库要么只做一种格式，要么（Google.Protobuf）JSON 很慢；BaoHuLu 两种格式都在第一梯队，AllTypes 解码的分配也是所有库中最少的（395 KB，STJ 622 KB，Google.Protobuf 810 KB）。
4. **优化方向**：小消息 protobuf 编码的 tag 预计算 + 整块写 fixed 字段 + 先预留后无检查写入已经完成（见 BaoHuLu 报告）；剩下的方向是 JSON 编码合并追加片段并同样改为先预留后 `AppendNoCheck`、base64 直接写 UTF-8；JSON 解码改用专用扫描器或至少把字段匹配改为按长度 switch；解码复用嵌套对象和字符串。
5. 另外发现两个与性能无关的问题：C# 与 Go 版生成的 JSON 对 64 位整数的表示不一致；NuGet 上的 QiWa.Common 0.2.5 包缺少 DLL，无法使用（0.2.6 已修复）。本次 benchmark 通过 ProjectReference 使用本地 QiWa.Common 源码，因为生成代码用到的 `AppendNoCheck` 等 API 还没有发布到 NuGet。
