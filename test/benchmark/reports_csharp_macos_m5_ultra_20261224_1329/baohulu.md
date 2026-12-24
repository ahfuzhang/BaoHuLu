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
| 运行时 | .NET 10.0.16 (10.0.16, 10.0.1626.57010)，Apple M5 Ultra |
| BenchmarkDotNet | 0.15.8，launchCount=3, warmupCount=5, iterationCount=10, iterationTime=250ms |

## 实现方式

BaoHuLu 为每个 message 生成两个 C# `partial struct`：可写的 `AllTypes`（编码）和只读的 `ReadonlyAllTypes`（解码）。编码直接向 QiWa.Common 的 `RentedBuffer`（`ArrayPool` 租借的 byte[]）追加 UTF-8 字节，字段名是 `"..."u8` 常量，不经过反射或 `Utf8JsonWriter`；protobuf 编码先预留上界并按局部游标写入固定字段，嵌套消息/map entry 通过 `ProtobufSize()` 计算长度后顺序写入。JSON 解码基于 `System.Text.Json.Utf8JsonReader` 逐 token 读取，字段匹配是按字段顺序展开的 `SequenceEqual` if/else 链，数字用 `Utf8Parser` 直接从 UTF-8 解析；protobuf 解码是按字段号 `switch` 的手写 varint/fixed 读取，带深度/长度等安全检查。`Reset()` 清空 map/list 但保留容量，嵌套消息的 wrapper（`Next`、`Values` 中的值）置空，下次解码重新分配。

## 结果（8 个核心维度）

MB/s 按 canonical payload 计算；ns/op 为 BenchmarkDotNet 中位数；B/op 为每次操作的托管堆分配字节数。

| 维度 | payload | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,360.34 | 10,608 | 94,266 | 0 | 0.000 | 0.000 | 1.00× |
| AllTypes JSON decode | 128,234 | 568.70 | 4,435 | 225,488 | 394,952 | 46.655 | 16.725 | 1.00× |
| ValueTypes JSON encode | 232 | 3,177.57 | 13,696,417 | 73.0 | 0 | 0.000 | 0.000 | 1.00× |
| ValueTypes JSON decode | 232 | 846.66 | 3,649,388 | 274.0 | 0 | 0.000 | 0.000 | 1.00× |
| AllTypes Protobuf encode | 80,839 | 2,248.55 | 27,815 | 35,952 | 0 | 0.000 | 0.000 | 1.00× |
| AllTypes Protobuf decode | 80,839 | 1,048.57 | 12,971 | 77,095 | 394,952 | 47.181 | 1.225 | 1.00× |
| ValueTypes Protobuf encode | 59 | 9,374.84 | 158,895,560 | 6.3 | 0 | 0.000 | 0.000 | 1.00× |
| ValueTypes Protobuf decode | 59 | 3,614.99 | 61,271,006 | 16.3 | 0 | 0.000 | 0.000 | 1.00× |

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
| `AllTypes_JSONEncodeToArray` | 1,214.05 | 9,467 | 105,625 | 131,348 | 41.527 | 41.527 |
| `AllTypes_ProtobufEncodeToArray` | 1,995.83 | 24,689 | 40,504 | 80,864 | 9.553 | 0.000 |
| `AllTypes_JSONDecodeFresh` | 550.48 | 4,293 | 232,951 | 527,232 | 60.662 | 27.574 |
| `AllTypes_ProtobufDecodeFresh` | 939.31 | 11,619 | 86,062 | 527,232 | 60.783 | 29.190 |

`*EncodeToArray`：每次新建 `RentedBuffer` 编码后 `ToArray()`，对应其它库的分配版 API；`*DecodeFresh`：每次 `new ReadonlyAllTypes()`，不复用 map/list 容量，用来对照 `Reset()` 复用的收益。

## 性能分析

BaoHuLu C# 在 8 个维度中的 6 个排名第一。Protobuf 四个维度全部第一：AllTypes 编码 2,248.55 MB/s（36.0 µs），是第二名 protobuf-net 的 2.98×、Google.Protobuf 的 3.19×；AllTypes 解码 1,048.57 MB/s（77.1 µs），是第二名 LightProto 的 1.57×；ValueTypes 编码 6.29 ns，是 Google.Protobuf（16.46 ns）的 2.62×；ValueTypes 解码 16.32 ns，是 Google.Protobuf（37.30 ns）的 2.29×；编码都是 0 分配。JSON：两个编码维度都排第 1——AllTypes 编码 1,360.34 MB/s（System.Text.Json 反射版的 1.04×、源生成版的 1.06×），ValueTypes 编码 73.01 ns（SpanJson 的 1.67×、System.Text.Json 反射版的 1.98×），且都是 0 分配；两个解码维度排第 3，落后于 SpanJson 和 Utf8Json。

