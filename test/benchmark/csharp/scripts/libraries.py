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
            "JSON 解码基于 `System.Text.Json.Utf8JsonReader` 逐 token 读取，字段匹配是按字段顺序展开的 `SequenceEqual` if/else 链，"
            "数字用 `Utf8Parser` 直接从 UTF-8 解析；protobuf 解码是按字段号 `switch` 的手写 varint/fixed 读取，带深度/长度等安全检查。"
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
# Analysis (based on the 2026-12-24 13:46 run on Apple M5 Ultra / .NET 10.0.16; see reports/results.json)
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
        "BaoHuLu C# 在 8 个维度中的 6 个排名第一。Protobuf 四个维度全部第一：AllTypes 编码 2,248.55 MB/s（36.0 µs），"
        "是第二名 protobuf-net 的 2.98×、Google.Protobuf 的 3.19×；AllTypes 解码 1,048.57 MB/s（77.1 µs），"
        "是第二名 LightProto 的 1.57×；ValueTypes 编码 6.29 ns，是 Google.Protobuf（16.46 ns）的 2.62×；"
        "ValueTypes 解码 16.32 ns，是 Google.Protobuf（37.30 ns）的 2.29×；编码都是 0 分配。"
        "JSON：两个编码维度都排第 1——AllTypes 编码 1,360.34 MB/s（System.Text.Json 反射版的 1.04×、源生成版的 1.06×），"
        "ValueTypes 编码 73.01 ns（SpanJson 的 1.67×、System.Text.Json 反射版的 1.98×），且都是 0 分配；"
        "两个解码维度排第 3，落后于 SpanJson 和 Utf8Json。\n\n"
        "**Protobuf 编码模板改进**：`templates/csharp/methods/ToProtobuf.cs.tpl` 改为“局部写入游标”——"
        "连续的定长标量字段放在一个块里，先取一次 `Span<byte> _s = buf.Data.AsSpan(buf.Length)`，写入位置保存在局部变量 `int _p` 中，块结束时 `buf.Length += _p` 一次；"
        "map entry、string/bytes、repeated、嵌套消息在各自的 `Extend` 之后同样经由局部游标写入 tag/长度/内容，调用嵌套 `ToProtobuf(ref buf)` 前先写回 `buf.Length`；"
        "varint 只内联 1 字节快路径（`_PbPutVarint`），多字节部分放在 `NoInlining` 的 `_PbPutVarintSlow` 中。容量预留规则（`_scalarMax` 不变式）不变。"
        "原因：改进前每写一个字节都要通过 `ref RentedBuffer` 读写 `buf.Length`、重新读取 `buf.Data` 与数组长度（JIT 无法证明字节写入不会改到 `Length` 字段，"
        "Tier-1 汇编中每个 tag 字节都跟着一次 load/add/store）；Google.Protobuf 的 `WriteContext` 也是同样的写法，所以两者原来差不多快。"
        "放进局部变量后写入位置留在寄存器里，ValueTypes 的 Tier-1 机器码从 6,992 字节降到 1,596 字节。"
        "与 22:09 的运行（`test/benchmark/reports_csharp_macos_m5_20261223_2209/`）相比："
        "AllTypes Protobuf 编码 81.0 → 36.0 µs（−56%），ValueTypes Protobuf 编码 19.1 → 6.29 ns（−67%，排名从第 2 升到第 1）；"
        "附录中分配版 `AllTypes_ProtobufEncodeToArray` 84.7 → 40.5 µs（−52%）。"
        "旧模板、改进前模板与新模板生成的 protobuf 字节完全一致（`test/integration/csharp-contract` 的全类型 AllTypes，以及覆盖所有 packed/repeated/map 值类型、多字节/负数 varint、空值和缓冲区扩容路径的额外用例）。"
        "其它维度的代码没有改动，变化主要来自运行间波动（ValueTypes Protobuf 解码 17.1 → 16.3 ns；本次 load average 约 2.05 / 1.80 / 1.72）。\n\n"
        "**JSON 编码模板改进（22:09 那次运行）**：`templates/csharp/methods/ToJSON.cs.tpl`："
        "字段名在生成时拼成 `,\"key\":` 常量一次写入；方法入口按所有定长标量字段的上界之和（生成时的常量 `_scalarMax`）`Extend` 一次，"
        "之后标量字段只用 `RentedBuffer.AppendNoCheck`；变长字段（字符串、bytes、嵌套消息、repeated、map）自己预留，结束时再预留 `_scalarMax`；"
        "整数 key 的 map entry 和数字数组元素每个只做一次 `Extend`；每个字段以 `,` 开头、结束时把第一个 `,` 改成 `{`，去掉了逐字段的 `_first` 判断；"
        "`bytes` 用 `Base64.EncodeToUtf8` 直接写入 buffer，不再经过 `Convert.ToBase64String` 临时字符串。"
        "与同一台机器上改进前的运行（`test/benchmark/reports_csharp_macos_m5_20261223_2050/`）相比（22:09 那次的数字）："
        "AllTypes JSON 编码 132.8 → 98.9 µs（−26%，分配 10,728 → 0 B/op，排名从第 3 升到第 1），"
        "ValueTypes JSON 编码 171.5 → 79.5 ns（−54%，排名从第 5 升到第 1）；附录中分配版 `AllTypes_JSONEncodeToArray` 146.4 → 108.7 µs（−26%）。"
        "当时其它维度没有改动，变化在 ±1% 以内。"
        "改进前的消融实验已经指出差距来自追加粒度：一个整数 key 的 map entry 要 5 次 `Append`（每次一个 `Extend` 检查），"
        "嵌套 ValueTypes 每个字段 4–6 次；现在一个整数 key 的 entry 是 1 次 `Extend` + 4 次无检查写入，一个标量字段是 2–3 次无检查写入。\n\n"
        "可以改进的点（均由测量定位）：\n\n"
        "1. **JSON 解码**：`Utf8JsonReader` 本身就占 AllTypes 解码时间的一半以上，要超过 SpanJson 需要自带专用扫描器；"
        "字段名匹配可从线性 `SequenceEqual` 链改为按长度/首 8 字节 switch；\n"
        "2. **JSON 编码的写入游标**：`ToJSON` 现在也是先 `Extend` 再 `AppendNoCheck`，每次写入仍然要经过 `ref RentedBuffer` 读写 `buf.Length`；"
        "把 protobuf 编码的局部游标写法用到 JSON 编码上可能还有收益（未测量）；\n"
        "3. **解码复用**：`Reset()` 把嵌套消息 wrapper（`Next`、`values` 的 303 个值）置空，且每个 map key/字符串都重新分配，"
        "复用对象只比每次新建少 25% 分配（395 KB vs 527 KB），而 Go 版借助字符串 arena 只有 182 KB / 62 allocs。\n\n"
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
        "C# 版在 8 个维度中的 5 个慢于 Go 版、3 个快于 Go 版。Protobuf：AllTypes 编码 C# 是 Go 的 1.64×；"
        "ValueTypes 编码 Go 新版单遍 `ToProtobuf` 快 1.36×（C# 为 Go 的 0.73×）；AllTypes 解码 C# 为 Go 的 0.94×；"
        "ValueTypes 解码 C# 为 Go 的 1.33×。JSON 编码：AllTypes C# 为 Go 的 0.85×，ValueTypes 为 Go 的 1.20×"
        "（C# 还多写了 64 位整数的引号，输出 242 vs 232 字节）；JSON 解码 C# 为 Go 的 0.92–0.96×。"
        "分配方面，C# AllTypes 解码每次 395 KB，Go 只有 134–182 KB（62 allocs/op）：Go 版把字符串集中分配在 arena 中，"
        "C# 版每个字符串、每个 map key 单独分配，`Reset()` 还会丢弃嵌套 wrapper。"
    ),
    "conclusion": (
        "1. **Protobuf：BaoHuLu C# 在四个维度都是最快的实现。** AllTypes 编码/解码分别领先第二名 2.98× / 1.57×（对 Google.Protobuf 是 3.19× / 2.16×），"
        "ValueTypes 编码/解码领先 Google.Protobuf 2.62× / 2.29×。改用局部写入游标后，AllTypes 编码 81.0 → 36.0 µs，ValueTypes 编码 19.1 → 6.29 ns（之前排第 2）。\n"
        "2. **JSON 编码：BaoHuLu C# 在两个维度都排第 1。** AllTypes 1,360 MB/s，是 System.Text.Json（反射版）的 1.04×、源生成版的 1.06×；"
        "ValueTypes 73.0 ns，是 SpanJson 的 1.67×、System.Text.Json 的 1.98×；两者都是 0 分配。"
        "JSON 编码模板改进前分别排第 3 和第 5（132.8 µs / 171.5 ns）。\n"
        "3. **JSON 解码仍排第 3。** SpanJson 快 1.31–1.74×，Utf8Json 快 1.07–1.11×，根本原因是 BaoHuLu 建立在 `Utf8JsonReader` 之上，它的 tokenize 成本已占解码时间一半以上。"
        "整体上与最常用的 Newtonsoft.Json 相比快 2.3–5.3 倍，与 Google.Protobuf 的 JSON 相比快 3.8–10.9 倍。\n"
        "4. **一个库同时覆盖 JSON 和 protobuf**：其它库要么只做一种格式，要么（Google.Protobuf）JSON 很慢；BaoHuLu 两种格式都在第一梯队，"
        "AllTypes 解码的分配也是所有库中最少的（395 KB，STJ 622 KB，Google.Protobuf 810 KB）。\n"
        "5. **优化方向**：protobuf 编码（常量 tag + 整块写 fixed 字段 + 先预留后无检查写入 + 局部写入游标）和 JSON 编码"
        "（预编码 `,\"key\":` 片段 + 先预留后 `AppendNoCheck` + base64 直接写 UTF-8）都已完成；"
        "剩下的方向是 JSON 解码改用专用扫描器或至少把字段匹配改为按长度 switch，解码时复用嵌套对象和字符串，"
        "以及把局部写入游标用到 JSON 编码上（未测量）。\n"
        "6. 另外发现两个与性能无关的问题：C# 与 Go 版生成的 JSON 对 64 位整数的表示不一致；NuGet 上的 QiWa.Common 0.2.6 仍缺少生成代码使用的 `RentedBuffer.AppendNoCheck` 等 API。"
        "本次 benchmark 通过 `-p:QiWaCommonProject=...` 使用本地 QiWa.Common 源码。"
    ),
}
