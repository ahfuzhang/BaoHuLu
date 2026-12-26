# protobuf-net — C# 性能报告

[返回全局报告](global.md)

## 库信息

| 项目 | 值 |
|---|---|
| 库 | [protobuf-net](https://github.com/protobuf-net/protobuf-net) |
| 版本 | 3.4.68（protobuf-net.BuildTools 3.3.8 生成） |
| 代码 | [`Libraries/ProtobufNet/`](../csharp/Libraries/ProtobufNet/) |
| 覆盖维度 | Protobuf |
| 测试 API | `Serializer.Serialize(Stream, T)`（复用 `MemoryStream`）/ `Serializer.Deserialize<T>(ReadOnlySpan<byte>)` |
| 运行时 | .NET 10.0.15 (10.0.15, 10.0.1526.53008)，Apple M5 |
| BenchmarkDotNet | 0.15.8，launchCount=3, warmupCount=5, iterationCount=10, iterationTime=250ms |

## 实现方式

最流行的 code-first protobuf 库。类型由 BuildTools 源生成器根据 `proto/bench_pbnet.proto` 生成（带 `[ProtoContract]`/`[ProtoMember]`），序列化逻辑由 `RuntimeTypeModel` 在运行时通过 IL Emit 生成。写 Stream 时子消息先写入内部缓冲再回填长度前缀；写 `IBufferWriter` 时无法回填，只能对每个长度前缀的子消息先完整测量一遍长度再写入（嵌套越深重复测量越多）。

## 结果（8 个核心维度）

MB/s 按 canonical payload 计算；ns/op 为 BenchmarkDotNet 中位数；B/op 为每次操作的托管堆分配字节数。

| 维度 | payload | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | — | — | — | — | — | — | 不支持 |
| AllTypes JSON decode | 128,234 | — | — | — | — | — | — | 不支持 |
| ValueTypes JSON encode | 232 | — | — | — | — | — | — | 不支持 |
| ValueTypes JSON decode | 232 | — | — | — | — | — | — | 不支持 |
| AllTypes Protobuf encode | 80,839 | 725.79 | 8,978 | 111,381 | 1,720 | 0.000 | 0.000 | 0.35× |
| AllTypes Protobuf decode | 80,839 | 423.18 | 5,235 | 191,030 | 523,816 | 61.738 | 22.866 | 0.42× |
| ValueTypes Protobuf encode | 59 | 627.19 | 10,630,373 | 94.1 | 0 | 0.000 | 0.000 | 0.07× |
| ValueTypes Protobuf decode | 59 | 507.10 | 8,594,907 | 116.3 | 104 | 0.012 | 0.000 | 0.15× |

## 编码输出大小

由 `verify` 命令记录（语义均与 canonical 一致）。

| 维度 | 本库输出字节 | canonical 字节 | 差异 |
|---|---:|---:|---:|
| AllTypes Protobuf encode | 80,717 | 80,839 | -122 |
| ValueTypes Protobuf encode | 59 | 59 | +0 |

## 附录变体

| 方法 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op |
|---|---:|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeBufferWriter` | 363.94 | 4,502 | 222,124 | 31,320 | 3.552 | 0.000 |

`AllTypes_ProtobufEncodeBufferWriter`：`Serializer.Serialize(IBufferWriter<byte>, T)`（复用 `ArrayBufferWriter`），AllTypes 上约慢 2 倍（214 µs vs 107 µs），主指标统一使用 Stream API。

## 性能分析

使用 Stream API 时 AllTypes 编码 754 MB/s，是 protobuf 库中的第 2（BaoHuLu 是它的 2.98×）；但 `IBufferWriter` API 慢一倍（214 µs），因为 buffer-writer 模式不能回填长度前缀，每个子消息都要先测量一遍。小消息上固定开销高：ValueTypes 编码 87.4 ns、解码 114.0 ns，吞吐只有 BaoHuLu 的 7% / 14%。AllTypes 解码 447 MB/s，低于 Google.Protobuf（486 MB/s）。

## 与 BaoHuLu 的比较

在本库支持的所有维度上，BaoHuLu 都更快。

原始数据：[`raw/protobuf_net.json`](raw/protobuf_net.json)、[`raw/protobuf_net.md`](raw/protobuf_net.md)
