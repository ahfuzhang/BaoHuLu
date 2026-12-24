# SpanJson — C# 性能报告

[返回全局报告](global.md)

## 库信息

| 项目 | 值 |
|---|---|
| 库 | [SpanJson](https://github.com/Tornhoof/SpanJson) |
| 版本 | 4.2.1 |
| 代码 | [`Libraries/SpanJson/`](../csharp/Libraries/SpanJson/) |
| 覆盖维度 | JSON |
| 测试 API | `JsonSerializer.Generic.Utf8.SerializeToArrayPool<T, TResolver>`（池化 buffer，用后归还）/ `Deserialize<T, TResolver>(ReadOnlySpan<byte>)` |
| 运行时 | .NET 10.0.16 (10.0.16, 10.0.1626.57010)，Apple M5 Ultra |
| BenchmarkDotNet | 0.15.8，launchCount=3, warmupCount=5, iterationCount=10, iterationTime=250ms |

## 实现方式

基于 `Span<T>` 的 UTF-8/UTF-16 双模式序列化器。首次使用时用表达式树为每个类型编译专用 formatter，生成时把成员名内联为 UTF-8 常量；反序列化按成员名长度分组，再用整数分块比较做 switch 匹配（类似自动机）。本 benchmark 使用自定义 resolver：原始大小写、忽略 null、枚举写整数、byte[] 写 base64。

## 结果（8 个核心维度）

MB/s 按 canonical payload 计算；ns/op 为 BenchmarkDotNet 中位数；B/op 为每次操作的托管堆分配字节数。

| 维度 | payload | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 972.73 | 7,586 | 131,830 | 2,120 | 0.000 | 0.000 | 0.72× |
| AllTypes JSON decode | 128,234 | 746.95 | 5,825 | 171,676 | 527,424 | 61.253 | 22.023 | 1.31× |
| ValueTypes JSON encode | 232 | 1,907.32 | 8,221,218 | 121.6 | 0 | 0.000 | 0.000 | 0.60× |
| ValueTypes JSON decode | 232 | 1,470.22 | 6,337,170 | 157.8 | 96 | 0.011 | 0.000 | 1.74× |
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
| `AllTypes_JSONEncodeToArray` | 889.51 | 6,937 | 144,163 | 130,438 | 39.954 | 39.954 |

`AllTypes_JSONEncodeToArray`：`JsonSerializer.Generic.Utf8.Serialize`（返回新数组）。

## 性能分析

JSON 解码最快的库：AllTypes 747 MB/s、ValueTypes 1,470 MB/s；ValueTypes 编码 1,907 MB/s（121.64 ns，0 分配）排第 2，BaoHuLu 改进 JSON 编码模板后在这一维度领先 1.67×。AllTypes 编码 973 MB/s，是 BaoHuLu 的 0.72×；`SerializeToArrayPool` 需要从池中租借并在结束时归还 buffer，每次约 2 KB 分配。解码每次新建对象图，分配 527 KB（比 BaoHuLu 的复用方式多 34%）。

## 与 BaoHuLu 的比较

- **AllTypes JSON decode**：本库 746.95 MB/s，BaoHuLu 568.70 MB/s，快 **1.31×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。此前的独立微基准显示，仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。SpanJson 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。
- **ValueTypes JSON decode**：本库 1,470.22 MB/s，BaoHuLu 846.66 MB/s，快 **1.74×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。此前的独立微基准显示，仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。SpanJson 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。ValueTypes 上这一点最明显：SpanJson 的完整解码（158 ns）比 `Utf8JsonReader` 单纯 tokenize（209 ns）还快。

原始数据：[`raw/spanjson.json`](raw/spanjson.json)、[`raw/spanjson.md`](raw/spanjson.md)
