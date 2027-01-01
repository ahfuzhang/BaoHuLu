# System.Text.Json (csharp) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | System.Text.Json (csharp) |
| 版本 | .NET 10 内置（System.Text.Json 10.0，反射元数据） |
| 语言 | C# |
| 仓库 | https://learn.microsoft.com/dotnet/standard/serialization/system-text-json/overview |
| 测试目录 | `test/benchmark/csharp/Libraries/SystemTextJson` |
| 调用 API | `JsonSerializer.Serialize(Utf8JsonWriter, T, options)`（复用 writer + `ArrayBufferWriter`）/ `JsonSerializer.Deserialize<T>(ReadOnlySpan<byte>, options)` |

## 实现说明

.NET 内置的官方 JSON 库，默认（反射）模式：首次使用时通过反射构建 `JsonTypeInfo` 元数据并缓存，之后由通用的 converter 状态机读写 `Utf8JsonWriter` / `Utf8JsonReader`；属性名匹配使用按 UTF-8 前 8 字节打包成 `ulong` 的缓存 + 字典回退。选项：`WhenWritingNull` 忽略 null、`UnsafeRelaxedJsonEscaping`（默认 encoder 会把非 ASCII 和 HTML 敏感字符写成 Unicode 转义，输出变长）。编码复用同一个 `Utf8JsonWriter`（`Reset`）和 `ArrayBufferWriter`；分配版 `SerializeToUtf8Bytes` 在附录。POCO 模型 `csharp/Models/JsonModels.cs` 由 4 个 C# JSON 库共用（字段名与 canonical JSON 的 key 一致，枚举写整数、bytes 写 base64、null 省略），编码输入是参考解码器（System.Text.Json）从 canonical JSON 解出的同一个对象图；解码每次新建对象图，字符串/bytes/map key 从输入复制。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,203.86 | 9,388 | 106,518.60 | 312 | N/A | 0.77× |
| AllTypes JSON decode | 128,234 | 463.68 | 3,616 | 276,556.29 | 622,480 | N/A | 0.61× |
| ValueTypes JSON encode | 232 | 1,516.10 | 6,534,918 | 153.02 | 0 | N/A | 0.56× |
| ValueTypes JSON decode | 232 | 642.81 | 2,770,737 | 360.91 | 96 | N/A | 0.23× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 1,203.86 MB/s，BaoHuLu (golang) 1,561.24 MB/s，本库为 BaoHuLu (golang) 的 **0.77×**。
- **AllTypes JSON decode**：本库 463.68 MB/s，BaoHuLu (golang) 763.45 MB/s，本库为 BaoHuLu (golang) 的 **0.61×**。
- **ValueTypes JSON encode**：本库 1,516.10 MB/s，BaoHuLu (golang) 2,722.05 MB/s，本库为 BaoHuLu (golang) 的 **0.56×**。
- **ValueTypes JSON decode**：本库 642.81 MB/s，BaoHuLu (golang) 2,737.14 MB/s，本库为 BaoHuLu (golang) 的 **0.23×**。

AllTypes JSON 编码为 BaoHuLu (golang) 的 0.77×（BaoHuLu (csharp) 为 0.85×），复用 writer 后每次只分配 312 B；ValueTypes 编码 153.0 ns/op。解码走通用 converter 状态机 + 反射元数据，每次新建对象图：AllTypes 解码为 0.61×、分配 622 KB/op（BaoHuLu (csharp) 复用 `Readonly*` 为 370 KB/op），ValueTypes 解码 360.9 ns/op（BaoHuLu (golang) 84.8 ns/op）。与 source generator 版的差别见 [System.Text.Json source-gen 报告](system_text_json_sourcegen.md)。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeToArray` | 1,022.95 | 7,977 | 125,357.53 | 128,616 | N/A |

- `AllTypes_JSONEncodeToArray`：`JsonSerializer.SerializeToUtf8Bytes`（内部池化 buffer，返回新数组）。

## C# 构建与测量方式

- 运行时：.NET 10.0.15 (10.0.15, 10.0.1526.53008)（RyuJIT），SDK 10.0.404，BenchmarkDotNet 0.15.8；`dotnet build -c Release`，项目见 `csharp/BaoHuLu.CSharpBench.csproj`。所有 C# 库在同一个项目中，benchmark 类为 `SystemTextJsonBenchmarks`。
- 计时：BenchmarkDotNet 每次 launch 是一个独立进程，launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms；ns/op 取所有 launch 全部实际迭代的中位数（每次 launch 的中位数见 results.json 的 `launch_medians_ns`）。
- B/op：`[MemoryDiagnoser]` 统计的托管堆分配字节数；.NET 不提供分配次数，allocs/op 记为 N/A。
- 正确性：运行前执行 `verify`：编码输出与 canonical JSON 做语义比较（忽略 key 顺序，数字按值比较）；解码结果用参考序列化器（System.Text.Json）重新编码后与 canonical 比较；解码连续执行 3 次，检查状态泄漏。本库实际输出：AllTypes_JSONEncode 128,234 字节，ValueTypes_JSONEncode 232 字节（MB/s 按 canonical 大小计算）。

## 复现方式

```bash
cd test/benchmark
cd csharp && dotnet build -c Release
dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll verify SystemTextJson
taskpolicy -t 0 -l 0 dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.SystemTextJsonBenchmarks.*' --launchCount 3 --warmupCount 5 --iterationCount 10 --iterationTime 250
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
