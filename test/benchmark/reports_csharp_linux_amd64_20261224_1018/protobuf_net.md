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
| 运行时 | .NET 10.0.11 (10.0.11, 10.0.1126.37416)，Intel Core Ultra 7 265KF |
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
| AllTypes Protobuf encode | 80,839 | 580.78 | 7,184 | 139,190 | 1,720 | 0.000 | 0.000 | 0.39× |
| AllTypes Protobuf decode | 80,839 | 298.85 | 3,697 | 270,504 | 523,816 | 32.839 | 19.068 | 0.42× |
| ValueTypes Protobuf encode | 59 | 508.32 | 8,615,573 | 116.1 | 0 | 0.000 | 0.000 | 0.07× |
| ValueTypes Protobuf decode | 59 | 314.99 | 5,338,811 | 187.3 | 104 | 0.006 | 0.000 | 0.16× |

## 编码输出大小

由 `verify` 命令记录（语义均与 canonical 一致）。

| 维度 | 本库输出字节 | canonical 字节 | 差异 |
|---|---:|---:|---:|
| AllTypes Protobuf encode | 80,717 | 80,839 | -122 |
| ValueTypes Protobuf encode | 59 | 59 | +0 |

## 附录变体

| 方法 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op |
|---|---:|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeBufferWriter` | 272.55 | 3,372 | 296,601 | 31,320 | 1.175 | 0.000 |

`AllTypes_ProtobufEncodeBufferWriter`：`Serializer.Serialize(IBufferWriter<byte>, T)`（复用 `ArrayBufferWriter`），AllTypes 上约慢 2 倍；ValueTypes（无子消息）上反而略快（约 83 ns vs 92 ns，见首轮运行），主指标统一使用 Stream API。

## 性能分析

> 注意：本节文字来自 `scripts/libraries.py` 的固定文本，按 macOS M5 那次运行写成，其中的具体数字不代表本次 Linux + amd64 运行；本机数据以上方表格和 [全局报告](global.md) 为准。

使用 Stream API 时 AllTypes 编码 721 MB/s，是 protobuf 库中的第 2（BaoHuLu 是它的 2.87×）；但 `IBufferWriter` API 慢一倍（226 µs），因为 buffer-writer 模式不能回填长度前缀，每个子消息都要先测量一遍。小消息上固定开销高：ValueTypes 编码 91 ns、解码 117 ns，只有 BaoHuLu 的 7% / 16%。AllTypes 解码 431 MB/s，与 Google.Protobuf 接近。

## 与 BaoHuLu 的比较

在本库支持的所有维度上，BaoHuLu 都更快。

原始数据：[`raw/protobuf_net.json`](raw/protobuf_net.json)、[`raw/protobuf_net.md`](raw/protobuf_net.md)
