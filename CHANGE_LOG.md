* 2027-01-01（未发布，分支 `feat/go-json-jsonscan`）：C# 模板的 Protobuf 编码（`ToProtobuf`）改为永远成功、不抛异常；连续的标量字段不再逐次做边界检查。
  - 原因：ValueTypes Protobuf 编码 6.13 ns，是 Go（4.58 ns）的 0.75×。tag 字节和 `_scalarMax` 本来就是生成时算好的常量，`Extend` 也已内联；反汇编显示开销在每次写入的 `Span` 边界检查（`_s[_p++]` 和 `Slice` 各一次，每个字段 2～4 次）、`int` 游标的符号扩展，以及写入后 JIT 无法证明 `this` 没被改写，每个字段的值都要重新从内存读一次。另外，编码库应当百分之百成功，原来的代码在以下情况会抛异常：`default(RentedBuffer)`（`Extend` 内 `NullReferenceException`）；字段在判断和写入之间被另一个线程改掉（`NullReferenceException`、`ArgumentNullException`，写入超出预留空间时 `IndexOutOfRangeException`/`ArgumentException`）；遍历 List 时 List 被修改（`InvalidOperationException`）。
  - csharp（`templates/csharp/methods/ToProtobuf.cs.tpl`、`partials/helpers.tpl`）：
    - 所有预留都通过 `_PbReserve` / `_PbRoom`：空间不够就扩容（`NoInlining` 的 `_PbGrow`），`Data` 为 null 的 `default(RentedBuffer)` 当作空缓冲区，新租一块。生成的 `ToProtobuf` 里没有 `throw`。
    - 计算长度和写入用同一份值：string、bytes、map、wrapper 字段先读到局部变量；List 先取一次 `CollectionsMarshal.AsSpan` 快照，`ProtobufSize()` 和 `ToProtobuf` 都不再用枚举器。packed varint 是唯一分两遍（先算长度再写）的写法，第二遍写每个元素前检查剩余空间（多预留 10 字节，元素不变时这个检查不会扩容）。嵌套 message 写的比 `ProtobufSize()` 多时，后面的预留照样扩容。
    - 标量段改为 `ref byte _d` + `nint _p` 写入。段入口的 `_PbRoom(ref buf, _scalarMax)` 单独检查剩余空间 >= `_scalarMax`（不依赖前面的预留，也不依赖 `ProtobufSize()` 与嵌套 message 实际写入一致），不够就扩容。`_scalarMax` 是生成时算出的所有标量字段最大编码长度之和，段内写入不会越过这块空间。段末的 `Debug.Assert(_p <= _scalarMax)` 可以在 Debug 构建里发现模板算错 `_scalarMax` 的情况。方法开头的 `Extend(_scalarMax)` 因此多余，已删除。
    - 标量字段的值先读到局部变量 `_v<字段名>`，定长值用 `Unsafe.WriteUnaligned` 写入（大端机器上先调用 `ReverseEndianness`）。1 字节 tag 的 varint/bool/enum 字段用 `_PbPutTagVarint`：值 < 0x80 时 tag 和值合成一次 16 位写入。新增模板函数 `fn/csRefTag`、`fn/csRefTagVarint`。
    - 输出字节不变。
  - 仍然无法保证的情况（.NET 或 QiWa.Common 本身的限制）：另一个线程在原地修改 `Dictionary`（枚举器抛异常）或对 `List` 做 `Add`/`Remove`/`Clear`（.NET 10 的 `CollectionsMarshal.AsSpan` 发现内部状态不一致时抛 `ConcurrentOperationsNotSupported`），这两种集合本来就不支持并发修改；`buf.Length` 被调用方设成负数或超过容量；message 超过 2 GB 或内存不足；message 之间有环（无限递归）。
  - 测试：
    - 差分测试：用 HEAD 模板和新模板为 AllTypes/Shapes/Symmetry 各生成一份代码（共 35 种 message，含 5 字节 tag `big_tag`、2 字节 tag 的 enum、`@decimal`），编进同一个程序。随机填充字段（加权加入 varint 各字节数的边界、int/long 最值、负数、NaN/±Inf/-0.0、未知 enum 值、嵌套 message、字符串/bytes/repeated），随机缓冲区前缀，初始容量从 1 开始（强制扩容），约 1/8 的用例直接传 `default(RentedBuffer)`，逐字节比较输出。Release 每种 20 万例共 11.2 亿字节一致，Debug（Assert 生效）每种 2 万例一致。
    - 并发压力测试：一个线程不停修改共享的 AllTypes（替换 string/bytes/wrapper/map/List，原地改 List 元素的值，改嵌套的 Child 和 `next` 里的字段），3 个线程同时编码（部分用 `default(RentedBuffer)`），60 秒：新代码 1.27 亿次编码、0 次异常；旧代码同样条件下 3509 万次编码、692 万次异常。
    - 扩容路径：删掉生成代码里变长字段之前的预留，每种 5 万例仍一致。变异测试：快路径放宽为 `< 0x100`、32 位定长值写错、2 字节 tag 少写一字节，3 个都被差分测试发现；`_scalarMax` 改小后 Debug 下 Assert 触发。
    - 生成的 xunit 测试：AllTypes 177/179、Symmetry 401/407 通过。失败的都是 YAML roundtrip，用 HEAD 模板生成的代码失败的是同样这些用例，与本次改动无关。benchmark `verify` 全部通过，`go test ./cmd/... ./internal/...` 通过。
  - perf（Apple M5 Ultra，.NET 10，BenchmarkDotNet `--launchCount 2 --warmupCount 5 --iterationCount 15`）：ValueTypes Protobuf 编码 6.04 → 3.16 ns（−48%，Go 为 4.58 ns，Rust 为 3.17 ns）；AllTypes Protobuf 编码 35.4 → 32.1 µs（−9%）。全局报告 `test/benchmark/reports_macos_m5_ultra_20270101_1229/`（`--count 3`）：ValueTypes 6.1 → 3.15 ns、AllTypes 35.4 → 32.0 µs，均为第 2/12（第 1 为 BaoHuLu (rust)，ValueTypes 上只差 0.02%）。

