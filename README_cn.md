[English](./README.md) | 中文

# BaoHuLu (宝葫芦, Magic Calabash)

> 在中国的经典动画片 《金刚葫芦娃》 中，宝葫芦是七娃的法器，可以把妖怪吸进葫芦里。

> The name originates from the classic Chinese animated film "Calabash Brothers". The magic calabash is the magic weapon of the seventh brother, which can suck monsters into the calabash.

![](./doc/images/3.png)

> 今年开始，我准备为公司的直播等平台做一个高性能的 C# 的 RPC 框架，以便在直播打赏、有价礼物消费等场景可以做到类似高频交易的效果。于是我规划了“七娃”这个项目：https://github.com/ahfuzhang/QiWa
>
> 为了让这个框架高性能，我希望能够做到整个处理期间 0 内存分配，从而避免因为 GC 导致的交易延迟不稳定。而类似 grpc 一类的框架封装太厚重，框架内就有大量的内存分配。于是我计划，在 protobuf/JSON 序列化和反序列化的阶段就开始自主开发。
> 同时，为了让 QiWa 这个框架更好用，我希望使用者定义好 proto 文件后，框架就生成好基本的处理代码，然后开发者只需要在已经反序列化好的回调函数中填充业务逻辑即可。
>
> 因此，为了配合 QiWa 项目，我以七娃的宝葫芦为名字，建设一个命令行代码生成工具：BaoHuLu.

## 目标

* 一个基于 golang 实现的命令行工具，用于把 proto 文件生成多种编程语言的高性能的数据序列化代码
* 根据 *.proto 文件，生成多种语言的数据序列化/反序列化的代码
  * 支持 protobuf 二进制格式的序列化和反序列
  * 支持 JSON 格式的序列化和反序列化
  * 支持 YAML 格式序列化和反序列化(YAML 序列化时，还会保留 proto 文件中的注释，提高可读性)
  * 支持 URL encode 格式的序列化和反序列化
  * (在使用人数很多的情况下可以考虑) 支持 Thrift 二进制格式的序列化和反序列化
  * 考虑支持 FlatBuffers
* 为 QiWa RPC 框架，生成从请求处理 -> 反序列化 -> 触发回调 -> 对响应序列化 这个过程的脚手架代码
* 为多种编程语言生成代码：
  - golang
  - csharp
  - rust

## 性能优势

使用了如下的方法做到了高性能的序列化/反序列化。

* 完全的编译期决定解析流程，避免了在运行期使用反射等功能
  - 在代码生成阶段，直接把 tag 和数据类型生成到解析代码中，无任何反射的开销。编译期决定了大多数事情，反序列化会精准的逐个读出 tag，并精准的放到确定的字段。
  - 编译期计算：如果某种计算可以在编译期就决定下来，则直接计算成常量放在生成好的代码中
* 分为读对象和写对象，针对读写场景采用了多种优化手段
  - 读对象负责反序列化
  - 写对象负责序列化
