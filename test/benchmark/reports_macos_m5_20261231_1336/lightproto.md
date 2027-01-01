# LightProto (csharp) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | LightProto (csharp) |
| 版本 | 1.4.1（lightproto-gen 0.3.0 生成） |
| 语言 | C# |
| 仓库 | https://github.com/dameng324/LightProto |
| 测试目录 | `test/benchmark/csharp/Libraries/LightProto` |
| 调用 API | `Serializer.Serialize(IBufferWriter<byte>, T)`（复用 `ArrayBufferWriter`）/ `Serializer.Deserialize<T>(ReadOnlySpan<byte>)` |

## 实现说明

protobuf-net 风格 API 的新一代库：Roslyn 源生成器在编译期为每个 `[ProtoContract]` 生成 reader/writer，无运行时反射 / IL Emit，支持 Native AOT（契约 `csharp/gen/lightproto/bench.g.cs` 由 lightproto-gen 从 `proto/bench.proto` 生成），定位接近 Go 生态的 vtprotobuf / fastpb。编码主指标为 `Serializer.Serialize(IBufferWriter<byte>, T)` 写入复用的 `ArrayBufferWriter`，Stream 版本与分配版 `ToByteArray()` 在附录；解码为 `Serializer.Deserialize<T>(ReadOnlySpan<byte>)`，每次新建对象。输出与 canonical 等长。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes JSON decode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON encode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON decode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes Protobuf encode | 80,839 | 681.41 | 8,429 | 118,635.42 | 4,520 | N/A | 0.52× |
| AllTypes Protobuf decode | 80,839 | 648.50 | 8,022 | 124,654.64 | 525,976 | N/A | 0.60× |
| ValueTypes Protobuf encode | 59 | 2,411.48 | 40,872,462 | 24.47 | 0 | N/A | 0.20× |
| ValueTypes Protobuf decode | 59 | 1,324.83 | 22,454,811 | 44.53 | 96 | N/A | 0.49× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes Protobuf encode**：本库 681.41 MB/s，BaoHuLu (golang) 1,309.77 MB/s，本库为 BaoHuLu (golang) 的 **0.52×**。
- **AllTypes Protobuf decode**：本库 648.50 MB/s，BaoHuLu (golang) 1,077.54 MB/s，本库为 BaoHuLu (golang) 的 **0.60×**。
- **ValueTypes Protobuf encode**：本库 2,411.48 MB/s，BaoHuLu (golang) 11,982.13 MB/s，本库为 BaoHuLu (golang) 的 **0.20×**。
- **ValueTypes Protobuf decode**：本库 1,324.83 MB/s，BaoHuLu (golang) 2,730.22 MB/s，本库为 BaoHuLu (golang) 的 **0.49×**。

C# 第三方 protobuf 库中 AllTypes 解码最快：为 BaoHuLu (golang) 的 0.60×（Google.Protobuf 0.42×、protobuf-net 0.39×），每次新建对象、分配 526 KB/op。AllTypes 编码为 0.52×，Stream 版本（附录）为 121,666.8 ns/op。ValueTypes 编码 24.5 ns/op、解码 44.5 ns/op，固定开销低于 protobuf-net。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeStream` | 664.43 | 8,219 | 121,666.76 | 4,584 | N/A |
| `AllTypes_ProtobufEncodeToArray` | 551.43 | 6,821 | 146,597.86 | 87,672 | N/A |

- `AllTypes_ProtobufEncodeStream`：`Serializer.Serialize(Stream, T)`（复用 `MemoryStream`）。
- `AllTypes_ProtobufEncodeToArray`：`ToByteArray()` 扩展方法（分配版）。

## C# 构建与测量方式

- 运行时：.NET 10.0.15 (10.0.15, 10.0.1526.53008)（RyuJIT），SDK 10.0.404，BenchmarkDotNet 0.15.8；`dotnet build -c Release`，项目见 `csharp/BaoHuLu.CSharpBench.csproj`。所有 C# 库在同一个项目中，benchmark 类为 `LightProtoBenchmarks`。
- 计时：BenchmarkDotNet 每次 launch 是一个独立进程，launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms；ns/op 取所有 launch 全部实际迭代的中位数（每次 launch 的中位数见 results.json 的 `launch_medians_ns`）。
- B/op：`[MemoryDiagnoser]` 统计的托管堆分配字节数；.NET 不提供分配次数，allocs/op 记为 N/A。
- 正确性：运行前执行 `verify`：编码输出用 Google.Protobuf 解析后与 canonical 消息 `Equals`；解码结果由本库重新编码后同样比较；解码连续执行 3 次。本库实际输出：AllTypes_ProtobufEncode 80,839 字节，ValueTypes_ProtobufEncode 59 字节（MB/s 按 canonical 大小计算）。

## 复现方式

```bash
cd test/benchmark
cd csharp && dotnet build -c Release
dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll verify LightProto
taskpolicy -t 0 -l 0 dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.LightProtoBenchmarks.*' --launchCount 3 --warmupCount 5 --iterationCount 10 --iterationTime 250
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