* 2026-12-31（未发布，分支 `feat/go-json-jsonscan`）：Go 模板的 Protobuf 编码（`ToProtobufByAppend`）减少函数调用、ValueTypes 这类嵌套 message 改为单遍写入。
  - 原因：AllTypes Protobuf 编码 profile（Apple M5 Ultra，58.6 µs）中 `utils.AppendVarint` 占 33%：内联成本 386，超过预算 80，连编译期常量 tag 也要走一次函数调用；嵌套 message 先 `ProtobufSize()` 再写入，占 25%。
  - golang（`dependencies/golang/utils`，模板 `templates/golang`）：
    - `AppendVarint` 只保留 1 字节快路径（内联成本 71），2～10 字节移到 `//go:noinline` 的 `appendVarintSlow`。`AppendTag`/`AppendSint32`/`AppendSint64`/`AppendLenDelim` 加上快路径后都超过预算（81～90），所以模板不再调用它们：tag 在生成时展开为字节常量（新增 `fn/tagByteList`，如 `append(in, 0xC2, 0x3E)`），zigzag 和长度前缀直接写成 `utils.AppendVarint(...)`。
    - 只含定长标量字段的嵌套 message（`fn/isFixedScalarMsg`，如 ValueTypes，最大 112 字节）作为 map 值、单个字段或 repeated 元素时，先写 1 字节长度占位，写完 body 再回填，不再先调用 `ProtobufSize()`。最大编码长度生成时已知（model 新增 `FixedMsgMax`，按被引用的 schema message 计算，与声明顺序无关）：< 128 时直接写 1 字节长度；否则长度 ≥128 时调用新增的 `utils.PatchLenDelim`，把 body 后移一次（memmove）后写最短 varint。数字 key 的 map entry 总长也有上界（如 `map<uint64, ValueTypes>` ≤ 126），同样直接回填；string key 的 entry 走 `PatchLenDelim`。单个字段的空 message 写完后截掉 tag，与原来"空 message 不写"一致。其他嵌套 message（`next`、`children` 等含 map 的）不变，仍先算大小。
    - 输出字节与原来相同（规范编码），`ProtobufSize()`、`ToProtobufVT` 不变。
  - 测试：
    - `utils`：`TestPatchLenDelim`，body 长度覆盖每个 varint 字节数的边界（0、127、128、16383、16384、2^21…），有/无空余容量，与 `encoding/binary.AppendUvarint` 比较。
    - `test/benchmark/baohulu/protobuf_encode_test.go`：BaoHuLu 编码用 google.golang.org/protobuf 解码后 `proto.Equal`，并检查长度等于 `proto.Size`（证明每个 varint 都是最短形式）。用例：benchmark 的 AllTypes（含 dst 已有前缀、多次扩容）；`map<string, ValueTypes>` 的空 key/空值、nil 值、最大值（112 字节，与 `ValueTypesProtobufMaxSize` 一致）、entry 正好 127/128 字节、2 字节和 3 字节 entry 长度。
    - 变异测试：去掉 memmove、值长度差一、`PatchLenDelim` 后移少一字节，3 个都被发现。
    - `BAOHULU_BUILD_GENERATED=1` 的 `TestGoRoundtripFixtures`（AllTypes/Shapes/Symmetry，生成的测试逐字节比较 `ToProtobufByAppend` 与 `ToProtobufVT`）通过；Shapes 的 `Series` 覆盖单个字段、repeated 和 map 三种写法。`make test` 全部通过。
  - perf（Apple M5 Ultra，Go 1.27.5，`bench_report.py --benchtime 1s --count 3 --bind-pcores on`，与同一机器上一轮 `_2216` 比较，中位数）：
    - AllTypes Protobuf 编码 58.6 → 40.3 µs（−31%，1,378 → 2,004 MB/s），`EncodeAlloc` 90.2 → 72.2 µs；`ValueTypes.ToProtobufByAppend` 20.5 → 6.2 ns。其余维度 ±2% 以内（ValueTypes Protobuf 解码 17.2 → 14.9 ns，这次没有改解码代码，原因未查）。报告：`test/benchmark/reports_macos_m5_ultra_20261231_2241/`。
    - 新的 profile：map 迭代 61%，`next`/`children` 的 `ProtobufSize()` 28%，`AppendVarint` 5%。不改 map 类型的话，下一步是让含 map 的嵌套 message 也单遍写入、回填长度。

