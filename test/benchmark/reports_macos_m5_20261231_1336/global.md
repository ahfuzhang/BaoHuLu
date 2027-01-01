# BaoHuLu 序列化/反序列化性能对比报告

本报告把 BaoHuLu 的 3 个实现（BaoHuLu (golang)、BaoHuLu (rust)、BaoHuLu (csharp)）与其它 JSON/protobuf 库放在一起比较，共 29 个库（golang 14 个、rust 5 个、csharp 9 个、c++ 1 个），覆盖 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode，共 8 个核心维度。所有代码位于 [`test/benchmark/`](..)。

**库名后的括号是实现语言**（golang / rust / csharp / c++）。所有比值都以 **BaoHuLu (golang)** 为基线；正文中不带语言后缀的“BaoHuLu”也指 golang 版。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-31T14:01:46+08:00 |
| 操作系统 | Darwin 27.0.0 |
| 架构 | arm64 |
| CPU | Apple M5 (10 logical CPUs) |
| P/E 核 | P 核（perflevel0 / Super）: 4 核；E 核（perflevel1 / Efficiency）: 6 核 |
| CPU 绑定 | taskpolicy -t 0 -l 0 (P-core QoS) + GOMAXPROCS=4 |
| 报告目录 | `test/benchmark/reports_macos_m5_20261231_1336` |
| Go | go version go1.27.0 darwin/arm64 (darwin/arm64) |
| C++ 编译器 | Apple clang version 21.0.0 (clang-2100.5.3.3) |
| Rust | rustc 1.92.0 (ded5c06cf 2025-12-08) (Homebrew)；`RUSTFLAGS=-C target-cpu=native`；release + `lto="fat"` + `codegen-units=1`；crates（Cargo.lock）：hashbrown 0.17.2、pb-rs 0.10.0、prost 0.14.6、prost-build 0.14.6、quick-protobuf 0.8.1、serde 1.0.230、simd-json 0.19.0、sonic-rs 0.5.12 |
| .NET | .NET 10.0.15 (10.0.15, 10.0.1526.53008)（RyuJIT）；SDK 10.0.404；BenchmarkDotNet 0.15.8；Release；job：launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms |
| 系统负载 | loadavg（1/5/15 分钟）开始 `5.33 4.25 4.03`，结束 `3.81 3.78 3.86`；机器为多用户共享，未绑定的其它进程不受限制 |
| 命令 | `GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test <package> -run '^$' -bench . -benchmem -benchtime=1s -count=3`；Rust：`taskpolicy -t 0 -l 0 ./rust/run.sh --libs <ids> --samples 3 --duration-ms 1000`；C#（`csharp/` 目录）：`taskpolicy -t 0 -l 0 dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.<Class>.*' --launchCount 3 --warmupCount 5 --iterationCount 10 --iterationTime 250`；C++ simdjson 使用 `-O3 -std=c++17 -march=native -DNDEBUG -DSIMDJSON_EXCEPTIONS=0` |
| 采样 | benchtime `1s`，`-count=3`；表中取中位数；C# 为 BenchmarkDotNet 全部 launch 的实际迭代取中位数 |

## 数据与口径

| 消息 | JSON 字节 | Protobuf 字节 |
|---|---:|---:|
| AllTypes | 128,234 | 80,839 |
| ValueTypes | 232 | 59 |

- `AllTypes` 包含所有 protobuf wire type、多个 101 项 map/slice（覆盖全部 map key 类型）、含转义字符的字符串、bytes、枚举、嵌套消息和递归字段；`ValueTypes` 只包含标量/枚举字段。
- 核心指标是每秒处理字节数（MB/s）：`bytes / (ns/op) * 10^9 / 10^6`。同时给出 ops/sec、ns/op、B/op、allocs/op。
- MB/s 使用 canonical payload 大小。`go-faster/jx`、`bytedance/sonic`、`json-iterator`、`easyjson` 在 AllTypes 上会把 `\b`/`\f` 写成 `\u0008`/`\u000c`，输出多 24 字节（0.019%）；为公平比较语义相同的数据，统一按 canonical 大小计算。
- JSON encode 主指标优先使用各库的复用 buffer/append API；`easyjson` 使用复用 `jwriter.Writer`，分配版在附录。Protobuf encode 主指标使用各库的安全复用 buffer API，并把必需的 size 计算计入计时：`vtprotobuf.MarshalToVT`、`gogo.MarshalTo`、`fastpb.Size+FastWrite`、`google MarshalAppend`、`BaoHuLu ToProtobuf`。
- Decode 每个迭代都会重置目标对象：BaoHuLu 复用 `Readonly*` 并在每次解码后调用 `Reset()`（保留 map/slice 容量；字符串 arena 在 `Reset()` 时释放、下次解码重建），其它库使用零值结构体（BaoHuLu 的复用是其 API 设计的一部分，因此 AllTypes decode 分配显著更低；这不是遗漏 reset）。
- CPU 绑定：本机 macOS Apple Silicon 有 P/E 两类核；macOS 没有公开的硬亲和 API，因此使用 `taskpolicy -t 0 -l 0` 将任务提升到最高 latency/throughput QoS（调度器推荐 P 核），并设置 `GOMAXPROCS=4` 限制 Go runtime 到 P 核数量；C++ simdjson、Rust benchmark（单线程）、C# BenchmarkDotNet（每次 launch 一个子进程）同样通过 `taskpolicy -t 0 -l 0` 运行。
- map 迭代顺序不确定，但所有编码器的 protobuf/JSON 字节长度一致（除上面 24 字节转义差异，以及下文 prost 省略默认 map key 的 122 字节差异，以及下文 C# 库的输出差异），语义一致性由各包测试验证。
- `simdjson` 的 Go 包只支持 amd64 AVX2+CLMUL，本机 arm64 上跳过；C++ simdjson v5.5.0 在同一台机器上运行。全局榜单使用 DOM parse + 全量遍历作为主指标（最接近 decode 全部字段），on-demand 和 parse-only 放在附录；它不物化 Go struct。
- **Rust 库**（标注 `(rust)`）：`rust/` 下的独立 crate，由 `rust/run.sh` 构建（release + LTO + `-C target-cpu=native`）并运行，读取同一份 canonical 数据，运行前先做正确性校验。编码输入与 Go 一样先在代码中构造结构体（`rust/src/benchdata.rs` 逐字段对应 `benchdata.NewAllTypes()`，并校验与 canonical 数据相等），再序列化该结构体；计时循环的输出经过 `black_box`，计时后再校验该输出。计时为“ramp 预热 + 固定迭代次数 × 样本数”取中位数；B/op、allocs/op 由计数 `GlobalAlloc`（包装默认 `System` 分配器）在计时之外单独统计。口径与 Go 第三方库一致：编码复用调用方 buffer（prost/quick-protobuf 的 size 计算计入计时），解码每次构造新对象，字符串/bytes/map key 从输入复制；map 一律使用库默认生成的 `std::collections::HashMap`（SipHash-1-3）。
- Rust JSON 库（sonic-rs、simd-json）通过 serde 驱动同一份手写模型（`rust/src/json_model.rs`），输出与 canonical 等长；simd-json 原地解析，主指标每次迭代把输入拷贝到复用 buffer（计入计时）并复用 `Buffers`。prost 省略 map entry 中等于默认值的 key（如 key 0），AllTypes 输出 80,717 字节（少 122 字节，语义一致），MB/s 仍按 canonical 大小计算。quick-protobuf 主指标使用 owned（`String`/`Vec<u8>`）生成代码，零拷贝 `Cow` 与 hashbrown map 版本见 [quick_protobuf 报告](quick_protobuf.md) 附录。Rust 解码计时包含上一次结果的 drop；Go 的 GC 由后台 worker 并发完成，两者回收成本的计入方式不同。
- **C# 库**（标注 `(csharp)`）：`csharp/` 下同一个 BenchmarkDotNet 项目（.NET 10，Release），每个库一个 `*Benchmarks` 类（与 `csharp/scripts/bench_report.py` 的 C# 生态报告是同一份代码）；每个类运行前先执行 `verify`，编码输出与 canonical 数据做语义比较、解码结果重新编码后比较，失败则中止。B/op 为 `MemoryDiagnoser` 统计的托管堆分配；.NET 不提供分配次数，allocs/op 记为 N/A。BaoHuLu (csharp) 与 golang 版同口径：编码复用调用方的 `RentedBuffer`，解码复用 `Readonly*` 并在每次解码后 `Reset()`。其它 C# 库的编码使用各库的复用/池化 API，size 计算计入计时：System.Text.Json 复用 `Utf8JsonWriter` + `ArrayBufferWriter`、SpanJson `SerializeToArrayPool`、Utf8Json `SerializeUnsafe`、Newtonsoft.Json 复用 `MemoryStream` + UTF-8 `StreamWriter`、Google.Protobuf `CalculateSize()` + `WriteTo(Span)`、protobuf-net `Serialize(Stream)`、LightProto `Serialize(IBufferWriter)`；分配版 API 在各库报告的附录。解码每次新建对象（与 Go 第三方库口径一致；Google.Protobuf 等没有 Clear/Reset API）。
- C# 编码输入：BaoHuLu (csharp) 用 `BaoHuLuData` 逐字段复刻 Go 的 `benchdata.NewAllTypes()`；4 个 POCO JSON 库（System.Text.Json 两种模式、Newtonsoft.Json、SpanJson、Utf8Json）共用 `csharp/Models/JsonModels.cs`，输入是参考解码器从 canonical JSON 解出的同一个对象图；protobuf 库的输入由各自的解码器解析 canonical protobuf 得到。Newtonsoft.Json 与 Google.Protobuf 的 JSON API 基于 UTF-16 `TextWriter`/`TextReader`，经 UTF-8 `StreamWriter`/`StreamReader` 处理同一份 UTF-8 字节（转码计入计时）。
- C# 输出差异（语义均通过 `verify`，MB/s 统一按 canonical 大小计算）：BaoHuLu (csharp) 把 64 位整数写成带引号的字符串（AllTypes 多 3,060 字节、ValueTypes 多 10 字节）；Google.Protobuf 的 JSON 是 proto3 JSON 映射（64 位整数加引号、`:`/`,` 后带空格、`Child.child_id` 用 proto 字段名，AllTypes 约 149 KB），JSON 解码读的是它自己的输出；Google.Protobuf 与 protobuf-net 的二进制输出省略 map entry 中值为 0 的 key（AllTypes 少 122 字节）。各库的实际输出字节数见各库报告。

