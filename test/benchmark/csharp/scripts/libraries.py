"""Library metadata and hand-written analysis for the C# report.

`performance_notes`, `why_faster` and GLOBAL_TEXT are written after looking at the
numbers in reports/results.json; re-check them whenever the benchmark is re-run.
"""

from __future__ import annotations

from typing import Any

JSON_CAPS = {"json_encode": True, "json_decode": True, "protobuf_encode": False, "protobuf_decode": False}
PROTO_CAPS = {"json_encode": False, "json_decode": False, "protobuf_encode": True, "protobuf_decode": True}
BOTH_CAPS = {"json_encode": True, "json_decode": True, "protobuf_encode": True, "protobuf_decode": True}

LIBRARIES: list[dict[str, Any]] = [
    {
        "id": "baohulu",
        "class": "BaoHuLuBenchmarks",
        "dir": "BaoHuLu",
        "name": "BaoHuLu",
        "chart_name": "BaoHuLu",
        "version": "当前工作区（`hulu` builtin:csharp 生成）+ QiWa.Common（本地源码，ProjectReference）",
        "url": "https://github.com/ahfuzhang/BaoHuLu",
        "capabilities": BOTH_CAPS,
        "coverage": "JSON + Protobuf（8 个维度）",
        "api": "生成代码：`ToJSON(ref RentedBuffer)` / `FromJSON(ReadOnlySpan<byte>)` / `ToProtobuf(ref RentedBuffer)` / `FromProtobuf(ReadOnlySpan<byte>)`，解码复用 `Readonly*` + `Reset()`",
        "implementation": (
            "BaoHuLu 为每个 message 生成两个 C# `partial struct`：可写的 `AllTypes`（编码）和只读的 `ReadonlyAllTypes`（解码）。"
            "编码直接向 QiWa.Common 的 `RentedBuffer`（`ArrayPool` 租借的 byte[]）追加 UTF-8 字节，字段名是 `\"...\"u8` 常量，"
            "不经过反射或 `Utf8JsonWriter`；protobuf 编码先预留上界并按局部游标写入固定字段，嵌套消息/map entry 通过 `ProtobufSize()` 计算长度后顺序写入。"
            "JSON 解码使用 QiWa.Common 的流式读取器 `QiWa.Common.Json.JsonReader`（ref struct，无 DOM、无异常，错误“粘滞”：记录第一个错误后游标跳到末尾，"
            "所有循环自然结束）：成员名原样返回、与 `\"...\"u8` 常量按长度+字比较；数字直接在 UTF-8 字节上解析（浮点数走 Clinger 快速路径）；"
            "每个字段生成一行 `r.ReadXxx()` 或一次 `JsonDecode.Map/List/Boxed` 泛型 helper 调用（codec 结构体作为泛型参数，JIT 特化并内联）；"
            "短 ASCII 字符串（map key 等）经每线程缓存复用同一个 string 实例。"
            "protobuf 解码是按字段号 `switch` 的手写 varint/fixed 读取，带深度/长度等安全检查。"
            "`Reset()` 清空 map/list 但保留容量，嵌套消息的 wrapper（`Next`、`Values` 中的值）置空，下次解码重新分配。"
        ),
        "performance_notes": "",
        "appendix_notes": (
            "`*EncodeToArray`：每次新建 `RentedBuffer` 编码后 `ToArray()`，对应其它库的分配版 API；"
            "`*DecodeFresh`：每次 `new ReadonlyAllTypes()`，不复用 map/list 容量，用来对照 `Reset()` 复用的收益。"
        ),
    },
    {
        "id": "system_text_json",
        "class": "SystemTextJsonBenchmarks",
        "dir": "SystemTextJson",
        "name": "System.Text.Json",
        "chart_name": "System.Text.Json",
        "version": ".NET 10 内置（System.Text.Json 10.0）",
        "url": "https://learn.microsoft.com/dotnet/standard/serialization/system-text-json/overview",
        "capabilities": JSON_CAPS,
        "coverage": "JSON",
        "api": "`JsonSerializer.Serialize(Utf8JsonWriter, T, options)`（复用 writer + `ArrayBufferWriter`）/ `JsonSerializer.Deserialize<T>(ReadOnlySpan<byte>, options)`",
        "implementation": (
            ".NET 官方 JSON 库，默认（反射）模式：首次使用时通过反射构建 `JsonTypeInfo` 元数据并缓存，之后由通用的 converter 状态机"
            "读写 `Utf8JsonWriter`/`Utf8JsonReader`。属性名匹配使用按 UTF-8 前 8 字节打包成 `ulong` 的缓存 + 字典回退。"
            "选项：`WhenWritingNull` 忽略 null、`UnsafeRelaxedJsonEscaping`（默认 encoder 会把中文和 `\"`/`+` 等 HTML 敏感字符写成 `\\uXXXX`）。"
        ),
        "performance_notes": "",
        "appendix_notes": "`AllTypes_JSONEncodeToArray`：`JsonSerializer.SerializeToUtf8Bytes`（内部池化 buffer + 返回新数组）。",
    },
    {
        "id": "system_text_json_sourcegen",
        "class": "SystemTextJsonSourceGenBenchmarks",
        "dir": "SystemTextJsonSourceGen",
        "name": "System.Text.Json (source gen)",
        "chart_name": "STJ source-gen",
        "version": ".NET 10 内置（System.Text.Json 10.0 source generator）",
        "url": "https://learn.microsoft.com/dotnet/standard/serialization/system-text-json/source-generation",
        "capabilities": JSON_CAPS,
        "coverage": "JSON",
        "api": "同反射版，传入 `BenchJsonContext.Default.JsonAllTypes` 等编译期生成的 `JsonTypeInfo<T>`",
        "implementation": (
            "System.Text.Json 的 Roslyn 源生成器在编译期生成元数据和序列化“快速路径”（直接调用 `writer.WritePropertyName`/`WriteNumber` 的代码），"
            "省掉反射和启动开销，并支持 Native AOT。反序列化仍走通用 converter（源生成器只为序列化生成快速路径）。"
        ),
        "performance_notes": "",
        "appendix_notes": "`AllTypes_JSONEncodeToArray`：`JsonSerializer.SerializeToUtf8Bytes(value, typeInfo)`。",
    },
    {
        "id": "newtonsoft_json",
        "class": "NewtonsoftJsonBenchmarks",
        "dir": "NewtonsoftJson",
        "name": "Newtonsoft.Json",
        "chart_name": "Newtonsoft.Json",
        "version": "13.0.4",
        "url": "https://github.com/JamesNK/Newtonsoft.Json",
        "capabilities": JSON_CAPS,
        "coverage": "JSON",
        "api": "缓存的 `JsonSerializer` + `JsonTextWriter`（UTF-8 `StreamWriter` / 复用 `MemoryStream`）/ `JsonTextReader`（UTF-8 `StreamReader`）",
        "implementation": (
            "Json.NET，.NET 生态下载量最大的 JSON 库。基于 UTF-16 的 `TextWriter`/`TextReader`，通过反射 + 缓存的 contract "
            "（`JsonObjectContract`）和委托访问属性；`JsonTextReader` 读到的基础类型值经 `object`（`reader.Value`）装箱后再转换，map 的非字符串 key 通过 `TypeConverter` 与字符串互转。"
            "为了与其它库处理同一份 UTF-8 字节，benchmark 计入了 UTF-8 ↔ UTF-16 的转码。"
        ),
        "performance_notes": "",
        "appendix_notes": "`AllTypes_JSONEncodeToString`：`JsonConvert.SerializeObject`（输出 UTF-16 `string`，不含 UTF-8 转码）。",
    },
    {
        "id": "spanjson",
        "class": "SpanJsonBenchmarks",
        "dir": "SpanJson",
        "name": "SpanJson",
        "chart_name": "SpanJson",
        "version": "4.2.1",
        "url": "https://github.com/Tornhoof/SpanJson",
        "capabilities": JSON_CAPS,
        "coverage": "JSON",
        "api": "`JsonSerializer.Generic.Utf8.SerializeToArrayPool<T, TResolver>`（池化 buffer，用后归还）/ `Deserialize<T, TResolver>(ReadOnlySpan<byte>)`",
        "implementation": (
            "基于 `Span<T>` 的 UTF-8/UTF-16 双模式序列化器。首次使用时用表达式树为每个类型编译专用 formatter，"
            "生成时把成员名内联为 UTF-8 常量；反序列化按成员名长度分组，再用整数分块比较做 switch 匹配（类似自动机）。"
            "本 benchmark 使用自定义 resolver：原始大小写、忽略 null、枚举写整数、byte[] 写 base64。"
        ),
        "performance_notes": "",
        "appendix_notes": "`AllTypes_JSONEncodeToArray`：`JsonSerializer.Generic.Utf8.Serialize`（返回新数组）。",
    },
    {
        "id": "utf8json",
        "class": "Utf8JsonBenchmarks",
        "dir": "Utf8Json",
        "name": "Utf8Json",
        "chart_name": "Utf8Json",
        "version": "1.3.7（2018 年后停止维护，仍可在 .NET 10 运行）",
        "url": "https://github.com/neuecc/Utf8Json",
        "capabilities": JSON_CAPS,
        "coverage": "JSON",
        "api": "`JsonSerializer.SerializeUnsafe(T, resolver)`（返回内部线程静态 buffer 的切片）/ `Deserialize<T>(byte[], resolver)`",
        "implementation": (
            "neuecc 的 UTF-8 直写序列化器：运行时用 IL Emit 为每个类型生成 formatter，属性名预编码成 UTF-8 字节常量，"
            "反序列化用基于 `ulong` 分块比较的自动机（AutomataDictionary）匹配属性名。resolver：枚举写底层整数 + `StandardResolver.ExcludeNull`。"
        ),
        "performance_notes": "",
        "appendix_notes": "`AllTypes_JSONEncodeToArray`：`JsonSerializer.Serialize`（返回新数组）。",
    },
    {
        "id": "google_protobuf",
        "class": "GoogleProtobufBenchmarks",
        "dir": "GoogleProtobuf",
        "name": "Google.Protobuf",
        "chart_name": "Google.Protobuf",
        "version": "3.37.1（Grpc.Tools 2.86.0 / protoc 生成）",
        "url": "https://github.com/protocolbuffers/protobuf/tree/main/csharp",
        "capabilities": BOTH_CAPS,
        "coverage": "Protobuf + JSON（proto3 JSON 映射）",
        "api": (
            "Protobuf：`CalculateSize()` + `WriteTo(Span<byte>)`（复用 byte[]）/ `Parser.ParseFrom(ReadOnlySpan<byte>)`；"
            "JSON：`JsonFormatter.Format(msg, TextWriter)`（UTF-8 `StreamWriter`）/ `JsonParser.Parse<T>(TextReader)`"
        ),
        "implementation": (
            "官方 C# 运行时。protoc 为每个 message 生成 `WriteTo`/`MergeFrom`/`CalculateSize`，基于 `ref struct` 的 "
            "`WriteContext`/`ParseContext` 直接读写 span；map 字段使用 `MapField<K,V>` + 预生成的 `MapField.Codec`。"
            "JSON 由 `JsonFormatter`/`JsonParser` 通过反射式描述符（`MessageDescriptor`/`FieldDescriptor.Accessor`）实现 proto3 JSON 映射，"
            "并经过 `TextWriter`/`TextReader`（UTF-16）。设置：保留 proto 字段名、枚举写整数。"
        ),
        "performance_notes": "",
        "appendix_notes": (
            "`AllTypes_ProtobufEncodeToArray`：`ToByteArray()`；`AllTypes_JSONEncodeToString`：`JsonFormatter.Format(msg)`（UTF-16 字符串）。"
        ),
    },
    {
        "id": "protobuf_net",
        "class": "ProtobufNetBenchmarks",
        "dir": "ProtobufNet",
        "name": "protobuf-net",
        "chart_name": "protobuf-net",
        "version": "3.4.68（protobuf-net.BuildTools 3.3.8 生成）",
        "url": "https://github.com/protobuf-net/protobuf-net",
        "capabilities": PROTO_CAPS,
        "coverage": "Protobuf",
        "api": "`Serializer.Serialize(Stream, T)`（复用 `MemoryStream`）/ `Serializer.Deserialize<T>(ReadOnlySpan<byte>)`",
        "implementation": (
            "最流行的 code-first protobuf 库。类型由 BuildTools 源生成器根据 `proto/bench_pbnet.proto` 生成（带 `[ProtoContract]`/`[ProtoMember]`），"
            "序列化逻辑由 `RuntimeTypeModel` 在运行时通过 IL Emit 生成。写 Stream 时子消息先写入内部缓冲再回填长度前缀；"
            "写 `IBufferWriter` 时无法回填，只能对每个长度前缀的子消息先完整测量一遍长度再写入（嵌套越深重复测量越多）。"
        ),
        "performance_notes": "",
        "appendix_notes": "`AllTypes_ProtobufEncodeBufferWriter`：`Serializer.Serialize(IBufferWriter<byte>, T)`（复用 `ArrayBufferWriter`），AllTypes 上约慢 2 倍（214 µs vs 107 µs），主指标统一使用 Stream API。",
    },
    {
        "id": "lightproto",
        "class": "LightProtoBenchmarks",
        "dir": "LightProto",
        "name": "LightProto",
        "chart_name": "LightProto",
        "version": "1.4.1（lightproto-gen 0.3.0 生成）",
        "url": "https://github.com/dameng324/LightProto",
        "capabilities": PROTO_CAPS,
        "coverage": "Protobuf",
        "api": "`Serializer.Serialize(IBufferWriter<byte>, T)`（复用 `ArrayBufferWriter`）/ `Serializer.Deserialize<T>(ReadOnlySpan<byte>)`",
        "implementation": (
            "protobuf-net 风格 API 的新一代库：Roslyn 源生成器在编译期为每个 `[ProtoContract]` 生成 `IProtoReader/IProtoWriter`，"
            "无运行时反射/IL Emit，支持 Native AOT。项目宣称比 protobuf-net 快 20%–50%，定位接近 Go 生态的 vtprotobuf/fastpb。"
        ),
        "performance_notes": "",
        "appendix_notes": "`AllTypes_ProtobufEncodeStream`：`Serializer.Serialize(Stream, T)`（复用 `MemoryStream`）；`AllTypes_ProtobufEncodeToArray`：`ToByteArray()` 扩展方法。",
    },
]