* 2026-12-31（未发布，分支 `feat/go-json-jsonscan`）：Go 的 JSON 解码全部改用单遍读取器 `jsonscan`，删除 `dependencies/golang/fastjson`。
  - 原因：fastjson 路径要先建语法树再遍历，并且带着 AGENTS.md 里列为已知缺口的宽松语法、32 位整数截断和不精确的指数解析；之前只有值类型 message 走 `jsonscan`。
  - golang（`dependencies/golang/jsonscan`，模板 `templates/golang`）：
    - 每个 message 生成 `decodeJSON(d *jsonscan.Decoder)`；`FromJSON` 只负责建 arena、调用 `decodeJSON`、检查结尾。每个字段一行泛型 helper 调用：`String`/`Bytes`、`Repeated{Int,Uint,Float,Bool,String,Bytes,Msg}`、`MapOf`/`MapMsg`（key 用 `KeyString`/`KeyBool`/`KeyInt`/`KeyUint`，值用 `IntVal` 等）、`Msg`/`MsgPtr`（嵌套、递归 message，传入子类型的 `decodeJSON`）、`Scaled`（decimal）。`@AsArray`/`@AsMap` message 的 `decodeJSON` 是"顶层不能为 null + 一个 repeated/map helper"。benchmark 的三个 message 生成的 FromJSON 文件共 1480 行降到 279 行（AllTypes 1005 → 150）。
    - 字符串和 bytes 全部拷贝进每个对象一块的 `Arena`（从 fastjson 移入 `jsonscan`，大小等于输入长度，一次解码不会再分配第二块）：n 个字符串只有一次分配，解码结果不引用输入缓冲区。`Arena` 满了另开新块、不搬移已交出的内存；交出的切片 cap 等于 len，调用方 append 不会写进 arena。
    - 普通 bytes 字段改为解码进 arena。之前解码进字段自己的切片并复用容量，`Reset()` 之后再解码会覆盖调用方仍持有的旧数据，与 `Reset()` 注释"string/bytes 引用是安全的"不符。
    - message 对象的成员名按字节与字段名比较，不再对 key 反转义：带转义的名字不是字段名，作为未知成员跳过（仍完整校验）。12-31 的值类型版本会把 `"Int32\u0056alue"` 当作 Int32Value，现在不再这样（旧 fastjson 路径也不反转义）。map 的 key 仍按普通字符串解码。
    - hulu 检查 JSON 名（`@jsonName` 或字段名）：只允许 ASCII 字母、数字和 `_ - .`（其他字符总有 JSON 编码器会转义：`" \` 和控制字符；Go 的 `< > &`；PHP 的 `/`；.NET 的 `+`、`'` 和反引号；以及非 ASCII），同一 message 里 JSON 名不能重复。不合规的 proto 报错退出，不写任何文件。
    - bytes 字段按 protobuf JSON 映射接受标准或 URL-safe 字母表、带或不带填充；严格模式（最后一组的空余位必须为 0），换行不是 base64。修复：base64 里的 `\/` 之类转义会让旧路径解码失败（`StringBytes` 返回的是未反转义的原文）。
    - decimal 字段按数字原文精确缩放到小数位数，四舍六入五成双（与 ToJSON 写出前用的 `decimal.Round` 一致）；系数超出 int64 报 `ErrRange`。旧路径先转 float64 再乘 10^n，超出范围时得到错误的值。
    - map key 严格：整数 key 必须是范围内的规范整数（无前导零、无 `+`、无空格），bool key 只认 `"true"`/`"false"`。旧路径的 bool key 除 `"true"` 外一律当作 false，整数 key 宽松解析且 32 位截断。
    - 字段为 null 保持原值；repeated 元素和 map 值为 null 报 `ErrType`。容器（对象、数组）和其中的标量都按 `MaxDepth` 计深度，与跳过的未知成员一致。
    - 流式解析拿不到元素个数：字段还没有容量时（nil map、cap 为 0 的切片），先快速数一遍顶层逗号（不校验，只作容量提示，不超过扫描的字节数）再一次分配。message 类型的 map/数组也数：在 AllTypes 上比边插入边扩容慢约 3%，但少 14/76 次分配、13% 字节，分配不多于旧路径。
    - readonly 结构去掉 `parser fastjson.Parser` 字段，`strArena` 改为 `*jsonscan.Arena`；`FromProtobufWithArena` 的参数类型随之变为 `*jsonscan.Arena`（公开 API 变更，生成代码需重新生成）。`fastfloat` 不再被模板使用（包保留）。
  - 测试：
    - `jsonscan` 新增 `fields_test.go`：一个包含所有字段种类（string、bytes、各类 repeated、嵌套/递归 message、各类 key 的 map、message map、`@AsArray`/`@AsMap`、decimal）的测试 message，与按规范重写的参照解码器对拍（参照解析器生成语法树，字段规则用 `encoding/base64`、`strconv`、`math/big` 独立实现）；每次解码后把输入改写为 0xA5，再比较结果。非法输入表（每种新值类型、每个 key 类型、null 元素、顶层 null）、共享非法值放进每个字段和每种嵌套位置、decimal 对 `math/big` 的精确比较、arena 的增长/切片 cap/分配次数（有 arena 时 n 个字符串 0 次额外分配，没有时每个字符串一次）。语句覆盖率 100%。
    - 变异测试：对新代码注入 26 个 bug（字符串引用输入、不反转义、base64 宽松、null 元素、分隔符、深度差一、key 宽松、五入、系数溢出等），25 个被发现，剩下 1 个是等价变异（repeated message 的 null 元素本来就会被元素的 `ObjStart` 拒绝）。
    - 生成的测试新增 `Test<Msg>DecodedDoesNotReferToInput`：每个 round-trip 用例 JSON/Protobuf 解码后把输入缓冲区清零，结果必须不变。`TestGoRoundtripFixtures`（AllTypes/Shapes/Symmetry）全部通过。
    - hulu：`TestJSONNames`、`TestJSONNameRejected`。
    - fuzz 各 2 分钟：`FuzzFields` 3289 万次、`FuzzDifferential` 3280 万次、`FuzzKeyTable` 1860 万次，均无差异；`jsonscan` 语句覆盖率 100%，`-race` 通过。
  - perf（Apple M5；同一 benchmark 包分别链接旧/新的生成代码和运行库，交替运行 10 轮，benchstat）：
    - AllTypes JSON 解码 200.0 → 168.9 µs（−15.6%，吞吐 +18.4%），分配 62 → 62 次，177.7 → 173.2 KiB。ValueTypes JSON 解码 88.0 → 88.6 ns，无显著差异（它之前已经走 `jsonscan`）。Protobuf 解码无显著差异（AllTypes 130.5 → 126.8 KiB：readonly 结构不再含 parser）。
    - 调优中实测到的两点：arena 的 `PutString`/`PutBytes`/`Reserve` 要保持可内联、只改切片长度（改用 `append` 会重写切片头、多一次写屏障检查，AllTypes Protobuf 解码因此慢 3%）；深度检查放在每个对象/数组的第一个成员（每个成员都查会让 ValueTypes 慢约 2%）。
    - key 匹配：热路径本来就是按字节比较（预测下一个名字 + 首 8 字节哈希），去掉带转义 key 的反转义匹配只是简化了未命中后的分支，在 benchmark 上没有可测的差别。

