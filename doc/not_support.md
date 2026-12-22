English | [中文](./not_support_cn.md)

# Type Coverage of the Test Protos

This document analyzes whether `test/integration/testdata/AllTypes.proto` covers all protobuf types, and lists the parts that are not yet covered.

**Conclusion: coverage is not exhaustive.** All 15 scalar types are present, but quite a few field shapes and syntax features are still missing.

## What AllTypes.proto covers

- **All 15 scalar types**: double, float, int32, int64, uint32, uint64, sint32, sint64, fixed32, fixed64, sfixed32, sfixed64, bool, string, bytes.
- **enum and message fields**, including the recursive definition `AllTypes next`.
- **map keys**: every legal key type except bool. `map<bool, int32>` is commented out (it causes deserialization to fail in the sonic library).
- **map values**: int32, bytes, enum, message.
- **Maximum field number**: 536870911 (the encoded tag takes 5 bytes).
- **`@AsMap` / `@AsArray` wrapper types**: MapType, ArrayType.

## What AllTypes.proto is missing (partly filled in by other protos in the same directory)

| Missing item | Covered in another file? |
|---|---|
| `repeated` only has int32 and string; the packed-encoding cases for double/float/sint/fixed/bool/bytes are missing | `Lists` in `Symmetry.proto` covers all 15 |
| `repeated` enum | `RepeatedEnum.proto` |
| map values lack scalars such as double/float/int64/bool/string | `Maps` in `Symmetry.proto` |
| `map<bool, ...>` | `by_bool` in `Symmetry.proto` |
| Empty message | `Empty {}` in `Shapes.proto` |

## Not covered by any test proto

1. **`oneof`**: encoding, JSON, and code generation all need special handling; this is the most important gap.
2. **proto3 `optional`**: explicit presence, which requires distinguishing between "zero value" and "not set".
3. **Well-known types**: `google.protobuf.Timestamp`, `Duration`, `Any`, `Struct`, `Value`, `ListValue`, `Empty`, `FieldMask`, plus the wrappers (`Int32Value`, etc.). Their JSON mappings use special formats; for example, Timestamp is serialized as an RFC3339 string.
4. **Nested definitions**: defining a message or enum inside a message affects the generated type name, e.g. `Outer.Inner`.
5. **enum edge cases**: `option allow_alias = true`, negative enum values, and the behavior when an unknown enum value is received.
6. **Field options**: `[packed = false]`, `[json_name = "..."]`, `[deprecated = true]`. Currently only the comment form `@deprecated` is used.
7. **`reserved`**: reserved field numbers and field names.
8. **Cross-file `import`**: referencing types from other packages.
9. **Streaming RPC**: only unary RPCs exist; there is no client, server, or bidi streaming.
10. **proto2 / editions features**: `required`, `default`, groups, extensions. These can be ignored if the project only supports proto3.

## Recommendations

If the goal is to cover all of proto3's semantics, it is recommended to first add **oneof, optional, nested definitions, and well-known types**. These four are the most likely to expose problems in code generation and JSON compatibility.
