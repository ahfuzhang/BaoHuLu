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
      - Go uses: https://github.com/valyala/fastjson
      - C# uses: `System.Text.Json.Utf8JsonReader`
   - JSON keys are matched with switch-case; for many constant strings the compiler generates something faster than hash lookup (e.g. perfect hashing)
* Protobuf format
  - Serialization: tags are appended to a buffer one by one
  - Deserialization: tags are dispatched via switch-case, which the compiler (in some cases) turns into a jump table
* Memory:
  * Reuse-friendly: every type provides a `Reset()` method so it can be placed into an object pool for reuse. With an object pool in your business code, GC pressure and memory allocations are significantly reduced.
  * Serialization achieves zero allocations: fields are simply appended to the destination buffer
  * Deserialization:
    * Golang: strings are copied using an arena pattern. (This copy cannot be skipped; otherwise referenced strings would break once the original buffer becomes invalid)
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
* Others:
  * Optimized struct member layout: GC-scan friendly and memory efficient

For more implemented features, see: [TODO](./doc/TODO.md)

### Benchmark Data

#### golang

<table border=1>
<tr>
<td colspan=2> &nbsp; </td>
<td colspan=2 align="center">Linux Amd64<br/>Intel 4.5GHz</td>
<td colspan=2 align="center">MacOS Arm64<br/>macbook m2</td>
</tr>
<tr>
  <td colspan=2> &nbsp; </td>
  <td> 64kb json<br/>(All types)</td>
  <td> 232 bytes json<br/>(Value type only)</td>
  <td> 64kb json<br/>(All types)</td>
  <td> 232 bytes json<br/>(Value type only)</td>
</tr>
<tr>
  <td rowspan=2>JSON<br/></td>
  <td>encode</td>
  <td>1.68 GB/s<br>0 allocs/op<br>13068 times/s</td>
  <td>3.05 GB/s<br>0 allocs/op<br>13157380 times/s</td>
  <td>966.77 MB/s<br>0 allocs/op<br>7539 times/s</td>
  <td>1.89 GB/s<br>0 allocs/op<br>8153138 times/s</td>
</tr>
<tr>
  <td>decode</td>
  <td>466.12 MB/s<br>62 allocs/op<br>3635 times/s</td>
  <td>964.24 MB/s<br>0 allocs/op<br>4156190 times/s</td>
  <td>409.16 MB/s<br>62 allocs/op<br>3191 times/s</td>
  <td>577.07 MB/s<br>0 allocs/op<br>2487367 times/s</td>
</tr>
<tr>
  <td rowspan=2>JSON<br/>(vs encoding/json)</td>
  <td>encode</td>
  <td><span style="color:red">+948.4%</span></td>
  <td><span style="color:red">+647.1%</span></td>
  <td><span style="color:red">+561.6%</span></td>
  <td><span style="color:red">+450.6%</span></td>
</tr>
<tr>
  <td>decode</td>
  <td><span style="color:red">+222.1%</span></td>
  <td><span style="color:red">+294.7%</span></td>
  <td><span style="color:red">+224.4%</span></td>
  <td><span style="color:red">+231.9%</span></td>
</tr>
<tr>
  <td rowspan=2>JSON<br/>(vs encoding/json/v2)</td>
  <td>encode</td>
  <td><span style="color:red">+342.9%</span></td>
  <td><span style="color:red">+707.1%</span></td>
  <td><span style="color:red">+206.5%</span></td>
  <td><span style="color:red">+465.8%</span></td>
</tr>
<tr>
  <td>decode</td>
  <td><span style="color:red">+174.8%</span></td>
  <td><span style="color:red">+239.2%</span></td>
  <td><span style="color:red">+167.1%</span></td>
  <td><span style="color:red">+173.4%</span></td>
</tr>
<tr>
  <td rowspan=2>JSON<br/>(vs bytedance/sonic)</td>
  <td>encode</td>
  <td><span style="color:red">+58.7%</span></td>
  <td><span style="color:red">+158.2%</span></td>
  <td><span style="color:red">+182.8%</span></td>
  <td><span style="color:red">+343.0%</span></td>
</tr>
<tr>
  <td>decode</td>
  <td><span style="color:red">+20.5%</span></td>
  <td><span style="color:red">+53.0%</span></td>
  <td><span style="color:green">-3.9%</span></td>
  <td><span style="color:red">+50.7%</span></td>
</tr>
<tr>
  <td rowspan=2>Protobuf<br/></td>
  <td>encode</td>
  <td>1.24 GB/s<br>0 allocs/op<br>15368 times/s</td>
  <td>1.95 GB/s<br>0 allocs/op<br>33098481 times/s</td>
  <td>826.31 MB/s<br>0 allocs/op<br>10222 times/s</td>
  <td>1.52 GB/s<br>0 allocs/op<br>25728175 times/s</td>
</tr>
<tr>
  <td>decode</td>
  <td>606.00 MB/s<br>66 allocs/op<br>7497 times/s</td>
  <td>1.38 GB/s<br>0 allocs/op<br>23325147 times/s</td>
  <td>596.86 MB/s<br>66 allocs/op<br>7384 times/s</td>
  <td>788.86 MB/s<br>0 allocs/op<br>13370589 times/s</td>
</tr>
</table>

#### C#, Linux + amd64

<table border=1>
<tr>
  <td colspan=2> &nbsp; </td>
  <td> 64kb json<br/>(All types)</td>
  <td> 232 bytes json<br/>(Value type only)</td>
</tr>
<tr>
  <td rowspan=2>JSON<br/>(vs StdLib)</td>
  <td>encode</td>
  <td><span style="color:red">+9.07%</span></td>
  <td><span style="color:red">+26.72%</span></td>
</tr>
<tr>
  <td>decode</td>
  <td><span style="color:red">+48.34%</span></td>
  <td><span style="color:red">+18.53%</span></td>
</tr>
<tr>
  <td rowspan=2>Protobuf<br/>(vs Grpc.Tools)</td>
  <td>encode</td>
  <td><span style="color:red">+57.30%</span></td>
  <td><span style="color:red">+31.46%</span></td>
</tr>
<tr>
  <td>decode</td>
  <td><span style="color:red">+258%</span></td>
  <td><span style="color:red">+242%</span></td>
</tr>
</table>

See: [doc/Performance](./doc/Performance.md)

## How to Use (Command Line)

* Installation
  - `go install github.com/ahfuzhang/BaoHuLu/cmd/hulu@v0.14.2`

## Unified Generation Command

```sh
hulu -src=examples/DemoServer/proto/Demo.proto -template.dir=builtin:golang -out=build/generated/golang
hulu -src=examples/DemoServer/proto/Demo.proto -template.dir=builtin:csharp -out=build/generated/csharp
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

The defaults are `off/off/on` respectively. Project files include Go's `go.mod` and C#'s `.csproj`.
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