* 2026-12-31（未发布）：Go 运行库 `jsonscan` 改为严格校验（RFC 8259 + 明确列出的字段规则），不再以"与 fastjson 路径行为一致"为正确性标准。
  - 原因：12-27 版本照搬了 fastjson 的宽松语法，构造的 38 个非法 JSON 中有 36 个能被正常解析（例如 `1.`、`.5`、`01`、`+inf`、`nan`；未知成员里的 `1-2`、`E5`、`1.2.3`；非法转义 `\q`、`\u12`；字符串里的原始控制字符和非法 UTF-8）；`{"Int32":4294967297}` 被静默截断成 1；`8.41e21` 解析出的值不是最近的 double；float32 先转 double 再转 float32 有二次舍入错误；用转义写的字段名（如 `"Int32\u0056alue"`）被当成未知成员丢掉。
  - golang (`dependencies/golang/jsonscan`)：
    - 字符串（字段名、跳过的值、带引号的数字）：拒绝 0x20 以下的原始字节，只接受 `\" \\ \/ \b \f \n \r \t \uXXXX`，检查 UTF-8。转义写成的字段名先反转义再匹配。
    - 数字严格按 `-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?`，跳过的未知成员也一样检查。唯一的扩展是 ToJSON 会输出的裸 `NaN`、`+Inf`、`-Inf`，只接受这三种拼写；带引号的浮点数接受 protobuf JSON 规定的 `"NaN"`、`"Infinity"`、`"-Infinity"`。
    - 整数越界（int32/uint32/enum/int64/uint64）报 `ErrRange`，不再截断；浮点数用 strconv 按字段类型正确舍入（float32 直接按 32 位解析），有限数超出类型范围报 `ErrRange`，不再变成 Inf。快速路径只接受一定合法、且结果精确的输入（无前导零；float64 尾数 < 2^53 且小数位 ≤ 15；float32 尾数 < 2^24 且小数位 ≤ 10），其余交给完整检查的慢路径。不再依赖 fastfloat。
    - 测试改为与一个独立实现的参照解码器对拍（递归下降 + 正则数字语法 + strconv 取值），参照解码器本身再与 `encoding/json` + `utf8.Valid` 对拍；新增非法输入表（每条分别作为字段值、未知成员、数组元素测试）、范围测试、浮点舍入测试（随机十进制数和 float32 中点附近的数）；对每个快速路径做了变异测试（故意放宽后测试必须失败）。fuzz：jsonscan 对参照解码器 6406 万次、参照解码器对 `encoding/json` 1499 万次，均无差异；生成代码往返测试（`BAOHULU_BUILD_GENERATED=1`）通过。
    - 新增边界用例测试 `edge_test.go`（语句覆盖率 99.5% → 100%），期望值全部来自与解码器无关的实现（`encoding/json`、`utf8.Valid`、`strconv`、参照解码器）：
      - 字符串：反斜杠后的每个字节；全部 65536 个 `\uXXXX`（大小写）、全部 2^20 个代理对、各种残缺代理对，解出的值与 `json.Unmarshal` 逐字节比较；全部 1、2 字节字符串体，首字节为多字节前导字节的全部 3 字节字符串体，全部码点（含 UTF-8 形式的代理），截断的多字节序列；特殊字节放在 8 字节字循环的每个偏移，校验错误偏移；随机二进制数据、`encoding/json` 的输出、base64；转义写成的字段名。
      - 浮点：±0、次正规数、float32/float64 最大值与第一个溢出值、舍入中点、2^24/2^53 附近的整数、二次舍入陷阱、快速路径边界两侧、超长尾数和超大指数，裸值与带引号各一次，逐位对比 `strconv.ParseFloat`；ToJSON 输出格式（整数形式 / `'f', -1`）的随机位模式往返。
      - 整数：每种宽度（含 int8/int16/int 等泛型可用类型）的边界 ±2、2^k 与 10^k 附近、带引号形式（只有 64 位接受）、带小数或指数的整数值（ErrType）、ToJSON 往返（超出 ±(2^53-1) 带引号）。
      - null（保持原值）、空对象、空数组、空字符串。
      - 非法文档表（表本身用 `encoding/json` 核对）；合法文档逐字节替换为 256 个值、插入、删除，每个结果与参照解码器对拍，且解码器接受的必须是 `encoding/json` 接受的；每个前缀；嵌套深度上限两侧。
      - 错误类型与偏移、`Decoder` 复用后 `Reset` 清空状态、`ObjStart` 深度检查、首个错误粘滞；空字段表、大字段表（每种 key 长度、40 个前 8 字节相同的名字、互为前缀、非 ASCII）与 `encoding/json` 对拍。
      - 变异测试：41 个故意放宽的变体全部被新测试发现，其中 5 个原有测试发现不了（截断 UTF-8 的错误类型、残缺代理对吞掉后一个转义、高代理与任意 `\u` 配对、`ObjStart` 深度差一、`Reset` 不清 depth）。新增 fuzz `FuzzString`、`FuzzNumber`、`FuzzKeyTable`，各 2 分钟分别 1201 万、1901 万、1741 万次，`FuzzDifferential` 2 分钟 3267 万次，均无差异。
    - perf: ValueTypes JSON 解码 82.0 → 87.7 ns（中位数，同一份生成代码分别链接旧/新 jsonscan，交替运行 15 次，Apple M5），约 +7%，仍为 0 分配。代价来自快速路径上新增的前导零和范围判断。
  - 新增 `AGENTS.md`：校验严谨性优先于性能的规则。fastjson 路径（其它 message，以及嵌套在其中的值类型 message）仍有上述宽松问题，已列为已知缺口。

