# SpanJson — C# 性能报告

[返回全局报告](global.md)

## 库信息

| 项目 | 值 |
|---|---|
| 库 | [SpanJson](https://github.com/Tornhoof/SpanJson) |
| 版本 | 4.2.1 |
| 代码 | [`Libraries/SpanJson/`](../Libraries/SpanJson/) |
| 覆盖维度 | JSON |
| 测试 API | `JsonSerializer.Generic.Utf8.SerializeToArrayPool<T, TResolver>`（池化 buffer，用后归还）/ `Deserialize<T, TResolver>(ReadOnlySpan<byte>)` |
| 运行时 | .NET 10.0.15 (10.0.15, 10.0.1526.53008)，Apple M5 |
| BenchmarkDotNet | 0.15.8，launchCount=3, warmupCount=5, iterationCount=10, iterationTime=250ms |

## 实现方式

基于 `Span<T>` 的 UTF-8/UTF-16 双模式序列化器。首次使用时用表达式树为每个类型编译专用 formatter，生成时把成员名内联为 UTF-8 常量；反序列化按成员名长度分组，再用整数分块比较做 switch 匹配（类似自动机）。本 benchmark 使用自定义 resolver：原始大小写、忽略 null、枚举写整数、byte[] 写 base64。

## 结果（8 个核心维度）

MB/s 按 canonical payload 计算；ns/op 为 BenchmarkDotNet 中位数；B/op 为每次操作的托管堆分配字节数。

| 维度 | payload | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 919.02 | 7,167 | 139,533 | 2,120 | 0.000 | 0.000 | 0.70× |
| AllTypes JSON decode | 128,234 | 700.15 | 5,460 | 183,151 | 527,424 | 61.622 | 21.841 | 1.30× |
| ValueTypes JSON encode | 232 | 1,648.59 | 7,106,001 | 140.7 | 0 | 0.000 | 0.000 | 0.57× |
| ValueTypes JSON decode | 232 | 1,304.21 | 5,621,576 | 177.9 | 96 | 0.011 | 0.000 | 1.63× |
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
| `AllTypes_JSONEncodeToArray` | 823.27 | 6,420 | 155,761 | 130,437 | 39.698 | 39.698 |

`AllTypes_JSONEncodeToArray`：`JsonSerializer.Generic.Utf8.Serialize`（返回新数组）。

## 性能分析

JSON 解码最快的库：AllTypes 700 MB/s、ValueTypes 1,304 MB/s；ValueTypes 编码 1,649 MB/s（0 分配）排第 2，BaoHuLu 改进 JSON 编码模板之前它在这一维度排第 1。AllTypes 编码 919 MB/s，是 BaoHuLu 的 0.70×；`SerializeToArrayPool` 需要从池中租借并在结束时归还 buffer，每次约 2 KB 分配。解码每次新建对象图，分配 527 KB（比 BaoHuLu 的复用方式多 34%）。

## 与 BaoHuLu 的比较

- **AllTypes JSON decode**：本库 700.15 MB/s，BaoHuLu 540.60 MB/s，快 **1.30×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。SpanJson 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。
- **ValueTypes JSON decode**：本库 1,304.21 MB/s，BaoHuLu 802.53 MB/s，快 **1.63×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。SpanJson 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。ValueTypes 上这一点最明显：SpanJson 的完整解码（178 ns）比 `Utf8JsonReader` 单纯 tokenize（209 ns）还快。

原始数据：[`raw/spanjson.json`](raw/spanjson.json)、[`raw/spanjson.md`](raw/spanjson.md)
