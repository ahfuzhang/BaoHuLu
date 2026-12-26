# Utf8Json — C# 性能报告

[返回全局报告](global.md)

## 库信息

| 项目 | 值 |
|---|---|
| 库 | [Utf8Json](https://github.com/neuecc/Utf8Json) |
| 版本 | 1.3.7（2018 年后停止维护，仍可在 .NET 10 运行） |
| 代码 | [`Libraries/Utf8Json/`](../csharp/Libraries/Utf8Json/) |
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
| AllTypes JSON encode | 128,234 | 751.00 | 5,856 | 170,751 | 141,893 | 40.984 | 40.984 | 0.57× |
| AllTypes JSON decode | 128,234 | 594.25 | 4,634 | 215,790 | 538,152 | 64.180 | 22.550 | 0.60× |
| ValueTypes JSON encode | 232 | 1,515.50 | 6,532,343 | 153.1 | 0 | 0.000 | 0.000 | 0.52× |
| ValueTypes JSON decode | 232 | 833.96 | 3,594,674 | 278.2 | 96 | 0.011 | 0.000 | 0.44× |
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
| `AllTypes_JSONEncodeToArray` | 817.14 | 6,372 | 156,931 | 270,221 | 78.947 | 78.947 |

`AllTypes_JSONEncodeToArray`：`JsonSerializer.Serialize`（返回新数组）。

## 性能分析

老牌高性能库在 .NET 10 上仍然很快：AllTypes 解码 631 MB/s（第 2），ValueTypes 解码是 BaoHuLu 的 1.07×；ValueTypes 编码 147.6 ns，BaoHuLu 改进 JSON 编码模板后快 2.02×。AllTypes 编码 971 MB/s，但 `SerializeUnsafe` 每次分配约 139 KB——其内部线程静态 buffer 默认只有 64 KB，128 KB 的输出每次都要扩容复制（这是根据分配量与 buffer 大小的推断）。项目已归档，不建议新项目使用。

## 与 BaoHuLu 的比较

在本库支持的所有维度上，BaoHuLu 都更快。

原始数据：[`raw/utf8json.json`](raw/utf8json.json)、[`raw/utf8json.md`](raw/utf8json.md)
