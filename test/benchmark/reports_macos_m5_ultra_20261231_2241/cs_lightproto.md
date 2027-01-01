# LightProto (csharp) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | LightProto (csharp) |
| 版本 | 1.4.1（lightproto-gen 0.3.0 生成） |
| 语言 | C# |
| 仓库 | https://github.com/dameng324/LightProto |
| 测试目录 | `test/benchmark/csharp` |
| 调用 API | `Serializer.Serialize(IBufferWriter<byte>, T)`（复用 `ArrayBufferWriter`）/ `Serializer.Deserialize<T>(ReadOnlySpan<byte>)` |

## 实现说明

protobuf-net 风格 API 的新一代库：Roslyn 源生成器在编译期为每个 `[ProtoContract]` 生成 `IProtoReader/IProtoWriter`，无运行时反射/IL Emit，支持 Native AOT。项目宣称比 protobuf-net 快 20%–50%，定位接近 Go 生态的 vtprotobuf/fastpb。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes JSON decode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON encode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON decode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes Protobuf encode | 80,839 | 748.80 | 9,263 | 107,958.24 | 4,520 | N/A | 0.37× |
| AllTypes Protobuf decode | 80,839 | 684.38 | 8,466 | 118,120.51 | 525,976 | N/A | 0.59× |
| ValueTypes Protobuf encode | 59 | 2,773.36 | 47,006,075 | 21.27 | 0 | N/A | 0.22× |
| ValueTypes Protobuf decode | 59 | 1,427.24 | 24,190,484 | 41.34 | 96 | N/A | 0.36× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes Protobuf encode**：本库 748.80 MB/s，BaoHuLu (golang) 2,004.14 MB/s，本库为 BaoHuLu (golang) 的 **0.37×**。
- **AllTypes Protobuf decode**：本库 684.38 MB/s，BaoHuLu (golang) 1,155.44 MB/s，本库为 BaoHuLu (golang) 的 **0.59×**。
- **ValueTypes Protobuf encode**：本库 2,773.36 MB/s，BaoHuLu (golang) 12,887.72 MB/s，本库为 BaoHuLu (golang) 的 **0.22×**。
- **ValueTypes Protobuf decode**：本库 1,427.24 MB/s，BaoHuLu (golang) 3,951.77 MB/s，本库为 BaoHuLu (golang) 的 **0.36×**。

本库来自 `csharp/` 下的 BenchmarkDotNet 套件（.NET 10，Release），与 BaoHuLu (csharp) 在同一个项目、同一次运行中测量。口径与 C# 报告相同：编码尽量复用调用方的 buffer / writer，解码每次构造新对象。.NET 不提供分配次数，allocs/op 为 N/A；B/op 是 `MemoryDiagnoser` 统计的托管堆分配。MB/s 按 canonical 输入大小计算。C# 库之间的详细对比和分析见 C# 报告（`csharp/scripts/bench_report.py`）。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeStream` | 728.33 | 9,010 | 110,991.86 | 4,584 | N/A |
| `AllTypes_ProtobufEncodeToArray` | 587.06 | 7,262 | 137,702.59 | 87,672 | N/A |

- `AllTypes_ProtobufEncodeStream`：`Serializer.Serialize(Stream, T)`（复用 `MemoryStream`）。
- `AllTypes_ProtobufEncodeToArray`：`ToByteArray()` 扩展方法。

## C# 构建与测量方式

- 运行时：.NET 10.0.16 (10.0.16, 10.0.1626.57010)（RyuJIT），SDK 10.0.405，BenchmarkDotNet 0.15.8；`dotnet build -c Release`，项目见 `csharp/BaoHuLu.CSharpBench.csproj`（QiWa.Common 通过 `ProjectReference` 使用本地源码）。
- 计时：BenchmarkDotNet 每次 launch 是一个独立进程，launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms；ns/op 取所有 launch 全部实际迭代的中位数（每次 launch 的中位数见 results.json 的 `launch_medians_ns`）。
- B/op：`[MemoryDiagnoser]` 统计的托管堆分配字节数；.NET 不提供分配次数，allocs/op 记为 N/A。
- 正确性：运行前执行 `verify`：编码输出与 canonical 数据做语义比较（protobuf 用 Google.Protobuf 重新解码比较），解码按 benchmark 的复用方式（解码 → `Reset()`，3 轮）运行后 `Clone()` 再编码比较。

## 复现方式

```bash
cd test/benchmark
cd csharp && dotnet build -c Release
dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll verify LightProto
taskpolicy -t 0 -l 0 dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.LightProtoBenchmarks.*' --launchCount 3 --warmupCount 5 --iterationCount 10 --iterationTime 250
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
