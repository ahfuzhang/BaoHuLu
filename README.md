English | [中文](./README_cn.md)

# BaoHuLu (宝葫芦, Magic Calabash)

> The name originates from the classic Chinese animated film "Calabash Brothers". The magic calabash is the magic weapon of the seventh brother, which can suck monsters into the calabash.

![](./doc/images/3.png)

> This year I started building a high-performance C# RPC framework for my company's live-streaming and related platforms, so that scenarios such as live-stream tipping and paid virtual gifts can achieve something close to high-frequency trading. That is how I planned the "QiWa" (the Seventh Brother) project: https://github.com/ahfuzhang/QiWa
>
> To make the framework fast, I want zero memory allocation throughout request processing, which avoids unstable transaction latency caused by GC. Frameworks like gRPC have thick abstraction layers with lots of allocations inside the framework itself. So I decided to build my own implementation starting from the protobuf/JSON serialization and deserialization layer.
> At the same time, to make QiWa easy to use, I want the framework to generate the basic handling code once the user has defined a proto file; developers then only need to fill in business logic inside callbacks that receive already-deserialized data.
>
> Therefore, to support the QiWa project, I am building a command-line code generator named after the Seventh Brother's magic calabash: BaoHuLu.

## Goals

* A command-line tool written in Go that generates high-performance data serialization code in multiple programming languages from proto files
* Generate serialization/deserialization code for multiple languages from `*.proto` files
  * Protobuf binary format serialization and deserialization
  * JSON serialization and deserialization
  * YAML serialization and deserialization (YAML output also keeps the comments from the proto file for better readability)
  * URL-encoded format serialization and deserialization
  * (To be considered if there are many users) Thrift binary format serialization and deserialization
  * Considering support for FlatBuffers
* Generate scaffolding code for the QiWa RPC framework covering the whole flow: request handling -> deserialization -> callback invocation -> response serialization
* Generate code for multiple programming languages:
  - golang
  - csharp
  - rust

## Performance Advantages

High-performance serialization/deserialization is achieved with the following techniques.

* The parsing flow is fully decided at compile time, avoiding runtime reflection and similar features
  - During code generation, tags and data types are emitted directly into the parsing code, with no reflection overhead at all. Most decisions are made at compile time: deserialization reads each tag precisely and stores it into a known field.
  - Compile-time computation: if something can be computed at compile time, it is emitted as a constant in the generated code
* Separate read objects and write objects, with different optimizations for read and write scenarios
  - Read objects are responsible for deserialization
  - Write objects are responsible for serialization
