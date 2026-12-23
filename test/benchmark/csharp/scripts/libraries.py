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
        "version": "当前工作区（`hulu` builtin:csharp 生成）+ QiWa.Common 0.2.3",
        "url": "https://github.com/ahfuzhang/BaoHuLu",
        "capabilities": BOTH_CAPS,
        "coverage": "JSON + Protobuf（8 个维度）",
        "api": "生成代码：`ToJSON(ref RentedBuffer)` / `FromJSON(ReadOnlySpan<byte>)` / `ToProtobuf(ref RentedBuffer)` / `FromProtobuf(ReadOnlySpan<byte>)`，解码复用 `Readonly*` + `Reset()`",
        "implementation": (
            "BaoHuLu 为每个 message 生成两个 C# `partial struct`：可写的 `AllTypes`（编码）和只读的 `ReadonlyAllTypes`（解码）。"
            "编码直接向 QiWa.Common 的 `RentedBuffer`（`ArrayPool` 租借的 byte[]）追加 UTF-8 字节，字段名是 `\"...\"u8` 常量，"
            "不经过反射或 `Utf8JsonWriter`；protobuf 编码先 `ProtobufSize()` 计算长度再顺序写入。"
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
        "appendix_notes": "`AllTypes_ProtobufEncodeBufferWriter`：`Serializer.Serialize(IBufferWriter<byte>, T)`（复用 `ArrayBufferWriter`），AllTypes 上约慢 2 倍；ValueTypes（无子消息）上反而略快（约 83 ns vs 92 ns，见首轮运行），主指标统一使用 Stream API。",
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
# Analysis (based on the 2026-12-23 run on Apple M5 / .NET 10.0.15; see reports/results.json)
# ---------------------------------------------------------------------------

# Shared explanations, referenced from several libraries.
_WHY_STJ_ALLTYPES_ENCODE = (
    "差距集中在 map 密集的部分，而不是字符串：逐组删除字段的消融实验（同一输入，两边同时删除）显示，"
    "删掉 10 个整数 key 的 map（3,030 个 entry）后差距缩小约 7–13 µs，删掉 `values`（303 个嵌套 ValueTypes）后缩小约 4–9 µs（两次运行的范围；总差距约 23–27 µs），只剩标量骨架时两者只差约 0.6 µs；"
    "而在字符串（`StringValue`/`Tags`）、`bytes`/`m13` 和字符串 key 的 map 上 BaoHuLu 反而更快。"
    "原因是 BaoHuLu 的 `RentedBuffer` 以“小片段追加”为单位：一个整数 key 的 entry 要调用 5 次 `Append`"
    "（`\"`、key、`\":`、value、分隔符），每次都做一次 `Extend` 容量检查并返回一个 `Error` 结构体；"
    "嵌套 ValueTypes 每个字段 4–6 次 `Append`，且 64 位整数额外写引号。`Utf8JsonWriter` 每个属性/值只做一次容量检查，"
    "并把 `,\"name\":` 作为一个预编码片段一次写入（源生成器的快速路径直接调用 `WriteNumber(encodedName, value)`）。"
    "此外 BaoHuLu 对 `bytes` 使用 `Convert.ToBase64String` 产生临时字符串（约 10.7 KB/op 分配），STJ 用 `Base64.EncodeToUtf8` 直接写入。"
)
_WHY_SMALL_JSON_ENCODE = (
    "ValueTypes 只有 14 个标量字段（232 字节），固定开销占主导。BaoHuLu 每个字段要 4–6 次 `RentedBuffer.Append`"
    "（每次 `Extend` 检查 + `Error` 返回值），64 位整数还要多写两个引号（输出 242 字节）；"
    "{lib} 每个字段只有一次“预编码属性名 + 数字格式化”的写入，容量检查和调用次数只有 BaoHuLu 的几分之一。"
)
_WHY_JSON_DECODE = (
    "BaoHuLu C# 的 `FromJSON` 建立在 `System.Text.Json.Utf8JsonReader` 之上。实测仅用 `Utf8JsonReader` 把 canonical JSON "
    "完整 tokenize 一遍（不做任何字段处理）就需要约 137 µs（AllTypes）/ 209 ns（ValueTypes）：reader 要维护深度位栈、做完整的结构/UTF-8 校验、"
    "为每个 token 计算 `ValueSpan` 和转义标记。BaoHuLu 在此之上再用 `SequenceEqual` 的 if/else 链匹配字段名（AllTypes 36 个分支，平均要比较一半），"
    "并对 `ValueSpan` 再调用一次 `Utf8Parser` 解析数字（第二遍扫描）。{lib} 自带专用的 UTF-8 读取器，"
    "直接在字节流上边扫描边解析数字/字符串，属性名按长度 + 8 字节整数比较一次命中，因此没有 `Utf8JsonReader` 这层通用 tokenizer 的成本。"
)

_NOTES: dict[str, str] = {
    "baohulu": (
        "BaoHuLu C# 在 4 个 protobuf 维度中的 3 个排名第一，AllTypes Protobuf 编码 927 MB/s、解码 978 MB/s，分别是第二名的 1.31× 和 1.53×；"
        "ValueTypes Protobuf 解码（20 ns，0 分配）是 Google.Protobuf 的 1.9×。JSON 方面四个维度都排在第 3–5 名，"
        "比 Newtonsoft.Json / Google.Protobuf JSON 快 2–6 倍，但落后于 System.Text.Json（编码）和 SpanJson/Utf8Json（解码、小消息编码）。\n\n"
        "可以改进的点（均由本次测量定位）：\n\n"
        "1. **JSON 编码的 `bytes` 字段**：`Convert.ToBase64String` 每个字段/map 值都分配一个字符串（AllTypes 约 10.7 KB/op），"
        "可改为 `Base64.EncodeToUtf8` 直接写入 `RentedBuffer`；\n"
        "2. **JSON 编码的追加粒度**：把 `\"key\":` 和分隔符合并为一个预编码片段、整数 key 的 map entry 只做一次 `Extend`，"
        "可以消除大部分与 `Utf8JsonWriter` 的差距（见“与其它库的比较”中的消融数据）；\n"
        "3. **JSON 解码**：`Utf8JsonReader` 本身就占 AllTypes 解码时间的约 58%，要超过 SpanJson 需要自带专用扫描器；"
        "字段名匹配可从线性 `SequenceEqual` 链改为按长度/首 8 字节 switch；\n"
        "4. **小消息 protobuf 编码**：tag 走通用 `WriteVarint`、fixed64/double 逐字节写入、每次写入都 `Extend`，"
        "可改为预计算 tag 字节 + `BinaryPrimitives.WriteUInt64LittleEndian` + 一次性 `Extend(ProtobufSize())`（Go 版模板在 commit `1fa9ff9` 中对 fixed 字段做了同样的优化）；\n"
        "5. **解码复用**：`Reset()` 把嵌套消息 wrapper（`Next`、`values` 的 303 个值）置空，且每个 map key/字符串都重新分配，"
        "复用对象只比每次新建少 25% 分配（395 KB vs 527 KB），而 Go 版借助字符串 arena 只有 182 KB / 62 allocs。\n\n"
        "另外 C# 版 JSON 把 64 位整数写成带引号的字符串，而 Go 版写成数字：两个语言生成的 JSON 不一致（语义等价，C# 解码器两种都接受）。"
    ),
    "system_text_json": (
        "AllTypes JSON 编码第 2（1,172 MB/s），复用 `Utf8JsonWriter` 后每次只分配 312 B；ValueTypes 编码 1,507 MB/s，0 分配。"
        "解码是通用 converter 状态机 + 反射元数据，AllTypes 解码 463 MB/s、分配 622 KB（每次新建对象图），落后于 BaoHuLu 和 SpanJson/Utf8Json。"
        "反射版与源生成版在解码上几乎相同（源生成器只为序列化生成快速路径），编码上源生成版快约 3%。"
    ),
    "system_text_json_sourcegen": (
        "AllTypes JSON 编码第 1（1,207 MB/s）：源生成的快速路径直接调用 `Utf8JsonWriter.WriteNumber/WriteString(预编码属性名, 值)`，"
        "没有 converter 状态机分派。解码仍走通用 converter，与反射版几乎一样（463 MB/s）。"
    ),
    "newtonsoft_json": (
        "UTF-16 `TextWriter`/`TextReader` + 反射 contract，读取时基础类型经 `object` 装箱，map 的整数 key 要和字符串互转。"
        "AllTypes 编码 413 MB/s / 294 KB 分配，解码 235 MB/s / 836 KB 分配，约为 BaoHuLu 的 40%–45%。"
        "附录中直接输出 `string` 的 `JsonConvert.SerializeObject` 也没有更快（331 µs，分配 825 KB）。"
    ),
    "spanjson": (
        "JSON 解码最快的库：AllTypes 700 MB/s、ValueTypes 1,384 MB/s，也是 ValueTypes 编码最快（1,680 MB/s，0 分配）。"
        "AllTypes 编码 906 MB/s，略低于 BaoHuLu；`SerializeToArrayPool` 需要从池中租借并在结束时归还 buffer，每次约 2 KB 分配。"
        "解码每次新建对象图，分配 527 KB（比 BaoHuLu 的复用方式多 34%）。"
    ),
    "utf8json": (
        "老牌高性能库在 .NET 10 上仍然很快：AllTypes 解码 592 MB/s（第 2），ValueTypes 编码/解码分别是 BaoHuLu 的 1.10×/1.08×。"
        "AllTypes 编码 834 MB/s，但 `SerializeUnsafe` 每次分配约 139 KB——其内部线程静态 buffer 默认只有 64 KB，128 KB 的输出每次都要扩容复制"
        "（这是根据分配量与 buffer 大小的推断）。项目已归档，不建议新项目使用。"
    ),
    "google_protobuf": (
        "二进制：ValueTypes 编码最快（17.8 ns，且已包含 `CalculateSize()`），ValueTypes 解码 1,552 MB/s 排第 2；"
        "AllTypes 编码 652 MB/s、解码 444 MB/s，明显落后于 BaoHuLu——`MapField` 的每个 entry 都要通过泛型 codec 计算大小并写入，"
        "解码时每个 map entry/嵌套消息都新建对象（810 KB/op，是所有 protobuf 库中最多的）。"
        "注意它会省略 map entry 中值为 0 的 key，AllTypes 输出比 canonical 少 122 字节。\n\n"
        "JSON（`JsonFormatter`/`JsonParser`）是所有库中最慢的（AllTypes 编码 250 MB/s、解码 137 MB/s，解码分配 2.6 MB/op）："
        "基于描述符反射、字段值装箱、UTF-16 `TextWriter`/`TextReader`，并且严格实现 proto3 JSON 映射（64 位整数加引号、带空格的格式，输出 149 KB）。"
        "它的定位是正确性与互操作，而不是性能。"
    ),
    "protobuf_net": (
        "使用 Stream API 时 AllTypes 编码 707 MB/s，是 protobuf 库中的第 2；但 `IBufferWriter` API 慢一倍（230 µs），"
        "因为 buffer-writer 模式不能回填长度前缀，每个子消息都要先测量一遍。小消息上固定开销高：ValueTypes 编码 92 ns、解码 118 ns，"
        "只有 BaoHuLu 的 29% / 17%。AllTypes 解码 427 MB/s，与 Google.Protobuf 接近。"
    ),
    "lightproto": (
        "源生成的序列化器使它在 protobuf-net 风格的 API 中最快：AllTypes 解码 640 MB/s（protobuf 第 2），ValueTypes 编码 24 ns（略快于 BaoHuLu）。"
        "AllTypes 编码 672 MB/s，Stream 与 `IBufferWriter` 两种 API 几乎相同；解码每次新建对象，分配 526 KB。"
    ),
}

_WHY_FASTER: dict[str, dict[str, str]] = {
    "system_text_json": {
        "AllTypes_JSONEncode": _WHY_STJ_ALLTYPES_ENCODE,
        "ValueTypes_JSONEncode": _WHY_SMALL_JSON_ENCODE.format(lib="System.Text.Json"),
    },
    "system_text_json_sourcegen": {
        "AllTypes_JSONEncode": _WHY_STJ_ALLTYPES_ENCODE,
        "ValueTypes_JSONEncode": _WHY_SMALL_JSON_ENCODE.format(lib="源生成的快速路径"),
    },
    "spanjson": {
        "AllTypes_JSONDecode": _WHY_JSON_DECODE.format(lib="SpanJson"),
        "ValueTypes_JSONDecode": _WHY_JSON_DECODE.format(lib="SpanJson")
        + "ValueTypes 上这一点最明显：SpanJson 的完整解码（168 ns）比 `Utf8JsonReader` 单纯 tokenize（209 ns）还快。",
        "ValueTypes_JSONEncode": _WHY_SMALL_JSON_ENCODE.format(lib="SpanJson 为类型编译的 formatter"),
    },
    "utf8json": {
        "AllTypes_JSONDecode": _WHY_JSON_DECODE.format(lib="Utf8Json"),
        "ValueTypes_JSONDecode": _WHY_JSON_DECODE.format(lib="Utf8Json"),
        "ValueTypes_JSONEncode": _WHY_SMALL_JSON_ENCODE.format(lib="Utf8Json 的 IL Emit formatter"),
    },
    "google_protobuf": {
        "ValueTypes_ProtobufEncode": (
            "protoc 生成的 `WriteTo` 对每个字段调用 `WriteRawTag(常量字节)` 写入预先计算好的 tag，fixed64/double 用一次 8 字节小端写入，"
            "`WriteContext` 在 `ref struct` 中持有 span，只在剩余空间不足时才走慢路径。BaoHuLu 的 `ToProtobuf` 每个字段调用两次 helper"
            "（`WriteTag` + 值），tag 每次都经过通用 `WriteVarint`（长度计算 + switch），`WriteFixed64` 逐字节写 8 次，且每次 helper 都 `Extend` 检查容量。"
            "59 字节、14 个字段的消息上这些固定开销决定了结果；在 AllTypes 上 BaoHuLu 反而快 1.42×。"
        ),
    },
    "lightproto": {
        "ValueTypes_ProtobufEncode": (
            "与 Google.Protobuf 相同的原因：源生成的 writer 使用预计算 tag 和整块写入 fixed 字段，而 BaoHuLu 的 tag 走通用 varint、fixed64 逐字节写入、"
            "每个 helper 都检查容量。差距很小（24.5 vs 26.4 ns），在 AllTypes 上 BaoHuLu 快 1.38×。"
        ),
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
        "BaoHuLu 每次新建的对照见附录 `*DecodeFresh`（AllTypes JSON 249 µs、protobuf 93 µs，仍然分别排第 3 和第 1）。\n"
        "- Newtonsoft.Json 与 Google.Protobuf JSON 基于 UTF-16 `TextWriter`/`TextReader`，benchmark 经 UTF-8 `StreamWriter`/`StreamReader` 处理同一份 UTF-8 字节（转码计入）。\n"
        "- 输出格式差异（语义均一致，MB/s 统一按 canonical 大小计算）：BaoHuLu C# 把 64 位整数写成带引号的字符串（+3,060 / +10 字节）；"
        "Google.Protobuf JSON 是 proto3 JSON 映射（64 位整数加引号、带空格，`child_id` 用 proto 名），解码的是它自己的输出；"
        "Google.Protobuf 与 protobuf-net 的二进制输出省略 map entry 中为 0 的 key（−122 字节）。\n"
        "- 运行时机器上有其它负载（load average 约 3.3 / 10 核），每个库的 3 次 launch 中位数一致性见 `results.json` 的 `launch_medians_ns`。"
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
        "C# 版在 8 个维度中的 7 个慢于 Go 版，差距主要在编码：JSON 编码只有 Go 的 0.50–0.66×，protobuf 编码 0.54–0.73×。"
        "Go 版向 `[]byte` 直接 append，内联后几乎没有额外检查；C# 版每次 `RentedBuffer.Append`/`Write*` 都要 `Extend` 检查容量并经过数组边界检查，"
        "fixed64 逐字节写入，`bytes` 还要经过 base64 临时字符串。解码差距较小（0.90–0.95×），ValueTypes protobuf 解码 C# 反而快 1.14×"
        "（两边都是 0 分配的按字段号 switch 解码循环，具体原因本次未深入分析）。分配方面，C# AllTypes 解码每次 395 KB，Go 只有 134–182 KB："
        "Go 版把字符串集中分配在 arena 中（每次只有 62 次分配），C# 版每个字符串、每个 map key 单独分配，`Reset()` 还会丢弃嵌套 wrapper。"
    ),
    "conclusion": (
        "1. **Protobuf：BaoHuLu C# 是最快的实现。** AllTypes 编码/解码分别领先第二名 1.31× / 1.53×（对 Google.Protobuf 是 1.42× / 2.20×），"
        "ValueTypes 解码领先 1.90×；唯一落后的是 ValueTypes 编码（Google.Protobuf 快 1.48×，LightProto 快 1.08×），原因是小消息上的逐字段固定开销。\n"
        "2. **JSON：BaoHuLu C# 处于第一梯队但不是最快。** 编码落后 System.Text.Json 约 20%（差距在 map entry 的追加粒度和 base64 临时字符串），"
        "解码上 SpanJson 快 1.29–1.72×（根本原因是建立在 `Utf8JsonReader` 之上，它的 tokenize 成本已占解码时间一半以上）。"
        "与最常用的 Newtonsoft.Json 相比快 2.3–3.6 倍，与 Google.Protobuf 的 JSON 相比快 3.9–4.9 倍。\n"
        "3. **一个库同时覆盖 JSON 和 protobuf**：其它库要么只做一种格式，要么（Google.Protobuf）JSON 很慢；BaoHuLu 两种格式都在第一梯队，"
        "AllTypes 解码的分配也是所有库中最少的（395 KB，STJ 622 KB，Google.Protobuf 810 KB）。\n"
        "4. **优化方向**（均由本次测量定位）：小消息 protobuf 编码的 tag 预计算 + 整块写 fixed 字段 + 一次性 `Extend`；JSON 编码合并追加片段、base64 直接写 UTF-8；"
        "JSON 解码改用专用扫描器或至少把字段匹配改为按长度 switch；解码复用嵌套对象和字符串。其中 fixed 字段整块写入与 Go 版模板最近的优化（commit `1fa9ff9`，改用 `binary.LittleEndian.PutUint64/32`）是同一思路，可以直接移植到 C# 模板/QiWa.Common。\n"
        "5. 另外发现两个与性能无关的问题：C# 与 Go 版生成的 JSON 对 64 位整数的表示不一致；NuGet 上的 QiWa.Common 0.2.5 包缺少 DLL，无法使用。"
    ),
}