# ---------------------------------------------------------------------------
# Analysis (based on the 2026-12-26 12:12 run on Apple M5 / .NET 10.0.15; see ../reports_csharp_macos_m5_20261226_1212/results.json)
# ---------------------------------------------------------------------------

# Shared explanations, referenced from several libraries.
_WHY_JSON_DECODE = (
    "BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。此前的独立微基准显示，仅用 `Utf8JsonReader` 把 canonical JSON "
    "完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、"
    "为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），"
    "并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。{lib} 自带专用的 UTF-8 读取器，"
    "直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。"
)

_NOTES: dict[str, str] = {
    "baohulu": (
        "BaoHuLu C# 在 8 个维度全部排名第一。Protobuf：AllTypes 编码 2,103 MB/s（38.4 µs），是第二名 protobuf-net 的 2.90×；"
        "AllTypes 解码 1,018 MB/s（79.4 µs），是第二名 LightProto 的 1.58×；ValueTypes 编码 6.5 ns，是 Google.Protobuf（17.5 ns）的 2.68×；"
        "ValueTypes 解码 17.3 ns，是 Google.Protobuf（36.5 ns）的 2.10×。JSON：AllTypes 编码 1,317 MB/s（System.Text.Json 源生成版的 1.10×），"
        "ValueTypes 编码 79.6 ns（SpanJson 的 1.86×），编码都是 0 分配；AllTypes 解码 992 MB/s（129.3 µs，SpanJson 的 1.40×、Utf8Json 的 1.67×），"
        "ValueTypes 解码 123.3 ns（SpanJson 165.7 ns 的 1.34×），ValueTypes 解码 0 分配。\n\n"
        "**JSON 解码改用流式读取器（2026-12-26）**：`FromJSON` 不再建立在 `System.Text.Json.Utf8JsonReader` 之上，改用 QiWa.Common 新增的 "
        "`QiWa.Common.Json.JsonReader`。与同一台 Apple M5 上 2026-12-24 09:23 的运行（`csharp/reports/`）相比，AllTypes 解码 "
        "237 → 129 µs（−46%，排名从第 3 升到第 1），ValueTypes 解码 289 → 123 ns（−57%，从第 3 升到第 1）；AllTypes 解码分配 395 → 370 KB。"
        "收益来源（均在开发过程中用 Tier-1 反汇编和微基准确认）：\n\n"
        "1. 不再有通用 tokenizer：`Utf8JsonReader` 仅 tokenize 一遍就要 137 µs / 209 ns；新读取器直接从字节读字段名和值，没有 token 状态机、`ValueSpan` 计算和第二遍 `Utf8Parser` 扫描；\n"
        "2. 紧凑 JSON 快速路径：`Peek` 先看当前字节，不是空白就直接返回，不进入循环、不写回位置；成员名扫描、`:`、`null` 判断都在局部变量里完成，"
        "每个成员只写回一次位置（JIT 不会把 `ref` 传入的 struct 字段放进寄存器，最初的版本每次 `Peek` 都 store 后立刻 reload，ValueTypes 为 166 ns）；\n"
        "3. 整数解析前 19 位不做溢出检查（此前每一位都要做一次除法比较）；\n"
        "4. 短 ASCII 字符串缓存：`Scores`、`values`、`m13`、`m14` 的 key（\"0\"~\"100\"）每次解码都相同，命中缓存后不再分配。\n\n"
        "错误不再通过异常传递：读取器记录第一个错误并把游标移到末尾，`FromJSON` 返回 `Error`。生成的测试中历史失败的 "
        "`ArrayTypeTests.FromJSON_InvalidInput_ReturnsError` 也因此通过。\n\n"
        "**此前的编码改进**：protobuf 编码使用局部写入游标（AllTypes 81.0 → 36.0 µs，ValueTypes 19.1 → 6.3 ns），JSON 编码预编码 `,\"key\":` 片段、"
        "先按 `_scalarMax` 预留再 `AppendNoCheck`（AllTypes 132.8 → 98.9 µs，ValueTypes 171.5 → 79.5 ns），详见 2026-12-24 的报告。\n\n"
        "可以改进的点：\n\n"
        "1. **解码复用**：`Reset()` 把嵌套消息 wrapper（`Next`、`values` 的 303 个值）置空，下次解码重新分配，嵌套的 Dictionary 也要从零扩容；"
        "复用 wrapper 会改变 `Reset()` 的语义（调用方可能仍持有旧对象），需要维护者确认后再做；\n"
        "2. **JSON 编码的写入游标**：把 protobuf 编码的局部游标写法用到 JSON 编码上可能还有收益（未测量）。\n\n"
        "另外 C# 版 JSON 把 64 位整数写成带引号的字符串，而 Go 版写成数字：两个语言生成的 JSON 不一致（语义等价，C# 解码器两种都接受）。"
    ),
    "system_text_json": (
        "AllTypes JSON 编码第 2（1,309 MB/s，落后 BaoHuLu 约 4%），复用 `Utf8JsonWriter` 后每次只分配 312 B；"
        "ValueTypes 编码 1,604 MB/s，0 分配。"
        "解码是通用 converter 状态机 + 反射元数据，AllTypes 解码 503 MB/s、分配 622 KB（每次新建对象图），落后于 BaoHuLu 和 SpanJson/Utf8Json。"
        "反射版与源生成版在解码上几乎相同（源生成器只为序列化生成快速路径）；编码上两者相差 1%–2%，先后顺序在不同运行中会互换"
        "（本次 AllTypes 反射版快 1.9%、ValueTypes 反射版快 0.2%；解码 AllTypes 反射版快 1.6%、ValueTypes 源生成版快 0.2%），可以视为持平。"
    ),
    "system_text_json_sourcegen": (
        "AllTypes JSON 编码第 3（1,284 MB/s，与反射版只差约 2%）：源生成的快速路径直接调用 `Utf8JsonWriter.WriteNumber/WriteString(预编码属性名, 值)`，"
        "没有 converter 状态机分派。解码仍走通用 converter，与反射版几乎一样（495 MB/s）。"
    ),
    "newtonsoft_json": (
        "UTF-16 `TextWriter`/`TextReader` + 反射 contract，读取时基础类型经 `object` 装箱，map 的整数 key 要和字符串互转。"
        "AllTypes 编码 500 MB/s / 294 KB 分配，解码 244 MB/s / 836 KB 分配；JSON 编码吞吐约为 BaoHuLu 的 37%，解码约 43%，ValueTypes 约 19%–28%。"
        "附录中直接输出 `string` 的 `JsonConvert.SerializeObject` 也没有更快（304 µs，分配 825 KB）。"
    ),
    "spanjson": (
        "JSON 解码最快的库：AllTypes 747 MB/s、ValueTypes 1,470 MB/s；ValueTypes 编码 1,907 MB/s（121.64 ns，0 分配）排第 2，"
        "BaoHuLu 改进 JSON 编码模板后在这一维度领先 1.67×。"
        "AllTypes 编码 973 MB/s，是 BaoHuLu 的 0.72×；`SerializeToArrayPool` 需要从池中租借并在结束时归还 buffer，每次约 2 KB 分配。"
        "解码每次新建对象图，分配 527 KB（比 BaoHuLu 的复用方式多 34%）。"
    ),
    "utf8json": (
        "老牌高性能库在 .NET 10 上仍然很快：AllTypes 解码 631 MB/s（第 2），ValueTypes 解码是 BaoHuLu 的 1.07×；"
        "ValueTypes 编码 147.6 ns，BaoHuLu 改进 JSON 编码模板后快 2.02×。"
        "AllTypes 编码 971 MB/s，但 `SerializeUnsafe` 每次分配约 139 KB——其内部线程静态 buffer 默认只有 64 KB，128 KB 的输出每次都要扩容复制"
        "（这是根据分配量与 buffer 大小的推断）。项目已归档，不建议新项目使用。"
    ),
    "google_protobuf": (
        "二进制：ValueTypes 编码 16.46 ns（已包含 `CalculateSize()`，单独测量只有约 1.1 ns）排第 2，ValueTypes 解码 1,582 MB/s 排第 2。"
        "BaoHuLu 改进 protobuf 编码模板后 ValueTypes 编码从 19.1 ns 降到 6.29 ns（本次 Google.Protobuf 为 16.46 ns）：protoc 生成的 `InternalWriteTo` 用常量 tag 字节、"
        "1 字节 varint 快路径和一次 8 字节小端写入，慢路径都是 `NoInlining`；但它的写入位置 `state.position` 同样经由 `ref` 保存在内存中，"
        "每写一个字节都要 load/store 一次，这正是 BaoHuLu 改用局部游标后超过它的地方。"
        "AllTypes 编码 706 MB/s、解码 486 MB/s，明显落后于 BaoHuLu——`MapField` 的每个 entry 都要通过泛型 codec 计算大小并写入，"
        "解码时每个 map entry/嵌套消息都新建对象（810 KB/op，是所有 protobuf 库中最多的）。"
        "注意它会省略 map entry 中值为 0 的 key，AllTypes 输出比 canonical 少 122 字节。\n\n"
        "JSON（`JsonFormatter`/`JsonParser`）是所有库中最慢的（AllTypes 编码 269 MB/s、解码 148 MB/s，解码分配 2.58 MB/op）："
        "基于描述符反射、字段值装箱、UTF-16 `TextWriter`/`TextReader`，并且严格实现 proto3 JSON 映射（64 位整数加引号、带空格的格式，输出 149 KB）。"
        "它的定位是正确性与互操作，而不是性能。"
    ),
    "protobuf_net": (
        "使用 Stream API 时 AllTypes 编码 754 MB/s，是 protobuf 库中的第 2（BaoHuLu 是它的 2.98×）；但 `IBufferWriter` API 慢一倍（214 µs），"
        "因为 buffer-writer 模式不能回填长度前缀，每个子消息都要先测量一遍。小消息上固定开销高：ValueTypes 编码 87.4 ns、解码 114.0 ns，"
        "吞吐只有 BaoHuLu 的 7% / 14%。AllTypes 解码 447 MB/s，低于 Google.Protobuf（486 MB/s）。"
    ),
    "lightproto": (
        "源生成的序列化器使它在 protobuf-net 风格的 API 中最快：AllTypes 解码 669 MB/s（protobuf 第 2），ValueTypes 编码 22.47 ns"
        "（BaoHuLu 快 3.57×）。"
        "AllTypes 编码 714 MB/s，Stream 与 `IBufferWriter` 两种 API 几乎相同（116 µs vs 113 µs）；解码每次新建对象，分配 526 KB。"
    ),
}
_WHY_FASTER: dict[str, dict[str, str]] = {
    "spanjson": {
        "AllTypes_JSONDecode": _WHY_JSON_DECODE.format(lib="SpanJson"),
        "ValueTypes_JSONDecode": _WHY_JSON_DECODE.format(lib="SpanJson")
        + "ValueTypes 上这一点最明显：SpanJson 的完整解码（158 ns）比 `Utf8JsonReader` 单纯 tokenize（209 ns）还快。",
    },
    "utf8json": {
        "AllTypes_JSONDecode": _WHY_JSON_DECODE.format(lib="Utf8Json"),
        "ValueTypes_JSONDecode": _WHY_JSON_DECODE.format(lib="Utf8Json"),
    },
}

