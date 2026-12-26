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

BaoHuLu 为每个 message 生成两个 C# `partial struct`：可写的 `AllTypes`（编码）和只读的 `ReadonlyAllTypes`（解码）。编码直接向 QiWa.Common 的 `RentedBuffer`（`ArrayPool` 租借的 byte[]）追加 UTF-8 字节，字段名是 `"..."u8` 常量，不经过反射或 `Utf8JsonWriter`；protobuf 编码先预留上界并按局部游标写入固定字段，嵌套消息/map entry 通过 `ProtobufSize()` 计算长度后顺序写入。JSON 解码使用 QiWa.Common 的流式读取器 `QiWa.Common.Json.JsonReader`（ref struct，无 DOM、无异常，错误“粘滞”：记录第一个错误后游标跳到末尾，所有循环自然结束）：成员名原样返回、与 `"..."u8` 常量按长度+字比较；数字直接在 UTF-8 字节上解析（浮点数走 Clinger 快速路径）；每个字段生成一行 `r.ReadXxx()` 或一次 `JsonDecode.Map/List/Boxed` 泛型 helper 调用（codec 结构体作为泛型参数，JIT 特化并内联）；短 ASCII 字符串（map key 等）经每线程缓存复用同一个 string 实例。protobuf 解码是按字段号 `switch` 的手写 varint/fixed 读取，带深度/长度等安全检查。`Reset()` 清空 map/list 但保留容量，嵌套消息的 wrapper（`Next`、`Values` 中的值）置空，下次解码重新分配。

## 结果（8 个核心维度）

MB/s 按 canonical payload 计算；ns/op 为 BenchmarkDotNet 中位数；B/op 为每次操作的托管堆分配字节数。

| 维度 | payload | MB/s | ops/sec | ns/op | B/op | Gen0/1k op | Gen1/1k op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,316.83 | 10,269 | 97,381 | 0 | 0.000 | 0.000 | 1.00× |
| AllTypes JSON decode | 128,234 | 992.06 | 7,736 | 129,261 | 370,040 | 43.905 | 13.430 | 1.00× |
| ValueTypes JSON encode | 232 | 2,916.11 | 12,569,429 | 79.6 | 0 | 0.000 | 0.000 | 1.00× |
| ValueTypes JSON decode | 232 | 1,882.24 | 8,113,110 | 123.3 | 0 | 0.000 | 0.000 | 1.00× |
| AllTypes Protobuf encode | 80,839 | 2,103.15 | 26,016 | 38,437 | 0 | 0.000 | 0.000 | 1.00× |
| AllTypes Protobuf decode | 80,839 | 1,017.89 | 12,592 | 79,418 | 394,952 | 46.954 | 1.269 | 1.00× |
| ValueTypes Protobuf encode | 59 | 9,009.13 | 152,697,094 | 6.5 | 0 | 0.000 | 0.000 | 1.00× |
| ValueTypes Protobuf decode | 59 | 3,401.90 | 57,659,385 | 17.3 | 0 | 0.000 | 0.000 | 1.00× |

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
| `AllTypes_JSONEncodeToArray` | 1,174.66 | 9,160 | 109,167 | 131,348 | 41.521 | 41.521 |
| `AllTypes_ProtobufEncodeToArray` | 1,842.86 | 22,797 | 43,866 | 80,864 | 9.602 | 0.000 |
| `AllTypes_JSONDecodeFresh` | 936.87 | 7,306 | 136,875 | 502,320 | 59.783 | 1.087 |
| `AllTypes_ProtobufDecodeFresh` | 912.73 | 11,291 | 88,569 | 527,232 | 60.811 | 29.139 |

`*EncodeToArray`：每次新建 `RentedBuffer` 编码后 `ToArray()`，对应其它库的分配版 API；`*DecodeFresh`：每次 `new ReadonlyAllTypes()`，不复用 map/list 容量，用来对照 `Reset()` 复用的收益。

## 性能分析

