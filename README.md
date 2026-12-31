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
      - Go uses its own single-pass reader `dependencies/golang/jsonscan` (no parse tree; strings are copied into one arena per object, so the decoded object does not refer to the input)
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
    - During deserialization, references to the original buffer are kept, so parsing `string` and `bytes` fields causes no memory allocation.
      - If the input buffer may be overwritten, use `FromProtobufWithCopy()` and `FromJSONWithCopy()` instead. These methods copy the input buffer into the object.
    - If you want to modify a read object and re-serialize it, use `Clone()` to copy the read object's members into a write object. The write object uses an arena allocation technique to avoid allocating many small objects.
    - When objects are reused, `FromProtobuf()`, `FromJSON()`, `ToProtobuf()`, `ToJSON()` and similar methods perform zero allocations at runtime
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

BaoHuLu is compared against 13 Go JSON/protobuf libraries (encoding/json, encoding/json/v2, bytedance/sonic, goccy/go-json, json-iterator, segmentio/encoding/json, go-faster/jx, easyjson, google.golang.org/protobuf, vtprotobuf, gogo/protobuf, cloudwego/fastpb, simdjson) on two messages:

| Message | JSON bytes | Protobuf bytes | Description |
|---|---:|---:|---|
| AllTypes | 128,234 | 80,839 | All protobuf wire types, 101-entry maps/slices covering every map key type, escaped strings, bytes, enums, nested and recursive messages |
| ValueTypes | 232 | 59 | Scalar and enum fields only |

The main metric is throughput (MB/s, higher is better); BaoHuLu is highlighted as the baseline. The simdjson row is C++ simdjson v5.5.0 (DOM parse + full traversal) and does not materialize Go structs. Benchmark code: [test/benchmark](./test/benchmark).

#### Linux + amd64

* CPU: Intel Core Ultra 7 265KF, pinned to E-cores `8-19`, GOMAXPROCS=12
* OS: Linux 6.14, Go 1.27.5
* Full report (tables, allocations, analysis of libraries that beat BaoHuLu): [global.md](./test/benchmark/reports_linux_amd64_20261223_1429/global.md)

##### JSON

![AllTypes JSON encode](./test/benchmark/reports_linux_amd64_20261223_1429/charts/alltypes_json_encode.svg)

![AllTypes JSON decode](./test/benchmark/reports_linux_amd64_20261223_1429/charts/alltypes_json_decode.svg)

![ValueTypes JSON encode](./test/benchmark/reports_linux_amd64_20261223_1429/charts/valuetypes_json_encode.svg)

![ValueTypes JSON decode](./test/benchmark/reports_linux_amd64_20261223_1429/charts/valuetypes_json_decode.svg)

##### Protobuf

![AllTypes Protobuf encode](./test/benchmark/reports_linux_amd64_20261223_1429/charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf decode](./test/benchmark/reports_linux_amd64_20261223_1429/charts/alltypes_protobuf_decode.svg)

![ValueTypes Protobuf encode](./test/benchmark/reports_linux_amd64_20261223_1429/charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf decode](./test/benchmark/reports_linux_amd64_20261223_1429/charts/valuetypes_protobuf_decode.svg)

<details>
<summary>Ops/s charts (Linux + amd64)</summary>

##### JSON

![AllTypes JSON encode](./test/benchmark/reports_linux_amd64_20261223_1429/charts/alltypes_json_encode_ops.svg)

![AllTypes JSON decode](./test/benchmark/reports_linux_amd64_20261223_1429/charts/alltypes_json_decode_ops.svg)

![ValueTypes JSON encode](./test/benchmark/reports_linux_amd64_20261223_1429/charts/valuetypes_json_encode_ops.svg)

![ValueTypes JSON decode](./test/benchmark/reports_linux_amd64_20261223_1429/charts/valuetypes_json_decode_ops.svg)

##### Protobuf

![AllTypes Protobuf encode](./test/benchmark/reports_linux_amd64_20261223_1429/charts/alltypes_protobuf_encode_ops.svg)

![AllTypes Protobuf decode](./test/benchmark/reports_linux_amd64_20261223_1429/charts/alltypes_protobuf_decode_ops.svg)

![ValueTypes Protobuf encode](./test/benchmark/reports_linux_amd64_20261223_1429/charts/valuetypes_protobuf_encode_ops.svg)

![ValueTypes Protobuf decode](./test/benchmark/reports_linux_amd64_20261223_1429/charts/valuetypes_protobuf_decode_ops.svg)

</details>

#### macOS + arm64

* CPU: Apple M5 Ultra, P-core QoS via `taskpolicy -t 0 -l 0`, GOMAXPROCS=12
* OS: macOS (Darwin 27.2), Go 1.27.5
* Full report (tables, allocations, analysis of libraries that beat BaoHuLu): [global.md](./test/benchmark/reports_macos_m5_ultra_20261223_1449/global.md)

##### JSON

![AllTypes JSON encode](./test/benchmark/reports_macos_m5_ultra_20261223_1449/charts/alltypes_json_encode.svg)

![AllTypes JSON decode](./test/benchmark/reports_macos_m5_ultra_20261223_1449/charts/alltypes_json_decode.svg)

![ValueTypes JSON encode](./test/benchmark/reports_macos_m5_ultra_20261223_1449/charts/valuetypes_json_encode.svg)

![ValueTypes JSON decode](./test/benchmark/reports_macos_m5_ultra_20261223_1449/charts/valuetypes_json_decode.svg)

##### Protobuf

![AllTypes Protobuf encode](./test/benchmark/reports_macos_m5_ultra_20261223_1449/charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf decode](./test/benchmark/reports_macos_m5_ultra_20261223_1449/charts/alltypes_protobuf_decode.svg)

