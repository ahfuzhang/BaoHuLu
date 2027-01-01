# Google.Protobuf (csharp) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | Google.Protobuf (csharp) |
| 版本 | 3.37.1（Grpc.Tools 2.86.0 / protoc 生成） |
| 语言 | C# |
| 仓库 | https://github.com/protocolbuffers/protobuf/tree/main/csharp |
| 测试目录 | `test/benchmark/csharp/Libraries/GoogleProtobuf` |
| 调用 API | Protobuf：`CalculateSize()` + `WriteTo(Span<byte>)`（复用 byte[]）/ `Parser.ParseFrom(ReadOnlySpan<byte>)`；JSON：`JsonFormatter.Format(msg, TextWriter)`（UTF-8 `StreamWriter`）/ `JsonParser.Parse<T>(TextReader)`（proto3 JSON 映射） |

## 实现说明

官方 C# protobuf 运行时（Grpc.Tools 调用 protoc 从 `csharp/proto/bench_google.proto` 生成，与 `proto/bench.proto` 只差 `csharp_namespace`）。生成的 `WriteTo` / `MergeFrom` / `CalculateSize` 基于 `ref struct` 的 `WriteContext` / `ParseContext` 直接读写 span；map 字段为 `MapField<K,V>` + 预生成的 `MapField.Codec`。Protobuf 编码主指标为 `CalculateSize()` + `WriteTo(Span<byte>)` 写入复用的 byte[]（size 计算计入计时，与 Go 的 `MarshalAppend` 口径相同），`ToByteArray()` 在附录；解码为 `Parser.ParseFrom(ReadOnlySpan<byte>)`，C# 运行时没有 Clear/Reset，每次新建消息。它会省略 map entry 中值为 0 的 key（proto3 合法），AllTypes 输出比 canonical 少 122 字节。JSON 维度用官方 `JsonFormatter` / `JsonParser`（proto3 JSON 映射，基于描述符反射，经 UTF-16 `TextWriter` / `TextReader`；设置为保留 proto 字段名、枚举写整数）：它的输出不是 canonical JSON——64 位整数加引号、`:` / `,` 后带空格、`Child.child_id` 用 proto 字段名，AllTypes 输出约 149 KB；JSON 解码读的是它自己的输出，MB/s 仍按 canonical 大小计算。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 247.31 | 1,929 | 518,509.16 | 503,560 | N/A | 0.16× |
| AllTypes JSON decode | 128,234 | 135.34 | 1,055 | 947,460.28 | 2,576,868 | N/A | 0.18× |
| ValueTypes JSON encode | 232 | 270.58 | 1,166,314 | 857.40 | 584 | N/A | 0.10× |
| ValueTypes JSON decode | 232 | 171.10 | 737,508 | 1,355.92 | 6,360 | N/A | 0.06× |
| AllTypes Protobuf encode | 80,839 | 643.06 | 7,955 | 125,709.01 | 2,288 | N/A | 0.49× |
| AllTypes Protobuf decode | 80,839 | 452.52 | 5,598 | 178,643.28 | 810,288 | N/A | 0.42× |
| ValueTypes Protobuf encode | 59 | 3,410.28 | 57,801,408 | 17.30 | 0 | N/A | 0.28× |
| ValueTypes Protobuf decode | 59 | 1,579.01 | 26,762,844 | 37.37 | 104 | N/A | 0.58× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 247.31 MB/s，BaoHuLu (golang) 1,561.24 MB/s，本库为 BaoHuLu (golang) 的 **0.16×**。
- **AllTypes JSON decode**：本库 135.34 MB/s，BaoHuLu (golang) 763.45 MB/s，本库为 BaoHuLu (golang) 的 **0.18×**。
- **ValueTypes JSON encode**：本库 270.58 MB/s，BaoHuLu (golang) 2,722.05 MB/s，本库为 BaoHuLu (golang) 的 **0.10×**。
- **ValueTypes JSON decode**：本库 171.10 MB/s，BaoHuLu (golang) 2,737.14 MB/s，本库为 BaoHuLu (golang) 的 **0.06×**。
- **AllTypes Protobuf encode**：本库 643.06 MB/s，BaoHuLu (golang) 1,309.77 MB/s，本库为 BaoHuLu (golang) 的 **0.49×**。
- **AllTypes Protobuf decode**：本库 452.52 MB/s，BaoHuLu (golang) 1,077.54 MB/s，本库为 BaoHuLu (golang) 的 **0.42×**。
- **ValueTypes Protobuf encode**：本库 3,410.28 MB/s，BaoHuLu (golang) 11,982.13 MB/s，本库为 BaoHuLu (golang) 的 **0.28×**。
- **ValueTypes Protobuf decode**：本库 1,579.01 MB/s，BaoHuLu (golang) 2,730.22 MB/s，本库为 BaoHuLu (golang) 的 **0.58×**。

