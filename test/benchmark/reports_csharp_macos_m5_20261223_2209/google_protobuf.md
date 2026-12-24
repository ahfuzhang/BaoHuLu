# Google.Protobuf — C# 性能报告

[返回全局报告](global.md)

## 库信息

| 项目 | 值 |
|---|---|
| 库 | [Google.Protobuf](https://github.com/protocolbuffers/protobuf/tree/main/csharp) |
| 版本 | 3.37.1（Grpc.Tools 2.86.0 / protoc 生成） |
| 代码 | [`Libraries/GoogleProtobuf/`](../csharp/Libraries/GoogleProtobuf/) |
| 覆盖维度 | Protobuf + JSON（proto3 JSON 映射） |
| 测试 API | Protobuf：`CalculateSize()` + `WriteTo(Span<byte>)`（复用 byte[]）/ `Parser.ParseFrom(ReadOnlySpan<byte>)`；JSON：`JsonFormatter.Format(msg, TextWriter)`（UTF-8 `StreamWriter`）/ `JsonParser.Parse<T>(TextReader)` |
| 运行时 | .NET 10.0.15 (10.0.15, 10.0.1526.53008)，Apple M5 |
| BenchmarkDotNet | 0.15.8，launchCount=3, warmupCount=5, iterationCount=10, iterationTime=250ms |

## 实现方式

官方 C# 运行时。protoc 为每个 message 生成 `WriteTo`/`MergeFrom`/`CalculateSize`，基于 `ref struct` 的 `WriteContext`/`ParseContext` 直接读写 span；map 字段使用 `MapField<K,V>` + 预生成的 `MapField.Codec`。JSON 由 `JsonFormatter`/`JsonParser` 通过反射式描述符（`MessageDescriptor`/`FieldDescriptor.Accessor`）实现 proto3 JSON 映射，并经过 `TextWriter`/`TextReader`（UTF-16）。设置：保留 proto 字段名、枚举写整数。

## 结果（8 个核心维度）

MB/s 按 canonical payload 计算；ns/op 为 BenchmarkDotNet 中位数；B/op 为每次操作的托管堆分配字节数。

| 维度 | payload | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 279.40 | 2,179 | 458,956 | 503,560 | 58.468 | 0.000 | 0.22× |
| AllTypes JSON decode | 128,234 | 140.96 | 1,099 | 909,729 | 2,576,868 | 263.889 | 100.694 | 0.26× |
| ValueTypes JSON encode | 232 | 265.41 | 1,144,007 | 874.1 | 584 | 0.068 | 0.000 | 0.09× |
| ValueTypes JSON decode | 232 | 170.10 | 733,188 | 1,364 | 6,360 | 0.756 | 0.005 | 0.21× |
| AllTypes Protobuf encode | 80,839 | 654.72 | 8,099 | 123,471 | 2,288 | 0.000 | 0.000 | 0.66× |
| AllTypes Protobuf decode | 80,839 | 454.22 | 5,619 | 177,974 | 810,288 | 76.389 | 27.778 | 0.45× |
| ValueTypes Protobuf encode | 59 | 3,669.27 | 62,190,964 | 16.1 | 0 | 0.000 | 0.000 | 1.18× |
| ValueTypes Protobuf decode | 59 | 1,628.52 | 27,602,008 | 36.2 | 104 | 0.012 | 0.000 | 0.47× |

## 编码输出大小

由 `verify` 命令记录（语义均与 canonical 一致）。

| 维度 | 本库输出字节 | canonical 字节 | 差异 |
|---|---:|---:|---:|
| AllTypes JSON encode | 149,451 | 128,234 | +21,217 |
| ValueTypes JSON encode | 271 | 232 | +39 |
| AllTypes Protobuf encode | 80,717 | 80,839 | -122 |
| ValueTypes Protobuf encode | 59 | 59 | +0 |

## 附录变体

| 方法 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op |
|---|---:|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeToArray` | 642.26 | 7,945 | 125,867 | 83,096 | 9.500 | 0.000 |
| `AllTypes_JSONEncodeToString` | 275.07 | 2,145 | 466,190 | 1,108,989 | 136.029 | 90.074 |

`AllTypes_ProtobufEncodeToArray`：`ToByteArray()`；`AllTypes_JSONEncodeToString`：`JsonFormatter.Format(msg)`（UTF-16 字符串）。

## 性能分析

二进制：ValueTypes 编码最快（16.1 ns，且已包含 `CalculateSize()`），ValueTypes 解码 1,629 MB/s 排第 2；AllTypes 编码 655 MB/s、解码 454 MB/s，明显落后于 BaoHuLu——`MapField` 的每个 entry 都要通过泛型 codec 计算大小并写入，解码时每个 map entry/嵌套消息都新建对象（810 KB/op，是所有 protobuf 库中最多的）。注意它会省略 map entry 中值为 0 的 key，AllTypes 输出比 canonical 少 122 字节。

JSON（`JsonFormatter`/`JsonParser`）是所有库中最慢的（AllTypes 编码 279 MB/s、解码 141 MB/s，解码分配 2.6 MB/op）：基于描述符反射、字段值装箱、UTF-16 `TextWriter`/`TextReader`，并且严格实现 proto3 JSON 映射（64 位整数加引号、带空格的格式，输出 149 KB）。它的定位是正确性与互操作，而不是性能。

## 与 BaoHuLu 的比较

- **ValueTypes Protobuf encode**：本库 3,669.27 MB/s，BaoHuLu 3,096.65 MB/s，快 **1.18×**。
  - 差距约 3 ns（16.1 vs 19.1 ns；上一次运行 18.0 vs 19.9 ns，两边代码都没有改动）。改进 protobuf 编码模板前 BaoHuLu 慢 48%：tag 每次都经过通用 `WriteVarint`、`WriteFixed64` 逐字节写 8 次、每个 helper 都 `Extend` 检查容量；现在 BaoHuLu 与 protoc 生成的 `WriteTo` 做法相同（常量 tag 字节、fixed 字段一次小端写入、容量只检查一次）。剩下的差距原因本次没有测量。一个推测（未验证）：Google.Protobuf 的 `WriteContext` 是 `ref struct`，span 和写入位置可以留在寄存器中；BaoHuLu 通过 `ref RentedBuffer` 写入，每次写入都要读写 `buf.Data`/`buf.Length` 并做数组边界检查。在 AllTypes 上 BaoHuLu 快 1.52×。

原始数据：[`raw/google_protobuf.json`](raw/google_protobuf.json)、[`raw/google_protobuf.md`](raw/google_protobuf.md)
