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
      - golang 中使用了自研的单遍读取器 `dependencies/golang/jsonscan`（不建语法树；字符串拷贝到每个对象一块的 arena 中，解码结果不引用输入缓冲区）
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
    - 反序列化阶段，保持了对原始缓冲区的引用。因此解析 string 和 bytes 类型不会导致内存分配。
      - 如果输入 buffer 可能被覆盖，则可以使用 `FromProtobufWithCopy()` 和 `FromJSONWithCopy()` 代替。这两个方法会把输入缓冲区复制到类型内部。
    - 如果想根据读对象来修改并重新序列化，提供了 `Clone()` 方法来把读对象的各个成员复制到写对象。写对象中使用了 arena 内存分配技巧，避免了分配大量的小对象。
    - 重用对象的情况下：`FromProtobuf()`, `FromJSON()`, `ToProtobuf()`, `ToJSON()` 等方法在运行期间零内存分配  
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

将 BaoHuLu 与 13 个 Go 的 JSON/protobuf 库（encoding/json、encoding/json/v2、bytedance/sonic、goccy/go-json、json-iterator、segmentio/encoding/json、go-faster/jx、easyjson、google.golang.org/protobuf、vtprotobuf、gogo/protobuf、cloudwego/fastpb、simdjson）在两种消息上进行对比：

| 消息 | JSON 字节 | Protobuf 字节 | 说明 |
|---|---:|---:|---|
| AllTypes | 128,234 | 80,839 | 包含所有 protobuf wire type、覆盖全部 map key 类型的 101 项 map/slice、含转义字符的字符串、bytes、枚举、嵌套消息和递归字段 |
| ValueTypes | 232 | 59 | 只包含标量/枚举字段 |

核心指标为每秒处理字节数（MB/s，越高越好），图中高亮的 BaoHuLu 为基线。simdjson 一行为 C++ simdjson v5.5.0（DOM parse + 全量遍历），不物化 Go 结构体。Benchmark 代码：[test/benchmark](./test/benchmark)。

#### Linux + amd64

* CPU：Intel Core Ultra 7 265KF，绑定 E 核 `8-19`，GOMAXPROCS=12
* 系统：Linux 6.14，Go 1.27.5
* 完整报告（数据表格、内存分配、超过 BaoHuLu 的库及原因分析）：[global.md](./test/benchmark/reports_linux_amd64_20261223_1429/global.md)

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
<summary>每秒处理次数 ops/s 柱图（Linux + amd64）</summary>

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

* CPU：Apple M5 Ultra，通过 `taskpolicy -t 0 -l 0` 提升到 P 核 QoS，GOMAXPROCS=12
* 系统：macOS（Darwin 27.2），Go 1.27.5
* 完整报告（数据表格、内存分配、超过 BaoHuLu 的库及原因分析）：[global.md](./test/benchmark/reports_macos_m5_ultra_20261223_1449/global.md)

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

#### Rust：BaoHuLu (Rust) 与 Rust 生态库

BaoHuLu Rust 模板生成的代码与 sonic-rs、simd-json（JSON）和 prost、quick-protobuf（Protobuf）在同一进程、同一份 canonical 数据上对比，
**8 个维度全部第一**（Apple M5，详见 [Rust 报告](test/benchmark/reports_rust_macos_m5_20261226_1249/global.md)）：

| 维度 | BaoHuLu (Rust) MB/s | 最快的其它 Rust 库 | 倍数 |
|---|---:|---|---:|
| AllTypes JSON encode | 3,583.86 | sonic-rs 1,913.17 | 1.87× |
| AllTypes JSON decode | 1,743.15 | simd-json 765.59 | 2.28× |
| ValueTypes JSON encode | 4,637.68 | sonic-rs 2,570.18 | 1.80× |
| ValueTypes JSON decode | 2,914.39 | sonic-rs 1,752.68 | 1.66× |
| AllTypes Protobuf encode | 8,125.57 | quick-protobuf 2,182.55 | 3.72× |
| AllTypes Protobuf decode | 2,106.73 | quick-protobuf 543.60 | 3.88× |
| ValueTypes Protobuf encode | 8,071.14 | prost 3,428.64 | 2.35× |
| ValueTypes Protobuf decode | 5,292.43 | quick-protobuf 2,794.22 | 1.89× |