* 2026-12-27（未发布）：Go 模板中值类型 message 的 JSON 解码改为单遍读取器；修复 fastjson 在 nil arena 上反转义时的 panic。
  - golang:
    - 值类型 message（普通对象形式，字段只有数字、bool、枚举，不含 string/bytes/decimal/repeated/map/message）的顶层 `FromJSON` 改用新运行库 `dependencies/golang/jsonscan`：不建语法树，游标从头到尾扫一遍，值直接写入字段；错误粘滞（记录第一个错误并把游标移到末尾），结尾检查一次。
    - 每个这类 message 生成一个字段名表变量 `_X_jsonKeys`，顺序与 ToJSON 输出相同。解码时先猜下一个 key 是表里的下一项，用两次 8 字节比较确认，不扫描 key 内容；猜错时对 key 的第一个 8 字节做哈希查表。每个字段一行，调用泛型 helper `jsonscan.Int/Uint/Float/Bool`，模板不按类型展开代码。
    - 数字边扫描边解析。浮点数不超过 15 位有效数字且没有指数时，`尾数/10^n` 是精确结果，与 fastfloat 逐位相同；其余形式交给与原路径相同的 fastfloat 函数。
    - 行为与原 fastjson 路径一致（旧/新生成代码对 50 万份随机文档、以及 3790 万次 fuzz，接受/拒绝和取值都逐位相同）：null 保持原值；可解析裸 NaN/Inf（ToJSON 会输出）；只有 64 位整数和浮点数接受带引号的数字；32 位整数越界保留低 32 位；未知成员跳过但检查结构；嵌套深度上限 300；顶层 null 报错。不同之处只有错误信息文字（`*jsonscan.Error`，形如 `jsonscan: syntax error at offset N`）。
    - 这类 message 嵌套在其它 message 中时，仍由父 message 的 fastjson 路径解码（`fromJSONValue` 保留）。
    - perf: ValueTypes JSON 解码 203.0 ns → 79.7 ns（Apple M5，0 分配；基线已含 8565688 中的 fastjson 解析优化），在 Go 库中排第一（goccy/go-json 137 ns）。key 顺序完全颠倒时 134 ns，带缩进且 key 按字母排序时 163 ns（原路径 203 / 231 ns）。AllTypes 不变。
    - 生成代码新增依赖包 `dependencies/golang/jsonscan`，生成项目需要使用包含该包的 BaoHuLu 版本。
    - 测试：`test/integration/testdata/Shapes.proto` 新增值类型 message `Flag`、`Reading`（短 key、改名 key、超过 16 字节的 key、枚举），以及嵌套它们的 `Series`。
  - bug fix（Go 运行库 fastjson）：没有 string/bytes 字段的 message 解码时 arena 为 nil，带引号且含转义的数字（如 `"1\n"`、`"1"`）在反转义时会触发空指针 panic；int64/uint64/double/float 字段、repeated 元素、map 值都受影响。现在 `fastjson.Arena` 的方法接受 nil receiver，改为分配堆内存；三个方法仍可内联，JSON/Protobuf 解码性能不变。

