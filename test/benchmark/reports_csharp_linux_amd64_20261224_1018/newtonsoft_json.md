# Newtonsoft.Json — C# 性能报告

[返回全局报告](global.md)

## 库信息

| 项目 | 值 |
|---|---|
| 库 | [Newtonsoft.Json](https://github.com/JamesNK/Newtonsoft.Json) |
| 版本 | 13.0.4 |
| 代码 | [`Libraries/NewtonsoftJson/`](../csharp/Libraries/NewtonsoftJson/) |
| 覆盖维度 | JSON |
| 测试 API | 缓存的 `JsonSerializer` + `JsonTextWriter`（UTF-8 `StreamWriter` / 复用 `MemoryStream`）/ `JsonTextReader`（UTF-8 `StreamReader`） |
| 运行时 | .NET 10.0.11 (10.0.11, 10.0.1126.37416)，Intel Core Ultra 7 265KF |
| BenchmarkDotNet | 0.15.8，launchCount=3, warmupCount=5, iterationCount=10, iterationTime=250ms |

## 实现方式

Json.NET，.NET 生态下载量最大的 JSON 库。基于 UTF-16 的 `TextWriter`/`TextReader`，通过反射 + 缓存的 contract （`JsonObjectContract`）和委托访问属性；`JsonTextReader` 读到的基础类型值经 `object`（`reader.Value`）装箱后再转换，map 的非字符串 key 通过 `TypeConverter` 与字符串互转。为了与其它库处理同一份 UTF-8 字节，benchmark 计入了 UTF-8 ↔ UTF-16 的转码。

## 结果（8 个核心维度）

MB/s 按 canonical payload 计算；ns/op 为 BenchmarkDotNet 中位数；B/op 为每次操作的托管堆分配字节数。

| 维度 | payload | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 330.61 | 2,578 | 387,868 | 293,712 | 18.605 | 0.000 | 0.40× |
| AllTypes JSON decode | 128,234 | 166.11 | 1,295 | 771,992 | 835,660 | 52.632 | 18.576 | 0.39× |
| ValueTypes JSON encode | 232 | 383.68 | 1,653,785 | 604.7 | 824 | 0.052 | 0.000 | 0.24× |
| ValueTypes JSON decode | 232 | 152.34 | 656,619 | 1,523 | 6,120 | 0.387 | 0.000 | 0.22× |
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
| `AllTypes_JSONEncodeToString` | 260.47 | 2,031 | 492,322 | 824,543 | 76.493 | 76.493 |

`AllTypes_JSONEncodeToString`：`JsonConvert.SerializeObject`（输出 UTF-16 `string`，不含 UTF-8 转码）。

## 性能分析

> 注意：本节文字来自 `scripts/libraries.py` 的固定文本，按 macOS M5 那次运行写成，其中的具体数字不代表本次 Linux + amd64 运行；本机数据以上方表格和 [全局报告](global.md) 为准。

UTF-16 `TextWriter`/`TextReader` + 反射 contract，读取时基础类型经 `object` 装箱，map 的整数 key 要和字符串互转。AllTypes 编码 420 MB/s / 294 KB 分配，解码 234 MB/s / 836 KB 分配，约为 BaoHuLu 的 32%–43%。附录中直接输出 `string` 的 `JsonConvert.SerializeObject` 也没有更快（349 µs，分配 825 KB）。

## 与 BaoHuLu 的比较

在本库支持的所有维度上，BaoHuLu 都更快。

原始数据：[`raw/newtonsoft_json.json`](raw/newtonsoft_json.json)、[`raw/newtonsoft_json.md`](raw/newtonsoft_json.md)
