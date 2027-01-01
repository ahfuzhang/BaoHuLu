# BaoHuLu 序列化/反序列化性能对比报告

本报告把 BaoHuLu 的 3 个实现（BaoHuLu (golang)、BaoHuLu (rust)、BaoHuLu (csharp)）与其它 JSON/protobuf 库放在一起比较，共 29 个库（golang 14 个、rust 5 个、csharp 9 个、c++ 1 个），覆盖 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode，共 8 个核心维度。所有代码位于 [`test/benchmark/`](..)。

**库名后的括号是实现语言**（golang / rust / csharp / c++）。所有比值都以 **BaoHuLu (golang)** 为基线；正文中不带语言后缀的“BaoHuLu”也指 golang 版。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2027-01-01T12:53:49+08:00 |
| 操作系统 | Darwin 27.2.0 |
| 架构 | arm64 |
| CPU | Apple M5 Ultra (36 logical CPUs) |
| P/E 核 | P 核（perflevel0 / Super）: 12 核；E 核（perflevel1 / Performance）: 24 核 |
| CPU 绑定 | taskpolicy -t 0 -l 0 (P-core QoS) + GOMAXPROCS=12 |
| 报告目录 | `test/benchmark/reports_macos_m5_ultra_20270101_1229` |
| Go | go version go1.27.5 darwin/arm64 (darwin/arm64) |
| C++ 编译器 | Apple clang version 21.0.0 (clang-2100.4.1.1) |
| Rust | rustc 1.100.1 (20ddd0171 2026-11-25)；`RUSTFLAGS=-C target-cpu=native`；release + `lto="fat"` + `codegen-units=1`；crates（Cargo.lock）：hashbrown 0.17.2、pb-rs 0.10.0、prost 0.14.6、prost-build 0.14.6、quick-protobuf 0.8.1、serde 1.0.230、simd-json 0.19.0、sonic-rs 0.5.12 |
| .NET | .NET 10.0.16 (10.0.16, 10.0.1626.57010)（RyuJIT）；SDK 10.0.405；BenchmarkDotNet 0.15.8；Release；job：launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms |
| 系统负载 | loadavg（1/5/15 分钟）开始 `1.92 1.43 1.29`，结束 `1.19 1.37 1.40`；机器为多用户共享，未绑定的其它进程不受限制 |
| 命令 | `GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test <package> -run '^$' -bench . -benchmem -benchtime=1s -count=3`；Rust：`taskpolicy -t 0 -l 0 ./rust/run.sh --libs <ids> --samples 3 --duration-ms 1000`；C#（`csharp/` 目录）：`taskpolicy -t 0 -l 0 dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.<Class>.*' --launchCount 3 --warmupCount 5 --iterationCount 10 --iterationTime 250`；C++ simdjson 使用 `-O3 -std=c++17 -march=native -DNDEBUG -DSIMDJSON_EXCEPTIONS=0` |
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
- CPU 绑定：本机 macOS Apple Silicon 有 P/E 两类核；macOS 没有公开的硬亲和 API，因此使用 `taskpolicy -t 0 -l 0` 将任务提升到最高 latency/throughput QoS（调度器推荐 P 核），并设置 `GOMAXPROCS=12` 限制 Go runtime 到 P 核数量；C++ simdjson、Rust benchmark（单线程）、C# BenchmarkDotNet（每次 launch 一个子进程）同样通过 `taskpolicy -t 0 -l 0` 运行。
- map 迭代顺序不确定，但所有编码器的 protobuf/JSON 字节长度一致（除上面 24 字节转义差异，以及下文 prost 省略默认 map key 的 122 字节差异），语义一致性由各包测试验证。
- `simdjson` 的 Go 包只支持 amd64 AVX2+CLMUL，本机 arm64 上跳过；C++ simdjson v5.5.0 在同一台机器上运行。全局榜单使用 DOM parse + 全量遍历作为主指标（最接近 decode 全部字段），on-demand 和 parse-only 放在附录；它不物化 Go struct。
- **Rust 库**（标注 `(rust)`）：`rust/` 下的独立 crate，由 `rust/run.sh` 构建（release + LTO + `-C target-cpu=native`）并运行，读取同一份 canonical 数据，运行前先做正确性校验。编码输入与 Go 一样先在代码中构造结构体（`rust/src/benchdata.rs` 逐字段对应 `benchdata.NewAllTypes()`，并校验与 canonical 数据相等），再序列化该结构体；计时循环的输出经过 `black_box`，计时后再校验该输出。计时为“ramp 预热 + 固定迭代次数 × 样本数”取中位数；B/op、allocs/op 由计数 `GlobalAlloc`（包装默认 `System` 分配器）在计时之外单独统计。口径与 Go 第三方库一致：编码复用调用方 buffer（prost/quick-protobuf 的 size 计算计入计时），解码每次构造新对象，字符串/bytes/map key 从输入复制；map 一律使用库默认生成的 `std::collections::HashMap`（SipHash-1-3）。
- Rust JSON 库（sonic-rs、simd-json）通过 serde 驱动同一份手写模型（`rust/src/json_model.rs`），输出与 canonical 等长；simd-json 原地解析，主指标每次迭代把输入拷贝到复用 buffer（计入计时）并复用 `Buffers`。prost 省略 map entry 中等于默认值的 key（如 key 0），AllTypes 输出 80,717 字节（少 122 字节，语义一致），MB/s 仍按 canonical 大小计算。quick-protobuf 主指标使用 owned（`String`/`Vec<u8>`）生成代码，零拷贝 `Cow` 与 hashbrown map 版本见 [quick_protobuf 报告](quick_protobuf.md) 附录。Rust 解码计时包含上一次结果的 drop；Go 的 GC 由后台 worker 并发完成，两者回收成本的计入方式不同。
- **C# 库**（标注 `(csharp)`）：`csharp/` 下 BenchmarkDotNet 项目（.NET 10，Release）中的各个 `*Benchmarks` 类，每个类运行前先执行 `verify` 校验编码输出和解码结果。BaoHuLu (csharp) 的口径与 golang 版相同：编码复用调用方的 `RentedBuffer`，解码复用 `Readonly*` 并在每次解码后 `Reset()`；其它 C# 库（System.Text.Json (csharp)、System.Text.Json (source gen) (csharp)、Newtonsoft.Json (csharp)、SpanJson (csharp)、Utf8Json (csharp)、Google.Protobuf (csharp)、protobuf-net (csharp)、LightProto (csharp)）编码尽量复用调用方的 buffer / writer，解码每次构造新对象，Google.Protobuf 的 JSON 走 proto3 JSON 映射（`JsonFormatter`/`JsonParser`，经 UTF-16 `TextWriter`/`TextReader`）。B/op 为 `MemoryDiagnoser` 统计的托管堆分配；.NET 不提供分配次数，allocs/op 记为 N/A。C# 版 BaoHuLu 的 JSON 把 64 位整数写成带引号的字符串（AllTypes 多 3,060 字节、ValueTypes 多 10 字节），MB/s 仍按 canonical 大小计算。C# 库之间的详细分析见 C# 报告（`csharp/scripts/bench_report.py`）。

