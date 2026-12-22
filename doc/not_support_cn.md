[English](./not_support.md) | 中文

# 测试用 proto 的类型覆盖情况

本文档分析 `test/integration/testdata/AllTypes.proto` 是否覆盖了所有 protobuf 类型，并列出尚未覆盖的部分。

**结论：没有穷举。** 15 种标量类型都有了，但还缺不少字段形态和语法特性。

## AllTypes.proto 已覆盖的

- **15 种标量全部覆盖**：double、float、int32、int64、uint32、uint64、sint32、sint64、fixed32、fixed64、sfixed32、sfixed64、bool、string、bytes。
- **enum 和 message 字段**，包括递归定义 `AllTypes next`。
- **map key**：除 bool 外，所有合法的 key 类型都有。`map<bool, int32>` 被注释掉了（会导致 sonic 库反序列化失败）。
- **map value**：int32、bytes、enum、message。
- **最大字段号**：536870911（tag 编码后占 5 字节）。
- **`@AsMap` / `@AsArray` 包装类型**：MapType、ArrayType。

## AllTypes.proto 缺的（同目录的其他 proto 已补上一部分）

| 缺失项 | 有没有在别的文件覆盖 |
|---|---|
| `repeated` 只有 int32 和 string，缺 double/float/sint/fixed/bool/bytes 这些 packed 编码的情况 | `Symmetry.proto` 的 `Lists` 覆盖了全部 15 种 |
| `repeated` enum | `RepeatedEnum.proto` |
| map value 缺 double/float/int64/bool/string 等标量 | `Symmetry.proto` 的 `Maps` |
| `map<bool, ...>` | `Symmetry.proto` 的 `by_bool` |
| 空 message | `Shapes.proto` 的 `Empty {}` |

## 所有测试 proto 都没覆盖的

1. **`oneof`**：编码、JSON 和代码生成都要特殊处理，是最重要的缺口。
2. **proto3 `optional`**：显式 presence，需要区分「零值」和「未设置」。
3. **Well-known types**：`google.protobuf.Timestamp`、`Duration`、`Any`、`Struct`、`Value`、`ListValue`、`Empty`、`FieldMask`，以及 wrappers（`Int32Value` 等）。它们的 JSON 映射是特殊格式，比如 Timestamp 会序列化成 RFC3339 字符串。
4. **嵌套定义**：在 message 内部定义 message 或 enum，会影响生成的类型名，比如 `Outer.Inner`。
5. **enum 的特殊情况**：`option allow_alias = true`、负数枚举值，以及收到未知枚举值时的行为。
6. **字段选项**：`[packed = false]`、`[json_name = "..."]`、`[deprecated = true]`。目前只用了注释形式的 `@deprecated`。
7. **`reserved`**：保留的字段号和字段名。
8. **跨文件 `import`**：引用其他 package 的类型。
9. **流式 RPC**：只有一元 RPC，没有 client、server 或 bidi streaming。
10. **proto2 / editions 特性**：`required`、`default`、group、extensions。如果项目只支持 proto3，可以不管。

## 建议

如果目标是覆盖 proto3 的全部语义，建议先补 **oneof、optional、嵌套定义、well-known types** 这四项，它们最容易暴露代码生成和 JSON 兼容性的问题。
