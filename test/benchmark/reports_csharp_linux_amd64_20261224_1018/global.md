# BaoHuLu C# 序列化/反序列化性能对比报告

本报告比较 BaoHuLu C# 生成代码与 C#/.NET 生态中 7 个 JSON/protobuf 库（8 个对比项，System.Text.Json 分反射和源生成两种模式）在 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode 性能，共 8 个核心维度。方法与 Go 版报告（[`test/benchmark/reports/global.md`](../reports/global.md)）一致：同一份 canonical 输入、同一 MB/s 口径。代码位于 [`test/benchmark/csharp/`](../csharp)。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-24T10:36:02+08:00 |
| 操作系统 | Linux Ubuntu 24.04.3 LTS (Noble Numbat) |
| CPU | Intel Core Ultra 7 265KF（20 logical cores） |
| .NET | .NET 10.0.11 (10.0.11, 10.0.1126.37416)，X64 RyuJIT，SDK 10.0.400 |
| BenchmarkDotNet | 0.15.8，`[MemoryDiagnoser]` |
| Job | launchCount=3, warmupCount=5, iterationCount=10, iterationTime=250ms；表中 ns/op 取所有实际迭代的中位数 |
| GC | Workstation，非并发（`ServerGarbageCollector=false`、`ConcurrentGarbageCollection=false`），TieredPGO 开启 |
| CPU 绑定 | `taskset -c 8-19`（E-core；本机 P-core `0-7`、E-core `8-19`），BenchmarkDotNet 子进程与 Go 基线都继承该亲和性；与同日 Go 版报告（`reports_linux_amd64_20261224_1009`）一致 |
| 系统负载 | loadavg（1/5/15 分钟）开始 `4.20 4.10 4.12`，结束 `19.53 12.18 7.93`（结束前、Go 基线运行期间负载明显升高）；机器为多用户共享，未绑定的其它进程不受限制 |
| QiWa.Common | 本地源码 ProjectReference：`github.com/ahfuzhang/QiWa.Common` main `95b51e8`（2026-12-23，含 `AppendNoCheck` / `WriteVarintNoCheck`），通过环境变量 `QiWaCommonProject` 指定；NuGet 0.2.6 缺这些 API，无法编译当前生成代码 |
| 复现 | `cd test/benchmark/csharp && QiWaCommonProject=<QiWa.Common.csproj> taskset -c 8-19 python3 scripts/bench_report.py --go-baseline --go-count 5 --reports-dir ../reports_csharp_linux_amd64_20261224_1018` |

## 数据与口径

| 消息 | JSON 字节 | Protobuf 字节 |
|---|---:|---:|
| AllTypes | 128,234 | 80,839 |
| ValueTypes | 232 | 59 |