## BaoHuLu 三种语言实现对比

同一份 schema（`proto/bench.proto`）分别由 `builtin:golang`、`builtin:rust`、`builtin:csharp` 模板生成，三者的 API 形状相同：编码追加到调用方复用的 buffer，解码复用只读对象、每次之后 `Reset()`（rust 为 `reset()`）。括号中的“第 N/M”是在下文排行榜（所有语言的库一起排）中的名次，倍数为相对 BaoHuLu (golang) 的 MB/s 比值；每行最快的实现加粗。

![BaoHuLu 三种语言实现对比](charts/baohulu_languages.svg)

| 维度 | BaoHuLu (golang) | BaoHuLu (rust) | BaoHuLu (csharp) |
|---|---:|---:|---:|
| AllTypes JSON encode | 1,695.21 MB/s（第 3/20） | **3,945.75 MB/s（第 1/20，2.33×）** | 1,445.70 MB/s（第 4/20，0.85×） |
| AllTypes JSON decode | 838.23 MB/s（第 4/21） | **1,849.28 MB/s（第 1/21，2.21×）** | 1,067.39 MB/s（第 3/21，1.27×） |
| ValueTypes JSON encode | 2,787.79 MB/s（第 4/20） | **4,799.64 MB/s（第 1/20，1.72×）** | 3,336.40 MB/s（第 2/20，1.20×） |
| ValueTypes JSON decode | 2,819.98 MB/s（第 2/21） | **3,036.09 MB/s（第 1/21，1.08×）** | 2,003.12 MB/s（第 4/21，0.71×） |
| AllTypes Protobuf encode | 2,006.03 MB/s（第 4/12） | **9,259.42 MB/s（第 1/12，4.62×）** | 2,529.76 MB/s（第 2/12，1.26×） |
| AllTypes Protobuf decode | 1,135.76 MB/s（第 2/12） | **2,242.85 MB/s（第 1/12，1.97×）** | 1,070.35 MB/s（第 3/12，0.94×） |
| ValueTypes Protobuf encode | 12,893.36 MB/s（第 3/12） | **18,718.27 MB/s（第 1/12，1.45×）** | 18,713.70 MB/s（第 2/12，1.45×） |
| ValueTypes Protobuf decode | 2,955.91 MB/s（第 5/12） | **5,338.88 MB/s（第 1/12，1.81×）** | 3,714.17 MB/s（第 2/12，1.26×） |

每次操作的耗时 · B/op · allocs/op（.NET 不提供分配次数，记为 N/A）：

| 维度 | BaoHuLu (golang) | BaoHuLu (rust) | BaoHuLu (csharp) |
|---|---:|---:|---:|
| AllTypes JSON encode | 75.64 µs · 0 B · 0 | 32.50 µs · 0 B · 0 | 88.70 µs · 0 B · N/A |
| AllTypes JSON decode | 152.98 µs · 177,364 B · 62 | 69.34 µs · 0 B · 0 | 120.14 µs · 370,040 B · N/A |
| ValueTypes JSON encode | 83.22 ns · 0 B · 0 | 48.34 ns · 0 B · 0 | 69.54 ns · 0 B · N/A |
| ValueTypes JSON decode | 82.27 ns · 0 B · 0 | 76.41 ns · 0 B · 0 | 115.82 ns · 0 B · N/A |
| AllTypes Protobuf encode | 40.30 µs · 0 B · 0 | 8.73 µs · 0 B · 0 | 31.96 µs · 0 B · N/A |
| AllTypes Protobuf decode | 71.18 µs · 129,805 B · 62 | 36.04 µs · 0 B · 0 | 75.53 µs · 394,952 B · N/A |
| ValueTypes Protobuf encode | 4.58 ns · 0 B · 0 | 3.15 ns · 0 B · 0 | 3.15 ns · 0 B · N/A |
| ValueTypes Protobuf decode | 19.96 ns · 0 B · 0 | 11.05 ns · 0 B · 0 | 15.89 ns · 0 B · N/A |

- **BaoHuLu (golang)**：在全部库中排第 1 的维度 0/8 个。
- **BaoHuLu (rust)**：在全部库中排第 1 的维度 8/8 个（其中 ValueTypes Protobuf encode：与第 2 名 BaoHuLu (csharp) 只差 0.02%，属于测量误差范围内的并列）；相对 golang 版：8 个维度更快。
- **BaoHuLu (csharp)**：在全部库中排第 1 的维度 0/8 个；相对 golang 版：5 个维度更快，3 个维度更慢（AllTypes JSON encode 0.85×、ValueTypes JSON decode 0.71×、AllTypes Protobuf decode 0.94×）。

慢于 golang 版的维度：

- **BaoHuLu (csharp) · AllTypes JSON encode**（0.85×）：C# 版把 64 位整数写成带引号的字符串，AllTypes 输出 131,294 字节（比 canonical 多 3,060 字节，MB/s 仍按 canonical 计算）；其余写法与 Go 版相同（逐字段追加到复用 buffer）。
- **BaoHuLu (csharp) · ValueTypes JSON decode**（0.71×）：两者都是单遍读取、0 B/op。差别在字段名匹配：Go 版按 ToJSON 顺序预测下一个字段名，两次 8 字节比较即可确认，不扫描 key；C# 版 `NextMember` 先扫出成员名，再依次与各字段名 `SequenceEqual`（第 k 个字段要比较 k 次）。
- **BaoHuLu (csharp) · AllTypes Protobuf decode**（0.94×）：C# 版每个字符串/bytes 单独分配，`Reset()` 丢弃嵌套 wrapper，每次分配 395 KB；Go 版字符串集中分配在 arena 中（130 KB，62 allocs/op）。

