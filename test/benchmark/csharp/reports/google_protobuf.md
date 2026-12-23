# Google.Protobuf — C# 性能报告

[返回全局报告](global.md)

## 库信息

| 项目 | 值 |
|---|---|
| 库 | [Google.Protobuf](https://github.com/protocolbuffers/protobuf/tree/main/csharp) |
| 版本 | 3.37.1（Grpc.Tools 2.86.0 / protoc 生成） |
| 代码 | [`Libraries/GoogleProtobuf/`](../Libraries/GoogleProtobuf/) |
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
| AllTypes JSON encode | 128,234 | 249.48 | 1,946 | 513,999 | 503,560 | 58.824 | 0.000 | 0.26× |
| AllTypes JSON decode | 128,234 | 137.36 | 1,071 | 933,548 | 2,576,870 | 262.500 | 87.500 | 0.25× |
| ValueTypes JSON encode | 232 | 272.48 | 1,174,482 | 851.4 | 584 | 0.069 | 0.000 | 0.20× |
| ValueTypes JSON decode | 232 | 168.75 | 727,365 | 1,375 | 6,360 | 0.756 | 0.005 | 0.21× |
| AllTypes Protobuf encode | 80,839 | 651.74 | 8,062 | 124,036 | 2,288 | 0.000 | 0.000 | 0.70× |
| AllTypes Protobuf decode | 80,839 | 444.03 | 5,493 | 182,056 | 810,288 | 81.178 | 33.764 | 0.45× |
| ValueTypes Protobuf encode | 59 | 3,310.62 | 56,112,197 | 17.8 | 0 | 0.000 | 0.000 | 1.48× |
| ValueTypes Protobuf decode | 59 | 1,551.61 | 26,298,521 | 38.0 | 104 | 0.012 | 0.000 | 0.53× |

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
| `AllTypes_ProtobufEncodeToArray` | 622.40 | 7,699 | 129,883 | 83,096 | 9.734 | 0.000 |
| `AllTypes_JSONEncodeToString` | 270.17 | 2,107 | 474,646 | 1,108,988 | 134.470 | 89.015 |

`AllTypes_ProtobufEncodeToArray`：`ToByteArray()`；`AllTypes_JSONEncodeToString`：`JsonFormatter.Format(msg)`（UTF-16 字符串）。

## 性能分析

二进制：ValueTypes 编码最快（17.8 ns，且已包含 `CalculateSize()`），ValueTypes 解码 1,552 MB/s 排第 2；AllTypes 编码 652 MB/s、解码 444 MB/s，明显落后于 BaoHuLu——`MapField` 的每个 entry 都要通过泛型 codec 计算大小并写入，解码时每个 map entry/嵌套消息都新建对象（810 KB/op，是所有 protobuf 库中最多的）。注意它会省略 map entry 中值为 0 的 key，AllTypes 输出比 canonical 少 122 字节。

JSON（`JsonFormatter`/`JsonParser`）是所有库中最慢的（AllTypes 编码 250 MB/s、解码 137 MB/s，解码分配 2.6 MB/op）：基于描述符反射、字段值装箱、UTF-16 `TextWriter`/`TextReader`，并且严格实现 proto3 JSON 映射（64 位整数加引号、带空格的格式，输出 149 KB）。它的定位是正确性与互操作，而不是性能。

## 与 BaoHuLu 的比较

- **ValueTypes Protobuf encode**：本库 3,310.62 MB/s，BaoHuLu 2,231.48 MB/s，快 **1.48×**。
  - protoc 生成的 `WriteTo` 对每个字段调用 `WriteRawTag(常量字节)` 写入预先计算好的 tag，fixed64/double 用一次 8 字节小端写入，`WriteContext` 在 `ref struct` 中持有 span，只在剩余空间不足时才走慢路径。BaoHuLu 的 `ToProtobuf` 每个字段调用两次 helper（`WriteTag` + 值），tag 每次都经过通用 `WriteVarint`（长度计算 + switch），`WriteFixed64` 逐字节写 8 次，且每次 helper 都 `Extend` 检查容量。59 字节、14 个字段的消息上这些固定开销决定了结果；在 AllTypes 上 BaoHuLu 反而快 1.42×。

原始数据：[`raw/google_protobuf.json`](raw/google_protobuf.json)、[`raw/google_protobuf.md`](raw/google_protobuf.md)