BaoHuLu C# 在 8 个维度全部排名第一。Protobuf：AllTypes 编码 2,103 MB/s（38.4 µs），是第二名 protobuf-net 的 2.90×；AllTypes 解码 1,018 MB/s（79.4 µs），是第二名 LightProto 的 1.58×；ValueTypes 编码 6.5 ns，是 Google.Protobuf（17.5 ns）的 2.68×；ValueTypes 解码 17.3 ns，是 Google.Protobuf（36.5 ns）的 2.10×。JSON：AllTypes 编码 1,317 MB/s（System.Text.Json 源生成版的 1.10×），ValueTypes 编码 79.6 ns（SpanJson 的 1.86×），编码都是 0 分配；AllTypes 解码 992 MB/s（129.3 µs，SpanJson 的 1.40×、Utf8Json 的 1.67×），ValueTypes 解码 123.3 ns（SpanJson 165.7 ns 的 1.34×），ValueTypes 解码 0 分配。

**JSON 解码改用流式读取器（2026-12-26）**：`FromJSON` 不再建立在 `System.Text.Json.Utf8JsonReader` 之上，改用 QiWa.Common 新增的 `QiWa.Common.Json.JsonReader`。与同一台 Apple M5 上 2026-12-24 09:23 的运行（`csharp/reports/`）相比，AllTypes 解码 237 → 129 µs（−46%，排名从第 3 升到第 1），ValueTypes 解码 289 → 123 ns（−57%，从第 3 升到第 1）；AllTypes 解码分配 395 → 370 KB。收益来源（均在开发过程中用 Tier-1 反汇编和微基准确认）：

1. 不再有通用 tokenizer：`Utf8JsonReader` 仅 tokenize 一遍就要 137 µs / 209 ns；新读取器直接从字节读字段名和值，没有 token 状态机、`ValueSpan` 计算和第二遍 `Utf8Parser` 扫描；
2. 紧凑 JSON 快速路径：`Peek` 先看当前字节，不是空白就直接返回，不进入循环、不写回位置；成员名扫描、`:`、`null` 判断都在局部变量里完成，每个成员只写回一次位置（JIT 不会把 `ref` 传入的 struct 字段放进寄存器，最初的版本每次 `Peek` 都 store 后立刻 reload，ValueTypes 为 166 ns）；
3. 整数解析前 19 位不做溢出检查（此前每一位都要做一次除法比较）；
4. 短 ASCII 字符串缓存：`Scores`、`values`、`m13`、`m14` 的 key（"0"~"100"）每次解码都相同，命中缓存后不再分配。

错误不再通过异常传递：读取器记录第一个错误并把游标移到末尾，`FromJSON` 返回 `Error`。生成的测试中历史失败的 `ArrayTypeTests.FromJSON_InvalidInput_ReturnsError` 也因此通过。

**此前的编码改进**：protobuf 编码使用局部写入游标（AllTypes 81.0 → 36.0 µs，ValueTypes 19.1 → 6.3 ns），JSON 编码预编码 `,"key":` 片段、先按 `_scalarMax` 预留再 `AppendNoCheck`（AllTypes 132.8 → 98.9 µs，ValueTypes 171.5 → 79.5 ns），详见 2026-12-24 的报告。

可以改进的点：

1. **解码复用**：`Reset()` 把嵌套消息 wrapper（`Next`、`values` 的 303 个值）置空，下次解码重新分配，嵌套的 Dictionary 也要从零扩容；复用 wrapper 会改变 `Reset()` 的语义（调用方可能仍持有旧对象），需要维护者确认后再做；
2. **JSON 编码的写入游标**：把 protobuf 编码的局部游标写法用到 JSON 编码上可能还有收益（未测量）。

另外 C# 版 JSON 把 64 位整数写成带引号的字符串，而 Go 版写成数字：两个语言生成的 JSON 不一致（语义等价，C# 解码器两种都接受）。

原始数据：[`raw/baohulu.json`](raw/baohulu.json)、[`raw/baohulu.md`](raw/baohulu.md)