## BaoHuLu 三种语言实现对比

同一份 schema（`proto/bench.proto`）分别由 `builtin:golang`、`builtin:rust`、`builtin:csharp` 模板生成，三者的 API 形状相同：编码追加到调用方复用的 buffer，解码复用只读对象、每次之后 `Reset()`（rust 为 `reset()`）。括号中的“第 N/M”是在下文排行榜（所有语言的库一起排）中的名次，倍数为相对 BaoHuLu (golang) 的 MB/s 比值；每行最快的实现加粗。

![BaoHuLu 三种语言实现对比](charts/baohulu_languages.svg)

| 维度 | BaoHuLu (golang) | BaoHuLu (rust) | BaoHuLu (csharp) |
|---|---:|---:|---:|
| AllTypes JSON encode | 1,561.24 MB/s（第 3/20） | **3,464.21 MB/s（第 1/20，2.22×）** | 1,325.44 MB/s（第 4/20，0.85×） |
| AllTypes JSON decode | 763.45 MB/s（第 5/21） | **1,726.86 MB/s（第 1/21，2.26×）** | 996.71 MB/s（第 3/21，1.31×） |
| ValueTypes JSON encode | 2,722.05 MB/s（第 3/20） | **4,534.00 MB/s（第 1/20，1.67×）** | 2,977.13 MB/s（第 2/20，1.09×） |
| ValueTypes JSON decode | 2,737.14 MB/s（第 2/21） | **2,966.68 MB/s（第 1/21，1.08×）** | 1,849.22 MB/s（第 4/21，0.68×） |
| AllTypes Protobuf encode | 1,309.77 MB/s（第 5/12） | **8,407.72 MB/s（第 1/12，6.42×）** | 2,099.70 MB/s（第 3/12，1.60×） |
| AllTypes Protobuf decode | 1,077.54 MB/s（第 2/12） | **2,044.49 MB/s（第 1/12，1.90×）** | 984.35 MB/s（第 3/12，0.91×） |
| ValueTypes Protobuf encode | 11,982.13 MB/s（第 2/12） | **16,293.84 MB/s（第 1/12，1.36×）** | 8,930.22 MB/s（第 3/12，0.75×） |
| ValueTypes Protobuf decode | 2,730.22 MB/s（第 5/12） | **4,709.07 MB/s（第 1/12，1.72×）** | 3,445.52 MB/s（第 2/12，1.26×） |

每次操作的耗时 · B/op · allocs/op（.NET 不提供分配次数，记为 N/A）：

| 维度 | BaoHuLu (golang) | BaoHuLu (rust) | BaoHuLu (csharp) |
|---|---:|---:|---:|
| AllTypes JSON encode | 82.14 µs · 0 B · 0 | 37.02 µs · 0 B · 0 | 96.75 µs · 0 B · N/A |
| AllTypes JSON decode | 167.97 µs · 177,366 B · 62 | 74.26 µs · 0 B · 0 | 128.66 µs · 370,040 B · N/A |
| ValueTypes JSON encode | 85.23 ns · 0 B · 0 | 51.17 ns · 0 B · 0 | 77.93 ns · 0 B · N/A |
| ValueTypes JSON decode | 84.76 ns · 0 B · 0 | 78.20 ns · 0 B · 0 | 125.46 ns · 0 B · N/A |
| AllTypes Protobuf encode | 61.72 µs · 0 B · 0 | 9.61 µs · 0 B · 0 | 38.50 µs · 0 B · N/A |
| AllTypes Protobuf decode | 75.02 µs · 129,807 B · 62 | 39.54 µs · 0 B · 0 | 82.12 µs · 394,952 B · N/A |
| ValueTypes Protobuf encode | 4.92 ns · 0 B · 0 | 3.62 ns · 0 B · 0 | 6.61 ns · 0 B · N/A |
| ValueTypes Protobuf decode | 21.61 ns · 0 B · 0 | 12.53 ns · 0 B · 0 | 17.12 ns · 0 B · N/A |

- **BaoHuLu (golang)**：在全部库中排第 1 的维度 0/8 个。
- **BaoHuLu (rust)**：在全部库中排第 1 的维度 8/8 个；相对 golang 版：8 个维度更快。
- **BaoHuLu (csharp)**：在全部库中排第 1 的维度 0/8 个；相对 golang 版：4 个维度更快，4 个维度更慢（AllTypes JSON encode 0.85×、ValueTypes JSON decode 0.68×、AllTypes Protobuf decode 0.91×、ValueTypes Protobuf encode 0.75×）。

慢于 golang 版的维度：

