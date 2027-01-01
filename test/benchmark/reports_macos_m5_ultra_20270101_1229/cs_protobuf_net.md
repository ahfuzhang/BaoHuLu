# protobuf-net (csharp) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | protobuf-net (csharp) |
| 版本 | 3.4.68（protobuf-net.BuildTools 3.3.8 生成） |
| 语言 | C# |
| 仓库 | https://github.com/protobuf-net/protobuf-net |
| 测试目录 | `test/benchmark/csharp` |
| 调用 API | `Serializer.Serialize(Stream, T)`（复用 `MemoryStream`）/ `Serializer.Deserialize<T>(ReadOnlySpan<byte>)` |

## 实现说明

最流行的 code-first protobuf 库。类型由 BuildTools 源生成器根据 `proto/bench_pbnet.proto` 生成（带 `[ProtoContract]`/`[ProtoMember]`），序列化逻辑由 `RuntimeTypeModel` 在运行时通过 IL Emit 生成。写 Stream 时子消息先写入内部缓冲再回填长度前缀；写 `IBufferWriter` 时无法回填，只能对每个长度前缀的子消息先完整测量一遍长度再写入（嵌套越深重复测量越多）。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes JSON decode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON encode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON decode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes Protobuf encode | 80,839 | 755.79 | 9,349 | 106,959.93 | 1,720 | N/A | 0.38× |
| AllTypes Protobuf decode | 80,839 | 468.80 | 5,799 | 172,439.41 | 523,816 | N/A | 0.41× |
| ValueTypes Protobuf encode | 59 | 686.80 | 11,640,600 | 85.91 | 0 | N/A | 0.05× |
| ValueTypes Protobuf decode | 59 | 523.25 | 8,868,576 | 112.76 | 104 | N/A | 0.18× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes Protobuf encode**：本库 755.79 MB/s，BaoHuLu (golang) 2,006.03 MB/s，本库为 BaoHuLu (golang) 的 **0.38×**。
- **AllTypes Protobuf decode**：本库 468.80 MB/s，BaoHuLu (golang) 1,135.76 MB/s，本库为 BaoHuLu (golang) 的 **0.41×**。
- **ValueTypes Protobuf encode**：本库 686.80 MB/s，BaoHuLu (golang) 12,893.36 MB/s，本库为 BaoHuLu (golang) 的 **0.05×**。
- **ValueTypes Protobuf decode**：本库 523.25 MB/s，BaoHuLu (golang) 2,955.91 MB/s，本库为 BaoHuLu (golang) 的 **0.18×**。

本库来自 `csharp/` 下的 BenchmarkDotNet 套件（.NET 10，Release），与 BaoHuLu (csharp) 在同一个项目、同一次运行中测量。口径与 C# 报告相同：编码尽量复用调用方的 buffer / writer，解码每次构造新对象。.NET 不提供分配次数，allocs/op 为 N/A；B/op 是 `MemoryDiagnoser` 统计的托管堆分配。MB/s 按 canonical 输入大小计算。C# 库之间的详细对比和分析见 C# 报告（`csharp/scripts/bench_report.py`）。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeBufferWriter` | 383.51 | 4,744 | 210,787.26 | 31,320 | N/A |

- `AllTypes_ProtobufEncodeBufferWriter`：`Serializer.Serialize(IBufferWriter<byte>, T)`（复用 `ArrayBufferWriter`），主指标统一使用 Stream API。

## C# 构建与测量方式

- 运行时：.NET 10.0.16 (10.0.16, 10.0.1626.57010)（RyuJIT），SDK 10.0.405，BenchmarkDotNet 0.15.8；`dotnet build -c Release`，项目见 `csharp/BaoHuLu.CSharpBench.csproj`（QiWa.Common 通过 `ProjectReference` 使用本地源码）。
- 计时：BenchmarkDotNet 每次 launch 是一个独立进程，launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms；ns/op 取所有 launch 全部实际迭代的中位数（每次 launch 的中位数见 results.json 的 `launch_medians_ns`）。
- B/op：`[MemoryDiagnoser]` 统计的托管堆分配字节数；.NET 不提供分配次数，allocs/op 记为 N/A。
- 正确性：运行前执行 `verify`：编码输出与 canonical 数据做语义比较（protobuf 用 Google.Protobuf 重新解码比较），解码按 benchmark 的复用方式（解码 → `Reset()`，3 轮）运行后 `Clone()` 再编码比较。

## 复现方式

```bash
cd test/benchmark
cd csharp && dotnet build -c Release
dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll verify ProtobufNet
taskpolicy -t 0 -l 0 dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.ProtobufNetBenchmarks.*' --launchCount 3 --warmupCount 5 --iterationCount 10 --iterationTime 250
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
