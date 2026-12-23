# Utf8Json — C# 性能报告

[返回全局报告](global.md)

## 库信息

| 项目 | 值 |
|---|---|
| 库 | [Utf8Json](https://github.com/neuecc/Utf8Json) |
| 版本 | 1.3.7（2018 年后停止维护，仍可在 .NET 10 运行） |
| 代码 | [`Libraries/Utf8Json/`](../Libraries/Utf8Json/) |
| 覆盖维度 | JSON |
| 测试 API | `JsonSerializer.SerializeUnsafe(T, resolver)`（返回内部线程静态 buffer 的切片）/ `Deserialize<T>(byte[], resolver)` |
| 运行时 | .NET 10.0.15 (10.0.15, 10.0.1526.53008)，Apple M5 |
| BenchmarkDotNet | 0.15.8，launchCount=3, warmupCount=5, iterationCount=10, iterationTime=250ms |

## 实现方式

neuecc 的 UTF-8 直写序列化器：运行时用 IL Emit 为每个类型生成 formatter，属性名预编码成 UTF-8 字节常量，反序列化用基于 `ulong` 分块比较的自动机（AutomataDictionary）匹配属性名。resolver：枚举写底层整数 + `StandardResolver.ExcludeNull`。

## 结果（8 个核心维度）

MB/s 按 canonical payload 计算；ns/op 为 BenchmarkDotNet 中位数；B/op 为每次操作的托管堆分配字节数。

| 维度 | payload | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 833.96 | 6,503 | 153,765 | 141,893 | 41.141 | 41.141 | 0.85× |
| AllTypes JSON decode | 128,234 | 592.45 | 4,620 | 216,448 | 538,152 | 64.236 | 22.569 | 1.09× |
| ValueTypes JSON encode | 232 | 1,467.83 | 6,326,868 | 158.1 | 0 | 0.000 | 0.000 | 1.10× |
| ValueTypes JSON decode | 232 | 869.78 | 3,749,042 | 266.7 | 96 | 0.011 | 0.000 | 1.08× |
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
| `AllTypes_JSONEncodeToArray` | 785.38 | 6,125 | 163,277 | 270,221 | 79.376 | 79.376 |

`AllTypes_JSONEncodeToArray`：`JsonSerializer.Serialize`（返回新数组）。

## 性能分析

老牌高性能库在 .NET 10 上仍然很快：AllTypes 解码 592 MB/s（第 2），ValueTypes 编码/解码分别是 BaoHuLu 的 1.10×/1.08×。AllTypes 编码 834 MB/s，但 `SerializeUnsafe` 每次分配约 139 KB——其内部线程静态 buffer 默认只有 64 KB，128 KB 的输出每次都要扩容复制（这是根据分配量与 buffer 大小的推断）。项目已归档，不建议新项目使用。

## 与 BaoHuLu 的比较

- **AllTypes JSON decode**：本库 592.45 MB/s，BaoHuLu 541.91 MB/s，快 **1.09×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。Utf8Json 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。
- **ValueTypes JSON encode**：本库 1,467.83 MB/s，BaoHuLu 1,333.29 MB/s，快 **1.10×**。
  - ValueTypes 只有 14 个标量字段（232 字节），固定开销占主导。BaoHuLu 每个字段要 4–6 次 `RentedBuffer.Append`（每次 `Extend` 检查 + `Error` 返回值），64 位整数还要多写两个引号（输出 242 字节）；Utf8Json 的 IL Emit formatter 每个字段只有一次“预编码属性名 + 数字格式化”的写入，容量检查和调用次数只有 BaoHuLu 的几分之一。
- **ValueTypes JSON decode**：本库 869.78 MB/s，BaoHuLu 803.88 MB/s，快 **1.08×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。Utf8Json 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。

原始数据：[`raw/utf8json.json`](raw/utf8json.json)、[`raw/utf8json.md`](raw/utf8json.md)
