# Newtonsoft.Json (csharp) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | Newtonsoft.Json (csharp) |
| 版本 | 13.0.4 |
| 语言 | C# |
| 仓库 | https://github.com/JamesNK/Newtonsoft.Json |
| 测试目录 | `test/benchmark/csharp/Libraries/NewtonsoftJson` |
| 调用 API | 缓存的 `JsonSerializer` + `JsonTextWriter`（UTF-8 `StreamWriter` → 复用 `MemoryStream`）/ `JsonTextReader`（UTF-8 `StreamReader`） |

## 实现说明

Json.NET，.NET 生态下载量最大的 JSON 库。基于 UTF-16 的 `TextWriter` / `TextReader`，通过反射 + 缓存的 contract（`JsonObjectContract`）和委托访问属性；`JsonTextReader` 读到的基础类型值经 `object`（`reader.Value`）装箱后再转换，map 的非字符串 key 通过 `TypeConverter` 与字符串互转。为了与其它库处理同一份 UTF-8 字节，编码经 UTF-8 `StreamWriter` 写入复用的 `MemoryStream`（每次一个轻量 `JsonTextWriter`，它不能 reset），解码经 UTF-8 `StreamReader` 读取，UTF-8 ↔ UTF-16 转码计入计时；直接输出 `string` 的 `JsonConvert.SerializeObject` 在附录。POCO 模型 `csharp/Models/JsonModels.cs` 由 4 个 C# JSON 库共用（字段名与 canonical JSON 的 key 一致，枚举写整数、bytes 写 base64、null 省略），编码输入是参考解码器（System.Text.Json）从 canonical JSON 解出的同一个对象图；解码每次新建对象图，字符串/bytes/map key 从输入复制。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 477.00 | 3,720 | 268,836.02 | 293,712 | N/A | 0.31× |
| AllTypes JSON decode | 128,234 | 232.12 | 1,810 | 552,458.04 | 835,670 | N/A | 0.30× |
| ValueTypes JSON encode | 232 | 578.87 | 2,495,123 | 400.78 | 824 | N/A | 0.21× |
| ValueTypes JSON decode | 232 | 229.28 | 988,255 | 1,011.88 | 6,120 | N/A | 0.08× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 477.00 MB/s，BaoHuLu (golang) 1,561.24 MB/s，本库为 BaoHuLu (golang) 的 **0.31×**。
- **AllTypes JSON decode**：本库 232.12 MB/s，BaoHuLu (golang) 763.45 MB/s，本库为 BaoHuLu (golang) 的 **0.30×**。
- **ValueTypes JSON encode**：本库 578.87 MB/s，BaoHuLu (golang) 2,722.05 MB/s，本库为 BaoHuLu (golang) 的 **0.21×**。
- **ValueTypes JSON decode**：本库 229.28 MB/s，BaoHuLu (golang) 2,737.14 MB/s，本库为 BaoHuLu (golang) 的 **0.08×**。

AllTypes 编码 / 解码为 BaoHuLu (golang) 的 0.31× / 0.30×，分别分配 294 KB / 836 KB/op；ValueTypes 编码 / 解码为 0.21× / 0.08×。差距来自 UTF-16 管线（UTF-8 转码）、反射 contract、基础类型装箱和 map key 的字符串互转；附录中不经 UTF-8 转码的 `JsonConvert.SerializeObject` 为 320,470.2 ns/op、825 KB/op，也没有更快。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeToString` | 400.14 | 3,120 | 320,470.22 | 824,542 | N/A |

- `AllTypes_JSONEncodeToString`：`JsonConvert.SerializeObject`（输出 UTF-16 `string`，不含 UTF-8 转码）。

## C# 构建与测量方式

- 运行时：.NET 10.0.15 (10.0.15, 10.0.1526.53008)（RyuJIT），SDK 10.0.404，BenchmarkDotNet 0.15.8；`dotnet build -c Release`，项目见 `csharp/BaoHuLu.CSharpBench.csproj`。所有 C# 库在同一个项目中，benchmark 类为 `NewtonsoftJsonBenchmarks`。
- 计时：BenchmarkDotNet 每次 launch 是一个独立进程，launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms；ns/op 取所有 launch 全部实际迭代的中位数（每次 launch 的中位数见 results.json 的 `launch_medians_ns`）。
- B/op：`[MemoryDiagnoser]` 统计的托管堆分配字节数；.NET 不提供分配次数，allocs/op 记为 N/A。
- 正确性：运行前执行 `verify`：编码输出与 canonical JSON 做语义比较（忽略 key 顺序，数字按值比较）；解码结果用参考序列化器（System.Text.Json）重新编码后与 canonical 比较；解码连续执行 3 次，检查状态泄漏。本库实际输出：AllTypes_JSONEncode 128,234 字节，ValueTypes_JSONEncode 232 字节（MB/s 按 canonical 大小计算）。

## 复现方式

```bash
cd test/benchmark
cd csharp && dotnet build -c Release
dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll verify NewtonsoftJson
taskpolicy -t 0 -l 0 dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.NewtonsoftJsonBenchmarks.*' --launchCount 3 --warmupCount 5 --iterationCount 10 --iterationTime 250
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
