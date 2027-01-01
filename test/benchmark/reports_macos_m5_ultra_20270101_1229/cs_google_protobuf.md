# Google.Protobuf (csharp) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | Google.Protobuf (csharp) |
| 版本 | 3.37.1（Grpc.Tools 2.86.0 / protoc 生成） |
| 语言 | C# |
| 仓库 | https://github.com/protocolbuffers/protobuf/tree/main/csharp |
| 测试目录 | `test/benchmark/csharp` |
| 调用 API | Protobuf：`CalculateSize()` + `WriteTo(Span<byte>)`（复用 byte[]）/ `Parser.ParseFrom(ReadOnlySpan<byte>)`；JSON：`JsonFormatter.Format(msg, TextWriter)`（UTF-8 `StreamWriter`）/ `JsonParser.Parse<T>(TextReader)` |

## 实现说明

官方 C# 运行时。protoc 为每个 message 生成 `WriteTo`/`MergeFrom`/`CalculateSize`，基于 `ref struct` 的 `WriteContext`/`ParseContext` 直接读写 span；map 字段使用 `MapField<K,V>` + 预生成的 `MapField.Codec`。JSON 由 `JsonFormatter`/`JsonParser` 通过反射式描述符（`MessageDescriptor`/`FieldDescriptor.Accessor`）实现 proto3 JSON 映射，并经过 `TextWriter`/`TextReader`（UTF-16）。设置：保留 proto 字段名、枚举写整数。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 292.17 | 2,278 | 438,898.88 | 503,560 | N/A | 0.17× |
| AllTypes JSON decode | 128,234 | 149.86 | 1,169 | 855,675.61 | 2,576,870 | N/A | 0.18× |
| ValueTypes JSON encode | 232 | 297.77 | 1,283,471 | 779.14 | 584 | N/A | 0.11× |
| ValueTypes JSON decode | 232 | 178.89 | 771,060 | 1,296.92 | 6,360 | N/A | 0.06× |
| AllTypes Protobuf encode | 80,839 | 707.39 | 8,751 | 114,277.38 | 2,288 | N/A | 0.35× |
| AllTypes Protobuf decode | 80,839 | 476.87 | 5,899 | 169,520.88 | 810,288 | N/A | 0.42× |
| ValueTypes Protobuf encode | 59 | 3,733.17 | 63,274,034 | 15.80 | 0 | N/A | 0.29× |
| ValueTypes Protobuf decode | 59 | 1,608.65 | 27,265,274 | 36.68 | 104 | N/A | 0.54× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 292.17 MB/s，BaoHuLu (golang) 1,695.21 MB/s，本库为 BaoHuLu (golang) 的 **0.17×**。
- **AllTypes JSON decode**：本库 149.86 MB/s，BaoHuLu (golang) 838.23 MB/s，本库为 BaoHuLu (golang) 的 **0.18×**。
- **ValueTypes JSON encode**：本库 297.77 MB/s，BaoHuLu (golang) 2,787.79 MB/s，本库为 BaoHuLu (golang) 的 **0.11×**。
- **ValueTypes JSON decode**：本库 178.89 MB/s，BaoHuLu (golang) 2,819.98 MB/s，本库为 BaoHuLu (golang) 的 **0.06×**。
- **AllTypes Protobuf encode**：本库 707.39 MB/s，BaoHuLu (golang) 2,006.03 MB/s，本库为 BaoHuLu (golang) 的 **0.35×**。
- **AllTypes Protobuf decode**：本库 476.87 MB/s，BaoHuLu (golang) 1,135.76 MB/s，本库为 BaoHuLu (golang) 的 **0.42×**。
- **ValueTypes Protobuf encode**：本库 3,733.17 MB/s，BaoHuLu (golang) 12,893.36 MB/s，本库为 BaoHuLu (golang) 的 **0.29×**。
- **ValueTypes Protobuf decode**：本库 1,608.65 MB/s，BaoHuLu (golang) 2,955.91 MB/s，本库为 BaoHuLu (golang) 的 **0.54×**。

本库来自 `csharp/` 下的 BenchmarkDotNet 套件（.NET 10，Release），与 BaoHuLu (csharp) 在同一个项目、同一次运行中测量。口径与 C# 报告相同：编码尽量复用调用方的 buffer / writer，解码每次构造新对象。.NET 不提供分配次数，allocs/op 为 N/A；B/op 是 `MemoryDiagnoser` 统计的托管堆分配。MB/s 按 canonical 输入大小计算。C# 库之间的详细对比和分析见 C# 报告（`csharp/scripts/bench_report.py`）。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeToString` | 304.78 | 2,377 | 420,747.11 | 1,108,988 | N/A |
| `AllTypes_ProtobufEncodeToArray` | 683.38 | 8,454 | 118,292.85 | 83,096 | N/A |

- `AllTypes_JSONEncodeToString`：`JsonFormatter.Format(msg)`（UTF-16 字符串）。
- `AllTypes_ProtobufEncodeToArray`：`ToByteArray()`。

## C# 构建与测量方式

- 运行时：.NET 10.0.16 (10.0.16, 10.0.1626.57010)（RyuJIT），SDK 10.0.405，BenchmarkDotNet 0.15.8；`dotnet build -c Release`，项目见 `csharp/BaoHuLu.CSharpBench.csproj`（QiWa.Common 通过 `ProjectReference` 使用本地源码）。
- 计时：BenchmarkDotNet 每次 launch 是一个独立进程，launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms；ns/op 取所有 launch 全部实际迭代的中位数（每次 launch 的中位数见 results.json 的 `launch_medians_ns`）。
- B/op：`[MemoryDiagnoser]` 统计的托管堆分配字节数；.NET 不提供分配次数，allocs/op 记为 N/A。
- 正确性：运行前执行 `verify`：编码输出与 canonical 数据做语义比较（protobuf 用 Google.Protobuf 重新解码比较），解码按 benchmark 的复用方式（解码 → `Reset()`，3 轮）运行后 `Clone()` 再编码比较。

## 复现方式

```bash
cd test/benchmark
cd csharp && dotnet build -c Release
dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll verify GoogleProtobuf
taskpolicy -t 0 -l 0 dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.GoogleProtobufBenchmarks.*' --launchCount 3 --warmupCount 5 --iterationCount 10 --iterationTime 250
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