- **BaoHuLu (csharp) · AllTypes JSON encode**（0.85×）：C# 版把 64 位整数写成带引号的字符串，AllTypes 输出 131,294 字节（比 canonical 多 3,060 字节，MB/s 仍按 canonical 计算）；其余写法与 Go 版相同（逐字段追加到复用 buffer）。
- **BaoHuLu (csharp) · ValueTypes JSON decode**（0.68×）：两者都是单遍读取、0 B/op。差别在字段名匹配：Go 版按 ToJSON 顺序预测下一个字段名，两次 8 字节比较即可确认，不扫描 key；C# 版 `NextMember` 先扫出成员名，再依次与各字段名 `SequenceEqual`（第 k 个字段要比较 k 次）。
- **BaoHuLu (csharp) · AllTypes Protobuf decode**（0.91×）：C# 版每个字符串/bytes 单独分配，`Reset()` 丢弃嵌套 wrapper，每次分配 395 KB；Go 版字符串集中分配在 arena 中（130 KB，62 allocs/op）。
- **BaoHuLu (csharp) · ValueTypes Protobuf encode**（0.75×）：两者都按最大长度一次预留后写入 14 个标量；Go 版的写入全部使用无边界检查的 `PutVarintNoCheck` / `PutFixed*NoCheck`。

rust / csharp 版快于 golang 版的维度及原因见下一节；各实现的完整结果和附录见 [baohulu.md](baohulu.md)、[baohulu_rust.md](baohulu_rust.md)、[baohulu_csharp.md](baohulu_csharp.md)。

## 超过 BaoHuLu (golang) 的库及原因

### planetscale/vtprotobuf (golang)

- **ValueTypes Protobuf decode**：本库 3,045.95 MB/s，BaoHuLu (golang) 2,730.22 MB/s，快 **1.12×**。

### gogo/protobuf (golang)

- **ValueTypes Protobuf decode**：本库 3,060.17 MB/s，BaoHuLu (golang) 2,730.22 MB/s，快 **1.12×**。

### simdjson (c++)

- **AllTypes JSON decode**：本库 1,704.83 MB/s，BaoHuLu (golang) 763.45 MB/s，快 **2.23×**。
  - C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近（ValueTypes 上 on-demand 更快）。

### BaoHuLu (rust)

- **AllTypes JSON encode**：本库 3,464.21 MB/s，BaoHuLu (golang) 1,561.24 MB/s，快 **2.22×**。
  - 与 Go 版同样逐字段追加到复用 buffer，但：map 迭代被内联为 hashbrown 按控制字节组的位掩码扫描（Go 每个元素一次非内联的 `runtime.mapIterNext`，约占 Go `ToJSON` 的 21%）；整数格式化内联为两位查表；对象成员一律先写逗号、闭合时把第一个逗号改成 `{`，省去每个字段的“是否第一个成员”判断；写游标在整个函数内保存在寄存器中。
- **AllTypes JSON decode**：本库 1,726.86 MB/s，BaoHuLu (golang) 763.45 MB/s，快 **2.26×**。
  - 流式解析，不建 AST（Go 版同样单遍读取，用 `jsonscan`）；字段名按 8/4/2 字节字比较；字符串借用输入，只有含转义的字符串和 base64 bytes 才需要 owned 缓冲区，而 `reset()` 会把这些缓冲区还给每线程池供下次解码复用；`reset()` 同时保留 map 容量和嵌套 message 的容器，因此复用对象时为 0 allocs/op。
- **ValueTypes JSON encode**：本库 4,534.00 MB/s，BaoHuLu (golang) 2,722.05 MB/s，快 **1.67×**。
  - 14 个标量字段：整数两位查表格式化、浮点数用 ryu 最短表示（与 Go 输出逐字节一致），成员先写逗号最后回填 `{`，写游标在寄存器中，没有任何函数调用开销。
- **ValueTypes JSON decode**：本库 2,966.68 MB/s，BaoHuLu (golang) 2,737.14 MB/s，快 **1.08×**。
  - 单遍流式扫描直接写字段：读取器只有两个指针、整个循环在寄存器中；字段名字比较；整数逐位累加、浮点数走 Clinger 快速路径（尾数 < 2^53 且 |指数| ≤ 22 时一次乘/除即为正确舍入结果）。Go 版（`jsonscan`）同样单遍读取，并按 ToJSON 顺序预测字段名；差别在调用方式：Go 版每个成员调用一次非内联的 `Next` 和一个泛型 helper，游标经 `*Decoder` 在内存中读写。
- **AllTypes Protobuf encode**：本库 8,407.72 MB/s，BaoHuLu (golang) 1,309.77 MB/s，快 **6.42×**。
  - 单遍正向写入：map entry 与嵌套 message 的长度前缀先占 1 字节、写完回填（≥128 字节时整体后移一次），不需要 Go 版对嵌套 message 先 `ProtobufSize()` 再写入的两遍遍历；tag 在编译期算出、一次写入；标量 map entry 的长度前缀永远是 1 字节，整条 entry 只做一次容量检查；hashbrown 迭代内联。
- **AllTypes Protobuf decode**：本库 2,044.49 MB/s，BaoHuLu (golang) 1,077.54 MB/s，快 **1.90×**。
  - 字符串和 bytes 零拷贝借用输入（Go 版要复制进 arena）；`reset()` 复用 map 容量和嵌套 message（`next`、`children` 值）的对象池；map 首次填充前数出紧邻的同字段 entry 个数一次性 reserve；tag 和 varint 的 1~2 字节快速路径内联，读取器在寄存器中。
- **ValueTypes Protobuf encode**：本库 16,293.84 MB/s，BaoHuLu (golang) 11,982.13 MB/s，快 **1.36×**。
  - 与 Go 版同形：`to_protobuf` 是每个 message 一个非内联函数（`pb::encode` 内联生成的 `write_fields`），游标是局部变量；14 个标量字段合成一组，最大编码长度在编译期由各 codec 求和，只做一次容量检查，随后无检查写入。比 Go 版快在 store 次数：小于 128 的 varint、fixed32/float 与 tag 合成一次 store，14 个字段约 28 次 store 减到 17 次；Go 版每个字段 tag 与值分开写。（2026-12-26 之前 rust 版为 7.4 ns、慢于 Go 版：`pb::encode` 以 `&mut Writer` 调用非内联的 `write_pb`，4 个字的游标每次经内存传递；`Writer::new` 把 buffer 基址与长度合成一条 `ldp`，读到 `buf.clear()` 刚写入的长度，store-to-load forwarding 失败。现在先 `reserve` 再单独读取基址。）
- **ValueTypes Protobuf decode**：本库 4,709.07 MB/s，BaoHuLu (golang) 2,730.22 MB/s，快 **1.72×**。
  - 按完整 tag 值（字段号 + wire type）一次 match 分派为跳转表，varint 单字节快速路径内联，读取器两个指针始终在寄存器中；Go 版每字段还要额外检查 wire type。

### sonic-rs (rust)

- **AllTypes JSON encode**：本库 1,861.33 MB/s，BaoHuLu (golang) 1,561.24 MB/s，快 **1.19×**。
  - Apple M5（darwin/arm64）上的 CPU profile：BaoHuLu `AllTypes.ToJSON` 约 21% 时间在 Go 运行时 map 迭代（`runtime.mapIterNext`，每个元素一次非内联调用），约 25% 在 `strconv.AppendInt/AppendUint`（10 个整数 key map 的 key 和值），约 17% 在逐字节查表转义的 `utils.EncodeJSONString`。sonic-rs 的 serde 派生代码按具体类型单态化，`HashMap` 迭代和 itoa 整数格式化都内联进序列化代码，profile 热点只剩 SIMD 字符串转义（`serialize_str`）和 memcpy；输出用 `reserve_with` 预留后裸指针写入复用 buffer，0 allocs/op。

### simd-json (rust)

- **AllTypes JSON decode**：本库 772.08 MB/s，BaoHuLu (golang) 763.45 MB/s，快 **1.01×**。
  - stage 1 用 SIMD 一次性完成结构索引和 UTF-8 校验，字符串在输入缓冲内原地反转义；serde 单态化代码随后顺序遍历 tape 写入结构体。BaoHuLu (golang) 的 `jsonscan` 不建 tape，逐字节单遍读取并直接写字段；simd-json 每次要拷贝 128 KB 输入、为 map/字符串分配内存。

