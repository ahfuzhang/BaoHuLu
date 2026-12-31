# Newtonsoft.Json (csharp) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | Newtonsoft.Json (csharp) |
| 版本 | 13.0.4 |
| 语言 | C# |
| 仓库 | https://github.com/JamesNK/Newtonsoft.Json |
| 测试目录 | `test/benchmark/csharp` |
| 调用 API | 缓存的 `JsonSerializer` + `JsonTextWriter`（UTF-8 `StreamWriter` / 复用 `MemoryStream`）/ `JsonTextReader`（UTF-8 `StreamReader`） |

## 实现说明

Json.NET，.NET 生态下载量最大的 JSON 库。基于 UTF-16 的 `TextWriter`/`TextReader`，通过反射 + 缓存的 contract （`JsonObjectContract`）和委托访问属性；`JsonTextReader` 读到的基础类型值经 `object`（`reader.Value`）装箱后再转换，map 的非字符串 key 通过 `TypeConverter` 与字符串互转。为了与其它库处理同一份 UTF-8 字节，benchmark 计入了 UTF-8 ↔ UTF-16 的转码。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 506.30 | 3,948 | 253,276.45 | 293,712 | N/A | 0.30× |
| AllTypes JSON decode | 128,234 | 249.27 | 1,944 | 514,434.24 | 835,670 | N/A | 0.30× |
| ValueTypes JSON encode | 232 | 617.66 | 2,662,349 | 375.61 | 824 | N/A | 0.21× |
| ValueTypes JSON decode | 232 | 242.67 | 1,046,000 | 956.02 | 6,120 | N/A | 0.09× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 506.30 MB/s，BaoHuLu (golang) 1,692.43 MB/s，本库为 BaoHuLu (golang) 的 **0.30×**。
- **AllTypes JSON decode**：本库 249.27 MB/s，BaoHuLu (golang) 834.40 MB/s，本库为 BaoHuLu (golang) 的 **0.30×**。
- **ValueTypes JSON encode**：本库 617.66 MB/s，BaoHuLu (golang) 2,936.71 MB/s，本库为 BaoHuLu (golang) 的 **0.21×**。
- **ValueTypes JSON decode**：本库 242.67 MB/s，BaoHuLu (golang) 2,783.78 MB/s，本库为 BaoHuLu (golang) 的 **0.09×**。

本库来自 `csharp/` 下的 BenchmarkDotNet 套件（.NET 10，Release），与 BaoHuLu (csharp) 在同一个项目、同一次运行中测量。口径与 C# 报告相同：编码尽量复用调用方的 buffer / writer，解码每次构造新对象。.NET 不提供分配次数，allocs/op 为 N/A；B/op 是 `MemoryDiagnoser` 统计的托管堆分配。MB/s 按 canonical 输入大小计算。C# 库之间的详细对比和分析见 C# 报告（`csharp/scripts/bench_report.py`）。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeToString` | 431.84 | 3,368 | 296,951.22 | 824,542 | N/A |

- `AllTypes_JSONEncodeToString`：`JsonConvert.SerializeObject`（输出 UTF-16 `string`，不含 UTF-8 转码）。

## C# 构建与测量方式

- 运行时：.NET 10.0.16 (10.0.16, 10.0.1626.57010)（RyuJIT），SDK 10.0.405，BenchmarkDotNet 0.15.8；`dotnet build -c Release`，项目见 `csharp/BaoHuLu.CSharpBench.csproj`（QiWa.Common 通过 `ProjectReference` 使用本地源码）。
- 计时：BenchmarkDotNet 每次 launch 是一个独立进程，launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms；ns/op 取所有 launch 全部实际迭代的中位数（每次 launch 的中位数见 results.json 的 `launch_medians_ns`）。
- B/op：`[MemoryDiagnoser]` 统计的托管堆分配字节数；.NET 不提供分配次数，allocs/op 记为 N/A。
- 正确性：运行前执行 `verify`：编码输出与 canonical 数据做语义比较（protobuf 用 Google.Protobuf 重新解码比较），解码按 benchmark 的复用方式（解码 → `Reset()`，3 轮）运行后 `Clone()` 再编码比较。

## 复现方式

```bash
cd test/benchmark
cd csharp && dotnet build -c Release
dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll verify NewtonsoftJson
taskpolicy -t 0 -l 0 dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.NewtonsoftJsonBenchmarks.*' --launchCount 3 --warmupCount 5 --iterationCount 10 --iterationTime 250
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