- 核心指标 MB/s = canonical payload 字节数 × 10^9 ÷ ns/op ÷ 10^6；ns/op 为 BenchmarkDotNet 所有实际迭代（3 次 launch × 10 次迭代）的中位数。同时给出 ops/sec、B/op（`[MemoryDiagnoser]` 统计的托管堆分配）以及每 1000 次操作的 Gen0/Gen1 GC 次数（.NET 没有 Go 的 allocs/op）。
- 所有库先通过 `verify` 语义校验（见 [README](../csharp/README.md#verify-校验了什么)），失败则不运行 benchmark。
- 编码主指标使用各库的复用/池化 API（BaoHuLu `RentedBuffer`、STJ 复用 `Utf8JsonWriter`、SpanJson `SerializeToArrayPool`、Utf8Json `SerializeUnsafe`、Google.Protobuf `CalculateSize`+`WriteTo(Span)`、protobuf-net `Serialize(Stream)`、LightProto `Serialize(IBufferWriter)`），size 计算计入计时；分配版 API 在附录。
- Decode：BaoHuLu 复用同一个 `Readonly*` 并在每次解码后 `Reset()`（与 Go 版一致），其它库每次新建对象；BaoHuLu 每次新建的对照见附录 `*DecodeFresh`（AllTypes JSON 253 µs、protobuf 90 µs，仍然分别排第 3 和第 1）。
- Newtonsoft.Json 与 Google.Protobuf JSON 基于 UTF-16 `TextWriter`/`TextReader`，benchmark 经 UTF-8 `StreamWriter`/`StreamReader` 处理同一份 UTF-8 字节（转码计入）。
- 输出格式差异（语义均一致，MB/s 统一按 canonical 大小计算）：BaoHuLu C# 把 64 位整数写成带引号的字符串（+3,060 / +10 字节）；Google.Protobuf JSON 是 proto3 JSON 映射（64 位整数加引号、带空格，`child_id` 用 proto 名），解码的是它自己的输出；Google.Protobuf 与 protobuf-net 的二进制输出省略 map entry 中为 0 的 key（−122 字节）。
- 机器为多用户共享（见上表 loadavg），每个库 3 次 launch 的中位数见 `results.json` 的 `launch_medians_ns`：多数项目的 launch 间差异 <5%，个别解码项（如 BaoHuLu/Google.Protobuf/protobuf-net 的 ValueTypes protobuf decode）launch 间相差 15–20%，小于 1.2× 的排名差距应谨慎解读。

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

- **AllTypes JSON encode**：本库 865.69 MB/s，BaoHuLu 820.86 MB/s，快 **1.05×**。

### System.Text.Json (source gen)

- **AllTypes JSON encode**：本库 891.24 MB/s，BaoHuLu 820.86 MB/s，快 **1.09×**。

### SpanJson

- **AllTypes JSON encode**：本库 1,038.10 MB/s，BaoHuLu 820.86 MB/s，快 **1.26×**。

- **AllTypes JSON decode**：本库 602.81 MB/s，BaoHuLu 425.60 MB/s，快 **1.42×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。SpanJson 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

- **ValueTypes JSON encode**：本库 1,894.53 MB/s，BaoHuLu 1,627.44 MB/s，快 **1.16×**。

- **ValueTypes JSON decode**：本库 1,173.58 MB/s，BaoHuLu 687.63 MB/s，快 **1.71×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。SpanJson 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。ValueTypes 上这一点最明显：SpanJson 的完整解码（178 ns）比 `Utf8JsonReader` 单纯 tokenize（209 ns）还快。

### Utf8Json

- **AllTypes JSON decode**：本库 496.11 MB/s，BaoHuLu 425.60 MB/s，快 **1.17×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。Utf8Json 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

- **ValueTypes JSON decode**：本库 860.44 MB/s，BaoHuLu 687.63 MB/s，快 **1.25×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。Utf8Json 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

![AllTypes JSON encode](charts/alltypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [SpanJson](spanjson.md) | 1,038.10 | 8,095 | 123,527 | 2,120 | 0.000 | 0.000 | 1.26× |
| 2 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 891.24 | 6,950 | 143,882 | 312 | 0.000 | 0.000 | 1.09× |
| 3 | [System.Text.Json](system_text_json.md) | 865.69 | 6,751 | 148,129 | 312 | 0.000 | 0.000 | 1.05× |
| 4 | **BaoHuLu** | 820.86 | 6,401 | 156,219 | 0 | 0.000 | 0.000 | 1.00× |
| 5 | [Utf8Json](utf8json.md) | 683.34 | 5,329 | 187,657 | 141,893 | 40.953 | 40.953 | 0.83× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 330.61 | 2,578 | 387,868 | 293,712 | 18.605 | 0.000 | 0.40× |
| 7 | [Google.Protobuf](google_protobuf.md) | 174.01 | 1,357 | 736,926 | 503,560 | 31.250 | 0.000 | 0.21× |

### AllTypes JSON decode

![AllTypes JSON decode](charts/alltypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [SpanJson](spanjson.md) | 602.81 | 4,701 | 212,728 | 527,424 | 32.129 | 12.048 | 1.42× |
| 2 | [Utf8Json](utf8json.md) | 496.11 | 3,869 | 258,479 | 538,152 | 34.056 | 9.288 | 1.17× |
| 3 | **BaoHuLu** | 425.60 | 3,319 | 301,299 | 394,952 | 24.038 | 10.817 | 1.00× |
| 4 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 349.17 | 2,723 | 367,255 | 622,480 | 38.462 | 9.615 | 0.82× |
| 5 | [System.Text.Json](system_text_json.md) | 333.62 | 2,602 | 384,369 | 622,480 | 38.462 | 19.231 | 0.78× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 166.11 | 1,295 | 771,992 | 835,660 | 52.632 | 18.576 | 0.39× |
| 7 | [Google.Protobuf](google_protobuf.md) | 96.38 | 752 | 1,330,536 | 2,576,845 | 145.833 | 41.667 | 0.23× |

### ValueTypes JSON encode

![ValueTypes JSON encode](charts/valuetypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [SpanJson](spanjson.md) | 1,894.53 | 8,166,084 | 122.5 | 0 | 0.000 | 0.000 | 1.16× |
| 2 | **BaoHuLu** | 1,627.44 | 7,014,814 | 142.6 | 0 | 0.000 | 0.000 | 1.00× |
| 3 | [Utf8Json](utf8json.md) | 1,402.25 | 6,044,185 | 165.4 | 0 | 0.000 | 0.000 | 0.86× |
| 4 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 1,076.78 | 4,641,273 | 215.5 | 0 | 0.000 | 0.000 | 0.66× |
| 5 | [System.Text.Json](system_text_json.md) | 1,051.62 | 4,532,844 | 220.6 | 0 | 0.000 | 0.000 | 0.65× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 383.68 | 1,653,785 | 604.7 | 824 | 0.052 | 0.000 | 0.24× |
| 7 | [Google.Protobuf](google_protobuf.md) | 182.64 | 787,249 | 1,270 | 584 | 0.037 | 0.000 | 0.11× |

### ValueTypes JSON decode

![ValueTypes JSON decode](charts/valuetypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | [SpanJson](spanjson.md) | 1,173.58 | 5,058,529 | 197.7 | 96 | 0.005 | 0.000 | 1.71× |
| 2 | [Utf8Json](utf8json.md) | 860.44 | 3,708,794 | 269.6 | 96 | 0.005 | 0.000 | 1.25× |
| 3 | **BaoHuLu** | 687.63 | 2,963,932 | 337.4 | 0 | 0.000 | 0.000 | 1.00× |
| 4 | [System.Text.Json (source gen)](system_text_json_sourcegen.md) | 535.42 | 2,307,850 | 433.3 | 96 | 0.005 | 0.000 | 0.78× |
| 5 | [System.Text.Json](system_text_json.md) | 517.67 | 2,231,318 | 448.2 | 96 | 0.005 | 0.000 | 0.75× |
| 6 | [Newtonsoft.Json](newtonsoft_json.md) | 152.34 | 656,619 | 1,523 | 6,120 | 0.387 | 0.000 | 0.22× |
| 7 | [Google.Protobuf](google_protobuf.md) | 110.73 | 477,303 | 2,095 | 6,360 | 0.404 | 0.000 | 0.16× |

### AllTypes Protobuf encode

![AllTypes Protobuf encode](charts/alltypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 1,488.23 | 18,410 | 54,319 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [LightProto](lightproto.md) | 704.99 | 8,721 | 114,668 | 4,520 | 0.000 | 0.000 | 0.47× |
| 3 | [Google.Protobuf](google_protobuf.md) | 629.83 | 7,791 | 128,351 | 2,288 | 0.000 | 0.000 | 0.42× |
| 4 | [protobuf-net](protobuf_net.md) | 580.78 | 7,184 | 139,190 | 1,720 | 0.000 | 0.000 | 0.39× |

### AllTypes Protobuf decode

![AllTypes Protobuf decode](charts/alltypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 705.62 | 8,729 | 114,564 | 394,952 | 25.000 | 12.069 | 1.00× |
| 2 | [LightProto](lightproto.md) | 508.69 | 6,293 | 158,917 | 525,976 | 33.460 | 14.520 | 0.72× |
| 3 | [Google.Protobuf](google_protobuf.md) | 382.43 | 4,731 | 211,384 | 810,288 | 51.520 | 17.736 | 0.54× |
| 4 | [protobuf-net](protobuf_net.md) | 298.85 | 3,697 | 270,504 | 523,816 | 32.839 | 19.068 | 0.42× |

### ValueTypes Protobuf encode

![ValueTypes Protobuf encode](charts/valuetypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 7,523.42 | 127,515,541 | 7.8 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [Google.Protobuf](google_protobuf.md) | 2,954.97 | 50,084,182 | 20.0 | 0 | 0.000 | 0.000 | 0.39× |
| 3 | [LightProto](lightproto.md) | 2,837.90 | 48,100,031 | 20.8 | 0 | 0.000 | 0.000 | 0.38× |
| 4 | [protobuf-net](protobuf_net.md) | 508.32 | 8,615,573 | 116.1 | 0 | 0.000 | 0.000 | 0.07× |

### ValueTypes Protobuf decode

![ValueTypes Protobuf decode](charts/valuetypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu** | 1,956.91 | 33,168,018 | 30.1 | 0 | 0.000 | 0.000 | 1.00× |
| 2 | [Google.Protobuf](google_protobuf.md) | 1,390.57 | 23,568,931 | 42.4 | 104 | 0.007 | 0.000 | 0.71× |
| 3 | [LightProto](lightproto.md) | 1,105.32 | 18,734,191 | 53.4 | 96 | 0.006 | 0.000 | 0.56× |
| 4 | [protobuf-net](protobuf_net.md) | 314.99 | 5,338,811 | 187.3 | 104 | 0.006 | 0.000 | 0.16× |

## BaoHuLu：Go 与 C# 对比（同一台机器）

> **说明**：本次 `--go-baseline` 的 Go 原始输出（[`raw/go_baohulu.txt`](raw/go_baohulu.txt)）恰逢机器负载升高（结束时 loadavg 19.5），样本离散度很大（例如 AllTypes JSON decode 5 次分别为 324–554 µs），自动生成的 Go 列（AllTypes JSON decode 295 MB/s、AllTypes Protobuf decode 529 MB/s）明显偏低。因此下表的 Go 列改用同日、同机、同样绑定 E-core 8-19 的 Go 版完整报告 [`reports_linux_amd64_20261224_1009`](../reports_linux_amd64_20261224_1009/global.md)（`-benchtime=1s -count=5` 中位数，go1.27.0）；该报告与 12-23 的 Linux 运行差异均在 ±0.5% 以内，可信度更高。

| 维度 | Go MB/s | C# MB/s | C# / Go | Go B/op | C# B/op | Go allocs/op |
|---|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 1,150.66 | 820.86 | 0.71× | 0 | 0 | 0 |
| AllTypes JSON decode | 402.74 | 425.60 | 1.06× | 182,403 | 394,952 | 62 |
| ValueTypes JSON encode | 2,287.97 | 1,627.44 | 0.71× | 0 | 0 | 0 |
| ValueTypes JSON decode | 688.63 | 687.63 | 1.00× | 0 | 0 | 0 |
| AllTypes Protobuf encode | 832.83 | 1,488.23 | 1.79× | 0 | 0 | 0 |
| AllTypes Protobuf decode | 703.98 | 705.62 | 1.00× | 133,651 | 394,952 | 62 |
| ValueTypes Protobuf encode | 2,583.19 | 7,523.42 | 2.91× | 0 | 0 | 0 |
| ValueTypes Protobuf decode | 2,392.54 | 1,956.91 | 0.82× | 0 | 0 | 0 |

- **C# 明显快于 Go**：Protobuf 编码，AllTypes 1.79×、ValueTypes 2.91×。
- **基本持平**：AllTypes JSON decode（1.06×）、ValueTypes JSON decode（1.00×）、AllTypes Protobuf decode（1.00×）。
- **C# 慢于 Go**：JSON 编码两个维度都是 0.71×（C# 还多写了 64 位整数的引号，输出 131,294 vs 128,234 / 242 vs 232 字节）；ValueTypes Protobuf decode 0.82×（该项 C# 的 launch 间差异约 20%，结论偏弱）。
- **分配**：C# AllTypes 解码每次 395 KB，Go 只有 134–182 KB（62 allocs/op）。Go 版把字符串集中分配在 arena 中，C# 版每个字符串、每个 map key 单独分配，`Reset()` 还会丢弃嵌套 wrapper。

## 附录：变体 API

主指标之外的 API 变体（分配版编码、另一种复用 API、不复用对象的解码等），用于理解 API 选择带来的差异。

| 库 | 方法 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op |
|---|---|---:|---:|---:|---:|---:|---:|
| BaoHuLu | `AllTypes_JSONEncodeToArray` | 657.21 | 5,125 | 195,119 | 131,348 | 41.406 | 41.406 |
| BaoHuLu | `AllTypes_ProtobufEncodeToArray` | 1,292.58 | 15,990 | 62,541 | 80,864 | 4.927 | 0.000 |
| BaoHuLu | `AllTypes_JSONDecodeFresh` | 407.31 | 3,176 | 314,829 | 527,232 | 31.250 | 11.719 |
| BaoHuLu | `AllTypes_ProtobufDecodeFresh` | 557.86 | 6,901 | 144,908 | 527,232 | 33.405 | 17.241 |
| System.Text.Json | `AllTypes_JSONEncodeToArray` | 671.92 | 5,240 | 190,846 | 128,616 | 39.910 | 39.910 |
| System.Text.Json (source gen) | `AllTypes_JSONEncodeToArray` | 683.66 | 5,331 | 187,569 | 128,616 | 39.760 | 39.760 |
| Newtonsoft.Json | `AllTypes_JSONEncodeToString` | 260.47 | 2,031 | 492,322 | 824,543 | 76.493 | 76.493 |
| SpanJson | `AllTypes_JSONEncodeToArray` | 808.82 | 6,307 | 158,544 | 130,437 | 39.415 | 39.415 |
| Utf8Json | `AllTypes_JSONEncodeToArray` | 625.88 | 4,881 | 204,886 | 270,222 | 79.698 | 79.698 |
| Google.Protobuf | `AllTypes_ProtobufEncodeToArray` | 604.13 | 7,473 | 133,811 | 83,096 | 4.808 | 0.534 |
| Google.Protobuf | `AllTypes_JSONEncodeToString` | 163.69 | 1,277 | 783,388 | 1,108,987 | 90.625 | 90.625 |
| protobuf-net | `AllTypes_ProtobufEncodeBufferWriter` | 272.55 | 3,372 | 296,601 | 31,320 | 1.175 | 0.000 |
| LightProto | `AllTypes_ProtobufEncodeStream` | 701.92 | 8,683 | 115,168 | 4,584 | 0.000 | 0.000 |
| LightProto | `AllTypes_ProtobufEncodeToArray` | 533.82 | 6,603 | 151,436 | 87,672 | 5.383 | 0.598 |

## 未纳入的库

- **Jil 2.17.0**：可以在 .NET 10 运行，但无法产出 canonical 格式——`byte[]` 被写成数字数组而不是 base64，`Dictionary<string, enum>` 的值只能写成枚举名（`JilDirective` 只能作用于成员），语义校验失败；项目自 2019 年起未更新。
- **ServiceStack.Text**（商业许可，免费版有类型数配额）、**NetJSON**（使用面较小）未纳入；MessagePack-CSharp / MemoryPack 不是 JSON/protobuf 格式。
- **simdjson 的 .NET 绑定**（SimdJsonSharp）多年未维护；C++ simdjson 的数字见 Go 版报告。

## 结论

> 本节根据本次 Linux + amd64（Intel Core Ultra 7 265KF，E-core 8-19）的数据重写。`scripts/libraries.py` 里的固定分析文字是按 macOS M5 那次运行写的，各库报告（`<library>.md`）“性能分析”一节和上文“超过 BaoHuLu 的库及原因”里的具体数字（例如 `Utf8JsonReader` tokenize 137 µs / 209 ns）来自那次运行，**不代表本机数据**，请以表格为准。

1. **Protobuf：BaoHuLu C# 四个维度都是第 1。** AllTypes 编码 1,488 MB/s，是第二名 LightProto 的 2.11×、Google.Protobuf 的 2.36×；AllTypes 解码 706 MB/s，是 LightProto 的 1.39×、Google.Protobuf 的 1.85×；ValueTypes 编码 7.8 ns，是 Google.Protobuf 的 2.55×；ValueTypes 解码 30.1 ns，是 Google.Protobuf 的 1.41×。编码均为 0 分配。
2. **JSON 编码：AllTypes 排第 4、ValueTypes 排第 2（均 0 分配）。** AllTypes 821 MB/s，SpanJson（1.26×）、System.Text.Json 源生成（1.09×）和反射版（1.05×）都更快；ValueTypes 142.6 ns，SpanJson 快 1.16×。**这一点与 macOS M5 的结果不同**：在 M5 上 BaoHuLu 两个 JSON 编码维度都排第 1（AllTypes 1,309 MB/s）。为什么在 x64 E-core 上落后，本次没有分析。
3. **JSON 解码：两个维度都排第 3。** SpanJson 快 1.42× / 1.71×，Utf8Json 快 1.17× / 1.25×；BaoHuLu 比 System.Text.Json 快（源生成版的 1.22× / 1.28×），比 Newtonsoft.Json 快 2.56× / 4.51×，比 Google.Protobuf JSON 快 4.42× / 6.21×。
4. **分配**：AllTypes 解码每次 395 KB，是所有库中最少的（protobuf-net 524 KB、LightProto 526 KB、SpanJson 527 KB、STJ 622 KB、Google.Protobuf 810 KB）；不复用对象（`*DecodeFresh`）时为 527 KB。
5. **与 Go 版相比**：Protobuf 编码 C# 更快（1.79× / 2.91×），JSON 编码 C# 更慢（0.71×），解码大体持平（ValueTypes Protobuf decode 0.82×）。
6. **其它问题**：C# 与 Go 版生成的 JSON 对 64 位整数的表示不一致（C# 加引号）；生成代码依赖 QiWa.Common 尚未发布到 NuGet 的 API，csproj 默认的本地源码路径是 macOS 路径（`/Users/ahfu/...`），在 Linux 上直接运行会退回 NuGet 0.2.6 并编译失败，需要用 `QiWaCommonProject` 指定源码。
