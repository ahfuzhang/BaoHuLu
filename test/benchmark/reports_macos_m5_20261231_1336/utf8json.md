# Utf8Json (csharp) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | Utf8Json (csharp) |
| 版本 | 1.3.7（2018 年后停止维护） |
| 语言 | C# |
| 仓库 | https://github.com/neuecc/Utf8Json |
| 测试目录 | `test/benchmark/csharp/Libraries/Utf8Json` |
| 调用 API | `JsonSerializer.SerializeUnsafe(T, resolver)`（返回内部线程静态 buffer 的切片）/ `Deserialize<T>(byte[], resolver)` |

## 实现说明

neuecc 的 UTF-8 直写序列化器：运行时用 IL Emit 为每个类型生成 formatter，属性名预编码成 UTF-8 字节常量，反序列化用基于 `ulong` 分块比较的自动机（AutomataDictionary）匹配属性名。resolver：枚举写底层整数 + `StandardResolver.ExcludeNull`。编码主指标为 `SerializeUnsafe`（返回内部线程静态 buffer 的切片，库的免分配 API），返回新数组的 `Serialize` 在附录；项目自 2018 年起停止维护，但仍能在 .NET 10 上运行。POCO 模型 `csharp/Models/JsonModels.cs` 由 4 个 C# JSON 库共用（字段名与 canonical JSON 的 key 一致，枚举写整数、bytes 写 base64、null 省略），编码输入是参考解码器（System.Text.Json）从 canonical JSON 解出的同一个对象图；解码每次新建对象图，字符串/bytes/map key 从输入复制。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 875.78 | 6,830 | 146,423.26 | 141,894 | N/A | 0.56× |
| AllTypes JSON decode | 128,234 | 599.92 | 4,678 | 213,750.28 | 538,152 | N/A | 0.79× |
| ValueTypes JSON encode | 232 | 1,469.56 | 6,334,328 | 157.87 | 0 | N/A | 0.54× |
| ValueTypes JSON decode | 232 | 856.31 | 3,690,978 | 270.93 | 96 | N/A | 0.31× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 875.78 MB/s，BaoHuLu (golang) 1,561.24 MB/s，本库为 BaoHuLu (golang) 的 **0.56×**。
- **AllTypes JSON decode**：本库 599.92 MB/s，BaoHuLu (golang) 763.45 MB/s，本库为 BaoHuLu (golang) 的 **0.79×**。
- **ValueTypes JSON encode**：本库 1,469.56 MB/s，BaoHuLu (golang) 2,722.05 MB/s，本库为 BaoHuLu (golang) 的 **0.54×**。
- **ValueTypes JSON decode**：本库 856.31 MB/s，BaoHuLu (golang) 2,737.14 MB/s，本库为 BaoHuLu (golang) 的 **0.31×**。

AllTypes 解码为 BaoHuLu (golang) 的 0.79×（538 KB/op），ValueTypes 解码 270.9 ns/op。AllTypes 编码为 0.56×，但 `SerializeUnsafe` 每次仍分配 142 KB：内部线程静态 buffer 默认只有 64 KB，128 KB 的输出每次都要扩容复制（根据分配量与 buffer 大小推断）；ValueTypes 编码 157.9 ns/op、0 分配。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeToArray` | 706.11 | 5,506 | 181,605.44 | 270,222 | N/A |

- `AllTypes_JSONEncodeToArray`：`JsonSerializer.Serialize`（返回新数组）。

## C# 构建与测量方式

- 运行时：.NET 10.0.15 (10.0.15, 10.0.1526.53008)（RyuJIT），SDK 10.0.404，BenchmarkDotNet 0.15.8；`dotnet build -c Release`，项目见 `csharp/BaoHuLu.CSharpBench.csproj`。所有 C# 库在同一个项目中，benchmark 类为 `Utf8JsonBenchmarks`。
- 计时：BenchmarkDotNet 每次 launch 是一个独立进程，launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms；ns/op 取所有 launch 全部实际迭代的中位数（每次 launch 的中位数见 results.json 的 `launch_medians_ns`）。
- B/op：`[MemoryDiagnoser]` 统计的托管堆分配字节数；.NET 不提供分配次数，allocs/op 记为 N/A。
- 正确性：运行前执行 `verify`：编码输出与 canonical JSON 做语义比较（忽略 key 顺序，数字按值比较）；解码结果用参考序列化器（System.Text.Json）重新编码后与 canonical 比较；解码连续执行 3 次，检查状态泄漏。本库实际输出：AllTypes_JSONEncode 128,234 字节，ValueTypes_JSONEncode 232 字节（MB/s 按 canonical 大小计算）。

## 复现方式

```bash
cd test/benchmark
cd csharp && dotnet build -c Release
dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll verify Utf8Json
taskpolicy -t 0 -l 0 dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.Utf8JsonBenchmarks.*' --launchCount 3 --warmupCount 5 --iterationCount 10 --iterationTime 250
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