![ValueTypes Protobuf encode](./test/benchmark/reports_macos_m5_ultra_20261223_1449/charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf decode](./test/benchmark/reports_macos_m5_ultra_20261223_1449/charts/valuetypes_protobuf_decode.svg)

#### Rust: BaoHuLu (Rust) vs the Rust ecosystem

Code generated by the BaoHuLu Rust templates is compared with sonic-rs, simd-json (JSON), prost and quick-protobuf (Protobuf)
in the same process on the same canonical data: **first in all 8 dimensions** (Apple M5, see the [Rust report](test/benchmark/reports_rust_macos_m5_20261226_1249/global.md)):

| Dimension | BaoHuLu (Rust) MB/s | Fastest other Rust library | Ratio |
|---|---:|---|---:|
| AllTypes JSON encode | 3,583.86 | sonic-rs 1,913.17 | 1.87× |
| AllTypes JSON decode | 1,743.15 | simd-json 765.59 | 2.28× |
| ValueTypes JSON encode | 4,637.68 | sonic-rs 2,570.18 | 1.80× |
| ValueTypes JSON decode | 2,914.39 | sonic-rs 1,752.68 | 1.66× |
| AllTypes Protobuf encode | 8,125.57 | quick-protobuf 2,182.55 | 3.72× |
| AllTypes Protobuf decode | 2,106.73 | quick-protobuf 543.60 | 3.88× |
| ValueTypes Protobuf encode | 8,071.14 | prost 3,428.64 | 2.35× |
| ValueTypes Protobuf decode | 5,292.43 | quick-protobuf 2,794.22 | 1.89× |

For its rank among all Go libraries, C++ simdjson, the Rust libraries and BaoHuLu C#, see “BaoHuLu in three languages” below.

![AllTypes JSON decode (Rust)](test/benchmark/reports_rust_macos_m5_20261226_1249/charts/alltypes_json_decode.svg)

![AllTypes Protobuf encode (Rust)](test/benchmark/reports_rust_macos_m5_20261226_1249/charts/alltypes_protobuf_encode.svg)

#### C#: BaoHuLu C# vs the .NET ecosystem

With `FromJSON` on QiWa.Common's streaming reader, BaoHuLu C# is **first in all 8 dimensions** against System.Text.Json,
Newtonsoft.Json, SpanJson, Utf8Json, Google.Protobuf, protobuf-net and LightProto (JSON decode was 3rd before; Apple M5,
see the [C# report](test/benchmark/reports_csharp_macos_m5_20261226_1212/global.md)).

![AllTypes JSON decode (C#)](test/benchmark/reports_csharp_macos_m5_20261226_1212/charts/alltypes_json_decode.svg)

![ValueTypes JSON decode (C#)](test/benchmark/reports_csharp_macos_m5_20261226_1212/charts/valuetypes_json_decode.svg)

#### BaoHuLu in three languages (golang / rust / csharp)

The same schema is generated by the golang, rust and csharp template bundles and measured together with 13 Go libraries,
C++ simdjson and 4 Rust libraries in one [multi-language report](test/benchmark/reports_macos_m5_20261226_2002/global.md) (each library name ends with its language).
MB/s, with the rank among all libraries of that dimension in parentheses (Apple M5):

| Dimension | BaoHuLu (golang) | BaoHuLu (rust) | BaoHuLu (csharp) |
|---|---:|---:|---:|
| AllTypes JSON encode | 1,541.37 (#3/13) | **3,501.90 (#1/13)** | 1,316.66 (#4/13) |
| AllTypes JSON decode | 586.13 (#6/14) | **1,668.86 (#1/14)** | 989.98 (#3/14) |
| ValueTypes JSON encode | 2,729.73 (#3/13) | **4,606.28 (#1/13)** | 2,924.05 (#2/13) |
| ValueTypes JSON decode | 886.85 (#9/14) | **2,890.75 (#1/14)** | 1,867.64 (#3/14) |
| AllTypes Protobuf encode | 1,304.40 (#5/9) | **8,265.85 (#1/9)** | 2,094.96 (#3/9) |
| AllTypes Protobuf decode | 1,129.10 (#2/9) | **2,005.10 (#1/9)** | 1,014.50 (#3/9) |
| ValueTypes Protobuf encode | **12,105.05 (#1/9)** | 7,977.29 (#3/9) | 8,835.07 (#2/9) |
| ValueTypes Protobuf decode | 3,503.56 (#2/9) | **5,069.60 (#1/9)** | 3,451.46 (#3/9) |

The rust version is first in 7 dimensions (in AllTypes JSON decode it is within 0.01% of C++ simdjson, a tie within measurement noise);
the golang version is first in ValueTypes Protobuf encode (4.87 ns; csharp 6.68 ns, rust 7.40 ns — this run predates the rust
top-level encode fix, after which the rust version takes about 3.5–4.0 ns on the same machine). Compared with golang, the csharp version
is faster in JSON decode (1.69× / 2.11×) and AllTypes Protobuf encode (1.61×), slower in AllTypes JSON encode, AllTypes Protobuf decode
and ValueTypes Protobuf encode, and on par in ValueTypes Protobuf decode.

![BaoHuLu in three languages](test/benchmark/reports_macos_m5_20261226_2002/charts/baohulu_languages.svg)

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
  - JSON deserialization: optimize the library https://github.com/valyala/fastjson  ✅
* Support more programming languages
* Support more extended syntax

See: [TODO list and completion status](./doc/TODO.md)

## AI Usage Statement

Most of the code in this project is generated by AI.


## License

This project is licensed under the [MIT License](LICENSE).

Copyright (c) 2026 Fuchun Zhang
