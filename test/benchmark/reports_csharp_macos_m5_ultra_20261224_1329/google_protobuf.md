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
| 运行时 | .NET 10.0.16 (10.0.16, 10.0.1626.57010)，Apple M5 Ultra |
| BenchmarkDotNet | 0.15.8，launchCount=3, warmupCount=5, iterationCount=10, iterationTime=250ms |

## 实现方式

官方 C# 运行时。protoc 为每个 message 生成 `WriteTo`/`MergeFrom`/`CalculateSize`，基于 `ref struct` 的 `WriteContext`/`ParseContext` 直接读写 span；map 字段使用 `MapField<K,V>` + 预生成的 `MapField.Codec`。JSON 由 `JsonFormatter`/`JsonParser` 通过反射式描述符（`MessageDescriptor`/`FieldDescriptor.Accessor`）实现 proto3 JSON 映射，并经过 `TextWriter`/`TextReader`（UTF-16）。设置：保留 proto 字段名、枚举写整数。

## 结果（8 个核心维度）

MB/s 按 canonical payload 计算；ns/op 为 BenchmarkDotNet 中位数；B/op 为每次操作的托管堆分配字节数。

| 维度 | payload | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 268.85 | 2,097 | 476,978 | 503,560 | 58.824 | 0.000 | 0.20× |
| AllTypes JSON decode | 128,234 | 148.31 | 1,157 | 864,652 | 2,576,868 | 250.000 | 109.375 | 0.26× |
| ValueTypes JSON encode | 232 | 292.70 | 1,261,625 | 792.6 | 584 | 0.068 | 0.000 | 0.09× |
| ValueTypes JSON decode | 232 | 174.57 | 752,466 | 1,329 | 6,360 | 0.756 | 0.005 | 0.21× |
| AllTypes Protobuf encode | 80,839 | 705.76 | 8,730 | 114,542 | 2,288 | 0.000 | 0.000 | 0.31× |
| AllTypes Protobuf decode | 80,839 | 486.37 | 6,017 | 166,207 | 810,288 | 79.545 | 28.409 | 0.46× |
| ValueTypes Protobuf encode | 59 | 3,583.86 | 60,743,362 | 16.5 | 0 | 0.000 | 0.000 | 0.38× |
| ValueTypes Protobuf decode | 59 | 1,581.89 | 26,811,763 | 37.3 | 104 | 0.012 | 0.000 | 0.44× |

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
| `AllTypes_ProtobufEncodeToArray` | 699.66 | 8,655 | 115,541 | 83,096 | 9.722 | 0.000 |
| `AllTypes_JSONEncodeToString` | 294.22 | 2,294 | 435,850 | 1,108,989 | 135.417 | 90.278 |

`AllTypes_ProtobufEncodeToArray`：`ToByteArray()`；`AllTypes_JSONEncodeToString`：`JsonFormatter.Format(msg)`（UTF-16 字符串）。

## 性能分析

二进制：ValueTypes 编码 16.46 ns（已包含 `CalculateSize()`，单独测量只有约 1.1 ns）排第 2，ValueTypes 解码 1,582 MB/s 排第 2。BaoHuLu 改进 protobuf 编码模板后 ValueTypes 编码从 19.1 ns 降到 6.29 ns（本次 Google.Protobuf 为 16.46 ns）：protoc 生成的 `InternalWriteTo` 用常量 tag 字节、1 字节 varint 快路径和一次 8 字节小端写入，慢路径都是 `NoInlining`；但它的写入位置 `state.position` 同样经由 `ref` 保存在内存中，每写一个字节都要 load/store 一次，这正是 BaoHuLu 改用局部游标后超过它的地方。AllTypes 编码 706 MB/s、解码 486 MB/s，明显落后于 BaoHuLu——`MapField` 的每个 entry 都要通过泛型 codec 计算大小并写入，解码时每个 map entry/嵌套消息都新建对象（810 KB/op，是所有 protobuf 库中最多的）。注意它会省略 map entry 中值为 0 的 key，AllTypes 输出比 canonical 少 122 字节。

JSON（`JsonFormatter`/`JsonParser`）是所有库中最慢的（AllTypes 编码 269 MB/s、解码 148 MB/s，解码分配 2.58 MB/op）：基于描述符反射、字段值装箱、UTF-16 `TextWriter`/`TextReader`，并且严格实现 proto3 JSON 映射（64 位整数加引号、带空格的格式，输出 149 KB）。它的定位是正确性与互操作，而不是性能。

## 与 BaoHuLu 的比较

在本库支持的所有维度上，BaoHuLu 都更快。

原始数据：[`raw/google_protobuf.json`](raw/google_protobuf.json)、[`raw/google_protobuf.md`](raw/google_protobuf.md)
