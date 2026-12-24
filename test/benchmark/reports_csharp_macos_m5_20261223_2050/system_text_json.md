# System.Text.Json — C# 性能报告

[返回全局报告](global.md)

## 库信息

| 项目 | 值 |
|---|---|
| 库 | [System.Text.Json](https://learn.microsoft.com/dotnet/standard/serialization/system-text-json/overview) |
| 版本 | .NET 10 内置（System.Text.Json 10.0） |
| 代码 | [`Libraries/SystemTextJson/`](../csharp/Libraries/SystemTextJson/) |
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
| AllTypes JSON encode | 128,234 | 1,190.62 | 9,285 | 107,704 | 312 | 0.000 | 0.000 | 1.23× |
| AllTypes JSON decode | 128,234 | 465.44 | 3,630 | 275,510 | 622,480 | 72.545 | 24.554 | 0.86× |
| ValueTypes JSON encode | 232 | 1,500.84 | 6,469,150 | 154.6 | 0 | 0.000 | 0.000 | 1.11× |
| ValueTypes JSON decode | 232 | 642.78 | 2,770,586 | 360.9 | 96 | 0.010 | 0.000 | 0.80× |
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
| `AllTypes_JSONEncodeToArray` | 1,062.42 | 8,285 | 120,700 | 128,616 | 39.773 | 39.773 |

`AllTypes_JSONEncodeToArray`：`JsonSerializer.SerializeToUtf8Bytes`（内部池化 buffer + 返回新数组）。

## 性能分析

AllTypes JSON 编码第 1（1,191 MB/s），复用 `Utf8JsonWriter` 后每次只分配 312 B；ValueTypes 编码 1,501 MB/s，0 分配。解码是通用 converter 状态机 + 反射元数据，AllTypes 解码 465 MB/s、分配 622 KB（每次新建对象图），落后于 BaoHuLu 和 SpanJson/Utf8Json。反射版与源生成版在解码上几乎相同（源生成器只为序列化生成快速路径）；编码上两者相差 1%–3%，先后顺序在不同运行中会互换（本次 AllTypes 反射版快 1.3%、ValueTypes 源生成版快 1.7%，上一次运行 AllTypes 源生成版快 3%），可以视为持平。

## 与 BaoHuLu 的比较

- **AllTypes JSON encode**：本库 1,190.62 MB/s，BaoHuLu 965.56 MB/s，快 **1.23×**。
  - 差距集中在 map 密集的部分，而不是字符串：逐组删除字段的消融实验（同一输入，两边同时删除）显示，删掉 10 个整数 key 的 map（3,030 个 entry）后差距缩小约 7–13 µs，删掉 `values`（303 个嵌套 ValueTypes）后缩小约 4–9 µs（两次运行的范围；总差距约 23–27 µs），只剩标量骨架时两者只差约 0.6 µs；而在字符串（`StringValue`/`Tags`）、`bytes`/`m13` 和字符串 key 的 map 上 BaoHuLu 反而更快。原因是 BaoHuLu 的 `RentedBuffer` 以“小片段追加”为单位：一个整数 key 的 entry 要调用 5 次 `Append`（`"`、key、`":`、value、分隔符），每次都做一次 `Extend` 容量检查并返回一个 `Error` 结构体；嵌套 ValueTypes 每个字段 4–6 次 `Append`，且 64 位整数额外写引号。`Utf8JsonWriter` 每个属性/值只做一次容量检查，并把 `,"name":` 作为一个预编码片段一次写入（源生成器的快速路径直接调用 `WriteNumber(encodedName, value)`）。此外 BaoHuLu 对 `bytes` 使用 `Convert.ToBase64String` 产生临时字符串（约 10.7 KB/op 分配），STJ 用 `Base64.EncodeToUtf8` 直接写入。
- **ValueTypes JSON encode**：本库 1,500.84 MB/s，BaoHuLu 1,352.51 MB/s，快 **1.11×**。
  - ValueTypes 只有 14 个标量字段（232 字节），固定开销占主导。BaoHuLu 每个字段要 4–6 次 `RentedBuffer.Append`（每次 `Extend` 检查 + `Error` 返回值），64 位整数还要多写两个引号（输出 242 字节）；System.Text.Json 每个字段只有一次“预编码属性名 + 数字格式化”的写入，容量检查和调用次数只有 BaoHuLu 的几分之一。

原始数据：[`raw/system_text_json.json`](raw/system_text_json.json)、[`raw/system_text_json.md`](raw/system_text_json.md)
