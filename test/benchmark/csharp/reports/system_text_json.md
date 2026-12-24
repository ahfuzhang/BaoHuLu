# System.Text.Json — C# 性能报告

[返回全局报告](global.md)

## 库信息

| 项目 | 值 |
|---|---|
| 库 | [System.Text.Json](https://learn.microsoft.com/dotnet/standard/serialization/system-text-json/overview) |
| 版本 | .NET 10 内置（System.Text.Json 10.0） |
| 代码 | [`Libraries/SystemTextJson/`](../Libraries/SystemTextJson/) |
| 覆盖维度 | JSON |
| 测试 API | `JsonSerializer.Serialize(Utf8JsonWriter, T, options)`（复用 writer + `ArrayBufferWriter`）/ `JsonSerializer.Deserialize<T>(ReadOnlySpan<byte>, options)` |
| 运行时 | .NET 10.0.15 (10.0.15, 10.0.1526.53008)，Apple M5 |
| BenchmarkDotNet | 0.15.8，launchCount=3, warmupCount=5, iterationCount=10, iterationTime=250ms |

## 实现方式

.NET 官方 JSON 库，默认（反射）模式：首次使用时通过反射构建 `JsonTypeInfo` 元数据并缓存，之后由通用的 converter 状态机读写 `Utf8JsonWriter`/`Utf8JsonReader`。属性名匹配使用按 UTF-8 前 8 字节打包成 `ulong` 的缓存 + 字典回退。选项：`WhenWritingNull` 忽略 null、`UnsafeRelaxedJsonEscaping`（默认 encoder 会把中文和 `"`/`+` 等 HTML 敏感字符写成 `\uXXXX`）。

## 结果（8 个核心维度）

MB/s 按 canonical payload 计算；ns/op 为 BenchmarkDotNet 中位数；B/op 为每次操作的托管堆分配字节数。

| 维度 | payload | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,188.63 | 9,269 | 107,884 | 312 | 0.000 | 0.000 | 0.91× |
| AllTypes JSON decode | 128,234 | 458.75 | 3,577 | 279,531 | 622,480 | 71.429 | 26.786 | 0.85× |
| ValueTypes JSON encode | 232 | 1,482.05 | 6,388,164 | 156.5 | 0 | 0.000 | 0.000 | 0.51× |
| ValueTypes JSON decode | 232 | 643.40 | 2,773,283 | 360.6 | 96 | 0.011 | 0.000 | 0.80× |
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
| `AllTypes_JSONEncodeToArray` | 1,054.22 | 8,221 | 121,639 | 128,616 | 39.773 | 39.773 |

`AllTypes_JSONEncodeToArray`：`JsonSerializer.SerializeToUtf8Bytes`（内部池化 buffer + 返回新数组）。

## 性能分析

AllTypes JSON 编码第 3（1,189 MB/s，BaoHuLu 改进 JSON 编码模板之前它排第 1），复用 `Utf8JsonWriter` 后每次只分配 312 B；ValueTypes 编码 1,482 MB/s，0 分配。解码是通用 converter 状态机 + 反射元数据，AllTypes 解码 459 MB/s、分配 622 KB（每次新建对象图），落后于 BaoHuLu 和 SpanJson/Utf8Json。反射版与源生成版在解码上几乎相同（源生成器只为序列化生成快速路径）；编码上两者相差 1%–3%，先后顺序在不同运行中会互换（本次 AllTypes 源生成版快 1.0%、ValueTypes 源生成版快 3.4%；22:09 那次是 AllTypes 反射版快 0.7%、ValueTypes 源生成版快 2.0%），可以视为持平。

## 与 BaoHuLu 的比较

在本库支持的所有维度上，BaoHuLu 都更快。

原始数据：[`raw/system_text_json.json`](raw/system_text_json.json)、[`raw/system_text_json.md`](raw/system_text_json.md)