* JSON 格式
  - 对于 JSON 序列化
    - 往一个 buffer 中直接追加字符串 (容易做到较好的性能)
  - 对于 JSON 反序列化
    - 使用 JSON 的流式解析库，避免了 DOM 模式的 JSON 解析
      - golang 中模仿 [valyala/fastjson](https://github.com/valyala/fastjson) 实现了一遍扫描的 JSON 读取库 `dependencies/golang/jsonscan`（不建语法树；字符串拷贝到每个对象一块的 arena 中，解码结果不引用输入缓冲区；与 fastjson 不同，严格按 RFC 8259 校验）
      - csharp 中使用了 QiWa.Common 自研的流式读取器 `QiWa.Common.Json.JsonReader`（无 DOM、无异常）
      - rust 中使用了运行库 `baohulu` 自带的流式读取器（读取器只有两个指针，整个解码循环保存在寄存器中）
   - json key 的判断使用 switch-case，编译器会为多个常量字符串生成比 hash 查找更快的方法(eg: perfect hash )
* protobuf 格式
  - 序列化：逐个 tag 追加到一个 buffer 中
  - 反序列化：通过 switch-case 来判断 tag，(部分情况)编译器会编译为 jump-table
* 内存：
  * 重用友好：每个类型都提供 Reset() 方法，便于放到内存池中重用。业务中引入内存池后，可以有效减少 GC 和内存分配。
  * 对于数据序列化：做到 0 内存分配：只需要不断把各个字段追加到目标缓冲区即可
  * 对于数据反序列化：
    * Golang: 对 string 类型进行了 arena 模式的拷贝。(这里的拷贝无法省略，否则引用字符串会因为原始缓冲区失效而发生问题)
    * Rust: 只读类型的 string/bytes 直接借用输入（`Cow<'a, str>`），由借用检查保证输入比解码结果活得久，protobuf 解码不拷贝字符串
* 代码中大量使用了 switch-case 生成 jump table，以及循环展开的技术
  - 避免了分支预测失效
  - 天然内联，顺序执行的长函数对 CPU 的流水线更友好
  - PGO 友好：PGO 场景下，自动调整语句块能够提升性能

## 已实现的功能
* Proto 文件解析
  * 支持基本的 proto 语法，但是部分容易引起歧义的、性能不友好的、鸡肋的特性不会支持
* Proto 语法的扩展
  * 以注释的形式，支持扩展的语法。具体定义请看: [./doc/Extensions_cn.md](./doc/Extensions_cn.md)
    * 扩展语法的例子如下
    * `// @method=GET/POST` 声明某个 service 的 method 对 http method 的支持
    * `// @jsonName=xx` 声明 message 中的某个 field 对应的 JSON key 名字是什么
* Message 的代码生成
  * 每个 message 会生成用于读和用于写的两个类型
    * ReadonlyXX: 提供数据反序列化的方法，以只读的形式访问数据
    * XX: 用于序列化前的数据填充，与传统的 protoc 生成的类型相似。提供了数据序列化的方法
  * 只读类型，提供了如下方法：
    * FromProtobuf(): 输入一段 buffer，对数据进行 protobuf 二进制反序列化
    * FromJSON(): 输入一段 buffer，对数据进行 JSON 文本的反序列化
    * Clone():  把 Readonly 类型复制为可写的类型
    * Reset(): 清空成员，便于这个类型放到内存池中供下次重用
  * 普通类型，提供了如下方法：
    * ToProtobuf(): 提供写缓冲区，把各个字段以 protobuf 二进制格式序列化到缓冲区中
    * ToJSON(): 提供写缓冲区，把各个字段以 JSON 文本格式序列化到缓冲区中
    * Reset(): 清空成员，便于这个类型放到内存池中供下次重用
* 开发语言支持：
  * golang
    - 反序列化阶段，string 和 bytes 的值会拷贝到读对象自带的 arena 中（一块按输入大小分配的缓冲区，而不是每个字符串分配一次），因此解码结果不引用输入缓冲区：`FromProtobuf()` / `FromJSON()` 返回后，调用方即可复用或覆盖输入 buffer。
      - 可以用 `FromProtobufWithArena()` 由调用方提供 arena。
    - 如果想根据读对象来修改并重新序列化，提供了 `Clone()` 方法来把读对象的各个成员复制到写对象。写对象中使用了 arena 内存分配技巧，避免了分配大量的小对象。
    - 重用对象的情况下：`ToProtobuf()`, `ToJSON()` 在运行期间零内存分配。`FromProtobuf()`, `FromJSON()` 对只含标量和枚举字段的 message 零内存分配；含 string/bytes 字段的 message 每次解码都会重新分配 arena，因为 `Reset()` 会释放它（benchmark 中 AllTypes 解码为 62 allocs/op，ValueTypes 解码为 0）
    - 支持生成每个类型对应的 test 和 benchmark 代码
  * csharp
    - 尽可能减少 utf-8 到 utf-16 的转换
    - 尽可能减少发生 throw exception, 例如使用 TryParse() 代替 Parse()
    - 支持生成每个类型对应的 test 和 benchmark 代码
    - 使用值类型，便于利用栈空间来减少分配
  * rust（`-template.dir=builtin:rust`，详见 [templates/rust/README.md](templates/rust/README.md)）
    - 运行库为 crate [`baohulu`](dependencies/rust/baohulu)；生成代码中每个字段只调用一次泛型 helper，由 rustc 单态化并内联，不按类型展开代码
    - 只读类型 `ReadonlyX<'a>` 借用输入，`reset()` 保留 map/Vec 容量并复用嵌套 message；编码追加到复用的 `Vec<u8>`，零分配
    - protobuf 编码单遍完成：嵌套 message / map entry 的长度前缀写完后回填，不需要预先计算 size
    - 支持生成每个 proto 文件的往返测试与 benchmark 代码，以及 `Cargo.toml`
* 其他:
  * 优化 struct 中的成员布局，GC 扫描友好，且节约内存

更多已开发的功能列表，请看：[TODO](./doc/TODO_cn.md)

### Benchmark 数据

> `main` 分支只保留下面的摘要。Benchmark 代码、原始数据和完整报告（所有库的 ns/op、B/op、allocs/op、ops/s 柱图、附录，
> 以及每个超过 BaoHuLu 的库的原因分析）都在 [`benchmark` 分支](https://github.com/ahfuzhang/BaoHuLu/tree/benchmark/test/benchmark)：`git checkout benchmark` 后查看 `test/benchmark/`。

BaoHuLu 的三种实现（golang / rust / csharp，由同一份 `.proto` 生成）在每个平台上与以下库一起对比：
13 个 Go 的 JSON/protobuf 库（encoding/json、encoding/json/v2、bytedance/sonic、goccy/go-json、json-iterator、
segmentio/encoding/json、go-faster/jx、easyjson、gojay、google.golang.org/protobuf、vtprotobuf、gogo/protobuf、cloudwego/fastpb），
4 个 Rust 库（sonic-rs、simd-json、prost、quick-protobuf），C++ simdjson v5.5.0，以及 macOS 上的 8 个 .NET 库
（System.Text.Json、System.Text.Json source-gen、Newtonsoft.Json、SpanJson、Utf8Json、Google.Protobuf、protobuf-net、LightProto）。
测试数据为两种消息：

| 消息 | JSON 字节 | Protobuf 字节 | 说明 |
|---|---:|---:|---|
| AllTypes | 128,234 | 80,839 | 包含所有 protobuf wire type、覆盖全部 map key 类型的 101 项 map/slice、含转义字符的字符串、bytes、枚举、嵌套消息和递归字段 |
| ValueTypes | 232 | 59 | 只包含标量/枚举字段 |

指标为每秒处理字节数（MB/s，越高越好），括号内为在该维度全部库中的名次，第一名加粗。
编码追加到复用的 buffer；BaoHuLu 解码复用 `Readonly*` 对象、每次解码后 `Reset()`。
simdjson 一行为 C++ simdjson（DOM parse + 全量遍历），不物化结构体。

#### Linux + amd64

* CPU：Intel Core Ultra 7 265KF，绑定 E-core `8-19`，GOMAXPROCS=12，governor `powersave`
* 系统：Linux 6.14，Go 1.27.5，rustc 1.99.0，.NET 10.0.11，clang 18.1.3；运行于 2026-12-31
* 共 21 个库（本次 .NET 只有 BaoHuLu (csharp)）
* 完整报告：[global.md](https://github.com/ahfuzhang/BaoHuLu/blob/benchmark/test/benchmark/reports_linux_amd64_20261231_1352/global.md)（`benchmark` 分支）

| 维度 | BaoHuLu (golang) | BaoHuLu (rust) | BaoHuLu (csharp) | 最快的非 BaoHuLu 库 |
|---|---:|---:|---:|---|
| AllTypes JSON encode | 1,182.98 (#3/14) | **2,722.88 (#1/14)** | 819.68 (#7/14) | sonic-rs (rust) 1,360.36 (#2) |
| AllTypes JSON decode | 542.20 (#4/15) | **1,286.30 (#1/15)** | 780.48 (#3/15) | simdjson v5.5.0 (c++) 1,228.20 (#2) |
| ValueTypes JSON encode | 2,354.13 (#2/14) | **2,825.89 (#1/14)** | 1,651.99 (#3/14) | sonic-rs (rust) 1,595.82 (#4) |
| ValueTypes JSON decode | 2,010.40 (#2/15) | **2,192.55 (#1/15)** | 1,641.37 (#3/15) | simdjson v5.5.0 (c++) 1,341.35 (#4) |
| AllTypes Protobuf encode | 883.89 (#5/9) | **6,569.17 (#1/9)** | 1,491.22 (#3/9) | quick-protobuf (rust) 1,913.66 (#2) |
| AllTypes Protobuf decode | 702.09 (#3/9) | **1,262.84 (#1/9)** | 750.03 (#2/9) | quick-protobuf (rust) 368.21 (#4) |
| ValueTypes Protobuf encode | **9,830.06 (#1/9)** | 7,400.90 (#3/9) | 7,401.21 (#2/9) | quick-protobuf (rust) 3,278.14 (#4) |
| ValueTypes Protobuf decode | 2,564.10 (#2/9) | **2,671.86 (#1/9)** | 2,153.95 (#3/9) | gogo/protobuf (golang) 1,950.41 (#4) |

![BaoHuLu 三种语言实现对比（Linux）](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_linux_amd64_20261231_1352/charts/baohulu_languages.svg)

<details>
<summary>MB/s 排行榜柱图（Linux + amd64）</summary>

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

* CPU：Apple M5 Ultra，通过 `taskpolicy -t 0 -l 0` 使用 P 核 QoS，GOMAXPROCS=12
* 系统：macOS（Darwin 27.2），Go 1.27.5，rustc 1.100.1，.NET 10.0.16，Apple clang 21.0.0；运行于 2027-01-01
* 共 29 个库（Go 14、Rust 5、.NET 9、C++ 1）
* 完整报告：[global.md](https://github.com/ahfuzhang/BaoHuLu/blob/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/global.md)（`benchmark` 分支）

| 维度 | BaoHuLu (golang) | BaoHuLu (rust) | BaoHuLu (csharp) | 最快的非 BaoHuLu 库 |
|---|---:|---:|---:|---|
| AllTypes JSON encode | 1,695.21 (#3/20) | **3,945.75 (#1/20)** | 1,445.70 (#4/20) | sonic-rs (rust) 2,141.27 (#2) |
| AllTypes JSON decode | 838.23 (#4/21) | **1,849.28 (#1/21)** | 1,067.39 (#3/21) | simdjson v5.5.0 (c++) 1,800.29 (#2) |
| ValueTypes JSON encode | 2,787.79 (#4/20) | **4,799.64 (#1/20)** | 3,336.40 (#2/20) | sonic-rs (rust) 2,962.43 (#3) |
| ValueTypes JSON decode | 2,819.98 (#2/21) | **3,036.09 (#1/21)** | 2,003.12 (#4/21) | simdjson v5.5.0 (c++) 2,184.93 (#3) |
| AllTypes Protobuf encode | 2,006.03 (#4/12) | **9,259.42 (#1/12)** | 2,529.76 (#2/12) | quick-protobuf (rust) 2,258.67 (#3) |
| AllTypes Protobuf decode | 1,135.76 (#2/12) | **2,242.85 (#1/12)** | 1,070.35 (#3/12) | LightProto (csharp) 694.27 (#4) |
| ValueTypes Protobuf encode | 12,893.36 (#3/12) | **18,718.27 (#1/12)** | 18,713.70 (#2/12) | planetscale/vtprotobuf (golang) 5,017.01 (#4) |
| ValueTypes Protobuf decode | 2,955.91 (#5/12) | **5,338.88 (#1/12)** | 3,714.17 (#2/12) | gogo/protobuf (golang) 3,299.78 (#3) |

![BaoHuLu 三种语言实现对比（macOS）](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/charts/baohulu_languages.svg)

<details>
<summary>MB/s 排行榜柱图（macOS + arm64）</summary>

![AllTypes JSON encode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/charts/alltypes_json_encode.svg)

![AllTypes JSON decode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/charts/alltypes_json_decode.svg)

![ValueTypes JSON encode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/charts/valuetypes_json_encode.svg)

![ValueTypes JSON decode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/charts/valuetypes_json_decode.svg)

![AllTypes Protobuf encode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf decode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/charts/alltypes_protobuf_decode.svg)

![ValueTypes Protobuf encode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf decode](https://github.com/ahfuzhang/BaoHuLu/raw/benchmark/test/benchmark/reports_macos_m5_ultra_20270101_1229/charts/valuetypes_protobuf_decode.svg)

</details>

See: [doc/Performance](./doc/Performance_cn.md)

## How to use, 命令行说明

* 安装
  - `go install github.com/ahfuzhang/BaoHuLu/cmd/hulu@latest`

## 统一生成命令

```sh
hulu -src=examples/DemoServer/proto/Demo.proto -template.dir=builtin:golang -out=build/generated/golang
hulu -src=examples/DemoServer/proto/Demo.proto -template.dir=builtin:csharp -out=build/generated/csharp
hulu -src=examples/DemoServer/proto/Demo.proto -template.dir=builtin:rust -out=build/generated/rust
```

只有三个必填参数：输入 proto、模板包、输出目录。两种语言使用同一套参数；
没有 `generate/check/tu/xi` 子命令，每次生成前自动校验。
`-template.dir` 也接受外部模板目录，新增模板包不需要修改或重新编译核心。

在 proto 的 `syntax` 之前声明生成开关：

```protobuf
// @gen_test_code=on
// @gen_benchmark_code=on
// @gen_project_file=on
syntax = "proto3";
```

默认分别为 `off/off/on`。项目文件包括 Go 的 `go.mod`、C# 的 `.csproj`、Rust 的 `Cargo.toml`。
没有 `-with.*`、`-dry-run`、`-types.manifest` 或语言专属参数。
`hulu --help` 显示完整参数与迁移提示。

首次迁移请使用新输出目录。输出目录只包含生成的代码和项目文件，没有额外的清单文件。
带 `Code generated by ... DO NOT EDIT.` 文件头的产物每次都会被覆盖，请勿手改；
没有该文件头的同名手写文件会拒绝覆盖；已存在的项目文件保留不动。
生成器不删除旧产物：删除 message 或关闭开关后，请手工清理对应文件。

- `make test`：核心、解析、运行库和模板集成测试。
- `make gen`：使用 `test/integration/testdata/AllTypes.proto` 生成两种语言的完整测试与 benchmark。
- `make generated-build`：编译这些独立 Go/.NET 项目，不执行已知存在历史失败的全部生成测试。
- [模板协议与架构](doc/TemplateBundles_cn.md)
- [迁移及恢复指南](doc/Migration_cn.md)
- [本次验证结果与未完成项](doc/GenerationValidation_cn.md)
- [QiWa RPC 兼容包限制](templates/csharp/QiWa.rpc/README.md)：尚未通过 D16 正文适配审核，不能声称已可编译。



## 明确不支持的功能

* proto 文件解析：
  * 仅支持 proto3 单文件；required、optional、oneof、group、extensions、extend、stream，以及 message/service 内的 option 会报错。
  * 支持文件 options（如 go_package、csharp_namespace）和 enum allow_alias；import 仅保留并警告，不做多文件解析。
  * 为了避免工具太复杂，一些经典的外部语法扩展先 **不支持** (暂不支持通过 import 导入其他 proto 文件)
    * Google 定义的扩展数据类型
    * 我最喜欢的 gogo proto 中的各种 extension


## 开发中的功能

* Serivce 代码生成
  * 短期：仅针对 QiWa 项目生成 RPC 相关的代码
  * 后期：使用者可以自己以 golang template 的语法提供模板，然后生成代码。
  * 暂不支持 stream 关键字
* 开发语言支持：
  * 使用者可以自己以 golang template 的语法提供模板，然后生成代码。

### 远期目标
* 支持 thrift 二进制格式
* 支持 FlatBuffers 二进制格式
* golang:
  - 使用 plan9 汇编 + AVX2 来优化
  - 反序列化场景：对于 map 类型，key 的个数小于一定数量时，使用连续数组来存储 key，顺序查找代替 hash 查找。
  - 反序列化场景：对于 map 类型，key 超过一定数量后，使用定长的 SwissTable + AVX2 来做 hash 查找
  - JSON 反序列化场景：模仿 https://github.com/valyala/fastjson 实现一遍扫描的 `jsonscan` 库  ✅
* 支持更多编程语言
* 支持更多扩展语法

See: [TODO 及其完成的情况](./doc/TODO_cn.md)

## AI 使用声明

本项目大多数代码由 AI 生成。


## License

This project is licensed under the [MIT License](LICENSE).

Copyright (c) 2026 Fuchun Zhang
