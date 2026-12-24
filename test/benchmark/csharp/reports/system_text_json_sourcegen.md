# System.Text.Json (source gen) — C# 性能报告

[返回全局报告](global.md)

## 库信息

| 项目 | 值 |
|---|---|
| 库 | [System.Text.Json (source gen)](https://learn.microsoft.com/dotnet/standard/serialization/system-text-json/source-generation) |
| 版本 | .NET 10 内置（System.Text.Json 10.0 source generator） |
| 代码 | [`Libraries/SystemTextJsonSourceGen/`](../Libraries/SystemTextJsonSourceGen/) |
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
| AllTypes JSON encode | 128,234 | 1,199.96 | 9,358 | 106,865 | 312 | 0.000 | 0.000 | 0.92× |
| AllTypes JSON decode | 128,234 | 468.60 | 3,654 | 273,656 | 622,480 | 71.429 | 26.786 | 0.87× |
| ValueTypes JSON encode | 232 | 1,532.47 | 6,605,460 | 151.4 | 0 | 0.000 | 0.000 | 0.53× |
| ValueTypes JSON decode | 232 | 654.82 | 2,822,515 | 354.3 | 96 | 0.011 | 0.000 | 0.82× |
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
| `AllTypes_JSONEncodeToArray` | 1,065.91 | 8,312 | 120,305 | 128,616 | 39.904 | 39.904 |

`AllTypes_JSONEncodeToArray`：`JsonSerializer.SerializeToUtf8Bytes(value, typeInfo)`。

## 性能分析

AllTypes JSON 编码第 2（1,200 MB/s，与反射版只差约 1%）：源生成的快速路径直接调用 `Utf8JsonWriter.WriteNumber/WriteString(预编码属性名, 值)`，没有 converter 状态机分派。解码仍走通用 converter，与反射版几乎一样（469 MB/s）。

## 与 BaoHuLu 的比较

在本库支持的所有维度上，BaoHuLu 都更快。

原始数据：[`raw/system_text_json_sourcegen.json`](raw/system_text_json_sourcegen.json)、[`raw/system_text_json_sourcegen.md`](raw/system_text_json_sourcegen.md)
