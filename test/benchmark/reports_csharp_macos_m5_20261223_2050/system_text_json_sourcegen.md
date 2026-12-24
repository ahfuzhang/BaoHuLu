# System.Text.Json (source gen) — C# 性能报告

[返回全局报告](global.md)

## 库信息

| 项目 | 值 |
|---|---|
| 库 | [System.Text.Json (source gen)](https://learn.microsoft.com/dotnet/standard/serialization/system-text-json/source-generation) |
| 版本 | .NET 10 内置（System.Text.Json 10.0 source generator） |
| 代码 | [`Libraries/SystemTextJsonSourceGen/`](../csharp/Libraries/SystemTextJsonSourceGen/) |
| 覆盖维度 | JSON |
| 测试 API | 同反射版，传入 `BenchJsonContext.Default.JsonAllTypes` 等编译期生成的 `JsonTypeInfo<T>` |
| 运行时 | .NET 10.0.15 (10.0.15, 10.0.1526.53008)，Apple M5 |
| BenchmarkDotNet | 0.15.8，launchCount=3, warmupCount=5, iterationCount=10, iterationTime=250ms |

## 实现方式

System.Text.Json 的 Roslyn 源生成器在编译期生成元数据和序列化“快速路径”（直接调用 `writer.WritePropertyName`/`WriteNumber` 的代码），省掉反射和启动开销，并支持 Native AOT。反序列化仍走通用 converter（源生成器只为序列化生成快速路径）。

## 结果（8 个核心维度）

MB/s 按 canonical payload 计算；ns/op 为 BenchmarkDotNet 中位数；B/op 为每次操作的托管堆分配字节数。

| 维度 | payload | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,175.73 | 9,169 | 109,067 | 312 | 0.000 | 0.000 | 1.22× |
| AllTypes JSON decode | 128,234 | 465.20 | 3,628 | 275,653 | 622,480 | 71.429 | 26.786 | 0.86× |
| ValueTypes JSON encode | 232 | 1,526.62 | 6,580,275 | 152.0 | 0 | 0.000 | 0.000 | 1.13× |
| ValueTypes JSON decode | 232 | 665.11 | 2,866,861 | 348.8 | 96 | 0.011 | 0.000 | 0.83× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | — | 不支持 |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | — | 不支持 |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | — | 不支持 |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | — | 不支持 |

## 编码输出大小

由 `verify` 命令记录（语义均与 canonical 一致）。

| 维度 | 本库输出字节 | canonical 字节 | 差异 |
|---|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 128,234 | +0 |
| ValueTypes JSON encode | 232 | 232 | +0 |

## 附录变体

| 方法 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op |
|---|---:|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeToArray` | 1,017.54 | 7,935 | 126,024 | 128,616 | 39.916 | 39.916 |

`AllTypes_JSONEncodeToArray`：`JsonSerializer.SerializeToUtf8Bytes(value, typeInfo)`。

## 性能分析

AllTypes JSON 编码第 2（1,176 MB/s，与反射版只差约 1%，上一次运行中排第 1）：源生成的快速路径直接调用 `Utf8JsonWriter.WriteNumber/WriteString(预编码属性名, 值)`，没有 converter 状态机分派。解码仍走通用 converter，与反射版几乎一样（465 MB/s）。

## 与 BaoHuLu 的比较

- **AllTypes JSON encode**：本库 1,175.73 MB/s，BaoHuLu 965.56 MB/s，快 **1.22×**。
  - 差距集中在 map 密集的部分，而不是字符串：逐组删除字段的消融实验（同一输入，两边同时删除）显示，删掉 10 个整数 key 的 map（3,030 个 entry）后差距缩小约 7–13 µs，删掉 `values`（303 个嵌套 ValueTypes）后缩小约 4–9 µs（两次运行的范围；总差距约 23–27 µs），只剩标量骨架时两者只差约 0.6 µs；而在字符串（`StringValue`/`Tags`）、`bytes`/`m13` 和字符串 key 的 map 上 BaoHuLu 反而更快。原因是 BaoHuLu 的 `RentedBuffer` 以“小片段追加”为单位：一个整数 key 的 entry 要调用 5 次 `Append`（`"`、key、`":`、value、分隔符），每次都做一次 `Extend` 容量检查并返回一个 `Error` 结构体；嵌套 ValueTypes 每个字段 4–6 次 `Append`，且 64 位整数额外写引号。`Utf8JsonWriter` 每个属性/值只做一次容量检查，并把 `,"name":` 作为一个预编码片段一次写入（源生成器的快速路径直接调用 `WriteNumber(encodedName, value)`）。此外 BaoHuLu 对 `bytes` 使用 `Convert.ToBase64String` 产生临时字符串（约 10.7 KB/op 分配），STJ 用 `Base64.EncodeToUtf8` 直接写入。
- **ValueTypes JSON encode**：本库 1,526.62 MB/s，BaoHuLu 1,352.51 MB/s，快 **1.13×**。
  - ValueTypes 只有 14 个标量字段（232 字节），固定开销占主导。BaoHuLu 每个字段要 4–6 次 `RentedBuffer.Append`（每次 `Extend` 检查 + `Error` 返回值），64 位整数还要多写两个引号（输出 242 字节）；源生成的快速路径 每个字段只有一次“预编码属性名 + 数字格式化”的写入，容量检查和调用次数只有 BaoHuLu 的几分之一。

原始数据：[`raw/system_text_json_sourcegen.json`](raw/system_text_json_sourcegen.json)、[`raw/system_text_json_sourcegen.md`](raw/system_text_json_sourcegen.md)