rust / csharp 版快于 golang 版的维度及原因见下一节；各实现的完整结果和附录见 [baohulu.md](baohulu.md)、[baohulu_rust.md](baohulu_rust.md)、[baohulu_csharp.md](baohulu_csharp.md)。

## 超过 BaoHuLu (golang) 的库及原因

### planetscale/vtprotobuf (golang)

- **ValueTypes Protobuf decode**：本库 3,266.89 MB/s，BaoHuLu (golang) 2,955.91 MB/s，快 **1.11×**。

### gogo/protobuf (golang)

- **ValueTypes Protobuf decode**：本库 3,299.78 MB/s，BaoHuLu (golang) 2,955.91 MB/s，快 **1.12×**。

### simdjson (c++)

- **AllTypes JSON decode**：本库 1,800.29 MB/s，BaoHuLu (golang) 838.23 MB/s，快 **2.15×**。
  - C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近（ValueTypes 上 on-demand 更快）。

### BaoHuLu (rust)

- **AllTypes JSON encode**：本库 3,945.75 MB/s，BaoHuLu (golang) 1,695.21 MB/s，快 **2.33×**。
  - 与 Go 版同样逐字段追加到复用 buffer，但：map 迭代被内联为 hashbrown 按控制字节组的位掩码扫描（Go 每个元素一次非内联的 `runtime.mapIterNext`，约占 Go `ToJSON` 的 21%）；整数格式化内联为两位查表；对象成员一律先写逗号、闭合时把第一个逗号改成 `{`，省去每个字段的“是否第一个成员”判断；写游标在整个函数内保存在寄存器中。
- **AllTypes JSON decode**：本库 1,849.28 MB/s，BaoHuLu (golang) 838.23 MB/s，快 **2.21×**。
  - 流式解析，不建 AST（Go 版同样单遍读取，用 `jsonscan`）；字段名按 8/4/2 字节字比较；字符串借用输入，只有含转义的字符串和 base64 bytes 才需要 owned 缓冲区，而 `reset()` 会把这些缓冲区还给每线程池供下次解码复用；`reset()` 同时保留 map 容量和嵌套 message 的容器，因此复用对象时为 0 allocs/op。
- **ValueTypes JSON encode**：本库 4,799.64 MB/s，BaoHuLu (golang) 2,787.79 MB/s，快 **1.72×**。
  - 14 个标量字段：整数两位查表格式化、浮点数用 ryu 最短表示（与 Go 输出逐字节一致），成员先写逗号最后回填 `{`，写游标在寄存器中，没有任何函数调用开销。
- **ValueTypes JSON decode**：本库 3,036.09 MB/s，BaoHuLu (golang) 2,819.98 MB/s，快 **1.08×**。
  - 单遍流式扫描直接写字段：读取器只有两个指针、整个循环在寄存器中；字段名字比较；整数逐位累加、浮点数走 Clinger 快速路径（尾数 < 2^53 且 |指数| ≤ 22 时一次乘/除即为正确舍入结果）。Go 版（`jsonscan`）同样单遍读取，并按 ToJSON 顺序预测字段名；差别在调用方式：Go 版每个成员调用一次非内联的 `Next` 和一个泛型 helper，游标经 `*Decoder` 在内存中读写。
- **AllTypes Protobuf encode**：本库 9,259.42 MB/s，BaoHuLu (golang) 2,006.03 MB/s，快 **4.62×**。
  - 单遍正向写入：map entry 与嵌套 message 的长度前缀先占 1 字节、写完回填（≥128 字节时整体后移一次），不需要先 `ProtobufSize()` 再写入的两遍遍历（Go 版 2026-12-31 起只对 ValueTypes 这类定长标量 message 单遍写入、回填长度，`next`/`children` 仍是两遍）；tag 在编译期算出、一次写入；标量 map entry 的长度前缀永远是 1 字节，整条 entry 只做一次容量检查；hashbrown 迭代内联。
- **AllTypes Protobuf decode**：本库 2,242.85 MB/s，BaoHuLu (golang) 1,135.76 MB/s，快 **1.97×**。
  - 字符串和 bytes 零拷贝借用输入（Go 版要复制进 arena）；`reset()` 复用 map 容量和嵌套 message（`next`、`children` 值）的对象池；map 首次填充前数出紧邻的同字段 entry 个数一次性 reserve；tag 和 varint 的 1~2 字节快速路径内联，读取器在寄存器中。
- **ValueTypes Protobuf encode**：本库 18,718.27 MB/s，BaoHuLu (golang) 12,893.36 MB/s，快 **1.45×**。
  - 与 Go 版同形：`to_protobuf` 是每个 message 一个非内联函数（`pb::encode` 内联生成的 `write_fields`），游标是局部变量；14 个标量字段合成一组，最大编码长度在编译期由各 codec 求和，只做一次容量检查，随后无检查写入。比 Go 版快在 store 次数：小于 128 的 varint、fixed32/float 与 tag 合成一次 store，14 个字段约 28 次 store 减到 17 次；Go 版每个字段 tag 与值分开写。（2026-12-26 之前 rust 版为 7.4 ns、慢于 Go 版：`pb::encode` 以 `&mut Writer` 调用非内联的 `write_pb`，4 个字的游标每次经内存传递；`Writer::new` 把 buffer 基址与长度合成一条 `ldp`，读到 `buf.clear()` 刚写入的长度，store-to-load forwarding 失败。现在先 `reserve` 再单独读取基址。）
- **ValueTypes Protobuf decode**：本库 5,338.88 MB/s，BaoHuLu (golang) 2,955.91 MB/s，快 **1.81×**。
  - 按完整 tag 值（字段号 + wire type）一次 match 分派为跳转表，varint 单字节快速路径内联，读取器两个指针始终在寄存器中；Go 版每字段还要额外检查 wire type。

### sonic-rs (rust)

- **AllTypes JSON encode**：本库 2,141.27 MB/s，BaoHuLu (golang) 1,695.21 MB/s，快 **1.26×**。
  - Apple M5（darwin/arm64）上的 CPU profile：BaoHuLu `AllTypes.ToJSON` 约 21% 时间在 Go 运行时 map 迭代（`runtime.mapIterNext`，每个元素一次非内联调用），约 25% 在 `strconv.AppendInt/AppendUint`（10 个整数 key map 的 key 和值），约 17% 在逐字节查表转义的 `utils.EncodeJSONString`。sonic-rs 的 serde 派生代码按具体类型单态化，`HashMap` 迭代和 itoa 整数格式化都内联进序列化代码，profile 热点只剩 SIMD 字符串转义（`serialize_str`）和 memcpy；输出用 `reserve_with` 预留后裸指针写入复用 buffer，0 allocs/op。
