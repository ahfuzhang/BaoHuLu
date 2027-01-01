# System.Text.Json source-gen (csharp) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | System.Text.Json source-gen (csharp) |
| 版本 | .NET 10 内置（System.Text.Json 10.0 source generator） |
| 语言 | C# |
| 仓库 | https://learn.microsoft.com/dotnet/standard/serialization/system-text-json/source-generation |
| 测试目录 | `test/benchmark/csharp/Libraries/SystemTextJsonSourceGen` |
| 调用 API | 同反射版，传入编译期生成的 `JsonTypeInfo<T>`（`BenchJsonContext.Default.JsonAllTypes` 等） |

## 实现说明

System.Text.Json 的 Roslyn 源生成器（`JsonSerializerContext`）在编译期生成元数据和序列化“快速路径”（直接调用 `writer.WritePropertyName` / `WriteNumber` 的代码），省掉反射和启动开销，并支持 Native AOT；反序列化仍走通用 converter（源生成器只为序列化生成快速路径）。选项、writer 复用和解码方式与反射版相同，只是传入编译期生成的 `JsonTypeInfo<T>`。POCO 模型 `csharp/Models/JsonModels.cs` 由 4 个 C# JSON 库共用（字段名与 canonical JSON 的 key 一致，枚举写整数、bytes 写 base64、null 省略），编码输入是参考解码器（System.Text.Json）从 canonical JSON 解出的同一个对象图；解码每次新建对象图，字符串/bytes/map key 从输入复制。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,194.87 | 9,318 | 107,320.05 | 312 | N/A | 0.77× |
| AllTypes JSON decode | 128,234 | 470.24 | 3,667 | 272,696.17 | 622,480 | N/A | 0.62× |
| ValueTypes JSON encode | 232 | 1,532.99 | 6,607,722 | 151.34 | 0 | N/A | 0.56× |
| ValueTypes JSON decode | 232 | 647.82 | 2,792,328 | 358.12 | 96 | N/A | 0.24× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 1,194.87 MB/s，BaoHuLu (golang) 1,561.24 MB/s，本库为 BaoHuLu (golang) 的 **0.77×**。
- **AllTypes JSON decode**：本库 470.24 MB/s，BaoHuLu (golang) 763.45 MB/s，本库为 BaoHuLu (golang) 的 **0.62×**。
- **ValueTypes JSON encode**：本库 1,532.99 MB/s，BaoHuLu (golang) 2,722.05 MB/s，本库为 BaoHuLu (golang) 的 **0.56×**。
- **ValueTypes JSON decode**：本库 647.82 MB/s，BaoHuLu (golang) 2,737.14 MB/s，本库为 BaoHuLu (golang) 的 **0.24×**。

AllTypes / ValueTypes 编码 107,320.0 / 151.3 ns/op，反射版为 106,518.6 / 153.0 ns/op；解码 272,696.2 / 358.1 ns/op，反射版为 276,556.3 / 360.9 ns/op。元数据缓存建立之后，稳态吞吐与反射版基本相同（以往的 C# 套件运行中两者差 1%–2%，先后顺序会互换）；源生成器的价值主要在启动时间和 Native AOT，而不是稳态吞吐。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeToArray` | 1,044.65 | 8,146 | 122,752.54 | 128,616 | N/A |

- `AllTypes_JSONEncodeToArray`：`JsonSerializer.SerializeToUtf8Bytes(value, typeInfo)`（返回新数组）。

## C# 构建与测量方式

- 运行时：.NET 10.0.15 (10.0.15, 10.0.1526.53008)（RyuJIT），SDK 10.0.404，BenchmarkDotNet 0.15.8；`dotnet build -c Release`，项目见 `csharp/BaoHuLu.CSharpBench.csproj`。所有 C# 库在同一个项目中，benchmark 类为 `SystemTextJsonSourceGenBenchmarks`。
- 计时：BenchmarkDotNet 每次 launch 是一个独立进程，launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms；ns/op 取所有 launch 全部实际迭代的中位数（每次 launch 的中位数见 results.json 的 `launch_medians_ns`）。
- B/op：`[MemoryDiagnoser]` 统计的托管堆分配字节数；.NET 不提供分配次数，allocs/op 记为 N/A。
- 正确性：运行前执行 `verify`：编码输出与 canonical JSON 做语义比较（忽略 key 顺序，数字按值比较）；解码结果用参考序列化器（System.Text.Json）重新编码后与 canonical 比较；解码连续执行 3 次，检查状态泄漏。本库实际输出：AllTypes_JSONEncode 128,234 字节，ValueTypes_JSONEncode 232 字节（MB/s 按 canonical 大小计算）。

## 复现方式

```bash
cd test/benchmark
cd csharp && dotnet build -c Release
dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll verify SystemTextJsonSourceGen
taskpolicy -t 0 -l 0 dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.SystemTextJsonSourceGenBenchmarks.*' --launchCount 3 --warmupCount 5 --iterationCount 10 --iterationTime 250
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