**Protobuf 编码模板改进**：`templates/csharp/methods/ToProtobuf.cs.tpl` 改为“局部写入游标”——连续的定长标量字段放在一个块里，先取一次 `Span<byte> _s = buf.Data.AsSpan(buf.Length)`，写入位置保存在局部变量 `int _p` 中，块结束时 `buf.Length += _p` 一次；map entry、string/bytes、repeated、嵌套消息在各自的 `Extend` 之后同样经由局部游标写入 tag/长度/内容，调用嵌套 `ToProtobuf(ref buf)` 前先写回 `buf.Length`；varint 只内联 1 字节快路径（`_PbPutVarint`），多字节部分放在 `NoInlining` 的 `_PbPutVarintSlow` 中。容量预留规则（`_scalarMax` 不变式）不变。原因：改进前每写一个字节都要通过 `ref RentedBuffer` 读写 `buf.Length`、重新读取 `buf.Data` 与数组长度（JIT 无法证明字节写入不会改到 `Length` 字段，Tier-1 汇编中每个 tag 字节都跟着一次 load/add/store）；Google.Protobuf 的 `WriteContext` 也是同样的写法，所以两者原来差不多快。放进局部变量后写入位置留在寄存器里，ValueTypes 的 Tier-1 机器码从 6,992 字节降到 1,596 字节。与 22:09 的运行（`test/benchmark/reports_csharp_macos_m5_20261223_2209/`）相比：AllTypes Protobuf 编码 81.0 → 36.0 µs（−56%），ValueTypes Protobuf 编码 19.1 → 6.29 ns（−67%，排名从第 2 升到第 1）；附录中分配版 `AllTypes_ProtobufEncodeToArray` 84.7 → 40.5 µs（−52%）。旧模板、改进前模板与新模板生成的 protobuf 字节完全一致（`test/integration/csharp-contract` 的全类型 AllTypes，以及覆盖所有 packed/repeated/map 值类型、多字节/负数 varint、空值和缓冲区扩容路径的额外用例）。其它维度的代码没有改动，变化主要来自运行间波动（ValueTypes Protobuf 解码 17.1 → 16.3 ns；本次 load average 约 2.05 / 1.80 / 1.72）。

**JSON 编码模板改进（22:09 那次运行）**：`templates/csharp/methods/ToJSON.cs.tpl`：字段名在生成时拼成 `,"key":` 常量一次写入；方法入口按所有定长标量字段的上界之和（生成时的常量 `_scalarMax`）`Extend` 一次，之后标量字段只用 `RentedBuffer.AppendNoCheck`；变长字段（字符串、bytes、嵌套消息、repeated、map）自己预留，结束时再预留 `_scalarMax`；整数 key 的 map entry 和数字数组元素每个只做一次 `Extend`；每个字段以 `,` 开头、结束时把第一个 `,` 改成 `{`，去掉了逐字段的 `_first` 判断；`bytes` 用 `Base64.EncodeToUtf8` 直接写入 buffer，不再经过 `Convert.ToBase64String` 临时字符串。与同一台机器上改进前的运行（`test/benchmark/reports_csharp_macos_m5_20261223_2050/`）相比（22:09 那次的数字）：AllTypes JSON 编码 132.8 → 98.9 µs（−26%，分配 10,728 → 0 B/op，排名从第 3 升到第 1），ValueTypes JSON 编码 171.5 → 79.5 ns（−54%，排名从第 5 升到第 1）；附录中分配版 `AllTypes_JSONEncodeToArray` 146.4 → 108.7 µs（−26%）。当时其它维度没有改动，变化在 ±1% 以内。改进前的消融实验已经指出差距来自追加粒度：一个整数 key 的 map entry 要 5 次 `Append`（每次一个 `Extend` 检查），嵌套 ValueTypes 每个字段 4–6 次；现在一个整数 key 的 entry 是 1 次 `Extend` + 4 次无检查写入，一个标量字段是 2–3 次无检查写入。

可以改进的点（均由测量定位）：

1. **JSON 解码**：`Utf8JsonReader` 本身就占 AllTypes 解码时间的一半以上，要超过 SpanJson 需要自带专用扫描器；字段名匹配可从线性 `SequenceEqual` 链改为按长度/首 8 字节 switch；
2. **JSON 编码的写入游标**：`ToJSON` 现在也是先 `Extend` 再 `AppendNoCheck`，每次写入仍然要经过 `ref RentedBuffer` 读写 `buf.Length`；把 protobuf 编码的局部游标写法用到 JSON 编码上可能还有收益（未测量）；
3. **解码复用**：`Reset()` 把嵌套消息 wrapper（`Next`、`values` 的 303 个值）置空，且每个 map key/字符串都重新分配，复用对象只比每次新建少 25% 分配（395 KB vs 527 KB），而 Go 版借助字符串 arena 只有 182 KB / 62 allocs。

另外 C# 版 JSON 把 64 位整数写成带引号的字符串，而 Go 版写成数字：两个语言生成的 JSON 不一致（语义等价，C# 解码器两种都接受）。

原始数据：[`raw/baohulu.json`](raw/baohulu.json)、[`raw/baohulu.md`](raw/baohulu.md)
