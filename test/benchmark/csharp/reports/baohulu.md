# BaoHuLu — C# 性能报告

[返回全局报告](global.md)

## 库信息

| 项目 | 值 |
|---|---|
| 库 | [BaoHuLu](https://github.com/ahfuzhang/BaoHuLu) |
| 版本 | 当前工作区（`hulu` builtin:csharp 生成）+ QiWa.Common 0.2.3 |
| 代码 | [`Libraries/BaoHuLu/`](../Libraries/BaoHuLu/) |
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
| AllTypes JSON encode | 128,234 | 977.51 | 7,623 | 131,185 | 10,728 | 1.059 | 0.000 | 1.00× |
| AllTypes JSON decode | 128,234 | 541.91 | 4,226 | 236,632 | 394,952 | 46.642 | 16.791 | 1.00× |
| ValueTypes JSON encode | 232 | 1,333.29 | 5,746,937 | 174.0 | 0 | 0.000 | 0.000 | 1.00× |
| ValueTypes JSON decode | 232 | 803.88 | 3,465,001 | 288.6 | 0 | 0.000 | 0.000 | 1.00× |
| AllTypes Protobuf encode | 80,839 | 927.14 | 11,469 | 87,192 | 0 | 0.000 | 0.000 | 1.00× |
| AllTypes Protobuf decode | 80,839 | 977.64 | 12,094 | 82,688 | 394,952 | 46.958 | 1.323 | 1.00× |
| ValueTypes Protobuf encode | 59 | 2,231.48 | 37,821,720 | 26.4 | 0 | 0.000 | 0.000 | 1.00× |
| ValueTypes Protobuf decode | 59 | 2,953.44 | 50,058,282 | 20.0 | 0 | 0.000 | 0.000 | 1.00× |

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
| `AllTypes_JSONEncodeToArray` | 871.64 | 6,797 | 147,118 | 142,076 | 41.088 | 41.088 |
| `AllTypes_ProtobufEncodeToArray` | 861.48 | 10,657 | 93,837 | 80,864 | 9.413 | 0.000 |
| `AllTypes_JSONDecodeFresh` | 515.80 | 4,022 | 248,613 | 527,232 | 60.516 | 26.786 |
| `AllTypes_ProtobufDecodeFresh` | 869.03 | 10,750 | 93,023 | 527,232 | 61.012 | 30.134 |

`*EncodeToArray`：每次新建 `RentedBuffer` 编码后 `ToArray()`，对应其它库的分配版 API；`*DecodeFresh`：每次 `new ReadonlyAllTypes()`，不复用 map/list 容量，用来对照 `Reset()` 复用的收益。

## 性能分析

BaoHuLu C# 在 4 个 protobuf 维度中的 3 个排名第一，AllTypes Protobuf 编码 927 MB/s、解码 978 MB/s，分别是第二名的 1.31× 和 1.53×；ValueTypes Protobuf 解码（20 ns，0 分配）是 Google.Protobuf 的 1.9×。JSON 方面四个维度都排在第 3–5 名，比 Newtonsoft.Json / Google.Protobuf JSON 快 2–6 倍，但落后于 System.Text.Json（编码）和 SpanJson/Utf8Json（解码、小消息编码）。

可以改进的点（均由本次测量定位）：

1. **JSON 编码的 `bytes` 字段**：`Convert.ToBase64String` 每个字段/map 值都分配一个字符串（AllTypes 约 10.7 KB/op），可改为 `Base64.EncodeToUtf8` 直接写入 `RentedBuffer`；
2. **JSON 编码的追加粒度**：把 `"key":` 和分隔符合并为一个预编码片段、整数 key 的 map entry 只做一次 `Extend`，可以消除大部分与 `Utf8JsonWriter` 的差距（见“与其它库的比较”中的消融数据）；
3. **JSON 解码**：`Utf8JsonReader` 本身就占 AllTypes 解码时间的约 58%，要超过 SpanJson 需要自带专用扫描器；字段名匹配可从线性 `SequenceEqual` 链改为按长度/首 8 字节 switch；
4. **小消息 protobuf 编码**：tag 走通用 `WriteVarint`、fixed64/double 逐字节写入、每次写入都 `Extend`，可改为预计算 tag 字节 + `BinaryPrimitives.WriteUInt64LittleEndian` + 一次性 `Extend(ProtobufSize())`（Go 版模板在 commit `1fa9ff9` 中对 fixed 字段做了同样的优化）；
5. **解码复用**：`Reset()` 把嵌套消息 wrapper（`Next`、`values` 的 303 个值）置空，且每个 map key/字符串都重新分配，复用对象只比每次新建少 25% 分配（395 KB vs 527 KB），而 Go 版借助字符串 arena 只有 182 KB / 62 allocs。

另外 C# 版 JSON 把 64 位整数写成带引号的字符串，而 Go 版写成数字：两个语言生成的 JSON 不一致（语义等价，C# 解码器两种都接受）。

原始数据：[`raw/baohulu.json`](raw/baohulu.json)、[`raw/baohulu.md`](raw/baohulu.md)
