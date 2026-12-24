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
| 运行时 | .NET 10.0.11 (10.0.11, 10.0.1126.37416)，Intel Core Ultra 7 265KF |
| BenchmarkDotNet | 0.15.8，launchCount=3, warmupCount=5, iterationCount=10, iterationTime=250ms |

## 实现方式

基于 `Span<T>` 的 UTF-8/UTF-16 双模式序列化器。首次使用时用表达式树为每个类型编译专用 formatter，生成时把成员名内联为 UTF-8 常量；反序列化按成员名长度分组，再用整数分块比较做 switch 匹配（类似自动机）。本 benchmark 使用自定义 resolver：原始大小写、忽略 null、枚举写整数、byte[] 写 base64。

## 结果（8 个核心维度）

MB/s 按 canonical payload 计算；ns/op 为 BenchmarkDotNet 中位数；B/op 为每次操作的托管堆分配字节数。

| 维度 | payload | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,038.10 | 8,095 | 123,527 | 2,120 | 0.000 | 0.000 | 1.26× |
| AllTypes JSON decode | 128,234 | 602.81 | 4,701 | 212,728 | 527,424 | 32.129 | 12.048 | 1.42× |
| ValueTypes JSON encode | 232 | 1,894.53 | 8,166,084 | 122.5 | 0 | 0.000 | 0.000 | 1.16× |
| ValueTypes JSON decode | 232 | 1,173.58 | 5,058,529 | 197.7 | 96 | 0.005 | 0.000 | 1.71× |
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
| `AllTypes_JSONEncodeToArray` | 808.82 | 6,307 | 158,544 | 130,437 | 39.415 | 39.415 |

`AllTypes_JSONEncodeToArray`：`JsonSerializer.Generic.Utf8.Serialize`（返回新数组）。

## 性能分析

> 注意：本节文字来自 `scripts/libraries.py` 的固定文本，按 macOS M5 那次运行写成，其中的具体数字不代表本次 Linux + amd64 运行；本机数据以上方表格和 [全局报告](global.md) 为准。

JSON 解码最快的库：AllTypes 700 MB/s、ValueTypes 1,304 MB/s；ValueTypes 编码 1,649 MB/s（0 分配）排第 2，BaoHuLu 改进 JSON 编码模板之前它在这一维度排第 1。AllTypes 编码 919 MB/s，是 BaoHuLu 的 0.70×；`SerializeToArrayPool` 需要从池中租借并在结束时归还 buffer，每次约 2 KB 分配。解码每次新建对象图，分配 527 KB（比 BaoHuLu 的复用方式多 34%）。

## 与 BaoHuLu 的比较

- **AllTypes JSON encode**：本库 1,038.10 MB/s，BaoHuLu 820.86 MB/s，快 **1.26×**。
- **AllTypes JSON decode**：本库 602.81 MB/s，BaoHuLu 425.60 MB/s，快 **1.42×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。SpanJson 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。
- **ValueTypes JSON encode**：本库 1,894.53 MB/s，BaoHuLu 1,627.44 MB/s，快 **1.16×**。
- **ValueTypes JSON decode**：本库 1,173.58 MB/s，BaoHuLu 687.63 MB/s，快 **1.71×**。
  - BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON 完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。SpanJson 自带专用的 UTF-8 读取器，直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。ValueTypes 上这一点最明显：SpanJson 的完整解码（178 ns）比 `Utf8JsonReader` 单纯 tokenize（209 ns）还快。

原始数据：[`raw/spanjson.json`](raw/spanjson.json)、[`raw/spanjson.md`](raw/spanjson.md)