- **ValueTypes JSON encode**：本库 2,962.43 MB/s，BaoHuLu (golang) 2,787.79 MB/s，快 **1.06×**。
  - serde 单态化的序列化代码直接写入复用 buffer，14 个标量字段用 itoa/zmij 格式化，0 allocs/op。

### quick-protobuf (rust)

- **AllTypes Protobuf encode**：本库 2,258.67 MB/s，BaoHuLu (golang) 2,006.03 MB/s，快 **1.13×**。
  - 两者做的是同一类工作（每个 map entry 都写 tag、长度、key、value），而且 quick-protobuf 做得更多：`get_size()` 先算整棵树，写 `next`/`children` 时 `Writer::write_message` 又各算一次，每次编码共遍历 map entry 12,726 次，BaoHuLu 只需 7,070 次（顶层 1 次，`next`、`children[0]` 各 2 次）。2026-12-26 在 Apple M5 上的拆解实验：只遍历一遍全部 4,243 个 map entry、不编码，Go 需要 18.0 µs（4.24 ns/entry，`for range` 每个元素一次非内联的 `runtime.mapIterNext` 调用），Rust 只要 2.18 µs（0.51 ns/entry，hashbrown 迭代器内联为按控制字节组的位掩码扫描）。按访问次数折算，map 迭代在 BaoHuLu 中约占 25~30 µs（2026-12-31 Apple M5 Ultra profile：约 61%），在 quick-protobuf 中约 6.5 µs。2026-12-31 起 BaoHuLu 写字节的部分（tag 在生成时展开为字节常量、`AppendVarint` 的 1 字节快路径内联、ValueTypes 这类定长标量 message 单遍写入后回填长度）降到约 15 µs，已少于 quick-protobuf 的约 30 µs；剩下的差距全部来自 Go 的 map 迭代开销，而不是 quick-protobuf 少做了工作。（整棵树的 size 计算：quick-protobuf `get_size()` 4.45 µs，BaoHuLu `ProtobufSize()` 20.0 µs，差别同样主要来自 map 迭代。）

### BaoHuLu (csharp)

- **AllTypes JSON decode**：本库 1,067.39 MB/s，BaoHuLu (golang) 838.23 MB/s，快 **1.27×**。
  - 单遍流式读取、直接写字段，不建 AST（Go 版同样单遍读取，用 `jsonscan`）；成员名按长度 + 字比较；数字直接在 UTF-8 字节上解析；map/list 由泛型 helper 读取（JIT 特化后内联）；短 ASCII 字符串（map key 等）经每线程缓存复用同一个 string 实例。代价是分配更多：370 KB/op，Go 版 177 KB/op。
- **ValueTypes JSON encode**：本库 3,336.40 MB/s，BaoHuLu (golang) 2,787.79 MB/s，快 **1.20×**。
- **AllTypes Protobuf encode**：本库 2,529.76 MB/s，BaoHuLu (golang) 2,006.03 MB/s，快 **1.26×**。
  - 与 Go 版算法基本相同（`next`/`children` 先算 `ProtobufSize()` 再写入；Go 版 2026-12-31 起对 ValueTypes 这类定长标量 message 改为单遍写入、回填长度，C# 版仍先算大小），差别在 map 遍历：Go 每个元素一次非内联的 `runtime.mapIterNext`（2026-12-26 Apple M5 实测 4.24 ns/entry；2026-12-31 profile 中约占 Go 版 AllTypes protobuf 编码 61% 时间），而 .NET `Dictionary` 的 struct 枚举器是对内部 entries 数组的顺序扫描，可被 JIT 内联。
- **ValueTypes Protobuf encode**：本库 18,713.70 MB/s，BaoHuLu (golang) 12,893.36 MB/s，快 **1.45×**。
- **ValueTypes Protobuf decode**：本库 3,714.17 MB/s，BaoHuLu (golang) 2,955.91 MB/s，快 **1.26×**。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON encode MB/s 排行榜](charts/alltypes_json_encode.svg)

