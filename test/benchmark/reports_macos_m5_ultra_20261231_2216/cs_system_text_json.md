# System.Text.Json (csharp) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | System.Text.Json (csharp) |
| 版本 | .NET 10 内置（System.Text.Json 10.0） |
| 语言 | C# |
| 仓库 | https://learn.microsoft.com/dotnet/standard/serialization/system-text-json/overview |
| 测试目录 | `test/benchmark/csharp` |
| 调用 API | `JsonSerializer.Serialize(Utf8JsonWriter, T, options)`（复用 writer + `ArrayBufferWriter`）/ `JsonSerializer.Deserialize<T>(ReadOnlySpan<byte>, options)` |

## 实现说明

.NET 官方 JSON 库，默认（反射）模式：首次使用时通过反射构建 `JsonTypeInfo` 元数据并缓存，之后由通用的 converter 状态机读写 `Utf8JsonWriter`/`Utf8JsonReader`。属性名匹配使用按 UTF-8 前 8 字节打包成 `ulong` 的缓存 + 字典回退。选项：`WhenWritingNull` 忽略 null、`UnsafeRelaxedJsonEscaping`（默认 encoder 会把中文和 `"`/`+` 等 HTML 敏感字符写成 `\uXXXX`）。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,276.84 | 9,957 | 100,430.44 | 312 | N/A | 0.75× |
| AllTypes JSON decode | 128,234 | 490.97 | 3,829 | 261,182.66 | 622,480 | N/A | 0.59× |
| ValueTypes JSON encode | 232 | 1,563.49 | 6,739,197 | 148.39 | 0 | N/A | 0.53× |
| ValueTypes JSON decode | 232 | 744.04 | 3,207,089 | 311.81 | 96 | N/A | 0.27× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 1,276.84 MB/s，BaoHuLu (golang) 1,692.43 MB/s，本库为 BaoHuLu (golang) 的 **0.75×**。
- **AllTypes JSON decode**：本库 490.97 MB/s，BaoHuLu (golang) 834.40 MB/s，本库为 BaoHuLu (golang) 的 **0.59×**。
- **ValueTypes JSON encode**：本库 1,563.49 MB/s，BaoHuLu (golang) 2,936.71 MB/s，本库为 BaoHuLu (golang) 的 **0.53×**。
- **ValueTypes JSON decode**：本库 744.04 MB/s，BaoHuLu (golang) 2,783.78 MB/s，本库为 BaoHuLu (golang) 的 **0.27×**。

本库来自 `csharp/` 下的 BenchmarkDotNet 套件（.NET 10，Release），与 BaoHuLu (csharp) 在同一个项目、同一次运行中测量。口径与 C# 报告相同：编码尽量复用调用方的 buffer / writer，解码每次构造新对象。.NET 不提供分配次数，allocs/op 为 N/A；B/op 是 `MemoryDiagnoser` 统计的托管堆分配。MB/s 按 canonical 输入大小计算。C# 库之间的详细对比和分析见 C# 报告（`csharp/scripts/bench_report.py`）。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeToArray` | 1,152.81 | 8,990 | 111,236.09 | 128,616 | N/A |

- `AllTypes_JSONEncodeToArray`：`JsonSerializer.SerializeToUtf8Bytes`（内部池化 buffer + 返回新数组）。

## C# 构建与测量方式

- 运行时：.NET 10.0.16 (10.0.16, 10.0.1626.57010)（RyuJIT），SDK 10.0.405，BenchmarkDotNet 0.15.8；`dotnet build -c Release`，项目见 `csharp/BaoHuLu.CSharpBench.csproj`（QiWa.Common 通过 `ProjectReference` 使用本地源码）。
- 计时：BenchmarkDotNet 每次 launch 是一个独立进程，launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms；ns/op 取所有 launch 全部实际迭代的中位数（每次 launch 的中位数见 results.json 的 `launch_medians_ns`）。
- B/op：`[MemoryDiagnoser]` 统计的托管堆分配字节数；.NET 不提供分配次数，allocs/op 记为 N/A。
- 正确性：运行前执行 `verify`：编码输出与 canonical 数据做语义比较（protobuf 用 Google.Protobuf 重新解码比较），解码按 benchmark 的复用方式（解码 → `Reset()`，3 轮）运行后 `Clone()` 再编码比较。

## 复现方式

```bash
cd test/benchmark
cd csharp && dotnet build -c Release
dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll verify SystemTextJson
taskpolicy -t 0 -l 0 dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.SystemTextJsonBenchmarks.*' --launchCount 3 --warmupCount 5 --iterationCount 10 --iterationTime 250
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