* 2026-12-26（未发布，分支 `feat/rust-template`）：新增 Rust 模板包；C# JSON 解码改为自研流式读取器。
  - 核心:
    - 模板协议新增语言无关的 `module` 映射：文件级输出，每次生成都覆盖，不受 `@gen_project_file` 控制（用于 Rust 的 `mod.rs`）。新增通用模板函数 `snakeCase`。
  - rust（新增，`-template.dir=builtin:rust`，见 [templates/rust/README.md](templates/rust/README.md)）:
    - 生成写类型 `X`（`to_protobuf` / `to_json` 追加到调用方 buffer）与只读类型 `ReadonlyX<'a>`（`from_protobuf` / `from_json`、`reset`、`to_message`）；开放枚举；`@AsMap` / `@AsArray`；递归字段用 `Option<Box<_>>`。
    - 运行库 crate `dependencies/rust/baohulu`：每个字段只调用一次泛型 helper（codec 标记类型 + const tag），由 rustc 单态化内联，模板不按类型展开代码。
    - 只读类型的 string/bytes 借用输入（`Cow`，protobuf 零拷贝）；`reset()` 保留 map/Vec 容量，嵌套 message 进入内部对象池复用（借用检查保证无法在 `reset()` 后持有旧引用，因此不改变可观察语义）。
    - 读写游标不以引用形式传给任何非内联函数（慢路径按值传入/返回，读取器只有两个指针，编码器用 `Writer::scope` 分离出局部副本），整段编解码函数中游标都在寄存器里。
    - protobuf 编码单遍写入：嵌套 message / map entry 的长度前缀先占 1 字节、写完回填；连续标量字段合成一组，编译期求出最大长度、只做一次容量检查。
    - perf: ValueTypes protobuf 编码 7.4 ns → 约 3.6～4.0 ns（同机 Go 版 4.9 ns，此前 rust 版慢于 Go 版）。原因与修改：
      - 生成代码的消息体改为 `pb::Write::write_fields`（`#[inline(always)]`），`pb::encode` 改为每个 message 类型一个非内联函数并内联消息体，游标是局部变量；此前它以 `&mut Writer` 调用非内联的 `write_pb`，4 个字的游标每次经栈内存传递（约 2 ns）。嵌套 message 仍走 `write_pb`（默认实现 = `Writer::scope` + `write_fields`）。
      - 新增 `Writer::with_reserve`，`pb::encode` 先 `reserve` 再读取 buffer 基址：`Writer::new` 会让编译器把基址和长度合成一条 `ldp`，紧跟在调用方 `buf.clear()` 之后时读到刚写入的长度，store-to-load forwarding 失败（约 1.3 ns）。
      - `pb::put_scalars` 改为接收闭包，字段在容量检查之后才读取，热路径不再占用并保存/恢复 callee-saved 寄存器。
      - `Scalar::put_tagged`：小于 128 的 varint、fixed32/sfixed32/float 与 tag 合成一次 store（约 1 ns）。
      - AllTypes protobuf 编码与解码不变。
    - 生成的 `to_json` 在调用运行库 helper 之前显式判断字段是否有值（如 `if self.x != 0 { json::field::<C>(...) }`；空 string/bytes/list/map 与 `None` 不输出），helper 只负责写入，与 Go / C# 模板一致。
    - 生成的 `to_protobuf` 同样先判断字段是否有值再写入（`if self.x != 0`、`if !self.s.is_empty()`、`if let Some(v) = self.next.as_deref()`），与 Go 模板一致；运行库的 `pb::put`、`put_str`、`put_bytes`、`put_packed`、`put_map` 改为只负责写入。
      - 连续 2～16 个标量字段：`let mut s = pb::scalars::<N>(w);` 一次容量检查，N 由模板求和（各字段 tag 字节数 + 值的最大字节数，`rsScalars` 新增 `Max`），组内 `if 有值 { s.put::<C, TAG>(v) }`。`Scalars` 记录剩余空间（只取决于写了哪些字段），编译器折叠掉组内的检查；N 偏小只会多做容量检查，不会越界。取代 `pb::put_scalars` / `pb::F` / `ScalarRun`。
      - message 字段：`pb::put_msg` 改为写入存在的 message（`Some`，即使为空），取代 `put_msg_opt`；内联 message 改用 `pb::put_msg_nonempty`（编码为空时省略，与 Go 一致）。
      - 模板新增 `rsIsSet`（字段有值的条件表达式），ToJSON / ToProtobuf 共用；ToJSON 输出不变。
      - 性能不变：ValueTypes / AllTypes protobuf 编码与修改前同机交替测量持平（3.54 ns / 约 9.4 µs）。
    - JSON 格式与 Go 运行库一致（64 位整数超过 2^53 加引号、浮点数不用指数形式、base64、`\b` `\f` 转义；字段按 proto 声明顺序输出），benchmark 的 AllTypes 输出与 Go 生成的 canonical 数据等长；解码接受数字字符串、`null` 视为缺失、跳过未知成员。
    - `@gen_test_code=on` 生成往返测试，`@gen_benchmark_code=on` 生成每个 message 的基准程序，`@gen_project_file=on` 生成 `Cargo.toml`。
    - 不支持：`@yaml`、`@UrlValues`、`@decimal`、import 的外部类型、RPC。
    - benchmark：`test/benchmark/rust` 新增库 `baohulu_rust`，与 sonic-rs、simd-json、prost、quick-protobuf 同口径对比，8 个维度均为 Rust 生态第一，领先 1.66×～3.88×（`test/benchmark/reports_rust_macos_m5_20261226_1249`）；多语言总报告（`reports_macos_m5_20261226_1252`）中 6 个维度第一，AllTypes JSON 解码与 C++ simdjson（不构建对象）持平，ValueTypes Protobuf 编码 7.33 ns 仅次于 Go 版 BaoHuLu 的 4.90 ns。
    - 新增 `test/benchmark/scripts/rust_report.py`（Rust 生态报告，BaoHuLu (Rust) 为基线）。
  - csharp:
    - `FromJSON` 不再使用 `System.Text.Json.Utf8JsonReader`，改为 QiWa.Common 新增的 `QiWa.Common.Json.JsonReader`（ref struct 流式读取器，无 DOM、无异常、错误“粘滞”）；每个字段一行，map/list/递归字段调用 `JsonDecode` 的泛型 helper（codec 结构体作为类型参数，JIT 特化内联）。错误以 `Error` 返回，不再抛出/捕获 `JsonException`。
    - 字段名按长度+字比较，数字在字节上直接解析，短 ASCII 字符串（map key 等）经每线程缓存复用同一个 string 实例。
    - bug fix: `@AsArray` message 遇到非数组输入时返回错误（此前生成测试 `FromJSON_InvalidInput_ReturnsError` 失败）。
    - benchmark：8 个维度全部第一（此前 JSON 解码排第 3）；AllTypes / ValueTypes JSON 解码 237 µs → 129 µs、289 ns → 123 ns，领先 SpanJson 1.40× / 1.34×（`test/benchmark/reports_csharp_macos_m5_20261226_1212`）。
    - 依赖：需要 QiWa.Common 0.3.0（分支 `feat/json-reader`，尚未发布到 NuGet；本地源码存在时优先引用源码）。
    - 不变：`Reset()` 语义、类型定义、ToJSON / ToProtobuf / FromProtobuf。
  - benchmark（多语言总报告 `test/benchmark/scripts/bench_report.py`）:
    - 新增库 `baohulu_csharp`：构建 `test/benchmark/csharp`、`verify` 后用 BenchmarkDotNet 只运行 `BaoHuLuBenchmarks`（`--launchCount` 取 `--count`），结果并入同一份报告；新增 `--skip-csharp`。.NET 不提供分配次数，allocs/op 记为 N/A。
    - 每个库名后加实现语言：`(golang)`、`(rust)`、`(csharp)`、`(c++)`；比值基线写明为 BaoHuLu (golang)。
    - 全局报告新增“BaoHuLu 三种语言实现对比”一节（MB/s 与名次、耗时与分配、慢于 golang 版的原因）和 `charts/baohulu_languages.svg`；柱图中其它 BaoHuLu 实现单独着色；第一名与第二名相差 <1% 时标注为并列。
    - 报告 `test/benchmark/reports_macos_m5_20261226_2002`（20 个库，Apple M5）：rust 版 7 个维度第一（AllTypes JSON 解码与 C++ simdjson 相差 0.01%，并列），ValueTypes Protobuf 编码 golang 版第一（4.87 ns；该次运行早于上面 rust 版的顶层编码优化，优化后 rust 版约 3.5～4.0 ns）；csharp 版相对 golang 版 JSON 解码 1.69× / 2.11×、AllTypes Protobuf 编码 1.61×。