### prost (rust)

- **AllTypes Protobuf encode**：本库 1,384.54 MB/s，BaoHuLu (golang) 1,309.77 MB/s，快 **1.06×**。
  - prost 同样享有 Rust `HashMap` 内联迭代的低成本（见 quick-protobuf 报告中的拆解：Go 4.24 ns/entry，Rust 0.51 ns/entry），但 Apple M5 上的 profile 显示它约 44% 时间在非内联的 `encode_varint`（逐字节 `BufMut::put_u8`），写字节部分明显慢于 quick-protobuf，把 map 迭代上的优势基本抵消，因此只比 BaoHuLu 略快；另外 prost 省略 map entry 中的默认 key，少写 122 字节。

### quick-protobuf (rust)

- **AllTypes Protobuf encode**：本库 2,123.31 MB/s，BaoHuLu (golang) 1,309.77 MB/s，快 **1.62×**。
  - 两者做的是同一类工作（每个 map entry 都写 tag、长度、key、value），而且 quick-protobuf 做得更多：`get_size()` 先算整棵树，写 `next`/`children` 时 `Writer::write_message` 又各算一次，每次编码共遍历 map entry 12,726 次，BaoHuLu 只需 7,070 次（顶层 1 次，`next`、`children[0]` 各 2 次）。2026-12-26 在 Apple M5 上的拆解实验：只遍历一遍全部 4,243 个 map entry、不编码，Go 需要 18.0 µs（4.24 ns/entry，`for range` 每个元素一次非内联的 `runtime.mapIterNext` 调用），Rust 只要 2.18 µs（0.51 ns/entry，hashbrown 迭代器内联为按控制字节组的位掩码扫描）。按访问次数折算，map 迭代在 BaoHuLu 中约占 30 µs，在 quick-protobuf 中约 6.5 µs；扣除迭代后两者写字节的部分都约 30 µs，几乎相同。也就是说差距几乎全部来自 Go 的 map 迭代开销，而不是 quick-protobuf 少做了工作。（整棵树的 size 计算：quick-protobuf `get_size()` 4.45 µs，BaoHuLu `ProtobufSize()` 20.0 µs，差别同样主要来自 map 迭代。）

### BaoHuLu (csharp)

- **AllTypes JSON decode**：本库 996.71 MB/s，BaoHuLu (golang) 763.45 MB/s，快 **1.31×**。
  - 单遍流式读取、直接写字段，不建 AST（Go 版同样单遍读取，用 `jsonscan`）；成员名按长度 + 字比较；数字直接在 UTF-8 字节上解析；map/list 由泛型 helper 读取（JIT 特化后内联）；短 ASCII 字符串（map key 等）经每线程缓存复用同一个 string 实例。代价是分配更多：370 KB/op，Go 版 177 KB/op。
- **ValueTypes JSON encode**：本库 2,977.13 MB/s，BaoHuLu (golang) 2,722.05 MB/s，快 **1.09×**。
- **AllTypes Protobuf encode**：本库 2,099.70 MB/s，BaoHuLu (golang) 1,309.77 MB/s，快 **1.60×**。
  - 与 Go 版算法相同（嵌套 message / map entry 先算 `ProtobufSize()` 再写入），差别在 map 遍历：Go 每个元素一次非内联的 `runtime.mapIterNext`（2026-12-26 Apple M5 实测 4.24 ns/entry，约占 Go 版 AllTypes protobuf 编码一半时间），而 .NET `Dictionary` 的 struct 枚举器是对内部 entries 数组的顺序扫描，可被 JIT 内联。
- **ValueTypes Protobuf decode**：本库 3,445.52 MB/s，BaoHuLu (golang) 2,730.22 MB/s，快 **1.26×**。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON encode MB/s 排行榜](charts/alltypes_json_encode.svg)

