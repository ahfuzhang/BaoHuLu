# BaoHuLu — C# 性能报告

[返回全局报告](global.md)

## 库信息

| 项目 | 值 |
|---|---|
| 库 | [BaoHuLu](https://github.com/ahfuzhang/BaoHuLu) |
| 版本 | 当前工作区（`hulu` builtin:csharp 生成）+ QiWa.Common（本地源码，ProjectReference） |
| 代码 | [`Libraries/BaoHuLu/`](../csharp/Libraries/BaoHuLu/) |
| 覆盖维度 | JSON + Protobuf（8 个维度） |
| 测试 API | 生成代码：`ToJSON(ref RentedBuffer)` / `FromJSON(ReadOnlySpan<byte>)` / `ToProtobuf(ref RentedBuffer)` / `FromProtobuf(ReadOnlySpan<byte>)`，解码复用 `Readonly*` + `Reset()` |
| 运行时 | .NET 10.0.15 (10.0.15, 10.0.1526.53008)，Apple M5 |
| BenchmarkDotNet | 0.15.8，launchCount=3, warmupCount=5, iterationCount=10, iterationTime=250ms |

## 实现方式

BaoHuLu 为每个 message 生成两个 C# `partial struct`：可写的 `AllTypes`（编码）和只读的 `ReadonlyAllTypes`（解码）。编码直接向 QiWa.Common 的 `RentedBuffer`（`ArrayPool` 租借的 byte[]）追加 UTF-8 字节，字段名是 `"..."u8` 常量，不经过反射或 `Utf8JsonWriter`；protobuf 编码先 `ProtobufSize()` 计算长度再顺序写入。JSON 解码基于 `System.Text.Json.Utf8JsonReader` 逐 token 读取，字段匹配是按字段顺序展开的 `SequenceEqual` if/else 链，数字用 `Utf8Parser` 直接从 UTF-8 解析；protobuf 解码是按字段号 `switch` 的手写 varint/fixed 读取，带深度/长度等安全检查。`Reset()` 清空 map/list 但保留容量，嵌套消息的 wrapper（`Next`、`Values` 中的值）置空，下次解码重新分配。

## 结果（8 个核心维度）

MB/s 按 canonical payload 计算；ns/op 为 BenchmarkDotNet 中位数；B/op 为每次操作的托管堆分配字节数。

| 维度 | payload | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 965.56 | 7,530 | 132,808 | 10,728 | 1.068 | 0.000 | 1.00× |
| AllTypes JSON decode | 128,234 | 542.42 | 4,230 | 236,410 | 394,952 | 46.642 | 16.791 | 1.00× |
| ValueTypes JSON encode | 232 | 1,352.51 | 5,829,773 | 171.5 | 0 | 0.000 | 0.000 | 1.00× |
| ValueTypes JSON decode | 232 | 801.37 | 3,454,178 | 289.5 | 0 | 0.000 | 0.000 | 1.00× |
| AllTypes Protobuf encode | 80,839 | 993.76 | 12,293 | 81,346 | 0 | 0.000 | 0.000 | 1.00× |
| AllTypes Protobuf decode | 80,839 | 1,000.91 | 12,382 | 80,765 | 394,952 | 47.036 | 1.289 | 1.00× |
| ValueTypes Protobuf encode | 59 | 2,965.18 | 50,257,299 | 19.9 | 0 | 0.000 | 0.000 | 1.00× |
| ValueTypes Protobuf decode | 59 | 3,433.73 | 58,198,872 | 17.2 | 0 | 0.000 | 0.000 | 1.00× |

## 编码输出大小

由 `verify` 命令记录（语义均与 canonical 一致）。

| 维度 | 本库输出字节 | canonical 字节 | 差异 |
|---|---:|---:|---:|
| AllTypes JSON encode | 131,294 | 128,234 | +3,060 |
| ValueTypes JSON encode | 242 | 232 | +10 |
| AllTypes Protobuf encode | 80,839 | 80,839 | +0 |
| ValueTypes Protobuf encode | 59 | 59 | +0 |

## 附录变体

| 方法 | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op |
|---|---:|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeToArray` | 875.97 | 6,831 | 146,390 | 142,076 | 41.472 | 41.472 |
| `AllTypes_ProtobufEncodeToArray` | 961.89 | 11,899 | 84,042 | 80,864 | 9.358 | 0.000 |
| `AllTypes_JSONDecodeFresh` | 515.98 | 4,024 | 248,524 | 527,232 | 60.516 | 26.786 |
| `AllTypes_ProtobufDecodeFresh` | 905.80 | 11,205 | 89,246 | 527,236 | 60.724 | 29.119 |

`*EncodeToArray`：每次新建 `RentedBuffer` 编码后 `ToArray()`，对应其它库的分配版 API；`*DecodeFresh`：每次 `new ReadonlyAllTypes()`，不复用 map/list 容量，用来对照 `Reset()` 复用的收益。

## 性能分析

BaoHuLu C# 在 4 个 protobuf 维度中的 3 个排名第一，AllTypes Protobuf 编码 994 MB/s、解码 1,001 MB/s，分别是第二名的 1.39× 和 1.59×；ValueTypes Protobuf 解码（17.2 ns，0 分配）是 Google.Protobuf 的 2.2×；ValueTypes Protobuf 编码 19.9 ns 排第 2，比 Google.Protobuf（18.0 ns）慢约 10%。JSON 方面四个维度都排在第 3–5 名，比 Newtonsoft.Json / Google.Protobuf JSON 快 2–5 倍，但落后于 System.Text.Json（编码）和 SpanJson/Utf8Json（解码、小消息编码）。

本次运行使用的是改进后的 protobuf 编码/解码模板（tag 在生成时编码成常量字节，fixed32/fixed64/float/double 用 `BinaryPrimitives` 按小端整块读写，编码时先 `Extend` 预留容量、再用 `RentedBuffer.AppendNoCheck` / `WriteVarintNoCheck` 写入，packed 定长数组在小端机器上整块拷贝）。与同一台机器上改进前的运行（`test/benchmark/csharp/reports/`）相比：ValueTypes 编码 26.4 → 19.9 ns（−25%，排名从第 3 升到第 2），ValueTypes 解码 20.0 → 17.2 ns（−14%），AllTypes 编码 87.2 → 81.3 µs（−7%），AllTypes 解码 82.7 → 80.8 µs（−2%）；JSON 部分未改动，变化在 ±1% 以内。

可以改进的点（均由本次测量定位）：

1. **JSON 编码的 `bytes` 字段**：`Convert.ToBase64String` 每个字段/map 值都分配一个字符串（AllTypes 约 10.7 KB/op），可改为 `Base64.EncodeToUtf8` 直接写入 `RentedBuffer`；
2. **JSON 编码的追加粒度**：把 `"key":` 和分隔符合并为一个预编码片段、整数 key 的 map entry 只做一次 `Extend`，可以消除大部分与 `Utf8JsonWriter` 的差距（见“与其它库的比较”中的消融数据）；
3. **JSON 解码**：`Utf8JsonReader` 本身就占 AllTypes 解码时间的约 58%，要超过 SpanJson 需要自带专用扫描器；字段名匹配可从线性 `SequenceEqual` 链改为按长度/首 8 字节 switch；
4. **小消息 protobuf 编码**（已完成）：原来 tag 走通用 `WriteVarint`、fixed64/double 逐字节写入、每次写入都 `Extend`；现在改为常量 tag 字节 + `BinaryPrimitives` + 先预留后 `AppendNoCheck`（见上文）。与 Google.Protobuf 还差约 2 ns，原因本次未分析；同样的“先预留、后无检查写入”也可以用到 JSON 编码上（见第 2 点）；
5. **解码复用**：`Reset()` 把嵌套消息 wrapper（`Next`、`values` 的 303 个值）置空，且每个 map key/字符串都重新分配，复用对象只比每次新建少 25% 分配（395 KB vs 527 KB），而 Go 版借助字符串 arena 只有 182 KB / 62 allocs。

另外 C# 版 JSON 把 64 位整数写成带引号的字符串，而 Go 版写成数字：两个语言生成的 JSON 不一致（语义等价，C# 解码器两种都接受）。

原始数据：[`raw/baohulu.json`](raw/baohulu.json)、[`raw/baohulu.md`](raw/baohulu.md)
