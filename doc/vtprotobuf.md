English | [中文](./vtprotobuf_cn.md)

# Go Protobuf VT Encoding Path

The current built-in Go bundle keeps the existing VT encoding implementation in `templates/golang/methods/ToProtobuf.go.tpl`, and generates it together with `ProtobufSize`, `ToProtobufByAppend`, and `ToProtobuf` into each message's `TypeName.ToProtobuf.go`. The decoding entry points are `FromProtobuf` / `FromProtobufWithArena`, located in `TypeName.FromProtobuf.go`.

```sh
hulu -src=input.proto -template.dir=builtin:golang -out=new_dir
```

There is no `-go_out.with.vtprotobuf` option, and no separate `.vtprotobuf.go` file is generated; do not rely on the `ProtobufSizeVT` / `FromProtobufVT` names from the old draft. Tests and benchmarks are controlled by the proto file-level `@gen_test_code` / `@gen_benchmark_code` switches.

This change only migrates the template file boundaries and does not modify the existing algorithms. For a comparison of public methods against the old version's AST, see the [validation report](GenerationValidation.md); for the template bundle specification, see [TemplateBundles](TemplateBundles.md).