![AllTypes JSON encode ops/s 排行榜](charts/alltypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 3,464.21 | 27,015 | 37,016.78 | 0 | 0 | 2.22× |
| 2 | sonic-rs (rust) | 1,861.33 | 14,515 | 68,893.59 | 0 | 0 | 1.19× |
| 3 | **BaoHuLu (golang)（基线）** | 1,561.24 | 12,175 | 82,136.00 | 0 | 0 | 1.00× |
| 4 | **BaoHuLu (csharp)** | 1,325.44 | 10,336 | 96,748.60 | 0 | N/A | 0.85× |
| 5 | simd-json (rust) | 1,216.17 | 9,484 | 105,440.85 | 0 | 0 | 0.78× |
| 6 | System.Text.Json (csharp) | 1,203.86 | 9,388 | 106,518.60 | 312 | N/A | 0.77× |
| 7 | System.Text.Json source-gen (csharp) | 1,194.87 | 9,318 | 107,320.05 | 312 | N/A | 0.77× |
| 8 | mailru/easyjson (golang) | 1,083.06 | 8,446 | 118,400.00 | 1,188 | 13 | 0.69× |
| 9 | SpanJson (csharp) | 920.98 | 7,182 | 139,236.50 | 2,120 | N/A | 0.59× |
| 10 | Utf8Json (csharp) | 875.78 | 6,830 | 146,423.26 | 141,894 | N/A | 0.56× |
| 11 | go-faster/jx (golang) | 665.96 | 5,193 | 192,554.00 | 0 | 0 | 0.43× |
| 12 | bytedance/sonic (golang) | 606.49 | 4,730 | 211,438.00 | 135,823 | 46 | 0.39× |
| 13 | francoispqt/gojay (golang) | 589.08 | 4,594 | 217,684.00 | 0 | 0 | 0.38× |
| 14 | encoding/json/v2 (golang) | 508.23 | 3,963 | 252,317.00 | 132,543 | 89 | 0.33× |
| 15 | Newtonsoft.Json (csharp) | 477.00 | 3,720 | 268,836.02 | 293,712 | N/A | 0.31× |
| 16 | json-iterator/go (golang) | 412.29 | 3,215 | 311,026.00 | 151,101 | 269 | 0.26× |
| 17 | goccy/go-json (golang) | 386.99 | 3,018 | 331,361.00 | 132,249 | 2 | 0.25× |
| 18 | Google.Protobuf (csharp) | 247.31 | 1,929 | 518,509.16 | 503,560 | N/A | 0.16× |
| 19 | encoding/json (golang) | 217.93 | 1,699 | 588,427.00 | 427,405 | 3,878 | 0.14× |
| 20 | segmentio/encoding/json (golang) | 200.65 | 1,565 | 639,102.00 | 307,933 | 8,354 | 0.13× |

### AllTypes JSON decode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON decode MB/s 排行榜](charts/alltypes_json_decode.svg)

![AllTypes JSON decode ops/s 排行榜](charts/alltypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 1,726.86 | 13,466 | 74,258.50 | 0 | 0 | 2.26× |
| 2 | simdjson v5.5.0 (c++) | 1,704.83 | 13,295 | 75,218.23 | N/A | N/A | 2.23× |
| 3 | **BaoHuLu (csharp)** | 996.71 | 7,773 | 128,657.61 | 370,040 | N/A | 1.31× |
| 4 | simd-json (rust) | 772.08 | 6,021 | 166,089.55 | 1,028,337 | 1,878 | 1.01× |
| 5 | **BaoHuLu (golang)（基线）** | 763.45 | 5,954 | 167,966.00 | 177,366 | 62 | 1.00× |
| 6 | SpanJson (csharp) | 708.31 | 5,524 | 181,041.97 | 527,424 | N/A | 0.93× |
| 7 | sonic-rs (rust) | 663.74 | 5,176 | 193,198.33 | 319,209 | 2,121 | 0.87× |
| 8 | Utf8Json (csharp) | 599.92 | 4,678 | 213,750.28 | 538,152 | N/A | 0.79× |
| 9 | bytedance/sonic (golang) | 580.97 | 4,531 | 220,724.00 | 310,958 | 1,105 | 0.76× |
| 10 | System.Text.Json source-gen (csharp) | 470.24 | 3,667 | 272,696.17 | 622,480 | N/A | 0.62× |
| 11 | System.Text.Json (csharp) | 463.68 | 3,616 | 276,556.29 | 622,480 | N/A | 0.61× |
| 12 | go-faster/jx (golang) | 456.84 | 3,563 | 280,699.00 | 354,002 | 3,448 | 0.60× |
| 13 | goccy/go-json (golang) | 450.63 | 3,514 | 284,569.00 | 282,420 | 2,518 | 0.59× |
| 14 | mailru/easyjson (golang) | 348.18 | 2,715 | 368,298.00 | 271,249 | 2,506 | 0.46× |
| 15 | segmentio/encoding/json (golang) | 290.09 | 2,262 | 442,048.00 | 286,073 | 2,607 | 0.38× |
| 16 | json-iterator/go (golang) | 266.48 | 2,078 | 481,217.00 | 477,256 | 16,335 | 0.35× |
| 17 | encoding/json/v2 (golang) | 240.71 | 1,877 | 532,733.00 | 283,119 | 1,966 | 0.32× |
| 18 | Newtonsoft.Json (csharp) | 232.12 | 1,810 | 552,458.04 | 835,670 | N/A | 0.30× |
| 19 | francoispqt/gojay (golang) | 216.98 | 1,692 | 591,007.00 | 410,134 | 5,669 | 0.28× |
| 20 | encoding/json (golang) | 204.28 | 1,593 | 627,742.00 | 283,116 | 1,966 | 0.27× |
| 21 | Google.Protobuf (csharp) | 135.34 | 1,055 | 947,460.28 | 2,576,868 | N/A | 0.18× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### ValueTypes JSON encode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON encode MB/s 排行榜](charts/valuetypes_json_encode.svg)

![ValueTypes JSON encode ops/s 排行榜](charts/valuetypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 4,534.00 | 19,543,083 | 51.17 | 0 | 0 | 1.67× |
| 2 | **BaoHuLu (csharp)** | 2,977.13 | 12,832,474 | 77.93 | 0 | N/A | 1.09× |
| 3 | **BaoHuLu (golang)（基线）** | 2,722.05 | 11,732,958 | 85.23 | 0 | 0 | 1.00× |
| 4 | sonic-rs (rust) | 2,318.61 | 9,994,004 | 100.06 | 0 | 0 | 0.85× |
| 5 | goccy/go-json (golang) | 2,027.97 | 8,741,259 | 114.40 | 240 | 1 | 0.75× |
| 6 | SpanJson (csharp) | 1,582.87 | 6,822,733 | 146.57 | 0 | N/A | 0.58× |
| 7 | segmentio/encoding/json (golang) | 1,559.14 | 6,720,430 | 148.80 | 240 | 1 | 0.57× |
| 8 | System.Text.Json source-gen (csharp) | 1,532.99 | 6,607,722 | 151.34 | 0 | N/A | 0.56× |
| 9 | System.Text.Json (csharp) | 1,516.10 | 6,534,918 | 153.02 | 0 | N/A | 0.56× |
| 10 | Utf8Json (csharp) | 1,469.56 | 6,334,328 | 157.87 | 0 | N/A | 0.54× |
| 11 | simd-json (rust) | 1,279.23 | 5,513,925 | 181.36 | 0 | 0 | 0.47× |
| 12 | mailru/easyjson (golang) | 1,155.95 | 4,982,561 | 200.70 | 576 | 3 | 0.42× |
| 13 | go-faster/jx (golang) | 880.79 | 3,796,507 | 263.40 | 0 | 0 | 0.32× |
| 14 | bytedance/sonic (golang) | 830.95 | 3,581,662 | 279.20 | 260 | 2 | 0.31× |
| 15 | francoispqt/gojay (golang) | 646.60 | 2,787,068 | 358.80 | 0 | 0 | 0.24× |
| 16 | encoding/json/v2 (golang) | 594.41 | 2,562,132 | 390.30 | 352 | 2 | 0.22× |
| 17 | Newtonsoft.Json (csharp) | 578.87 | 2,495,123 | 400.78 | 824 | N/A | 0.21× |
| 18 | encoding/json (golang) | 569.88 | 2,456,399 | 407.10 | 352 | 2 | 0.21× |
| 19 | json-iterator/go (golang) | 335.16 | 1,444,669 | 692.20 | 240 | 1 | 0.12× |
| 20 | Google.Protobuf (csharp) | 270.58 | 1,166,314 | 857.40 | 584 | N/A | 0.10× |

### ValueTypes JSON decode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON decode MB/s 排行榜](charts/valuetypes_json_decode.svg)

![ValueTypes JSON decode ops/s 排行榜](charts/valuetypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 2,966.68 | 12,787,397 | 78.20 | 0 | 0 | 1.08× |
| 2 | **BaoHuLu (golang)（基线）** | 2,737.14 | 11,798,018 | 84.76 | 0 | 0 | 1.00× |
| 3 | simdjson v5.5.0 (c++) | 2,039.81 | 8,792,291 | 113.74 | N/A | N/A | 0.75× |
| 4 | **BaoHuLu (csharp)** | 1,849.22 | 7,970,790 | 125.46 | 0 | N/A | 0.68× |
| 5 | sonic-rs (rust) | 1,793.11 | 7,728,931 | 129.38 | 0 | 0 | 0.66× |
| 6 | goccy/go-json (golang) | 1,710.91 | 7,374,631 | 135.60 | 0 | 0 | 0.63× |
| 7 | simd-json (rust) | 1,414.64 | 6,097,598 | 164.00 | 1,368 | 1 | 0.52× |
| 8 | SpanJson (csharp) | 1,390.78 | 5,994,760 | 166.81 | 96 | N/A | 0.51× |
| 9 | segmentio/encoding/json (golang) | 1,086.14 | 4,681,648 | 213.60 | 0 | 0 | 0.40× |
| 10 | go-faster/jx (golang) | 1,021.13 | 4,401,408 | 227.20 | 0 | 0 | 0.37× |
| 11 | francoispqt/gojay (golang) | 949.26 | 4,091,653 | 244.40 | 240 | 1 | 0.35× |
| 12 | Utf8Json (csharp) | 856.31 | 3,690,978 | 270.93 | 96 | N/A | 0.31× |
| 13 | mailru/easyjson (golang) | 679.55 | 2,929,115 | 341.40 | 0 | 0 | 0.25× |
| 14 | System.Text.Json source-gen (csharp) | 647.82 | 2,792,328 | 358.12 | 96 | N/A | 0.24× |
| 15 | System.Text.Json (csharp) | 642.81 | 2,770,737 | 360.91 | 96 | N/A | 0.23× |
| 16 | bytedance/sonic (golang) | 616.20 | 2,656,042 | 376.50 | 390 | 3 | 0.23× |
| 17 | encoding/json/v2 (golang) | 434.13 | 1,871,257 | 534.40 | 0 | 0 | 0.16× |
| 18 | json-iterator/go (golang) | 398.69 | 1,718,508 | 581.90 | 208 | 14 | 0.15× |
| 19 | encoding/json (golang) | 341.63 | 1,472,537 | 679.10 | 0 | 0 | 0.12× |
| 20 | Newtonsoft.Json (csharp) | 229.28 | 988,255 | 1,011.88 | 6,120 | N/A | 0.08× |
| 21 | Google.Protobuf (csharp) | 171.10 | 737,508 | 1,355.92 | 6,360 | N/A | 0.06× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### AllTypes Protobuf encode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf encode MB/s 排行榜](charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf encode ops/s 排行榜](charts/alltypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 8,407.72 | 104,006 | 9,614.85 | 0 | 0 | 6.42× |
| 2 | quick-protobuf (rust) | 2,123.31 | 26,266 | 38,072.18 | 0 | 0 | 1.62× |
| 3 | **BaoHuLu (csharp)** | 2,099.70 | 25,974 | 38,500.31 | 0 | N/A | 1.60× |
| 4 | prost (rust) | 1,384.54 | 17,127 | 58,387.10 | 0 | 0 | 1.06× |
| 5 | **BaoHuLu (golang)（基线）** | 1,309.77 | 16,202 | 61,720.00 | 0 | 0 | 1.00× |
| 6 | gogo/protobuf (golang) | 992.79 | 12,281 | 81,426.00 | 3,072 | 3 | 0.76× |
| 7 | planetscale/vtprotobuf (golang) | 983.84 | 12,170 | 82,167.00 | 0 | 0 | 0.75× |
| 8 | protobuf-net (csharp) | 717.01 | 8,870 | 112,744.06 | 1,720 | N/A | 0.55× |
| 9 | cloudwego/fastpb (golang) | 696.04 | 8,610 | 116,142.00 | 0 | 0 | 0.53× |
| 10 | LightProto (csharp) | 681.41 | 8,429 | 118,635.42 | 4,520 | N/A | 0.52× |
| 11 | Google.Protobuf (csharp) | 643.06 | 7,955 | 125,709.01 | 2,288 | N/A | 0.49× |
| 12 | google.golang.org/protobuf (golang) | 236.88 | 2,930 | 341,263.00 | 130,897 | 16,364 | 0.18× |

### AllTypes Protobuf decode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf decode MB/s 排行榜](charts/alltypes_protobuf_decode.svg)

![AllTypes Protobuf decode ops/s 排行榜](charts/alltypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 2,044.49 | 25,291 | 39,539.96 | 0 | 0 | 1.90× |
| 2 | **BaoHuLu (golang)（基线）** | 1,077.54 | 13,329 | 75,022.00 | 129,807 | 62 | 1.00× |
| 3 | **BaoHuLu (csharp)** | 984.35 | 12,177 | 82,124.36 | 394,952 | N/A | 0.91× |
| 4 | LightProto (csharp) | 648.50 | 8,022 | 124,654.64 | 525,976 | N/A | 0.60× |
| 5 | gogo/protobuf (golang) | 568.72 | 7,035 | 142,142.00 | 283,849 | 2,506 | 0.53× |
| 6 | planetscale/vtprotobuf (golang) | 567.39 | 7,019 | 142,476.00 | 288,697 | 2,506 | 0.53× |
| 7 | quick-protobuf (rust) | 534.45 | 6,611 | 151,255.82 | 318,020 | 2,117 | 0.50× |
| 8 | prost (rust) | 461.04 | 5,703 | 175,339.02 | 328,221 | 2,423 | 0.43× |
| 9 | Google.Protobuf (csharp) | 452.52 | 5,598 | 178,643.28 | 810,288 | N/A | 0.42× |
| 10 | protobuf-net (csharp) | 417.77 | 5,168 | 193,501.25 | 523,816 | N/A | 0.39× |
| 11 | cloudwego/fastpb (golang) | 399.86 | 4,946 | 202,166.00 | 290,497 | 2,524 | 0.37× |
| 12 | google.golang.org/protobuf (golang) | 169.45 | 2,096 | 477,056.00 | 378,114 | 11,900 | 0.16× |

### ValueTypes Protobuf encode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf encode MB/s 排行榜](charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf encode ops/s 排行榜](charts/valuetypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 16,293.84 | 276,166,805 | 3.62 | 0 | 0 | 1.36× |
| 2 | **BaoHuLu (golang)（基线）** | 11,982.13 | 203,086,921 | 4.92 | 0 | 0 | 1.00× |
| 3 | **BaoHuLu (csharp)** | 8,930.22 | 151,359,642 | 6.61 | 0 | N/A | 0.75× |
| 4 | gogo/protobuf (golang) | 4,712.46 | 79,872,204 | 12.52 | 0 | 0 | 0.39× |
| 5 | planetscale/vtprotobuf (golang) | 4,693.72 | 79,554,495 | 12.57 | 0 | 0 | 0.39× |
| 6 | prost (rust) | 3,433.03 | 58,186,896 | 17.19 | 0 | 0 | 0.29× |
| 7 | Google.Protobuf (csharp) | 3,410.28 | 57,801,408 | 17.30 | 0 | N/A | 0.28× |
| 8 | LightProto (csharp) | 2,411.48 | 40,872,462 | 24.47 | 0 | N/A | 0.20× |
| 9 | quick-protobuf (rust) | 2,064.67 | 34,994,401 | 28.58 | 0 | 0 | 0.17× |
| 10 | cloudwego/fastpb (golang) | 1,470.95 | 24,931,439 | 40.11 | 0 | 0 | 0.12× |
| 11 | google.golang.org/protobuf (golang) | 819.44 | 13,888,889 | 72.00 | 0 | 0 | 0.07× |
| 12 | protobuf-net (csharp) | 646.99 | 10,965,875 | 91.19 | 0 | N/A | 0.05× |

### ValueTypes Protobuf decode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf decode MB/s 排行榜](charts/valuetypes_protobuf_decode.svg)

![ValueTypes Protobuf decode ops/s 排行榜](charts/valuetypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 4,709.07 | 79,814,830 | 12.53 | 0 | 0 | 1.72× |
| 2 | **BaoHuLu (csharp)** | 3,445.52 | 58,398,596 | 17.12 | 0 | N/A | 1.26× |
| 3 | gogo/protobuf (golang) | 3,060.17 | 51,867,220 | 19.28 | 0 | 0 | 1.12× |
| 4 | planetscale/vtprotobuf (golang) | 3,045.95 | 51,626,226 | 19.37 | 0 | 0 | 1.12× |
| 5 | **BaoHuLu (golang)（基线）** | 2,730.22 | 46,274,873 | 21.61 | 0 | 0 | 1.00× |
| 6 | quick-protobuf (rust) | 2,671.13 | 45,273,452 | 22.09 | 0 | 0 | 0.98× |
| 7 | prost (rust) | 2,163.63 | 36,671,678 | 27.27 | 0 | 0 | 0.79× |
| 8 | Google.Protobuf (csharp) | 1,579.01 | 26,762,844 | 37.37 | 104 | N/A | 0.58× |
| 9 | LightProto (csharp) | 1,324.83 | 22,454,811 | 44.53 | 96 | N/A | 0.49× |
| 10 | cloudwego/fastpb (golang) | 938.00 | 15,898,251 | 62.90 | 0 | 0 | 0.34× |
| 11 | google.golang.org/protobuf (golang) | 772.76 | 13,097,577 | 76.35 | 0 | 0 | 0.28× |
| 12 | protobuf-net (csharp) | 504.90 | 8,557,616 | 116.85 | 104 | N/A | 0.18× |

## 各库报告

| 库 | 版本 | 报告 | 主要特点 |
|---|---|---|---|
| BaoHuLu (golang) | local workspace (current checkout) | [baohulu.md](baohulu.md) | 生成代码：`ToJSON` / `FromJSON` / `ToProtobuf` / `FromProtobuf`，配合 `Readonly*` + `Reset()` 复用状态 |
| encoding/json (golang) | Go stdlib (Go 1.27.5) | [encoding_json.md](encoding_json.md) | `json.Marshal` / `json.Unmarshal` |
| encoding/json/v2 (golang) | Go stdlib (Go 1.27.5) | [encoding_json_v2.md](encoding_json_v2.md) | `jsonv2.Marshal` / `jsonv2.Unmarshal` |
| bytedance/sonic (golang) | v1.16.0 | [sonic.md](sonic.md) | `sonic.Marshal` / `sonic.Unmarshal` |
| goccy/go-json (golang) | v0.12.0 | [goccy_go_json.md](goccy_go_json.md) | `goccyjson.Marshal` / `goccyjson.Unmarshal` |
| json-iterator/go (golang) | v1.1.12 | [json_iterator.md](json_iterator.md) | `jsoniter.Marshal` / `jsoniter.Unmarshal`（默认 ConfigDefault） |
| segmentio/encoding/json (golang) | v0.5.4 | [segmentio_encoding_json.md](segmentio_encoding_json.md) | `segmentiojson.Marshal` / `segmentiojson.Unmarshal` |
| go-faster/jx (golang) | v1.2.0 | [go_faster_jx.md](go_faster_jx.md) | `jx.Encoder` / `jx.Decoder` + `internal/jxcodec` 手写 schema 专用编解码 |
| francoispqt/gojay (golang) | v1.2.13 | [gojay.md](gojay.md) | `gojay.UnmarshalJSONObject` / 复用的 `gojay.Encoder.EncodeObject` + `internal/gojaycodec` 手写 `UnmarshalerJSONObject`/`MarshalerJSONObject` 实现 |
| mailru/easyjson (golang) | v0.9.2 | [easyjson.md](easyjson.md) | easyjson 生成的 `MarshalEasyJSON` / `UnmarshalJSON`；编码主指标复用 `jwriter.Writer` 与 buffer |
| google.golang.org/protobuf (golang) | v1.36.11 | [google_protobuf.md](google_protobuf.md) | `proto.MarshalOptions{}.MarshalAppend` / `proto.Unmarshal` |
| planetscale/vtprotobuf (golang) | v0.6.0 | [vtprotobuf.md](vtprotobuf.md) | `MarshalToVT`（内部计算 `SizeVT` + backward-fill）/ `UnmarshalVT` |
| cloudwego/fastpb (golang) | v0.0.6 | [cloudwego_fastpb.md](cloudwego_fastpb.md) | `FastWrite(buf)`（调用方先 `Size()`）/ `fastpb.ReadMessage` |
| gogo/protobuf (golang) | v1.3.2 (protoc-gen-gofast v1.3.2) | [gogo_protobuf.md](gogo_protobuf.md) | `MarshalTo(buf)`（内部计算 `Size` + backward-fill）/ `Unmarshal` |
| simdjson (c++) | minio/simdjson-go v0.4.5；C++ simdjson v5.5.0 | [simdjson.md](simdjson.md) | Go: `simdjson.Parse` + 遍历；C++: `dom::parser::parse` + 遍历 / `ondemand::parser::iterate` |
| BaoHuLu (rust) | local workspace（`templates/rust` + `dependencies/rust/baohulu`） | [baohulu_rust.md](baohulu_rust.md) | 生成代码：`to_json` / `to_protobuf`（追加到复用 `Vec<u8>`）/ `ReadonlyX::from_json` / `from_protobuf`，配合 `reset()` 复用 |
| sonic-rs (rust) | 0.5.12 | [sonic_rs.md](sonic_rs.md) | `sonic_rs::to_writer(&mut Vec<u8>, &T)`（复用 buffer）/ `sonic_rs::from_slice::<T>`；serde 模型见 `rust/src/json_model.rs` |
| simd-json (rust) | 0.19.0 | [simd_json.md](simd_json.md) | `simd_json::serde::to_writer`（复用 buffer）/ `simd_json::serde::from_slice_with_buffers`（复用 `Buffers`，每次拷贝输入） |
| prost (rust) | 0.14.6（prost-build 0.14.6 生成代码） | [prost.md](prost.md) | `Message::encode(&mut Vec<u8>)`（内部 `encoded_len()` + 写入，复用 buffer）/ `Message::decode(&[u8])` |
| quick-protobuf (rust) | 0.8.1（pb-rs 0.10.0 生成代码） | [quick_protobuf.md](quick_protobuf.md) | `get_size()` + `write_message(&mut Writer<BytesWriter>)`（复用 buffer）/ `MessageRead::from_reader(&mut BytesReader, &[u8])` |
| BaoHuLu (csharp) | local workspace（`templates/csharp`）+ QiWa.Common 0.3.0（NuGet） | [baohulu_csharp.md](baohulu_csharp.md) | 生成代码：`ToJSON(ref RentedBuffer)` / `ToProtobuf(ref RentedBuffer)`（复用 buffer）/ `ReadonlyX.FromJSON(ReadOnlySpan<byte>)` / `FromProtobuf`，配合 `Reset()` 复用 |
| System.Text.Json (csharp) | .NET 10 内置（System.Text.Json 10.0，反射元数据） | [system_text_json.md](system_text_json.md) | `JsonSerializer.Serialize(Utf8JsonWriter, T, options)`（复用 writer + `ArrayBufferWriter`）/ `JsonSerializer.Deserialize<T>(ReadOnlySpan<byte>, options)` |
| System.Text.Json source-gen (csharp) | .NET 10 内置（System.Text.Json 10.0 source generator） | [system_text_json_sourcegen.md](system_text_json_sourcegen.md) | 同反射版，传入编译期生成的 `JsonTypeInfo<T>`（`BenchJsonContext.Default.JsonAllTypes` 等） |
| Newtonsoft.Json (csharp) | 13.0.4 | [newtonsoft_json.md](newtonsoft_json.md) | 缓存的 `JsonSerializer` + `JsonTextWriter`（UTF-8 `StreamWriter` → 复用 `MemoryStream`）/ `JsonTextReader`（UTF-8 `StreamReader`） |
| SpanJson (csharp) | 4.2.1 | [spanjson.md](spanjson.md) | `JsonSerializer.Generic.Utf8.SerializeToArrayPool<T, TResolver>`（池化 buffer，用后归还）/ `Deserialize<T, TResolver>(ReadOnlySpan<byte>)` |
| Utf8Json (csharp) | 1.3.7（2018 年后停止维护） | [utf8json.md](utf8json.md) | `JsonSerializer.SerializeUnsafe(T, resolver)`（返回内部线程静态 buffer 的切片）/ `Deserialize<T>(byte[], resolver)` |
| Google.Protobuf (csharp) | 3.37.1（Grpc.Tools 2.86.0 / protoc 生成） | [google_protobuf_csharp.md](google_protobuf_csharp.md) | Protobuf：`CalculateSize()` + `WriteTo(Span<byte>)`（复用 byte[]）/ `Parser.ParseFrom(ReadOnlySpan<byte>)`；JSON：`JsonFormatter.Format(msg, TextWriter)`（UTF-8 `StreamWriter`）/ `JsonParser.Parse<T>(TextReader)`（proto3 JSON 映射） |
| protobuf-net (csharp) | 3.4.68（protobuf-net.BuildTools 3.3.8 生成） | [protobuf_net.md](protobuf_net.md) | `Serializer.Serialize(Stream, T)`（复用 `MemoryStream`）/ `Serializer.Deserialize<T>(ReadOnlySpan<byte>)` |
| LightProto (csharp) | 1.4.1（lightproto-gen 0.3.0 生成） | [lightproto.md](lightproto.md) | `Serializer.Serialize(IBufferWriter<byte>, T)`（复用 `ArrayBufferWriter`）/ `Serializer.Deserialize<T>(ReadOnlySpan<byte>)` |

## 结论

- **AllTypes JSON encode**：第一名 BaoHuLu (rust)（3,464.21 MB/s），BaoHuLu (golang) 第 3/20（1,561.24 MB/s，为第一名的 0.45×）；BaoHuLu (csharp) 第 4。
- **AllTypes JSON decode**：第一名 BaoHuLu (rust)（1,726.86 MB/s），BaoHuLu (golang) 第 5/21（763.45 MB/s，为第一名的 0.44×）；BaoHuLu (csharp) 第 3。
- **ValueTypes JSON encode**：第一名 BaoHuLu (rust)（4,534.00 MB/s），BaoHuLu (golang) 第 3/20（2,722.05 MB/s，为第一名的 0.60×）；BaoHuLu (csharp) 第 2。
- **ValueTypes JSON decode**：第一名 BaoHuLu (rust)（2,966.68 MB/s），BaoHuLu (golang) 第 2/21（2,737.14 MB/s，为第一名的 0.92×）；BaoHuLu (csharp) 第 4。
- **AllTypes Protobuf encode**：第一名 BaoHuLu (rust)（8,407.72 MB/s），BaoHuLu (golang) 第 5/12（1,309.77 MB/s，为第一名的 0.16×）；BaoHuLu (csharp) 第 3。
- **AllTypes Protobuf decode**：第一名 BaoHuLu (rust)（2,044.49 MB/s），BaoHuLu (golang) 第 2/12（1,077.54 MB/s，为第一名的 0.53×）；BaoHuLu (csharp) 第 3。
- **ValueTypes Protobuf encode**：第一名 BaoHuLu (rust)（16,293.84 MB/s），BaoHuLu (golang) 第 2/12（11,982.13 MB/s，为第一名的 0.74×）；BaoHuLu (csharp) 第 3。
- **ValueTypes Protobuf decode**：第一名 BaoHuLu (rust)（4,709.07 MB/s），BaoHuLu (golang) 第 5/12（2,730.22 MB/s，为第一名的 0.58×）；BaoHuLu (csharp) 第 2。

- **JSON encode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、sonic-rs (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **JSON decode 超过 BaoHuLu (golang) 的库**：simdjson v5.5.0 (c++)、BaoHuLu (rust)、simd-json (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **Protobuf encode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、prost (rust)、quick-protobuf (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **Protobuf decode 超过 BaoHuLu (golang) 的库**：planetscale/vtprotobuf (golang)、gogo/protobuf (golang)、BaoHuLu (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。

- **AllTypes Protobuf decode 的分配优势**：BaoHuLu (golang) 为 62 allocs/op，对比 google.golang.org/protobuf (golang) 11,900、planetscale/vtprotobuf (golang) 2,506、cloudwego/fastpb (golang) 2,524、gogo/protobuf (golang) 2,506、BaoHuLu (rust) 0、prost (rust) 2,423、quick-protobuf (rust) 2,117；这来自 `Readonly*` + `Reset()` 对 map/slice 容量的复用（字符串 arena 在 `Reset()` 后重建）。
- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。
- **Rust 库对比**：JSON 方面，sonic-rs 的 AllTypes 编码为 BaoHuLu 的 1.19×、ValueTypes 编码为 0.85×；AllTypes 解码 simd-json 为 BaoHuLu 的 1.01×、sonic-rs 为 0.87×，ValueTypes 解码 sonic-rs 为 0.66×、simd-json 为 0.52×（BaoHuLu 的 JSON 解码用单遍读取器 `jsonscan`），但 AllTypes 解码要 1,878～2,121 allocs/op（BaoHuLu 62）。Protobuf 方面，quick-protobuf 的 AllTypes 编码为 BaoHuLu 的 1.62×、prost 为 1.06×；其余 3 个 Protobuf 维度 BaoHuLu 领先：ValueTypes 编码 4.9 ns/op（prost 17.2、quick-protobuf 28.6），AllTypes 解码 75,022.0 ns/op（quick-protobuf 151,255.8、prost 175,339.0；即使是零拷贝 `Cow` 版本 127,490.0、hashbrown 版本 119,426.9 ns/op 也仍落后）。这与 BaoHuLu `Readonly*` + `Reset()` 复用 map/slice 容量的 设计一致（62 allocs/op），而 Rust 库在“每次新建对象”的口径下要逐条分配。Rust 编码领先的主因是 map 迭代：2026-12-26 Apple M5 拆解实验中，遍历一个 map entry Go 需要 4.24 ns（每个元素一次非内联的 `runtime.mapIterNext`），Rust 只要 0.51 ns；BaoHuLu 的 AllTypes Protobuf 编码约一半时间（≈30 µs / 60 µs）花在 map 迭代上，扣除后与 quick-protobuf 写字节的成本（≈30 µs）几乎相同，而 quick-protobuf 遍历 map 的次数反而多 1.8 倍。JSON 编码的 profile 中 map 迭代也约占 BaoHuLu 的 21%。因此减少 map 遍历次数（例如嵌套消息先预留长度前缀、写完后回填，避免 `ProtobufSize` + 写入两遍遍历）是 BaoHuLu AllTypes 编码最直接的优化方向。
- **C# 库内部排名**（只在标注 `(csharp)` 的库之间比较）：各维度最快的 C# 实现为 BaoHuLu (csharp) 8/8（AllTypes JSON encode、AllTypes JSON decode、ValueTypes JSON encode、ValueTypes JSON decode、AllTypes Protobuf encode、AllTypes Protobuf decode、ValueTypes Protobuf encode、ValueTypes Protobuf decode）。领先第二名的倍数：AllTypes JSON encode 1.10×（第二名 System.Text.Json (csharp)）；AllTypes JSON decode 1.41×（第二名 SpanJson (csharp)）；ValueTypes JSON encode 1.88×（第二名 SpanJson (csharp)）；ValueTypes JSON decode 1.33×（第二名 SpanJson (csharp)）；AllTypes Protobuf encode 2.93×（第二名 protobuf-net (csharp)）；AllTypes Protobuf decode 1.52×（第二名 LightProto (csharp)）；ValueTypes Protobuf encode 2.62×（第二名 Google.Protobuf (csharp)）；ValueTypes Protobuf decode 2.18×（第二名 Google.Protobuf (csharp)）。
- **C# 库对比**：C# 第三方 JSON 库中，AllTypes 编码最快的是 System.Text.Json（反射版 / source-gen 为 BaoHuLu (golang) 的 0.77× / 0.77×，两者基本持平；BaoHuLu (csharp) 0.85×），AllTypes 解码最快的 SpanJson 为 0.93×（BaoHuLu (csharp) 1.31×）；ValueTypes JSON 解码 SpanJson 166.8 ns/op、System.Text.Json 360.9 ns/op，BaoHuLu (csharp) 125.5 ns/op。Protobuf 方面，AllTypes 编码 protobuf-net / LightProto / Google.Protobuf 为 0.55× / 0.52× / 0.49×（BaoHuLu (csharp) 1.60×），AllTypes 解码 LightProto 0.60×、Google.Protobuf 0.42×（BaoHuLu (csharp) 0.91×）；ValueTypes 编码 Google.Protobuf 17.3 ns/op、LightProto 24.5 ns/op，BaoHuLu (csharp) 6.6 ns/op。AllTypes 解码的托管堆分配：BaoHuLu (csharp) JSON 370 KB / protobuf 395 KB，SpanJson 527 KB、System.Text.Json 622 KB、LightProto 526 KB、Google.Protobuf 810 KB（其它 C# 库每次解码都新建对象图，BaoHuLu (csharp) 复用 `Readonly*` 的 map/list 容量）。

完整原始结果见 [results.json](results.json)，原始 `go test` / native / Rust / BenchmarkDotNet 输出见 [`raw/`](raw/)。