for _lib in LIBRARIES:
    _lib["performance_notes"] = _NOTES[_lib["id"]]
    _lib["why_faster"] = _WHY_FASTER.get(_lib["id"], {})

GLOBAL_TEXT = {
    "method_notes": (
        "- 核心指标 MB/s = canonical payload 字节数 × 10^9 ÷ ns/op ÷ 10^6；ns/op 为 BenchmarkDotNet 所有实际迭代（3 次 launch × 10 次迭代）的中位数。"
        "同时给出 ops/sec、B/op（`[MemoryDiagnoser]` 统计的托管堆分配）以及每 1000 次操作的 Gen0/Gen1 GC 次数（.NET 没有 Go 的 allocs/op）。\n"
        "- 所有库先通过 `verify` 语义校验（见 [README](../README.md#verify-校验了什么)），失败则不运行 benchmark。\n"
        "- 编码主指标使用各库的复用/池化 API（BaoHuLu `RentedBuffer`、STJ 复用 `Utf8JsonWriter`、SpanJson `SerializeToArrayPool`、"
        "Utf8Json `SerializeUnsafe`、Google.Protobuf `CalculateSize`+`WriteTo(Span)`、protobuf-net `Serialize(Stream)`、LightProto `Serialize(IBufferWriter)`），"
        "size 计算计入计时；分配版 API 在附录。\n"
        "- Decode：BaoHuLu 复用同一个 `Readonly*` 并在每次解码后 `Reset()`（与 Go 版一致），其它库每次新建对象；"
        "BaoHuLu 每次新建的对照见附录 `*DecodeFresh`（AllTypes JSON 233 µs、protobuf 86 µs，仍然分别排第 3 和第 1）。\n"
        "- Newtonsoft.Json 与 Google.Protobuf JSON 基于 UTF-16 `TextWriter`/`TextReader`，benchmark 经 UTF-8 `StreamWriter`/`StreamReader` 处理同一份 UTF-8 字节（转码计入）。\n"
        "- 输出格式差异（语义均一致，MB/s 统一按 canonical 大小计算）：BaoHuLu C# 把 64 位整数写成带引号的字符串（+3,060 / +10 字节）；"
        "Google.Protobuf JSON 是 proto3 JSON 映射（64 位整数加引号、带空格，`child_id` 用 proto 名），解码的是它自己的输出；"
        "Google.Protobuf 与 protobuf-net 的二进制输出省略 map entry 中为 0 的 key（−122 字节）。\n"
        "- 运行时机器上有其它负载（桌面应用，load average 约 {{load_average}}，共 {{cores}} logical cores），每个库的 3 次 launch 中位数一致性见 `results.json` 的 `launch_medians_ns`。"
    ),
    "appendix_intro": (
        "主指标之外的 API 变体（分配版编码、另一种复用 API、不复用对象的解码等），用于理解 API 选择带来的差异。"
    ),
    "excluded": (
        "- **Jil 2.17.0**：可以在 .NET 10 运行，但无法产出 canonical 格式——`byte[]` 被写成数字数组而不是 base64，"
        "`Dictionary<string, enum>` 的值只能写成枚举名（`JilDirective` 只能作用于成员），语义校验失败；项目自 2019 年起未更新。\n"
        "- **ServiceStack.Text**（商业许可，免费版有类型数配额）、**NetJSON**（使用面较小）未纳入；"
        "MessagePack-CSharp / MemoryPack 不是 JSON/protobuf 格式。\n"
        "- **simdjson 的 .NET 绑定**（SimdJsonSharp）多年未维护；C++ simdjson 的数字见 Go 版报告。"
    ),
    "go_vs_csharp": (
        "C# 版在 8 个维度中的 5 个快于 Go 版、3 个慢于 Go 版。JSON 解码改用流式读取器后，C# 的 AllTypes / ValueTypes 解码分别是 Go 的 1.75× / 2.12×"
        "（测量时 Go 版的 AllTypes 仍是 fastjson 先建 AST 再遍历）。Protobuf：AllTypes 编码 C# 是 Go 的 1.64×，ValueTypes 解码 1.28×；ValueTypes 编码 Go 的单遍 "
        "`ToProtobuf` 更快（C# 为 Go 的 0.75×），AllTypes 解码 C# 为 Go 的 0.92×。JSON 编码：AllTypes C# 为 Go 的 0.87×，ValueTypes 为 1.10×"
        "（C# 还多写了 64 位整数的引号，输出 242 vs 232 字节）。分配方面，C# AllTypes 解码每次 370–395 KB，Go 只有 134–182 KB（62 allocs/op）："
        "Go 版把字符串集中分配在 arena 中，C# 版每个字符串单独分配，`Reset()` 还会丢弃嵌套 wrapper。"
    ),
    "conclusion": (
        "1. **BaoHuLu C# 在 8 个维度全部是最快的实现。** Protobuf 四项领先第二名 1.58×–2.90×；JSON 编码领先 1.10×（AllTypes）和 1.86×（ValueTypes）；"
        "JSON 解码改用 QiWa.Common 的流式读取器后从第 3 升到第 1，领先 SpanJson 1.40×（AllTypes）和 1.34×（ValueTypes）。\n"
        "2. **流式读取器的关键不是“流式”本身，而是去掉通用层**：`Utf8JsonReader` 也是流式的，但它的 tokenize 状态机、`ValueSpan` 与第二遍数字解析"
        "占了原实现一半以上的时间；专用读取器直接在字节上读字段名和值，并且让位置留在局部变量里。\n"
        "3. **一个库同时覆盖 JSON 和 protobuf**：其它库要么只做一种格式，要么（Google.Protobuf）JSON 很慢；BaoHuLu 两种格式都是第一，"
        "AllTypes 解码的分配也是所有库中最少的（JSON 370 KB，SpanJson 527 KB，STJ 622 KB）。\n"
        "4. **剩余方向**：解码时复用嵌套 wrapper 会改变 `Reset()` 语义，需维护者确认；JSON 编码可尝试局部写入游标。\n"
        "5. **依赖**：生成代码使用 QiWa.Common 新增的 `QiWa.Common.Json`（分支 `feat/json-reader`），NuGet 上的 0.2.7 还没有这些 API；"
        "生成的 csproj 在本地源码不存在时回退到 0.3.0，需要先发布。C# 与 Go 版生成的 JSON 对 64 位整数的表示仍不一致。"
    ),
}