* JSON format
  - JSON serialization
    - Strings are appended directly to a buffer (which makes good performance easy to achieve)
  - JSON deserialization
    - A streaming JSON parser is used, avoiding DOM-style JSON parsing
      - Go uses `dependencies/golang/jsonscan`, a single-pass JSON reader modeled on [valyala/fastjson](https://github.com/valyala/fastjson) (no parse tree; strings are copied into one arena per object, so the decoded object does not refer to the input; unlike fastjson, it validates strictly against RFC 8259)
      - C# uses QiWa.Common's own streaming reader `QiWa.Common.Json.JsonReader` (no DOM, no exceptions)
      - Rust uses the streaming reader of the `baohulu` runtime crate (two pointers, the whole decoding loop stays in registers)
   - JSON keys are matched with switch-case; for many constant strings the compiler generates something faster than hash lookup (e.g. perfect hashing)
* Protobuf format
  - Serialization: tags are appended to a buffer one by one
  - Deserialization: tags are dispatched via switch-case, which the compiler (in some cases) turns into a jump table
* Memory:
  * Reuse-friendly: every type provides a `Reset()` method so it can be placed into an object pool for reuse. With an object pool in your business code, GC pressure and memory allocations are significantly reduced.
  * Serialization achieves zero allocations: fields are simply appended to the destination buffer
  * Deserialization:
    * Golang: strings are copied using an arena pattern. (This copy cannot be skipped; otherwise referenced strings would break once the original buffer becomes invalid)
    * Rust: read-only types borrow strings/bytes from the input (`Cow<'a, str>`); the borrow checker guarantees the input outlives the decoded object, so protobuf decoding copies no strings
* The generated code makes heavy use of switch-case (producing jump tables) and loop unrolling
  - Avoids branch mispredictions
  - Naturally inlined; long, sequentially executed functions are friendlier to the CPU pipeline
  - PGO-friendly: under PGO, automatic block layout adjustments can further improve performance

## Implemented Features
* Proto file parsing
  * Supports basic proto syntax, but some features that are ambiguous, performance-unfriendly, or of little value will not be supported
* Proto syntax extensions
  * Extended syntax is supported in the form of comments. See the definitions in: [./doc/Extensions.md](./doc/Extensions.md)
    * Examples of extended syntax:
    * `// @method=GET/POST` declares which HTTP methods a service method supports
    * `// @jsonName=xx` declares the JSON key name of a field in a message
* Message code generation
  * Each message generates two types: one for reading and one for writing
    * ReadonlyXX: provides deserialization methods and read-only access to the data
    * XX: used to fill in data before serialization, similar to the types generated by the traditional protoc. Provides serialization methods
  * The read-only type provides the following methods:
    * FromProtobuf(): takes a buffer and deserializes it from protobuf binary format
    * FromJSON(): takes a buffer and deserializes it from JSON text
    * Clone(): copies the Readonly type into a writable type
    * Reset(): clears the members so the object can be put into a pool for later reuse
  * The regular type provides the following methods:
    * ToProtobuf(): given a write buffer, serializes all fields into it in protobuf binary format
    * ToJSON(): given a write buffer, serializes all fields into it as JSON text
    * Reset(): clears the members so the object can be put into a pool for later reuse
* Language support:
  * golang
    - During deserialization, `string` and `bytes` values are copied into an arena owned by the read object (one buffer sized to the input, instead of one allocation per string), so the decoded object never refers to the input buffer: the caller may reuse or overwrite the input as soon as `FromProtobuf()` / `FromJSON()` returns.
      - `FromProtobufWithArena()` lets the caller provide the arena.
    - If you want to modify a read object and re-serialize it, use `Clone()` to copy the read object's members into a write object. The write object uses an arena allocation technique to avoid allocating many small objects.
    - When objects are reused, `ToProtobuf()` and `ToJSON()` perform zero allocations at runtime. `FromProtobuf()` and `FromJSON()` perform zero allocations for messages with only scalar and enum fields; messages with `string`/`bytes` fields allocate a new arena on every decode, because `Reset()` releases it (in the benchmark, AllTypes decoding takes 62 allocs/op and ValueTypes decoding takes 0)
    - Can generate test and benchmark code for every type
  * csharp
    - Minimizes UTF-8 to UTF-16 conversions
    - Minimizes thrown exceptions, e.g. by using `TryParse()` instead of `Parse()`
    - Can generate test and benchmark code for every type
    - Uses value types to take advantage of stack space and reduce allocations
  * rust (`-template.dir=builtin:rust`, see [templates/rust/README.md](templates/rust/README.md))
    - Runtime crate [`baohulu`](dependencies/rust/baohulu); every field is one call to a generic helper that rustc monomorphizes and inlines — no per-type code is generated
    - Read-only types `ReadonlyX<'a>` borrow from the input; `reset()` keeps map/Vec capacity and reuses nested messages; encoding appends to a reused `Vec<u8>` with zero allocations
    - Protobuf encoding is single-pass: length prefixes of nested messages and map entries are back-patched, no size pre-computation
    - Can generate round-trip tests and benchmarks per proto file, plus `Cargo.toml`
* Others:
  * Optimized struct member layout: GC-scan friendly and memory efficient

For more implemented features, see: [TODO](./doc/TODO.md)

### Benchmark Data

> The `main` branch only keeps the summary below. The benchmark code, the raw data and the full reports
> (every library, ns/op, B/op, allocs/op, ops/s charts, appendices and the analysis of every library that beats BaoHuLu)
> live in the [`benchmark` branch](https://github.com/ahfuzhang/BaoHuLu/tree/benchmark/test/benchmark): `git checkout benchmark`, then see `test/benchmark/`.

BaoHuLu's three implementations (golang / rust / csharp, all generated from the same `.proto`) are compared in one process per
platform with 13 Go JSON/protobuf libraries (encoding/json, encoding/json/v2, bytedance/sonic, goccy/go-json, json-iterator,
segmentio/encoding/json, go-faster/jx, easyjson, gojay, google.golang.org/protobuf, vtprotobuf, gogo/protobuf, cloudwego/fastpb),
4 Rust libraries (sonic-rs, simd-json, prost, quick-protobuf), C++ simdjson v5.5.0 and, on macOS, 8 .NET libraries
(System.Text.Json, System.Text.Json source-gen, Newtonsoft.Json, SpanJson, Utf8Json, Google.Protobuf, protobuf-net, LightProto),
on two messages:

| Message | JSON bytes | Protobuf bytes | Description |
|---|---:|---:|---|
| AllTypes | 128,234 | 80,839 | All protobuf wire types, 101-entry maps/slices covering every map key type, escaped strings, bytes, enums, nested and recursive messages |
| ValueTypes | 232 | 59 | Scalar and enum fields only |

The metric is throughput (MB/s, higher is better). The rank among all libraries of that dimension is in parentheses; the fastest library is in bold.
Encoders append to a reused buffer; BaoHuLu decoders reuse a `Readonly*` object and call `Reset()` after each decode.
The simdjson row is C++ simdjson (DOM parse + full traversal) and does not materialize structs.

#### Linux + amd64

* CPU: Intel Core Ultra 7 265KF, pinned to E-cores `8-19`, GOMAXPROCS=12, governor `powersave`
* OS: Linux 6.14, Go 1.27.5, rustc 1.99.0, .NET 10.0.11, clang 18.1.3; run on 2026-12-31
* 21 libraries (the only .NET library in this run is BaoHuLu (csharp))
* Full report: [global.md](https://github.com/ahfuzhang/BaoHuLu/blob/benchmark/test/benchmark/reports_linux_amd64_20261231_1352/global.md) (in the `benchmark` branch)

| Dimension | BaoHuLu (golang) | BaoHuLu (rust) | BaoHuLu (csharp) | Fastest non-BaoHuLu library |
|---|---:|---:|---:|---|
| AllTypes JSON encode | 1,182.98 (#3/14) | **2,722.88 (#1/14)** | 819.68 (#7/14) | sonic-rs (rust) 1,360.36 (#2) |
| AllTypes JSON decode | 542.20 (#4/15) | **1,286.30 (#1/15)** | 780.48 (#3/15) | simdjson v5.5.0 (c++) 1,228.20 (#2) |
| ValueTypes JSON encode | 2,354.13 (#2/14) | **2,825.89 (#1/14)** | 1,651.99 (#3/14) | sonic-rs (rust) 1,595.82 (#4) |
| ValueTypes JSON decode | 2,010.40 (#2/15) | **2,192.55 (#1/15)** | 1,641.37 (#3/15) | simdjson v5.5.0 (c++) 1,341.35 (#4) |
| AllTypes Protobuf encode | 883.89 (#5/9) | **6,569.17 (#1/9)** | 1,491.22 (#3/9) | quick-protobuf (rust) 1,913.66 (#2) |
| AllTypes Protobuf decode | 702.09 (#3/9) | **1,262.84 (#1/9)** | 750.03 (#2/9) | quick-protobuf (rust) 368.21 (#4) |
| ValueTypes Protobuf encode | **9,830.06 (#1/9)** | 7,400.90 (#3/9) | 7,401.21 (#2/9) | quick-protobuf (rust) 3,278.14 (#4) |
| ValueTypes Protobuf decode | 2,564.10 (#2/9) | **2,671.86 (#1/9)** | 2,153.95 (#3/9) | gogo/protobuf (golang) 1,950.41 (#4) |

![BaoHuLu in three languages (Linux)](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_linux_amd64_20261231_1352/charts/baohulu_languages.svg)

<details>
<summary>MB/s leaderboards (Linux + amd64)</summary>

![AllTypes JSON encode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_linux_amd64_20261231_1352/charts/alltypes_json_encode.svg)

![AllTypes JSON decode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_linux_amd64_20261231_1352/charts/alltypes_json_decode.svg)

![ValueTypes JSON encode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_linux_amd64_20261231_1352/charts/valuetypes_json_encode.svg)

![ValueTypes JSON decode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_linux_amd64_20261231_1352/charts/valuetypes_json_decode.svg)

![AllTypes Protobuf encode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_linux_amd64_20261231_1352/charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf decode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_linux_amd64_20261231_1352/charts/alltypes_protobuf_decode.svg)

![ValueTypes Protobuf encode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_linux_amd64_20261231_1352/charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf decode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_linux_amd64_20261231_1352/charts/valuetypes_protobuf_decode.svg)

</details>

#### macOS + arm64

* CPU: Apple M5 Ultra, P-core QoS via `taskpolicy -t 0 -l 0`, GOMAXPROCS=12
* OS: macOS (Darwin 27.2), Go 1.27.5, rustc 1.100.1, .NET 10.0.16, Apple clang 21.0.0; run on 2027-01-01
* 29 libraries (Go 14, Rust 5, .NET 9, C++ 1)
* Full report: [global.md](https://github.com/ahfuzhang/BaoHuLu/blob/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/global.md) (in the `benchmark` branch)

| Dimension | BaoHuLu (golang) | BaoHuLu (rust) | BaoHuLu (csharp) | Fastest non-BaoHuLu library |
|---|---:|---:|---:|---|
| AllTypes JSON encode | 1,695.21 (#3/20) | **3,945.75 (#1/20)** | 1,445.70 (#4/20) | sonic-rs (rust) 2,141.27 (#2) |
| AllTypes JSON decode | 838.23 (#4/21) | **1,849.28 (#1/21)** | 1,067.39 (#3/21) | simdjson v5.5.0 (c++) 1,800.29 (#2) |
| ValueTypes JSON encode | 2,787.79 (#4/20) | **4,799.64 (#1/20)** | 3,336.40 (#2/20) | sonic-rs (rust) 2,962.43 (#3) |
| ValueTypes JSON decode | 2,819.98 (#2/21) | **3,036.09 (#1/21)** | 2,003.12 (#4/21) | simdjson v5.5.0 (c++) 2,184.93 (#3) |
| AllTypes Protobuf encode | 2,006.03 (#4/12) | **9,259.42 (#1/12)** | 2,529.76 (#2/12) | quick-protobuf (rust) 2,258.67 (#3) |
| AllTypes Protobuf decode | 1,135.76 (#2/12) | **2,242.85 (#1/12)** | 1,070.35 (#3/12) | LightProto (csharp) 694.27 (#4) |
| ValueTypes Protobuf encode | 12,893.36 (#3/12) | **18,718.27 (#1/12)** | 18,713.70 (#2/12) | planetscale/vtprotobuf (golang) 5,017.01 (#4) |
| ValueTypes Protobuf decode | 2,955.91 (#5/12) | **5,338.88 (#1/12)** | 3,714.17 (#2/12) | gogo/protobuf (golang) 3,299.78 (#3) |

![BaoHuLu in three languages (macOS)](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/charts/baohulu_languages.svg)

<details>
<summary>MB/s leaderboards (macOS + arm64)</summary>

![AllTypes JSON encode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/charts/alltypes_json_encode.svg)

![AllTypes JSON decode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/charts/alltypes_json_decode.svg)

![ValueTypes JSON encode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/charts/valuetypes_json_encode.svg)

![ValueTypes JSON decode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/charts/valuetypes_json_decode.svg)

![AllTypes Protobuf encode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf decode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/charts/alltypes_protobuf_decode.svg)

![ValueTypes Protobuf encode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf decode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/charts/valuetypes_protobuf_decode.svg)

</details>

See: [doc/Performance](./doc/Performance.md)

## How to Use (Command Line)

* Installation
  - `go install github.com/ahfuzhang/BaoHuLu/cmd/hulu@latest`

## Unified Generation Command

```sh
hulu -src=examples/DemoServer/proto/Demo.proto -template.dir=builtin:golang -out=build/generated/golang
hulu -src=examples/DemoServer/proto/Demo.proto -template.dir=builtin:csharp -out=build/generated/csharp
hulu -src=examples/DemoServer/proto/Demo.proto -template.dir=builtin:rust -out=build/generated/rust
```

There are only three required parameters: the input proto, the template bundle, and the output directory. Both languages use the same set of parameters.
There are no `generate/check/tu/xi` subcommands; validation runs automatically before every generation.
`-template.dir` also accepts an external template directory, so adding a new template bundle requires no changes to, or rebuild of, the core.

Declare generation switches before `syntax` in the proto file:

```protobuf
// @gen_test_code=on
// @gen_benchmark_code=on
// @gen_project_file=on
syntax = "proto3";
```

The defaults are `off/off/on` respectively. Project files include Go's `go.mod`, C#'s `.csproj` and Rust's `Cargo.toml`.
There are no `-with.*`, `-dry-run`, `-types.manifest` or language-specific parameters.
`hulu --help` shows the full list of parameters and migration hints.

For your first migration, please use a new output directory. The output directory contains only generated code and project files, with no extra manifest files.
Artifacts carrying the `Code generated by ... DO NOT EDIT.` header are overwritten on every run, so do not edit them by hand;
a hand-written file with the same name but without that header will not be overwritten (generation refuses); existing project files are left untouched.
The generator never deletes old artifacts: after removing a message or turning off a switch, please clean up the corresponding files manually.

- `make test`: core, parser, runtime library and template integration tests.
- `make gen`: generates full tests and benchmarks for both languages from `test/integration/testdata/AllTypes.proto`.
- `make generated-build`: compiles these standalone Go/.NET projects, without running the full generated test suite (which has known historical failures).
- [Template protocol and architecture](doc/TemplateBundles.md)
- [Migration and recovery guide](doc/Migration.md)
- [Validation results and outstanding items](doc/GenerationValidation.md)
- [QiWa RPC compatibility bundle limitations](templates/csharp/QiWa.rpc/README.md): it has not yet passed the D16 body-adaptation review and must not be claimed to compile.



## Explicitly Unsupported Features

* Proto file parsing:
  * Only single-file proto3 is supported; required, optional, oneof, group, extensions, extend, stream, and options inside message/service produce errors.
  * File options (such as go_package, csharp_namespace) and enum allow_alias are supported; import statements are kept with a warning, and multi-file parsing is not performed.
  * To keep the tool from becoming too complex, some classic external syntax extensions are **not supported** for now (importing other proto files via import is not supported yet)
    * Google's well-known extension data types
    * The various extensions from gogo proto, my personal favorite

## Features in Development

* Service code generation
  * Short term: generate RPC-related code for the QiWa project only
  * Later: users can provide their own templates in Go template syntax to generate code.
  * The stream keyword is not supported yet
* Language support:
  * Users can provide their own templates in Go template syntax to generate code.

### Long-term Goals
* Support the Thrift binary format
* Support the FlatBuffers binary format
* golang:
  - Optimize with Plan 9 assembly + AVX2
  - Deserialization: for map types with fewer keys than a threshold, store keys in a contiguous array and use linear search instead of hash lookup.
  - Deserialization: for map types with more keys than the threshold, use a fixed-size SwissTable + AVX2 for hash lookup
  - JSON deserialization: implement the single-pass `jsonscan` library, modeled on https://github.com/valyala/fastjson  ✅
* Support more programming languages
* Support more extended syntax

See: [TODO list and completion status](./doc/TODO.md)

## AI Usage Statement

Most of the code in this project is generated by AI.


## License

This project is licensed under the [MIT License](LICENSE).

Copyright (c) 2026 Fuchun Zhang
