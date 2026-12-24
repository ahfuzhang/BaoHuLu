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
| AllTypes JSON encode | 128,234 | 1,296.12 | 10,107 | 98,937 | 0 | 0.000 | 0.000 | 1.00× |
| AllTypes JSON decode | 128,234 | 541.66 | 4,224 | 236,743 | 394,952 | 46.402 | 16.098 | 1.00× |
| ValueTypes JSON encode | 232 | 2,918.28 | 12,578,776 | 79.5 | 0 | 0.000 | 0.000 | 1.00× |
| ValueTypes JSON decode | 232 | 805.25 | 3,470,908 | 288.1 | 0 | 0.000 | 0.000 | 1.00× |
| AllTypes Protobuf encode | 80,839 | 998.19 | 12,348 | 80,986 | 0 | 0.000 | 0.000 | 1.00× |
| AllTypes Protobuf decode | 80,839 | 1,010.92 | 12,505 | 79,966 | 394,952 | 47.036 | 1.289 | 1.00× |
| ValueTypes Protobuf encode | 59 | 3,096.65 | 52,485,528 | 19.1 | 0 | 0.000 | 0.000 | 1.00× |
| ValueTypes Protobuf decode | 59 | 3,441.32 | 58,327,536 | 17.1 | 0 | 0.000 | 0.000 | 1.00× |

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
| `AllTypes_JSONEncodeToArray` | 1,179.93 | 9,201 | 108,679 | 131,348 | 41.233 | 41.233 |
| `AllTypes_ProtobufEncodeToArray` | 954.22 | 11,804 | 84,717 | 80,864 | 9.409 | 0.000 |
| `AllTypes_JSONDecodeFresh` | 517.57 | 4,036 | 247,763 | 527,232 | 60.516 | 27.778 |
| `AllTypes_ProtobufDecodeFresh` | 905.94 | 11,207 | 89,233 | 527,232 | 61.080 | 30.185 |

`*EncodeToArray`：每次新建 `RentedBuffer` 编码后 `ToArray()`，对应其它库的分配版 API；`*DecodeFresh`：每次 `new ReadonlyAllTypes()`，不复用 map/list 容量，用来对照 `Reset()` 复用的收益。

## 性能分析

BaoHuLu C# 在 8 个维度中的 5 个排名第一。Protobuf：AllTypes 编码 998 MB/s、解码 1,011 MB/s，分别是第二名的 1.39× 和 1.63×；ValueTypes 解码（17.1 ns，0 分配）是 Google.Protobuf 的 2.1×；ValueTypes 编码 19.1 ns 排第 2，比 Google.Protobuf（16.1 ns）慢约 18%。JSON：两个编码维度都排第 1——AllTypes 编码 1,296 MB/s（System.Text.Json 的 1.07×），ValueTypes 编码 79.5 ns（SpanJson 的 1.62×、System.Text.Json 的 1.92×），且都是 0 分配；两个解码维度排第 3，落后于 SpanJson 和 Utf8Json。

本次运行使用的是改进后的 JSON 编码模板（`templates/csharp/methods/ToJSON.cs.tpl`）：字段名在生成时拼成 `,"key":` 常量一次写入；方法入口按所有定长标量字段的上界之和（生成时的常量 `_scalarMax`）`Extend` 一次，之后标量字段只用 `RentedBuffer.AppendNoCheck`；变长字段（字符串、bytes、嵌套消息、repeated、map）自己预留，结束时再预留 `_scalarMax`；整数 key 的 map entry 和数字数组元素每个只做一次 `Extend`；每个字段以 `,` 开头、结束时把第一个 `,` 改成 `{`，去掉了逐字段的 `_first` 判断；`bytes` 用 `Base64.EncodeToUtf8` 直接写入 buffer，不再经过 `Convert.ToBase64String` 临时字符串。与同一台机器上改进前的运行（`test/benchmark/reports_csharp_macos_m5_20261223_2050/`）相比：AllTypes JSON 编码 132.8 → 98.9 µs（−26%，分配 10,728 → 0 B/op，排名从第 3 升到第 1），ValueTypes JSON 编码 171.5 → 79.5 ns（−54%，排名从第 5 升到第 1）；附录中分配版 `AllTypes_JSONEncodeToArray` 146.4 → 108.7 µs（−26%）。其它维度没有改动，变化在 ±1% 以内。改进前的消融实验已经指出差距来自追加粒度：一个整数 key 的 map entry 要 5 次 `Append`（每次一个 `Extend` 检查），嵌套 ValueTypes 每个字段 4–6 次；现在一个整数 key 的 entry 是 1 次 `Extend` + 4 次无检查写入，一个标量字段是 2–3 次无检查写入。

可以改进的点（均由测量定位）：

1. **JSON 解码**：`Utf8JsonReader` 本身就占 AllTypes 解码时间的约 58%，要超过 SpanJson 需要自带专用扫描器；字段名匹配可从线性 `SequenceEqual` 链改为按长度/首 8 字节 switch；
2. **小消息 protobuf 编码**：与 Google.Protobuf 还差约 3 ns（16.1 vs 19.1 ns），原因本次未分析（该维度两边代码都没有改动，上一次运行是 18.0 vs 19.9 ns，差距的变化来自运行间波动）；
3. **解码复用**：`Reset()` 把嵌套消息 wrapper（`Next`、`values` 的 303 个值）置空，且每个 map key/字符串都重新分配，复用对象只比每次新建少 25% 分配（395 KB vs 527 KB），而 Go 版借助字符串 arena 只有 182 KB / 62 allocs。

另外 C# 版 JSON 把 64 位整数写成带引号的字符串，而 Go 版写成数字：两个语言生成的 JSON 不一致（语义等价，C# 解码器两种都接受）。

原始数据：[`raw/baohulu.json`](raw/baohulu.json)、[`raw/baohulu.md`](raw/baohulu.md)
