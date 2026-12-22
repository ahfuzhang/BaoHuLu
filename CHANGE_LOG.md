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
