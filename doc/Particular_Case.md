English | [中文](./Particular_Case_cn.md)


# Particular cases

This document describes the areas where BaoHuLu behaves differently from other proto code generators.

## Map keys of type bool

The JSON standard does not allow bool values as object keys.
Protobuf, however, does allow them: `map<bool, string>`

* Therefore, when a proto file contains a map with bool keys:
  - Serialization: it becomes a map with string keys, named "true" and "false"
  - Deserialization: if the key is "true", it is deserialized as mapName[true] = xx; otherwise it goes to mapName[false] = xx

## The bytes type
When a proto file contains a bytes field, there is no corresponding type in JSON.

* Therefore:
  - Serialization: bytes fields are serialized as a base64 string
  - Deserialization: the base64 string is decoded into a byte[] array

## Special handling of floating-point numbers

When a floating-point number is exactly equal to its integer-truncated value, it is treated as an integer:

For example:
`float64(5.0)==float64(int64(5))`
