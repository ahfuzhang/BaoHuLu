# LightProto — C# 性能报告

[返回全局报告](global.md)

## 库信息

| 项目 | 值 |
|---|---|
| 库 | [LightProto](https://github.com/dameng324/LightProto) |
| 版本 | 1.4.1（lightproto-gen 0.3.0 生成） |
| 代码 | [`Libraries/LightProto/`](../Libraries/LightProto/) |
| 覆盖维度 | Protobuf |
| 测试 API | `Serializer.Serialize(IBufferWriter<byte>, T)`（复用 `ArrayBufferWriter`）/ `Serializer.Deserialize<T>(ReadOnlySpan<byte>)` |
| 运行时 | .NET 10.0.15 (10.0.15, 10.0.1526.53008)，Apple M5 |
| BenchmarkDotNet | 0.15.8，launchCount=3, warmupCount=5, iterationCount=10, iterationTime=250ms |

## 实现方式

protobuf-net 风格 API 的新一代库：Roslyn 源生成器在编译期为每个 `[ProtoContract]` 生成 `IProtoReader/IProtoWriter`，无运行时反射/IL Emit，支持 Native AOT。项目宣称比 protobuf-net 快 20%–50%，定位接近 Go 生态的 vtprotobuf/fastpb。

## 结果（8 个核心维度）

MB/s 按 canonical payload 计算；ns/op 为 BenchmarkDotNet 中位数；B/op 为每次操作的托管堆分配字节数。

| 维度 | payload | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | — | — | — | — | — | — | 不支持 |
| AllTypes JSON decode | 128,234 | — | — | — | — | — | — | 不支持 |
| ValueTypes JSON encode | 232 | — | — | — | — | — | — | 不支持 |
| ValueTypes JSON decode | 232 | — | — | — | — | — | — | 不支持 |
| AllTypes Protobuf encode | 80,839 | 671.58 | 8,308 | 120,372 | 4,520 | 0.484 | 0.000 | 0.72× |
| AllTypes Protobuf decode | 80,839 | 638.56 | 7,899 | 126,596 | 525,976 | 62.500 | 18.955 | 0.65× |
| ValueTypes Protobuf encode | 59 | 2,409.82 | 40,844,340 | 24.5 | 0 | 0.000 | 0.000 | 1.08× |
| ValueTypes Protobuf decode | 59 | 1,325.49 | 22,465,873 | 44.5 | 96 | 0.011 | 0.000 | 0.45× |

## 编码输出大小

由 `verify` 命令记录（语义均与 canonical 一致）。

| 维度 | 本库输出字节 | canonical 字节 | 差异 |
|---|---:|---:|---:|
| AllTypes Protobuf encode | 80,839 | 80,839 | +0 |
| ValueTypes Protobuf encode | 59 | 59 | +0 |

## 附录变体

| 方法 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op |
|---|---:|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeStream` | 676.17 | 8,364 | 119,554 | 4,584 | 0.481 | 0.000 |
| `AllTypes_ProtobufEncodeToArray` | 542.21 | 6,707 | 149,091 | 87,672 | 10.024 | 1.179 |

`AllTypes_ProtobufEncodeStream`：`Serializer.Serialize(Stream, T)`（复用 `MemoryStream`）；`AllTypes_ProtobufEncodeToArray`：`ToByteArray()` 扩展方法。

## 性能分析

源生成的序列化器使它在 protobuf-net 风格的 API 中最快：AllTypes 解码 640 MB/s（protobuf 第 2），ValueTypes 编码 24 ns（略快于 BaoHuLu）。AllTypes 编码 672 MB/s，Stream 与 `IBufferWriter` 两种 API 几乎相同；解码每次新建对象，分配 526 KB。

## 与 BaoHuLu 的比较

- **ValueTypes Protobuf encode**：本库 2,409.82 MB/s，BaoHuLu 2,231.48 MB/s，快 **1.08×**。
  - 与 Google.Protobuf 相同的原因：源生成的 writer 使用预计算 tag 和整块写入 fixed 字段，而 BaoHuLu 的 tag 走通用 varint、fixed64 逐字节写入、每个 helper 都检查容量。差距很小（24.5 vs 26.4 ns），在 AllTypes 上 BaoHuLu 快 1.38×。

原始数据：[`raw/lightproto.json`](raw/lightproto.json)、[`raw/lightproto.md`](raw/lightproto.md)