![AllTypes JSON encode ops/s 排行榜](charts/alltypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 3,945.75 | 30,770 | 32,499.27 | 0 | 0 | 2.33× |
| 2 | sonic-rs (rust) | 2,141.27 | 16,698 | 59,886.95 | 0 | 0 | 1.26× |
| 3 | **BaoHuLu (golang)（基线）** | 1,695.21 | 13,220 | 75,645.00 | 0 | 0 | 1.00× |
| 4 | **BaoHuLu (csharp)** | 1,445.70 | 11,274 | 88,700.51 | 0 | N/A | 0.85× |
| 5 | STJ source-gen (csharp) | 1,317.19 | 10,272 | 97,354.56 | 312 | N/A | 0.78× |
| 6 | System.Text.Json (csharp) | 1,313.49 | 10,243 | 97,628.15 | 312 | N/A | 0.77× |
| 7 | simd-json (rust) | 1,308.83 | 10,207 | 97,976.36 | 0 | 0 | 0.77× |
| 8 | mailru/easyjson (golang) | 1,168.85 | 9,115 | 109,710.00 | 1,199 | 13 | 0.69× |
| 9 | Utf8Json (csharp) | 978.07 | 7,627 | 131,109.14 | 141,894 | N/A | 0.58× |
| 10 | SpanJson (csharp) | 972.25 | 7,582 | 131,893.74 | 2,120 | N/A | 0.57× |
| 11 | go-faster/jx (golang) | 751.71 | 5,862 | 170,589.00 | 0 | 0 | 0.44× |
| 12 | francoispqt/gojay (golang) | 632.84 | 4,935 | 202,632.00 | 0 | 0 | 0.37× |
| 13 | bytedance/sonic (golang) | 624.35 | 4,869 | 205,388.00 | 138,401 | 46 | 0.37× |
| 14 | encoding/json/v2 (golang) | 551.65 | 4,302 | 232,456.00 | 133,314 | 89 | 0.33× |
| 15 | Newtonsoft.Json (csharp) | 502.09 | 3,915 | 255,398.53 | 293,712 | N/A | 0.30× |
| 16 | json-iterator/go (golang) | 435.34 | 3,395 | 294,560.00 | 151,288 | 269 | 0.26× |
| 17 | goccy/go-json (golang) | 409.52 | 3,194 | 313,134.00 | 132,270 | 2 | 0.24× |
| 18 | Google.Protobuf (csharp) | 292.17 | 2,278 | 438,898.88 | 503,560 | N/A | 0.17× |
| 19 | encoding/json (golang) | 231.28 | 1,804 | 554,465.00 | 428,226 | 3,878 | 0.14× |
| 20 | segmentio/encoding/json (golang) | 217.40 | 1,695 | 589,848.00 | 308,569 | 8,354 | 0.13× |

### AllTypes JSON decode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON decode MB/s 排行榜](charts/alltypes_json_decode.svg)

![AllTypes JSON decode ops/s 排行榜](charts/alltypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 1,849.28 | 14,421 | 69,342.64 | 0 | 0 | 2.21× |
| 2 | simdjson v5.5.0 (c++) | 1,800.29 | 14,039 | 71,229.52 | N/A | N/A | 2.15× |
| 3 | **BaoHuLu (csharp)** | 1,067.39 | 8,324 | 120,138.38 | 370,040 | N/A | 1.27× |
| 4 | **BaoHuLu (golang)（基线）** | 838.23 | 6,537 | 152,982.00 | 177,364 | 62 | 1.00× |
| 5 | simd-json (rust) | 835.98 | 6,519 | 153,393.35 | 1,028,337 | 1,878 | 1.00× |
| 6 | SpanJson (csharp) | 753.99 | 5,880 | 170,073.83 | 527,424 | N/A | 0.90× |
| 7 | sonic-rs (rust) | 735.51 | 5,736 | 174,346.94 | 319,209 | 2,121 | 0.88× |
| 8 | Utf8Json (csharp) | 625.08 | 4,875 | 205,149.18 | 538,152 | N/A | 0.75× |
| 9 | bytedance/sonic (golang) | 612.74 | 4,778 | 209,280.00 | 310,544 | 1,105 | 0.73× |
| 10 | STJ source-gen (csharp) | 514.39 | 4,011 | 249,292.62 | 622,480 | N/A | 0.61× |
| 11 | System.Text.Json (csharp) | 509.77 | 3,975 | 251,553.59 | 622,480 | N/A | 0.61× |
| 12 | go-faster/jx (golang) | 485.41 | 3,785 | 264,176.00 | 354,002 | 3,448 | 0.58× |
| 13 | goccy/go-json (golang) | 469.21 | 3,659 | 273,296.00 | 285,066 | 2,519 | 0.56× |
| 14 | mailru/easyjson (golang) | 371.88 | 2,900 | 344,825.00 | 271,249 | 2,506 | 0.44× |
| 15 | segmentio/encoding/json (golang) | 307.91 | 2,401 | 416,468.00 | 286,074 | 2,607 | 0.37× |
| 16 | json-iterator/go (golang) | 283.18 | 2,208 | 452,839.00 | 477,470 | 16,335 | 0.34× |
| 17 | encoding/json/v2 (golang) | 250.02 | 1,950 | 512,902.00 | 283,246 | 1,966 | 0.30× |
| 18 | Newtonsoft.Json (csharp) | 247.88 | 1,933 | 517,324.65 | 835,670 | N/A | 0.30× |
| 19 | francoispqt/gojay (golang) | 238.85 | 1,863 | 536,878.00 | 410,315 | 5,669 | 0.28× |
| 20 | encoding/json (golang) | 212.94 | 1,661 | 602,217.00 | 283,240 | 1,966 | 0.25× |
| 21 | Google.Protobuf (csharp) | 149.86 | 1,169 | 855,675.61 | 2,576,870 | N/A | 0.18× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### ValueTypes JSON encode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON encode MB/s 排行榜](charts/valuetypes_json_encode.svg)

![ValueTypes JSON encode ops/s 排行榜](charts/valuetypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 4,799.64 | 20,688,086 | 48.34 | 0 | 0 | 1.72× |
| 2 | **BaoHuLu (csharp)** | 3,336.40 | 14,381,017 | 69.54 | 0 | N/A | 1.20× |
| 3 | sonic-rs (rust) | 2,962.43 | 12,769,109 | 78.31 | 0 | 0 | 1.06× |
| 4 | **BaoHuLu (golang)（基线）** | 2,787.79 | 12,016,342 | 83.22 | 0 | 0 | 1.00× |
| 5 | goccy/go-json (golang) | 2,084.46 | 8,984,726 | 111.30 | 240 | 1 | 0.75× |
| 6 | SpanJson (csharp) | 1,765.96 | 7,611,885 | 131.37 | 0 | N/A | 0.63× |
| 7 | STJ source-gen (csharp) | 1,649.21 | 7,108,674 | 140.67 | 0 | N/A | 0.59× |
| 8 | segmentio/encoding/json (golang) | 1,644.22 | 7,087,172 | 141.10 | 240 | 1 | 0.59× |
| 9 | System.Text.Json (csharp) | 1,640.44 | 7,070,851 | 141.43 | 0 | N/A | 0.59× |
| 10 | Utf8Json (csharp) | 1,559.95 | 6,723,914 | 148.72 | 0 | N/A | 0.56× |
| 11 | simd-json (rust) | 1,356.57 | 5,847,304 | 171.02 | 0 | 0 | 0.49× |
| 12 | mailru/easyjson (golang) | 1,186.09 | 5,112,474 | 195.60 | 576 | 3 | 0.43× |
| 13 | go-faster/jx (golang) | 975.20 | 4,203,447 | 237.90 | 0 | 0 | 0.35× |
| 14 | bytedance/sonic (golang) | 861.81 | 3,714,710 | 269.20 | 260 | 2 | 0.31× |
| 15 | francoispqt/gojay (golang) | 685.98 | 2,956,830 | 338.20 | 0 | 0 | 0.25× |
| 16 | encoding/json/v2 (golang) | 623.32 | 2,686,728 | 372.20 | 352 | 2 | 0.22× |
| 17 | encoding/json (golang) | 616.69 | 2,658,161 | 376.20 | 352 | 2 | 0.22× |
| 18 | Newtonsoft.Json (csharp) | 615.70 | 2,653,895 | 376.80 | 824 | N/A | 0.22× |
| 19 | json-iterator/go (golang) | 365.01 | 1,573,317 | 635.60 | 240 | 1 | 0.13× |
| 20 | Google.Protobuf (csharp) | 297.77 | 1,283,471 | 779.14 | 584 | N/A | 0.11× |

### ValueTypes JSON decode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON decode MB/s 排行榜](charts/valuetypes_json_decode.svg)

![ValueTypes JSON decode ops/s 排行榜](charts/valuetypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 3,036.09 | 13,086,607 | 76.41 | 0 | 0 | 1.08× |
| 2 | **BaoHuLu (golang)（基线）** | 2,819.98 | 12,155,099 | 82.27 | 0 | 0 | 1.00× |
| 3 | simdjson v5.5.0 (c++) | 2,184.93 | 9,417,792 | 106.18 | N/A | N/A | 0.77× |
| 4 | **BaoHuLu (csharp)** | 2,003.12 | 8,634,130 | 115.82 | 0 | N/A | 0.71× |
| 5 | goccy/go-json (golang) | 1,864.95 | 8,038,585 | 124.40 | 0 | 0 | 0.66× |
| 6 | sonic-rs (rust) | 1,783.20 | 7,686,218 | 130.10 | 0 | 0 | 0.63× |
| 7 | simd-json (rust) | 1,525.39 | 6,574,968 | 152.09 | 1,368 | 1 | 0.54× |
| 8 | SpanJson (csharp) | 1,480.03 | 6,379,456 | 156.75 | 96 | N/A | 0.52× |
| 9 | segmentio/encoding/json (golang) | 1,192.19 | 5,138,746 | 194.60 | 0 | 0 | 0.42× |
| 10 | go-faster/jx (golang) | 1,101.61 | 4,748,338 | 210.60 | 0 | 0 | 0.39× |
| 11 | francoispqt/gojay (golang) | 972.75 | 4,192,872 | 238.50 | 240 | 1 | 0.34× |
| 12 | Utf8Json (csharp) | 861.99 | 3,715,486 | 269.14 | 96 | N/A | 0.31× |
| 13 | STJ source-gen (csharp) | 742.62 | 3,200,942 | 312.41 | 96 | N/A | 0.26× |
| 14 | System.Text.Json (csharp) | 739.50 | 3,187,486 | 313.73 | 96 | N/A | 0.26× |
| 15 | mailru/easyjson (golang) | 704.74 | 3,037,667 | 329.20 | 0 | 0 | 0.25× |
| 16 | bytedance/sonic (golang) | 633.53 | 2,730,748 | 366.20 | 413 | 3 | 0.22× |
| 17 | json-iterator/go (golang) | 435.27 | 1,876,173 | 533.00 | 208 | 14 | 0.15× |
| 18 | encoding/json/v2 (golang) | 404.82 | 1,744,896 | 573.10 | 0 | 0 | 0.14× |
| 19 | encoding/json (golang) | 350.67 | 1,511,487 | 661.60 | 0 | 0 | 0.12× |
| 20 | Newtonsoft.Json (csharp) | 239.90 | 1,034,051 | 967.07 | 6,120 | N/A | 0.09× |
| 21 | Google.Protobuf (csharp) | 178.89 | 771,060 | 1,296.92 | 6,360 | N/A | 0.06× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### AllTypes Protobuf encode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf encode MB/s 排行榜](charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf encode ops/s 排行榜](charts/alltypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 9,259.42 | 114,542 | 8,730.46 | 0 | 0 | 4.62× |
| 2 | **BaoHuLu (csharp)** | 2,529.76 | 31,294 | 31,955.24 | 0 | N/A | 1.26× |
| 3 | quick-protobuf (rust) | 2,258.67 | 27,940 | 35,790.58 | 0 | 0 | 1.13× |
| 4 | **BaoHuLu (golang)（基线）** | 2,006.03 | 24,815 | 40,298.00 | 0 | 0 | 1.00× |
| 5 | prost (rust) | 1,549.59 | 19,169 | 52,168.04 | 0 | 0 | 0.77× |
| 6 | planetscale/vtprotobuf (golang) | 1,136.58 | 14,060 | 71,125.00 | 0 | 0 | 0.57× |
| 7 | gogo/protobuf (golang) | 1,086.79 | 13,444 | 74,383.00 | 3,072 | 3 | 0.54× |
| 8 | protobuf-net (csharp) | 755.79 | 9,349 | 106,959.93 | 1,720 | N/A | 0.38× |
| 9 | cloudwego/fastpb (golang) | 751.85 | 9,301 | 107,520.00 | 0 | 0 | 0.37× |
| 10 | LightProto (csharp) | 718.92 | 8,893 | 112,444.74 | 4,520 | N/A | 0.36× |
| 11 | Google.Protobuf (csharp) | 707.39 | 8,751 | 114,277.38 | 2,288 | N/A | 0.35× |
| 12 | google.golang.org/protobuf (golang) | 264.02 | 3,266 | 306,183.00 | 130,897 | 16,364 | 0.13× |

### AllTypes Protobuf decode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf decode MB/s 排行榜](charts/alltypes_protobuf_decode.svg)

![AllTypes Protobuf decode ops/s 排行榜](charts/alltypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 2,242.85 | 27,745 | 36,042.95 | 0 | 0 | 1.97× |
| 2 | **BaoHuLu (golang)（基线）** | 1,135.76 | 14,050 | 71,176.00 | 129,805 | 62 | 1.00× |
| 3 | **BaoHuLu (csharp)** | 1,070.35 | 13,241 | 75,525.61 | 394,952 | N/A | 0.94× |
| 4 | LightProto (csharp) | 694.27 | 8,588 | 116,437.81 | 525,976 | N/A | 0.61× |
| 5 | quick-protobuf (rust) | 626.25 | 7,747 | 129,083.29 | 318,020 | 2,117 | 0.55× |
| 6 | gogo/protobuf (golang) | 589.91 | 7,297 | 137,037.00 | 283,849 | 2,506 | 0.52× |
| 7 | planetscale/vtprotobuf (golang) | 580.92 | 7,186 | 139,157.00 | 288,697 | 2,506 | 0.51× |
| 8 | prost (rust) | 517.22 | 6,398 | 156,296.68 | 328,221 | 2,423 | 0.46× |
| 9 | Google.Protobuf (csharp) | 476.87 | 5,899 | 169,520.88 | 810,288 | N/A | 0.42× |
| 10 | protobuf-net (csharp) | 468.80 | 5,799 | 172,439.41 | 523,816 | N/A | 0.41× |
| 11 | cloudwego/fastpb (golang) | 419.62 | 5,191 | 192,650.00 | 290,498 | 2,524 | 0.37× |
| 12 | google.golang.org/protobuf (golang) | 185.29 | 2,292 | 436,272.00 | 378,114 | 11,900 | 0.16× |

### ValueTypes Protobuf encode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf encode MB/s 排行榜](charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf encode ops/s 排行榜](charts/valuetypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 18,718.27 | 317,258,883 | 3.15 | 0 | 0 | 1.45× |
| 2 | **BaoHuLu (csharp)** | 18,713.70 | 317,181,350 | 3.15 | 0 | N/A | 1.45× |
| 3 | **BaoHuLu (golang)（基线）** | 12,893.36 | 218,531,469 | 4.58 | 0 | 0 | 1.00× |
| 4 | planetscale/vtprotobuf (golang) | 5,017.01 | 85,034,014 | 11.76 | 0 | 0 | 0.39× |
| 5 | gogo/protobuf (golang) | 4,987.32 | 84,530,854 | 11.83 | 0 | 0 | 0.39× |
| 6 | Google.Protobuf (csharp) | 3,733.17 | 63,274,034 | 15.80 | 0 | N/A | 0.29× |
| 7 | prost (rust) | 3,675.55 | 62,297,533 | 16.05 | 0 | 0 | 0.29× |
| 8 | LightProto (csharp) | 2,694.14 | 45,663,315 | 21.90 | 0 | N/A | 0.21× |
| 9 | quick-protobuf (rust) | 2,414.87 | 40,929,928 | 24.43 | 0 | 0 | 0.19× |
| 10 | cloudwego/fastpb (golang) | 1,601.09 | 27,137,042 | 36.85 | 0 | 0 | 0.12× |
| 11 | google.golang.org/protobuf (golang) | 819.90 | 13,896,609 | 71.96 | 0 | 0 | 0.06× |
| 12 | protobuf-net (csharp) | 686.80 | 11,640,600 | 85.91 | 0 | N/A | 0.05× |

### ValueTypes Protobuf decode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf decode MB/s 排行榜](charts/valuetypes_protobuf_decode.svg)

![ValueTypes Protobuf decode ops/s 排行榜](charts/valuetypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 5,338.88 | 90,489,548 | 11.05 | 0 | 0 | 1.81× |
| 2 | **BaoHuLu (csharp)** | 3,714.17 | 62,951,982 | 15.89 | 0 | N/A | 1.26× |
| 3 | gogo/protobuf (golang) | 3,299.78 | 55,928,412 | 17.88 | 0 | 0 | 1.12× |
| 4 | planetscale/vtprotobuf (golang) | 3,266.89 | 55,370,986 | 18.06 | 0 | 0 | 1.11× |
| 5 | **BaoHuLu (golang)（基线）** | 2,955.91 | 50,100,200 | 19.96 | 0 | 0 | 1.00× |
| 6 | quick-protobuf (rust) | 2,808.45 | 47,600,914 | 21.01 | 0 | 0 | 0.95× |
| 7 | prost (rust) | 2,292.24 | 38,851,548 | 25.74 | 0 | 0 | 0.78× |
| 8 | Google.Protobuf (csharp) | 1,608.65 | 27,265,274 | 36.68 | 104 | N/A | 0.54× |
| 9 | LightProto (csharp) | 1,453.54 | 24,636,263 | 40.59 | 96 | N/A | 0.49× |
| 10 | cloudwego/fastpb (golang) | 1,074.88 | 18,218,255 | 54.89 | 0 | 0 | 0.36× |
| 11 | google.golang.org/protobuf (golang) | 839.38 | 14,226,775 | 70.29 | 0 | 0 | 0.28× |
| 12 | protobuf-net (csharp) | 523.25 | 8,868,576 | 112.76 | 104 | N/A | 0.18× |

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
| BaoHuLu (csharp) | local workspace（`templates/csharp` + QiWa.Common 本地源码） | [baohulu_csharp.md](baohulu_csharp.md) | 生成代码：`ToJSON(ref RentedBuffer)` / `ToProtobuf(ref RentedBuffer)`（复用 buffer）/ `ReadonlyX.FromJSON(ReadOnlySpan<byte>)` / `FromProtobuf`，配合 `Reset()` 复用 |
| System.Text.Json (csharp) | .NET 10 内置（System.Text.Json 10.0） | [cs_system_text_json.md](cs_system_text_json.md) | `JsonSerializer.Serialize(Utf8JsonWriter, T, options)`（复用 writer + `ArrayBufferWriter`）/ `JsonSerializer.Deserialize<T>(ReadOnlySpan<byte>, options)` |
| System.Text.Json (source gen) (csharp) | .NET 10 内置（System.Text.Json 10.0 source generator） | [cs_system_text_json_sourcegen.md](cs_system_text_json_sourcegen.md) | 同反射版，传入 `BenchJsonContext.Default.JsonAllTypes` 等编译期生成的 `JsonTypeInfo<T>` |
| Newtonsoft.Json (csharp) | 13.0.4 | [cs_newtonsoft_json.md](cs_newtonsoft_json.md) | 缓存的 `JsonSerializer` + `JsonTextWriter`（UTF-8 `StreamWriter` / 复用 `MemoryStream`）/ `JsonTextReader`（UTF-8 `StreamReader`） |
| SpanJson (csharp) | 4.2.1 | [cs_spanjson.md](cs_spanjson.md) | `JsonSerializer.Generic.Utf8.SerializeToArrayPool<T, TResolver>`（池化 buffer，用后归还）/ `Deserialize<T, TResolver>(ReadOnlySpan<byte>)` |
| Utf8Json (csharp) | 1.3.7（2018 年后停止维护，仍可在 .NET 10 运行） | [cs_utf8json.md](cs_utf8json.md) | `JsonSerializer.SerializeUnsafe(T, resolver)`（返回内部线程静态 buffer 的切片）/ `Deserialize<T>(byte[], resolver)` |
| Google.Protobuf (csharp) | 3.37.1（Grpc.Tools 2.86.0 / protoc 生成） | [cs_google_protobuf.md](cs_google_protobuf.md) | Protobuf：`CalculateSize()` + `WriteTo(Span<byte>)`（复用 byte[]）/ `Parser.ParseFrom(ReadOnlySpan<byte>)`；JSON：`JsonFormatter.Format(msg, TextWriter)`（UTF-8 `StreamWriter`）/ `JsonParser.Parse<T>(TextReader)` |
| protobuf-net (csharp) | 3.4.68（protobuf-net.BuildTools 3.3.8 生成） | [cs_protobuf_net.md](cs_protobuf_net.md) | `Serializer.Serialize(Stream, T)`（复用 `MemoryStream`）/ `Serializer.Deserialize<T>(ReadOnlySpan<byte>)` |
| LightProto (csharp) | 1.4.1（lightproto-gen 0.3.0 生成） | [cs_lightproto.md](cs_lightproto.md) | `Serializer.Serialize(IBufferWriter<byte>, T)`（复用 `ArrayBufferWriter`）/ `Serializer.Deserialize<T>(ReadOnlySpan<byte>)` |

## 结论

- **AllTypes JSON encode**：第一名 BaoHuLu (rust)（3,945.75 MB/s），BaoHuLu (golang) 第 3/20（1,695.21 MB/s，为第一名的 0.43×）；BaoHuLu (csharp) 第 4。
- **AllTypes JSON decode**：第一名 BaoHuLu (rust)（1,849.28 MB/s），BaoHuLu (golang) 第 4/21（838.23 MB/s，为第一名的 0.45×）；BaoHuLu (csharp) 第 3。
- **ValueTypes JSON encode**：第一名 BaoHuLu (rust)（4,799.64 MB/s），BaoHuLu (golang) 第 4/20（2,787.79 MB/s，为第一名的 0.58×）；BaoHuLu (csharp) 第 2。
- **ValueTypes JSON decode**：第一名 BaoHuLu (rust)（3,036.09 MB/s），BaoHuLu (golang) 第 2/21（2,819.98 MB/s，为第一名的 0.93×）；BaoHuLu (csharp) 第 4。
- **AllTypes Protobuf encode**：第一名 BaoHuLu (rust)（9,259.42 MB/s），BaoHuLu (golang) 第 4/12（2,006.03 MB/s，为第一名的 0.22×）；BaoHuLu (csharp) 第 2。
- **AllTypes Protobuf decode**：第一名 BaoHuLu (rust)（2,242.85 MB/s），BaoHuLu (golang) 第 2/12（1,135.76 MB/s，为第一名的 0.51×）；BaoHuLu (csharp) 第 3。
- **ValueTypes Protobuf encode**：第一名 BaoHuLu (rust)（18,718.27 MB/s；与第 2 名 BaoHuLu (csharp) 只差 0.02%，属于测量误差范围内的并列），BaoHuLu (golang) 第 3/12（12,893.36 MB/s，为第一名的 0.69×）；BaoHuLu (csharp) 第 2。
- **ValueTypes Protobuf decode**：第一名 BaoHuLu (rust)（5,338.88 MB/s），BaoHuLu (golang) 第 5/12（2,955.91 MB/s，为第一名的 0.55×）；BaoHuLu (csharp) 第 2。

- **JSON encode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、sonic-rs (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **JSON decode 超过 BaoHuLu (golang) 的库**：simdjson v5.5.0 (c++)、BaoHuLu (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **Protobuf encode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、quick-protobuf (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **Protobuf decode 超过 BaoHuLu (golang) 的库**：planetscale/vtprotobuf (golang)、gogo/protobuf (golang)、BaoHuLu (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。

- **AllTypes Protobuf decode 的分配优势**：BaoHuLu (golang) 为 62 allocs/op，对比 google.golang.org/protobuf (golang) 11,900、planetscale/vtprotobuf (golang) 2,506、cloudwego/fastpb (golang) 2,524、gogo/protobuf (golang) 2,506、BaoHuLu (rust) 0、prost (rust) 2,423、quick-protobuf (rust) 2,117；这来自 `Readonly*` + `Reset()` 对 map/slice 容量的复用（字符串 arena 在 `Reset()` 后重建）。
- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。
- **Rust 库对比**：JSON 方面，sonic-rs 的 AllTypes 编码为 BaoHuLu 的 1.26×、ValueTypes 编码为 1.06×；AllTypes 解码 simd-json 为 BaoHuLu 的 1.00×、sonic-rs 为 0.88×，ValueTypes 解码 sonic-rs 为 0.63×、simd-json 为 0.54×（BaoHuLu 的 JSON 解码用单遍读取器 `jsonscan`），但 AllTypes 解码要 1,878～2,121 allocs/op（BaoHuLu 62）。Protobuf 方面，quick-protobuf 的 AllTypes 编码为 BaoHuLu 的 1.13×、prost 为 0.77×；其余 3 个 Protobuf 维度 BaoHuLu 领先：ValueTypes 编码 4.6 ns/op（prost 16.1、quick-protobuf 24.4），AllTypes 解码 71,176.0 ns/op（quick-protobuf 129,083.3、prost 156,296.7；即使是零拷贝 `Cow` 版本 115,472.2、hashbrown 版本 98,992.7 ns/op 也仍落后）。这与 BaoHuLu `Readonly*` + `Reset()` 复用 map/slice 容量的 设计一致（62 allocs/op），而 Rust 库在“每次新建对象”的口径下要逐条分配。Rust 编码领先的主因是 map 迭代：2026-12-26 Apple M5 拆解实验中，遍历一个 map entry Go 需要 4.24 ns（每个元素一次非内联的 `runtime.mapIterNext`），Rust 只要 0.51 ns；2026-12-31 的 profile 中 BaoHuLu AllTypes Protobuf 编码（约 40 µs）61% 的时间花在 map 迭代上，写字节约 15 µs，已少于 quick-protobuf（≈30 µs），而 quick-protobuf 遍历 map 的次数反而多 1.8 倍。JSON 编码的 profile 中 map 迭代也约占 BaoHuLu 的 21%。剩下可做的是减少 map 遍历次数：`next`/`children` 这类含 map 的嵌套消息仍先 `ProtobufSize()` 再写入（约占 28%），改为先预留长度前缀、写完后回填即可省掉第二遍。

完整原始结果见 [results.json](results.json)，原始 `go test` / native / Rust / BenchmarkDotNet 输出见 [`raw/`](raw/)。