* 2026-12-22（未发布）：protobuf 解码安全加固。输入按“可能被恶意构造”处理；防护全部在生成代码中，Go 的 `utils.go` 和 C# 的 `QiWa.Common.ProtobufUtils` 不变。
  - golang:
    - 安全: 只有 tag、没有值的截断数据（如 `[]byte{0x18}`）会让 utils 的读函数访问空切片而 panic；现在返回 `io.ErrUnexpectedEOF`。该检查与 ConsumeTag 的错误判断合并为一个分支，热路径不增加判断。
    - 安全: 嵌套 message 深度上限为 100；此前约 3.6 MB 的 `Next{Next{...}}` 会触发无法 recover 的 `fatal error: stack overflow`，整个进程退出。
    - 安全: 取消固定预分配（slice 64 个、map 64 项、map 值数组 16 个），改为按紧邻的真实元素个数分配。此前构造的输入可把内存放大约 800~1200 倍（1 MB 输入分配约 1 GB），现在最大约 170 倍，由 message 结构体本身的大小决定，与官方实现同一量级。
    - 安全/bug fix: map entry 的 key/value 按“字段号 + wire type”一起匹配，wire type 不符时按未知字段跳过；repeated 标量支持非 packed 编码（此前非 packed 的 `[3,4]` 被静默解成 `[144,4]`），其他 wire type 报错；packed 定长字段的长度必须是元素大小的整数倍；拒绝字段号 0 和大于 2^29-1 的字段号。
    - 性能: 解码耗时与此前持平（±2.5% 噪声内；Series 因探测嵌套集合的元素个数约 +2%），AllTypes 每次解码的内存分配减少约 15%（66 → 62 次分配）。
  - csharp:
    - 安全: 未知 LEN 字段的长度构造为 2^32-7 时，`ProtobufUtils.SkipField` 内部的 `(int)len` 为负数，读位置回退到 tag 之前，7 个字节即可让解码死循环；现在由生成代码自行用 ulong 校验长度后跳过。
    - 安全: 所有长度先用 ulong 校验再切片；此前超长会抛 ArgumentOutOfRangeException，长度 `2^32+n` 会被截断成 n 后静默通过。
    - 安全: 嵌套 message 深度上限为 100，并用 `RuntimeHelpers.TryEnsureSufficientExecutionStack()` 兜底剩余栈空间（Debug 构建或 1 MB 栈的线程上不到 100 层也可能溢出）；此前深度嵌套会触发无法 catch 的 StackOverflowException。
    - 安全/bug fix: 每个字段检查 wire type；超过 uint32 的 tag 直接拒绝（此前字段号 2^32+14 会被截断成 14 号字段）；map entry 中任何读取失败都返回错误（此前静默使用默认值）；packed 字段只在自身范围内解码；repeated 枚举支持 packed 编码（proto3 默认编码，此前报错）；decimal 字段遇到 NaN、Infinity 或超出范围的值时返回错误，不再抛 OverflowException；拒绝字段号 0。
    - 性能: 错误出口合并为方法末尾的一处，AllTypes 解码方法的栈帧从 3.3 KB 降到 1.4 KB，解码速度提升约 18%。注意：错误信息里的行号统一为该出口的行号，具体原因看错误文本。
  - 生成的测试: 新增“只有 tag 没有值”、嵌套深度上限、恶意长度与超宽 tag（C#）、repeated 非 packed 编码（Go）的回归测试；它们在加固前的代码上失败。
  - 遗留: Go 的 `utils.ReadVarint` 接受第 10 个字节大于 1 的溢出 varint（protobuf-go 会拒绝），按要求未修改 utils。字段为大 message 的 map/repeated 本身约有 100~170 倍的内存放大，调用方仍应限制请求体大小。`QiWa.Common.ProtobufUtils.SkipField` 的 `(int)len` 溢出已在 QiWa.Common 0.2.5 中修复；生成代码继续使用自己的 `SkipUnknownField`，以兼容 0.2.5 之前的 QiWa.Common。

