# LightProto — C# 性能报告

[返回全局报告](global.md)

## 库信息

| 项目 | 值 |
|---|---|
| 库 | [LightProto](https://github.com/dameng324/LightProto) |
| 版本 | 1.4.1（lightproto-gen 0.3.0 生成） |
| 代码 | [`Libraries/LightProto/`](../csharp/Libraries/LightProto/) |
| 覆盖维度 | Protobuf |
| 测试 API | `Serializer.Serialize(IBufferWriter<byte>, T)`（复用 `ArrayBufferWriter`）/ `Serializer.Deserialize<T>(ReadOnlySpan<byte>)` |
| 运行时 | .NET 10.0.11 (10.0.11, 10.0.1126.37416)，Intel Core Ultra 7 265KF |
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
| AllTypes Protobuf encode | 80,839 | 704.99 | 8,721 | 114,668 | 4,520 | 0.000 | 0.000 | 0.47× |
| AllTypes Protobuf decode | 80,839 | 508.69 | 6,293 | 158,917 | 525,976 | 33.460 | 14.520 | 0.72× |
| ValueTypes Protobuf encode | 59 | 2,837.90 | 48,100,031 | 20.8 | 0 | 0.000 | 0.000 | 0.38× |
| ValueTypes Protobuf decode | 59 | 1,105.32 | 18,734,191 | 53.4 | 96 | 0.006 | 0.000 | 0.56× |

## 编码输出大小

由 `verify` 命令记录（语义均与 canonical 一致）。

| 维度 | 本库输出字节 | canonical 字节 | 差异 |
|---|---:|---:|---:|
| AllTypes Protobuf encode | 80,839 | 80,839 | +0 |
| ValueTypes Protobuf encode | 59 | 59 | +0 |

## 附录变体

| 方法 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op |
|---|---:|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeStream` | 701.92 | 8,683 | 115,168 | 4,584 | 0.000 | 0.000 |
| `AllTypes_ProtobufEncodeToArray` | 533.82 | 6,603 | 151,436 | 87,672 | 5.383 | 0.598 |

`AllTypes_ProtobufEncodeStream`：`Serializer.Serialize(Stream, T)`（复用 `MemoryStream`）；`AllTypes_ProtobufEncodeToArray`：`ToByteArray()` 扩展方法。

## 性能分析

> 注意：本节文字来自 `scripts/libraries.py` 的固定文本，按 macOS M5 那次运行写成，其中的具体数字不代表本次 Linux + amd64 运行；本机数据以上方表格和 [全局报告](global.md) 为准。

源生成的序列化器使它在 protobuf-net 风格的 API 中最快：AllTypes 解码 646 MB/s（protobuf 第 2），ValueTypes 编码 24.4 ns（BaoHuLu 快 3.62×）。AllTypes 编码 657 MB/s，Stream 与 `IBufferWriter` 两种 API 几乎相同；解码每次新建对象，分配 526 KB。

## 与 BaoHuLu 的比较

在本库支持的所有维度上，BaoHuLu 都更快。

原始数据：[`raw/lightproto.json`](raw/lightproto.json)、[`raw/lightproto.md`](raw/lightproto.md)