在包含全部 Go 库、C++ simdjson、Rust 库和 BaoHuLu C# 的多语言总报告中的名次，见下文“BaoHuLu 三种语言实现对比”。

![AllTypes JSON decode (Rust)](test/benchmark/reports_rust_macos_m5_20261226_1249/charts/alltypes_json_decode.svg)

![AllTypes Protobuf encode (Rust)](test/benchmark/reports_rust_macos_m5_20261226_1249/charts/alltypes_protobuf_encode.svg)

#### C#：BaoHuLu C# 与 .NET 生态库

C# 的 `FromJSON` 改用 QiWa.Common 的流式读取器后，BaoHuLu C# 在 System.Text.Json、Newtonsoft.Json、SpanJson、Utf8Json、
Google.Protobuf、protobuf-net、LightProto 中 **8 个维度全部第一**（JSON 解码此前排第 3；Apple M5，详见 [C# 报告](test/benchmark/reports_csharp_macos_m5_20261226_1212/global.md)）。

![AllTypes JSON decode (C#)](test/benchmark/reports_csharp_macos_m5_20261226_1212/charts/alltypes_json_decode.svg)

![ValueTypes JSON decode (C#)](test/benchmark/reports_csharp_macos_m5_20261226_1212/charts/valuetypes_json_decode.svg)

#### BaoHuLu 三种语言实现对比（golang / rust / csharp）

同一份 schema 由 golang、rust、csharp 三套模板生成，与 13 个 Go 库、C++ simdjson、4 个 Rust 库放进同一份
[多语言总报告](test/benchmark/reports_macos_m5_20261226_2002/global.md)（库名后的括号是实现语言）。单位 MB/s，括号内为在该维度全部库中的名次（Apple M5）：

| 维度 | BaoHuLu (golang) | BaoHuLu (rust) | BaoHuLu (csharp) |
|---|---:|---:|---:|
| AllTypes JSON encode | 1,541.37（#3/13） | **3,501.90（#1/13）** | 1,316.66（#4/13） |
| AllTypes JSON decode | 586.13（#6/14） | **1,668.86（#1/14）** | 989.98（#3/14） |
| ValueTypes JSON encode | 2,729.73（#3/13） | **4,606.28（#1/13）** | 2,924.05（#2/13） |
| ValueTypes JSON decode | 886.85（#9/14） | **2,890.75（#1/14）** | 1,867.64（#3/14） |
| AllTypes Protobuf encode | 1,304.40（#5/9） | **8,265.85（#1/9）** | 2,094.96（#3/9） |
| AllTypes Protobuf decode | 1,129.10（#2/9） | **2,005.10（#1/9）** | 1,014.50（#3/9） |
| ValueTypes Protobuf encode | **12,105.05（#1/9）** | 7,977.29（#3/9） | 8,835.07（#2/9） |
| ValueTypes Protobuf decode | 3,503.56（#2/9） | **5,069.60（#1/9）** | 3,451.46（#3/9） |

rust 版在 7 个维度排第一（其中 AllTypes JSON 解码与 C++ simdjson 只差 0.01%，属于测量误差内的并列）；ValueTypes Protobuf 编码
golang 版第一（4.87 ns，csharp 6.68 ns，rust 7.40 ns；这次运行早于 rust 版的顶层编码优化，优化后 rust 版同机约 3.5～4.0 ns）。csharp 版相对 golang 版：JSON 解码 1.69× / 2.11×、AllTypes Protobuf 编码 1.61×，
AllTypes JSON 编码、AllTypes Protobuf 解码、ValueTypes Protobuf 编码较慢，ValueTypes Protobuf 解码持平。

![BaoHuLu 三种语言实现对比](test/benchmark/reports_macos_m5_20261226_2002/charts/baohulu_languages.svg)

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
  - JSON 反序列化场景：优化库 https://github.com/valyala/fastjson  ✅
* 支持更多编程语言
* 支持更多扩展语法

See: [TODO 及其完成的情况](./doc/TODO_cn.md)

## AI 使用声明

本项目大多数代码由 AI 生成。


## License

This project is licensed under the [MIT License](LICENSE).

Copyright (c) 2026 Fuchun Zhang
