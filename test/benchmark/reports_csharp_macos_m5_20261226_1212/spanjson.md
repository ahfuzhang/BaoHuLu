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
| 运行时 | .NET 10.0.15 (10.0.15, 10.0.1526.53008)，Apple M5 |
| BenchmarkDotNet | 0.15.8，launchCount=3, warmupCount=5, iterationCount=10, iterationTime=250ms |

## 实现方式

基于 `Span<T>` 的 UTF-8/UTF-16 双模式序列化器。首次使用时用表达式树为每个类型编译专用 formatter，生成时把成员名内联为 UTF-8 常量；反序列化按成员名长度分组，再用整数分块比较做 switch 匹配（类似自动机）。本 benchmark 使用自定义 resolver：原始大小写、忽略 null、枚举写整数、byte[] 写 base64。

## 结果（8 个核心维度）

MB/s 按 canonical payload 计算；ns/op 为 BenchmarkDotNet 中位数；B/op 为每次操作的托管堆分配字节数。

| 维度 | payload | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 919.98 | 7,174 | 139,388 | 2,120 | 0.000 | 0.000 | 0.70× |
| AllTypes JSON decode | 128,234 | 706.78 | 5,512 | 181,435 | 527,424 | 61.328 | 21.645 | 0.71× |
| ValueTypes JSON encode | 232 | 1,571.23 | 6,772,536 | 147.7 | 0 | 0.000 | 0.000 | 0.54× |
| ValueTypes JSON decode | 232 | 1,400.52 | 6,036,712 | 165.7 | 96 | 0.011 | 0.000 | 0.74× |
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
| `AllTypes_JSONEncodeToArray` | 833.51 | 6,500 | 153,848 | 130,438 | 39.877 | 39.877 |

`AllTypes_JSONEncodeToArray`：`JsonSerializer.Generic.Utf8.Serialize`（返回新数组）。

## 性能分析

JSON 解码最快的库：AllTypes 747 MB/s、ValueTypes 1,470 MB/s；ValueTypes 编码 1,907 MB/s（121.64 ns，0 分配）排第 2，BaoHuLu 改进 JSON 编码模板后在这一维度领先 1.67×。AllTypes 编码 973 MB/s，是 BaoHuLu 的 0.72×；`SerializeToArrayPool` 需要从池中租借并在结束时归还 buffer，每次约 2 KB 分配。解码每次新建对象图，分配 527 KB（比 BaoHuLu 的复用方式多 34%）。

## 与 BaoHuLu 的比较

在本库支持的所有维度上，BaoHuLu 都更快。

原始数据：[`raw/spanjson.json`](raw/spanjson.json)、[`raw/spanjson.md`](raw/spanjson.md)
