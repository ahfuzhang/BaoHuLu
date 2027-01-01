# Utf8Json (csharp) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | Utf8Json (csharp) |
| 版本 | 1.3.7（2018 年后停止维护，仍可在 .NET 10 运行） |
| 语言 | C# |
| 仓库 | https://github.com/neuecc/Utf8Json |
| 测试目录 | `test/benchmark/csharp` |
| 调用 API | `JsonSerializer.SerializeUnsafe(T, resolver)`（返回内部线程静态 buffer 的切片）/ `Deserialize<T>(byte[], resolver)` |

## 实现说明

neuecc 的 UTF-8 直写序列化器：运行时用 IL Emit 为每个类型生成 formatter，属性名预编码成 UTF-8 字节常量，反序列化用基于 `ulong` 分块比较的自动机（AutomataDictionary）匹配属性名。resolver：枚举写底层整数 + `StandardResolver.ExcludeNull`。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 977.85 | 7,626 | 131,138.57 | 141,894 | N/A | 0.58× |
| AllTypes JSON decode | 128,234 | 638.11 | 4,976 | 200,959.21 | 538,152 | N/A | 0.77× |
| ValueTypes JSON encode | 232 | 1,567.24 | 6,755,332 | 148.03 | 0 | N/A | 0.53× |
| ValueTypes JSON decode | 232 | 891.13 | 3,841,063 | 260.34 | 96 | N/A | 0.32× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 977.85 MB/s，BaoHuLu (golang) 1,692.61 MB/s，本库为 BaoHuLu (golang) 的 **0.58×**。
- **AllTypes JSON decode**：本库 638.11 MB/s，BaoHuLu (golang) 833.77 MB/s，本库为 BaoHuLu (golang) 的 **0.77×**。
- **ValueTypes JSON encode**：本库 1,567.24 MB/s，BaoHuLu (golang) 2,953.53 MB/s，本库为 BaoHuLu (golang) 的 **0.53×**。
- **ValueTypes JSON decode**：本库 891.13 MB/s，BaoHuLu (golang) 2,820.67 MB/s，本库为 BaoHuLu (golang) 的 **0.32×**。

本库来自 `csharp/` 下的 BenchmarkDotNet 套件（.NET 10，Release），与 BaoHuLu (csharp) 在同一个项目、同一次运行中测量。口径与 C# 报告相同：编码尽量复用调用方的 buffer / writer，解码每次构造新对象。.NET 不提供分配次数，allocs/op 为 N/A；B/op 是 `MemoryDiagnoser` 统计的托管堆分配。MB/s 按 canonical 输入大小计算。C# 库之间的详细对比和分析见 C# 报告（`csharp/scripts/bench_report.py`）。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeToArray` | 931.34 | 7,263 | 137,687.73 | 270,222 | N/A |

- `AllTypes_JSONEncodeToArray`：`JsonSerializer.Serialize`（返回新数组）。

## C# 构建与测量方式

- 运行时：.NET 10.0.16 (10.0.16, 10.0.1626.57010)（RyuJIT），SDK 10.0.405，BenchmarkDotNet 0.15.8；`dotnet build -c Release`，项目见 `csharp/BaoHuLu.CSharpBench.csproj`（QiWa.Common 通过 `ProjectReference` 使用本地源码）。
- 计时：BenchmarkDotNet 每次 launch 是一个独立进程，launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms；ns/op 取所有 launch 全部实际迭代的中位数（每次 launch 的中位数见 results.json 的 `launch_medians_ns`）。
- B/op：`[MemoryDiagnoser]` 统计的托管堆分配字节数；.NET 不提供分配次数，allocs/op 记为 N/A。
- 正确性：运行前执行 `verify`：编码输出与 canonical 数据做语义比较（protobuf 用 Google.Protobuf 重新解码比较），解码按 benchmark 的复用方式（解码 → `Reset()`，3 轮）运行后 `Clone()` 再编码比较。

## 复现方式

```bash
cd test/benchmark
cd csharp && dotnet build -c Release
dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll verify Utf8Json
taskpolicy -t 0 -l 0 dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.Utf8JsonBenchmarks.*' --launchCount 3 --warmupCount 5 --iterationCount 10 --iterationTime 250
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