* 2026-10-12（未发布，架构迁移中）：
  - 统一为 `hulu -src -template.dir -out`，生成前自动 check；测试/benchmark/项目改为 proto 文件级开关。
  - 中立 Schema、Service/RPC 引用、通用模板包引擎与受保护输出；Go/C# 规则迁入根目录模板。
  - 类型与方法按计划拆分，移除旧语言生成器及配置草案，运行库路径不变。
  - AllTypes 新旧 API/正文、双向协议/官方 Protobuf、Clone/Reset 及 Go 性能对比见 `doc/GenerationValidation.md`。
  - golang:
    - 保留 `ToProtobufVT()`：不含 map / message 字段的纯值类型，`ToProtobuf()` 仍走 VT 编码（删除后此类序列化慢约 20%）。原先 repeated 中的空 message、指向空对象的递归字段会导致 VT 编码 panic，因 `ProtobufSize()` 已修正而不再出现；生成的测试会校验 VT 与 ByAppend 输出逐字节一致。
    - bug fix: ToProtobuf() 会丢弃 repeated 中所有字段均为零值的 message，导致元素个数减少、后续元素前移。现在按 protobuf 规范编码为长度 0 的元素；空数组仍不编码。
    - bug fix: protobuf 中 `map<*, sint32/sint64>` 的值未按 zigzag 编码，解码结果错误且与官方 protobuf 不兼容；`map<*, bool>` 生成的代码无法编译。
    - bug fix: Clone() 遇到数组元素或 map key 为空字符串时 panic；Clone() 到已使用过的对象时残留旧的 map 内容和递归字段。
    - bug fix: 递归字段指向空 message 时，protobuf / YAML / URL Values 会丢弃该字段；现在保留，与 nil 区分。
    - bug fix: YAML 中首尾空白的字符串、数组中的空字符串和空 bytes、含冒号的 map key、message 数组中的空元素，以及 @AsArray 的 message 数组，解码后与原值不一致；map 的 value 为 nil 时 ToYAML() panic。
    - bug fix: URL Values 中 base64 的 `+`、map 的 key / value、+Inf 未转义，导致解码失败或结果错误。
    - 不兼容变更: map 的 value 为 nil message 时，ToJSON() 输出空 message（`{}` 或 `[]`）而不是 `null`，因为 FromJSON() 不接受 `null`。
    - 生成的测试: 新增 `Test<Message>RoundtripEveryField`，对每种格式编码后立即解码，并与原值逐字段比较，覆盖各字段的边界值和对象复用。
    - 生成的测试: message 含 decimal 字段，或 map 的 value 为 message 时，JSONRoundtrip 不再用 encoding/json 验证（其无法解析这些布局），仍用 FromJSON() 验证。
    - 生成的测试和 benchmark: 修复直接字段与 repeated / map 共同构成循环引用时（如 Outer 含 Inner、Inner 含 repeated Outer）编译失败。
  - csharp:
    - bug fix: ProtobufSize() 漏算 repeated 中所有字段均为零值的 message，导致外层 message 写入的长度偏小（数据损坏、解码抛异常）或整个内层 message 丢失。
    - 生成的测试: message 通过 repeated / map 引用自身或互相引用时，构造样例不再无限递归导致测试进程栈溢出。
    - 生成的 benchmark: 递归 message（如 AllTypes）的样例只展开一层，不再栈溢出；修复含 decimal 字段时编译失败。
  - RPC 业务适配、Go repeated enum 等仍需 D16 review；保留并记录旧测试失败，不宣称全部验收完成。

* 2026-07-22:
  - csharp:
    - bug fix: 解决 url values 中因为使用 JsonSerializer.Serialize 而带来的 AOT 编译告警。
* 2026-07-15: v0.16.0
  - csharp:
    - bug fix: 当某个 message 中包含了不在当前 proto 文件中的 message 时，程序会生成一个空的 message 的处理代码。
    - url values 编码中：父 message 定义了 @UrlValues，但是子 message 未加上 @UrlValues，这时候这个属性应该是传染性的。

* 2026-07-12: v0.15.0
  - golang:
    - bug fix: FromJSON() 中，对 null 的处理有错
    - bug fix: FromYAML() 中，对行内的尾部注释的处理有错
  - csharp:
    - bug fix: FromJSON() 对 @AsArray 的两层嵌套的处理有错
    - bug fix: ToYAML() 对 @AsArray 的两层嵌套的处理有错