Protobuf：AllTypes 编码 / 解码为 BaoHuLu (golang) 的 0.49× / 0.42×（BaoHuLu (csharp) 为 1.60× / 0.91×）：`MapField` 的每个 entry 都要经泛型 codec 计算大小并写入，解码时每个 map entry / 嵌套消息都新建对象（810 KB/op）。ValueTypes 编码 17.3 ns/op（含 `CalculateSize()`）、解码 37.4 ns/op；protoc 生成的写入代码用常量 tag 字节和 1 字节 varint 快路径，但写入位置 `state.position` 经 `ref` 保存在内存中，每写一个字节都要 load/store 一次。JSON（`JsonFormatter` / `JsonParser`）是本报告中最慢的 C# JSON 实现：AllTypes 编码 / 解码为 BaoHuLu (golang) 的 0.16× / 0.18×，解码分配 2577 KB/op——描述符反射、字段值装箱、UTF-16 管线，并严格实现 proto3 JSON 映射；它的定位是互操作而不是性能。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeToString` | 303.14 | 2,364 | 423,015.81 | 1,108,989 | N/A |
| `AllTypes_ProtobufEncodeToArray` | 641.16 | 7,931 | 126,081.72 | 83,096 | N/A |

- `AllTypes_JSONEncodeToString`：`JsonFormatter.Format(msg)`（输出 UTF-16 `string`）。
- `AllTypes_ProtobufEncodeToArray`：`ToByteArray()`（分配版）。

## C# 构建与测量方式

- 运行时：.NET 10.0.15 (10.0.15, 10.0.1526.53008)（RyuJIT），SDK 10.0.404，BenchmarkDotNet 0.15.8；`dotnet build -c Release`，项目见 `csharp/BaoHuLu.CSharpBench.csproj`。所有 C# 库在同一个项目中，benchmark 类为 `GoogleProtobufBenchmarks`。
- 计时：BenchmarkDotNet 每次 launch 是一个独立进程，launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms；ns/op 取所有 launch 全部实际迭代的中位数（每次 launch 的中位数见 results.json 的 `launch_medians_ns`）。
- B/op：`[MemoryDiagnoser]` 统计的托管堆分配字节数；.NET 不提供分配次数，allocs/op 记为 N/A。
- 正确性：运行前执行 `verify`：protobuf 编码输出用 Google.Protobuf 解析后与 canonical 消息 `Equals`，解码结果与 canonical 消息 `Equals`；JSON 编码输出（复用 writer）与一次性 `Format()` 的输出语义相等，ValueTypes 还与 canonical JSON 语义相等（AllTypes 因 `child_id` 字段名不同而不比较 canonical），JSON 解码结果与 canonical 消息 `Equals`。本库实际输出：AllTypes_JSONEncode 149,451 字节，AllTypes_ProtobufEncode 80,717 字节，ValueTypes_JSONEncode 271 字节，ValueTypes_ProtobufEncode 59 字节（MB/s 按 canonical 大小计算）。

## 复现方式

```bash
cd test/benchmark
cd csharp && dotnet build -c Release
dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll verify GoogleProtobuf
taskpolicy -t 0 -l 0 dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.GoogleProtobufBenchmarks.*' --launchCount 3 --warmupCount 5 --iterationCount 10 --iterationTime 250
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
