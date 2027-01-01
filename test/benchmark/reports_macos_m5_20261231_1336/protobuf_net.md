# protobuf-net (csharp) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | protobuf-net (csharp) |
| 版本 | 3.4.68（protobuf-net.BuildTools 3.3.8 生成） |
| 语言 | C# |
| 仓库 | https://github.com/protobuf-net/protobuf-net |
| 测试目录 | `test/benchmark/csharp/Libraries/ProtobufNet` |
| 调用 API | `Serializer.Serialize(Stream, T)`（复用 `MemoryStream`）/ `Serializer.Deserialize<T>(ReadOnlySpan<byte>)` |

## 实现说明

最流行的 code-first protobuf 库（v3）。类型由 protobuf-net.BuildTools 源生成器从 `csharp/proto/bench_pbnet.proto` 生成（带 `[ProtoContract]` / `[ProtoMember]`），序列化逻辑由 `RuntimeTypeModel` 在运行时通过 IL Emit 生成。编码主指标为 `Serializer.Serialize(Stream, T)` 写入复用的 `MemoryStream`（子消息先写入内部缓冲再回填长度前缀）；`IBufferWriter` 版本不能回填，只能对每个长度前缀的子消息先完整测量一遍长度再写入，放在附录。解码为 `Serializer.Deserialize<T>(ReadOnlySpan<byte>)`，每次新建对象。与 Google.Protobuf 一样省略 map entry 中值为 0 的 key（AllTypes 少 122 字节）。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes JSON decode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON encode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON decode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes Protobuf encode | 80,839 | 717.01 | 8,870 | 112,744.06 | 1,720 | N/A | 0.55× |
| AllTypes Protobuf decode | 80,839 | 417.77 | 5,168 | 193,501.25 | 523,816 | N/A | 0.39× |
| ValueTypes Protobuf encode | 59 | 646.99 | 10,965,875 | 91.19 | 0 | N/A | 0.05× |
| ValueTypes Protobuf decode | 59 | 504.90 | 8,557,616 | 116.85 | 104 | N/A | 0.18× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes Protobuf encode**：本库 717.01 MB/s，BaoHuLu (golang) 1,309.77 MB/s，本库为 BaoHuLu (golang) 的 **0.55×**。
- **AllTypes Protobuf decode**：本库 417.77 MB/s，BaoHuLu (golang) 1,077.54 MB/s，本库为 BaoHuLu (golang) 的 **0.39×**。
- **ValueTypes Protobuf encode**：本库 646.99 MB/s，BaoHuLu (golang) 11,982.13 MB/s，本库为 BaoHuLu (golang) 的 **0.05×**。
- **ValueTypes Protobuf decode**：本库 504.90 MB/s，BaoHuLu (golang) 2,730.22 MB/s，本库为 BaoHuLu (golang) 的 **0.18×**。

AllTypes 编码为 BaoHuLu (golang) 的 0.55×；附录中 `IBufferWriter` 版本为 227,681.7 ns/op（主指标 112,744.1 ns/op），因为每个子消息都要先测量一遍。AllTypes 解码为 0.39×（524 KB/op）。小消息上固定开销高：ValueTypes 编码 91.2 ns/op、解码 116.9 ns/op（BaoHuLu (golang) 4.9 / 21.6 ns/op）。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeBufferWriter` | 355.05 | 4,392 | 227,681.74 | 31,320 | N/A |

- `AllTypes_ProtobufEncodeBufferWriter`：`Serializer.Serialize(IBufferWriter<byte>, T)`（复用 `ArrayBufferWriter`）：不能回填长度前缀，每个子消息先测量一遍再写入。

## C# 构建与测量方式

- 运行时：.NET 10.0.15 (10.0.15, 10.0.1526.53008)（RyuJIT），SDK 10.0.404，BenchmarkDotNet 0.15.8；`dotnet build -c Release`，项目见 `csharp/BaoHuLu.CSharpBench.csproj`。所有 C# 库在同一个项目中，benchmark 类为 `ProtobufNetBenchmarks`。
- 计时：BenchmarkDotNet 每次 launch 是一个独立进程，launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms；ns/op 取所有 launch 全部实际迭代的中位数（每次 launch 的中位数见 results.json 的 `launch_medians_ns`）。
- B/op：`[MemoryDiagnoser]` 统计的托管堆分配字节数；.NET 不提供分配次数，allocs/op 记为 N/A。
- 正确性：运行前执行 `verify`：编码输出用 Google.Protobuf 解析后与 canonical 消息 `Equals`；解码结果由本库重新编码后同样比较；解码连续执行 3 次。本库实际输出：AllTypes_ProtobufEncode 80,717 字节，ValueTypes_ProtobufEncode 59 字节（MB/s 按 canonical 大小计算）。

## 复现方式

```bash
cd test/benchmark
cd csharp && dotnet build -c Release
dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll verify ProtobufNet
taskpolicy -t 0 -l 0 dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.ProtobufNetBenchmarks.*' --launchCount 3 --warmupCount 5 --iterationCount 10 --iterationTime 250
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
