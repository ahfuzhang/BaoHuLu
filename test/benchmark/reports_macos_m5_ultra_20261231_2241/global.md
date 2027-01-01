# BaoHuLu 序列化/反序列化性能对比报告

本报告把 BaoHuLu 的 3 个实现（BaoHuLu (golang)、BaoHuLu (rust)、BaoHuLu (csharp)）与其它 JSON/protobuf 库放在一起比较，共 29 个库（golang 14 个、rust 5 个、csharp 9 个、c++ 1 个），覆盖 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode，共 8 个核心维度。所有代码位于 [`test/benchmark/`](..)。

**库名后的括号是实现语言**（golang / rust / csharp / c++）。所有比值都以 **BaoHuLu (golang)** 为基线；正文中不带语言后缀的“BaoHuLu”也指 golang 版。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-31T23:05:24+08:00 |
| 操作系统 | Darwin 27.2.0 |
| 架构 | arm64 |
| CPU | Apple M5 Ultra (36 logical CPUs) |
| P/E 核 | P 核（perflevel0 / Super）: 12 核；E 核（perflevel1 / Performance）: 24 核 |
| CPU 绑定 | taskpolicy -t 0 -l 0 (P-core QoS) + GOMAXPROCS=12 |
| 报告目录 | `test/benchmark/reports_macos_m5_ultra_20261231_2241` |
| Go | go version go1.27.5 darwin/arm64 (darwin/arm64) |
| C++ 编译器 | Apple clang version 21.0.0 (clang-2100.4.1.1) |
| Rust | rustc 1.100.1 (20ddd0171 2026-11-25)；`RUSTFLAGS=-C target-cpu=native`；release + `lto="fat"` + `codegen-units=1`；crates（Cargo.lock）：hashbrown 0.17.2、pb-rs 0.10.0、prost 0.14.6、prost-build 0.14.6、quick-protobuf 0.8.1、serde 1.0.230、simd-json 0.19.0、sonic-rs 0.5.12 |
| .NET | .NET 10.0.16 (10.0.16, 10.0.1626.57010)（RyuJIT）；SDK 10.0.405；BenchmarkDotNet 0.15.8；Release；job：launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms |
| 系统负载 | loadavg（1/5/15 分钟）开始 `1.64 1.80 2.04`，结束 `1.36 1.40 1.52`；机器为多用户共享，未绑定的其它进程不受限制 |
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
| AllTypes JSON encode | 1,692.61 MB/s（第 3/20） | **4,034.86 MB/s（第 1/20，2.38×）** | 1,424.95 MB/s（第 4/20，0.84×） |
| AllTypes JSON decode | 833.77 MB/s（第 4/21） | **1,851.38 MB/s（第 1/21，2.22×）** | 1,061.00 MB/s（第 3/21，1.27×） |
| ValueTypes JSON encode | 2,953.53 MB/s（第 3/20） | **4,990.96 MB/s（第 1/20，1.69×）** | 3,268.18 MB/s（第 2/20，1.11×） |
| ValueTypes JSON decode | 2,820.67 MB/s（第 2/21） | **3,034.35 MB/s（第 1/21，1.08×）** | 2,004.21 MB/s（第 4/21，0.71×） |
| AllTypes Protobuf encode | 2,004.14 MB/s（第 4/12） | **9,249.97 MB/s（第 1/12，4.62×）** | 2,283.76 MB/s（第 2/12，1.14×） |
| AllTypes Protobuf decode | 1,155.44 MB/s（第 2/12） | **2,247.76 MB/s（第 1/12，1.95×）** | 1,069.94 MB/s（第 3/12，0.93×） |
| ValueTypes Protobuf encode | 12,887.72 MB/s（第 2/12） | **18,611.99 MB/s（第 1/12，1.44×）** | 9,619.38 MB/s（第 3/12，0.75×） |
| ValueTypes Protobuf decode | 3,951.77 MB/s（第 2/12） | **5,518.14 MB/s（第 1/12，1.40×）** | 3,669.18 MB/s（第 3/12，0.93×） |

每次操作的耗时 · B/op · allocs/op（.NET 不提供分配次数，记为 N/A）：

| 维度 | BaoHuLu (golang) | BaoHuLu (rust) | BaoHuLu (csharp) |
|---|---:|---:|---:|
| AllTypes JSON encode | 75.76 µs · 0 B · 0 | 31.78 µs · 0 B · 0 | 89.99 µs · 0 B · N/A |
| AllTypes JSON decode | 153.80 µs · 177,364 B · 62 | 69.26 µs · 0 B · 0 | 120.86 µs · 370,040 B · N/A |
| ValueTypes JSON encode | 78.55 ns · 0 B · 0 | 46.48 ns · 0 B · 0 | 70.99 ns · 0 B · N/A |
| ValueTypes JSON decode | 82.25 ns · 0 B · 0 | 76.46 ns · 0 B · 0 | 115.76 ns · 0 B · N/A |
| AllTypes Protobuf encode | 40.34 µs · 0 B · 0 | 8.74 µs · 0 B · 0 | 35.40 µs · 0 B · N/A |
| AllTypes Protobuf decode | 69.96 µs · 129,805 B · 62 | 35.96 µs · 0 B · 0 | 75.55 µs · 394,956 B · N/A |
| ValueTypes Protobuf encode | 4.58 ns · 0 B · 0 | 3.17 ns · 0 B · 0 | 6.13 ns · 0 B · N/A |
| ValueTypes Protobuf decode | 14.93 ns · 0 B · 0 | 10.69 ns · 0 B · 0 | 16.08 ns · 0 B · N/A |

- **BaoHuLu (golang)**：在全部库中排第 1 的维度 0/8 个。
- **BaoHuLu (rust)**：在全部库中排第 1 的维度 8/8 个（其中 AllTypes JSON decode：与第 2 名 simdjson v5.5.0 (c++) 只差 0.17%，属于测量误差范围内的并列）；相对 golang 版：8 个维度更快。
- **BaoHuLu (csharp)**：在全部库中排第 1 的维度 0/8 个；相对 golang 版：3 个维度更快，5 个维度更慢（AllTypes JSON encode 0.84×、ValueTypes JSON decode 0.71×、AllTypes Protobuf decode 0.93×、ValueTypes Protobuf encode 0.75×、ValueTypes Protobuf decode 0.93×）。

慢于 golang 版的维度：

- **BaoHuLu (csharp) · AllTypes JSON encode**（0.84×）：C# 版把 64 位整数写成带引号的字符串，AllTypes 输出 131,294 字节（比 canonical 多 3,060 字节，MB/s 仍按 canonical 计算）；其余写法与 Go 版相同（逐字段追加到复用 buffer）。
- **BaoHuLu (csharp) · ValueTypes JSON decode**（0.71×）：两者都是单遍读取、0 B/op。差别在字段名匹配：Go 版按 ToJSON 顺序预测下一个字段名，两次 8 字节比较即可确认，不扫描 key；C# 版 `NextMember` 先扫出成员名，再依次与各字段名 `SequenceEqual`（第 k 个字段要比较 k 次）。
- **BaoHuLu (csharp) · AllTypes Protobuf decode**（0.93×）：C# 版每个字符串/bytes 单独分配，`Reset()` 丢弃嵌套 wrapper，每次分配 395 KB；Go 版字符串集中分配在 arena 中（130 KB，62 allocs/op）。
- **BaoHuLu (csharp) · ValueTypes Protobuf encode**（0.75×）：两者都按最大长度一次预留后写入 14 个标量；Go 版的写入全部使用无边界检查的 `PutVarintNoCheck` / `PutFixed*NoCheck`。

rust / csharp 版快于 golang 版的维度及原因见下一节；各实现的完整结果和附录见 [baohulu.md](baohulu.md)、[baohulu_rust.md](baohulu_rust.md)、[baohulu_csharp.md](baohulu_csharp.md)。

## 超过 BaoHuLu (golang) 的库及原因

### simdjson (c++)

- **AllTypes JSON decode**：本库 1,848.19 MB/s，BaoHuLu (golang) 833.77 MB/s，快 **2.22×**。
  - C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近（ValueTypes 上 on-demand 更快）。

### BaoHuLu (rust)

- **AllTypes JSON encode**：本库 4,034.86 MB/s，BaoHuLu (golang) 1,692.61 MB/s，快 **2.38×**。
  - 与 Go 版同样逐字段追加到复用 buffer，但：map 迭代被内联为 hashbrown 按控制字节组的位掩码扫描（Go 每个元素一次非内联的 `runtime.mapIterNext`，约占 Go `ToJSON` 的 21%）；整数格式化内联为两位查表；对象成员一律先写逗号、闭合时把第一个逗号改成 `{`，省去每个字段的“是否第一个成员”判断；写游标在整个函数内保存在寄存器中。
- **AllTypes JSON decode**：本库 1,851.38 MB/s，BaoHuLu (golang) 833.77 MB/s，快 **2.22×**。
  - 流式解析，不建 AST（Go 版同样单遍读取，用 `jsonscan`）；字段名按 8/4/2 字节字比较；字符串借用输入，只有含转义的字符串和 base64 bytes 才需要 owned 缓冲区，而 `reset()` 会把这些缓冲区还给每线程池供下次解码复用；`reset()` 同时保留 map 容量和嵌套 message 的容器，因此复用对象时为 0 allocs/op。
- **ValueTypes JSON encode**：本库 4,990.96 MB/s，BaoHuLu (golang) 2,953.53 MB/s，快 **1.69×**。
  - 14 个标量字段：整数两位查表格式化、浮点数用 ryu 最短表示（与 Go 输出逐字节一致），成员先写逗号最后回填 `{`，写游标在寄存器中，没有任何函数调用开销。
- **ValueTypes JSON decode**：本库 3,034.35 MB/s，BaoHuLu (golang) 2,820.67 MB/s，快 **1.08×**。
  - 单遍流式扫描直接写字段：读取器只有两个指针、整个循环在寄存器中；字段名字比较；整数逐位累加、浮点数走 Clinger 快速路径（尾数 < 2^53 且 |指数| ≤ 22 时一次乘/除即为正确舍入结果）。Go 版（`jsonscan`）同样单遍读取，并按 ToJSON 顺序预测字段名；差别在调用方式：Go 版每个成员调用一次非内联的 `Next` 和一个泛型 helper，游标经 `*Decoder` 在内存中读写。
- **AllTypes Protobuf encode**：本库 9,249.97 MB/s，BaoHuLu (golang) 2,004.14 MB/s，快 **4.62×**。
  - 单遍正向写入：map entry 与嵌套 message 的长度前缀先占 1 字节、写完回填（≥128 字节时整体后移一次），不需要先 `ProtobufSize()` 再写入的两遍遍历（Go 版 2026-12-31 起只对 ValueTypes 这类定长标量 message 单遍写入、回填长度，`next`/`children` 仍是两遍）；tag 在编译期算出、一次写入；标量 map entry 的长度前缀永远是 1 字节，整条 entry 只做一次容量检查；hashbrown 迭代内联。
- **AllTypes Protobuf decode**：本库 2,247.76 MB/s，BaoHuLu (golang) 1,155.44 MB/s，快 **1.95×**。
  - 字符串和 bytes 零拷贝借用输入（Go 版要复制进 arena）；`reset()` 复用 map 容量和嵌套 message（`next`、`children` 值）的对象池；map 首次填充前数出紧邻的同字段 entry 个数一次性 reserve；tag 和 varint 的 1~2 字节快速路径内联，读取器在寄存器中。
- **ValueTypes Protobuf encode**：本库 18,611.99 MB/s，BaoHuLu (golang) 12,887.72 MB/s，快 **1.44×**。
  - 与 Go 版同形：`to_protobuf` 是每个 message 一个非内联函数（`pb::encode` 内联生成的 `write_fields`），游标是局部变量；14 个标量字段合成一组，最大编码长度在编译期由各 codec 求和，只做一次容量检查，随后无检查写入。比 Go 版快在 store 次数：小于 128 的 varint、fixed32/float 与 tag 合成一次 store，14 个字段约 28 次 store 减到 17 次；Go 版每个字段 tag 与值分开写。（2026-12-26 之前 rust 版为 7.4 ns、慢于 Go 版：`pb::encode` 以 `&mut Writer` 调用非内联的 `write_pb`，4 个字的游标每次经内存传递；`Writer::new` 把 buffer 基址与长度合成一条 `ldp`，读到 `buf.clear()` 刚写入的长度，store-to-load forwarding 失败。现在先 `reserve` 再单独读取基址。）
- **ValueTypes Protobuf decode**：本库 5,518.14 MB/s，BaoHuLu (golang) 3,951.77 MB/s，快 **1.40×**。
  - 按完整 tag 值（字段号 + wire type）一次 match 分派为跳转表，varint 单字节快速路径内联，读取器两个指针始终在寄存器中；Go 版每字段还要额外检查 wire type。

### sonic-rs (rust)

- **AllTypes JSON encode**：本库 2,140.46 MB/s，BaoHuLu (golang) 1,692.61 MB/s，快 **1.26×**。
  - Apple M5（darwin/arm64）上的 CPU profile：BaoHuLu `AllTypes.ToJSON` 约 21% 时间在 Go 运行时 map 迭代（`runtime.mapIterNext`，每个元素一次非内联调用），约 25% 在 `strconv.AppendInt/AppendUint`（10 个整数 key map 的 key 和值），约 17% 在逐字节查表转义的 `utils.EncodeJSONString`。sonic-rs 的 serde 派生代码按具体类型单态化，`HashMap` 迭代和 itoa 整数格式化都内联进序列化代码，profile 热点只剩 SIMD 字符串转义（`serialize_str`）和 memcpy；输出用 `reserve_with` 预留后裸指针写入复用 buffer，0 allocs/op。

### quick-protobuf (rust)

- **AllTypes Protobuf encode**：本库 2,270.58 MB/s，BaoHuLu (golang) 2,004.14 MB/s，快 **1.13×**。
  - 两者做的是同一类工作（每个 map entry 都写 tag、长度、key、value），而且 quick-protobuf 做得更多：`get_size()` 先算整棵树，写 `next`/`children` 时 `Writer::write_message` 又各算一次，每次编码共遍历 map entry 12,726 次，BaoHuLu 只需 7,070 次（顶层 1 次，`next`、`children[0]` 各 2 次）。2026-12-26 在 Apple M5 上的拆解实验：只遍历一遍全部 4,243 个 map entry、不编码，Go 需要 18.0 µs（4.24 ns/entry，`for range` 每个元素一次非内联的 `runtime.mapIterNext` 调用），Rust 只要 2.18 µs（0.51 ns/entry，hashbrown 迭代器内联为按控制字节组的位掩码扫描）。按访问次数折算，map 迭代在 BaoHuLu 中约占 25~30 µs（2026-12-31 Apple M5 Ultra profile：约 61%），在 quick-protobuf 中约 6.5 µs。2026-12-31 起 BaoHuLu 写字节的部分（tag 在生成时展开为字节常量、`AppendVarint` 的 1 字节快路径内联、ValueTypes 这类定长标量 message 单遍写入后回填长度）降到约 15 µs，已少于 quick-protobuf 的约 30 µs；剩下的差距全部来自 Go 的 map 迭代开销，而不是 quick-protobuf 少做了工作。（整棵树的 size 计算：quick-protobuf `get_size()` 4.45 µs，BaoHuLu `ProtobufSize()` 20.0 µs，差别同样主要来自 map 迭代。）

### BaoHuLu (csharp)

- **AllTypes JSON decode**：本库 1,061.00 MB/s，BaoHuLu (golang) 833.77 MB/s，快 **1.27×**。
  - 单遍流式读取、直接写字段，不建 AST（Go 版同样单遍读取，用 `jsonscan`）；成员名按长度 + 字比较；数字直接在 UTF-8 字节上解析；map/list 由泛型 helper 读取（JIT 特化后内联）；短 ASCII 字符串（map key 等）经每线程缓存复用同一个 string 实例。代价是分配更多：370 KB/op，Go 版 177 KB/op。
- **ValueTypes JSON encode**：本库 3,268.18 MB/s，BaoHuLu (golang) 2,953.53 MB/s，快 **1.11×**。
- **AllTypes Protobuf encode**：本库 2,283.76 MB/s，BaoHuLu (golang) 2,004.14 MB/s，快 **1.14×**。
  - 与 Go 版算法基本相同（`next`/`children` 先算 `ProtobufSize()` 再写入；Go 版 2026-12-31 起对 ValueTypes 这类定长标量 message 改为单遍写入、回填长度，C# 版仍先算大小），差别在 map 遍历：Go 每个元素一次非内联的 `runtime.mapIterNext`（2026-12-26 Apple M5 实测 4.24 ns/entry；2026-12-31 profile 中约占 Go 版 AllTypes protobuf 编码 61% 时间），而 .NET `Dictionary` 的 struct 枚举器是对内部 entries 数组的顺序扫描，可被 JIT 内联。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON encode MB/s 排行榜](charts/alltypes_json_encode.svg)

![AllTypes JSON encode ops/s 排行榜](charts/alltypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 4,034.86 | 31,465 | 31,781.51 | 0 | 0 | 2.38× |
| 2 | sonic-rs (rust) | 2,140.46 | 16,692 | 59,909.65 | 0 | 0 | 1.26× |
| 3 | **BaoHuLu (golang)（基线）** | 1,692.61 | 13,199 | 75,761.00 | 0 | 0 | 1.00× |
| 4 | **BaoHuLu (csharp)** | 1,424.95 | 11,112 | 89,991.82 | 0 | N/A | 0.84× |
| 5 | STJ source-gen (csharp) | 1,322.69 | 10,315 | 96,949.37 | 312 | N/A | 0.78× |
| 6 | simd-json (rust) | 1,322.02 | 10,309 | 96,998.45 | 0 | 0 | 0.78× |
| 7 | System.Text.Json (csharp) | 1,303.81 | 10,167 | 98,353.00 | 312 | N/A | 0.77× |
| 8 | mailru/easyjson (golang) | 1,168.48 | 9,112 | 109,744.00 | 1,190 | 13 | 0.69× |
| 9 | Utf8Json (csharp) | 977.85 | 7,626 | 131,138.57 | 141,894 | N/A | 0.58× |
| 10 | SpanJson (csharp) | 969.93 | 7,564 | 132,208.93 | 2,120 | N/A | 0.57× |
| 11 | go-faster/jx (golang) | 748.25 | 5,835 | 171,379.00 | 0 | 0 | 0.44× |
| 12 | francoispqt/gojay (golang) | 631.81 | 4,927 | 202,963.00 | 0 | 0 | 0.37× |
| 13 | bytedance/sonic (golang) | 626.72 | 4,887 | 204,610.00 | 137,172 | 46 | 0.37× |
| 14 | encoding/json/v2 (golang) | 545.69 | 4,255 | 234,996.00 | 132,806 | 89 | 0.32× |
| 15 | Newtonsoft.Json (csharp) | 505.05 | 3,938 | 253,904.93 | 293,712 | N/A | 0.30× |
| 16 | json-iterator/go (golang) | 436.82 | 3,406 | 293,564.00 | 151,286 | 269 | 0.26× |
| 17 | goccy/go-json (golang) | 411.71 | 3,211 | 311,467.00 | 132,553 | 2 | 0.24× |
| 18 | Google.Protobuf (csharp) | 281.37 | 2,194 | 455,747.66 | 503,560 | N/A | 0.17× |
| 19 | encoding/json (golang) | 231.17 | 1,803 | 554,716.00 | 428,274 | 3,878 | 0.14× |
| 20 | segmentio/encoding/json (golang) | 218.61 | 1,705 | 586,581.00 | 308,320 | 8,354 | 0.13× |

### AllTypes JSON decode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON decode MB/s 排行榜](charts/alltypes_json_decode.svg)

![AllTypes JSON decode ops/s 排行榜](charts/alltypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 1,851.38 | 14,437 | 69,264.12 | 0 | 0 | 2.22× |
| 2 | simdjson v5.5.0 (c++) | 1,848.19 | 14,413 | 69,383.38 | N/A | N/A | 2.22× |
| 3 | **BaoHuLu (csharp)** | 1,061.00 | 8,274 | 120,861.89 | 370,040 | N/A | 1.27× |
| 4 | **BaoHuLu (golang)（基线）** | 833.77 | 6,502 | 153,801.00 | 177,364 | 62 | 1.00× |
| 5 | simd-json (rust) | 828.80 | 6,463 | 154,721.79 | 1,028,337 | 1,878 | 0.99× |
| 6 | SpanJson (csharp) | 753.32 | 5,875 | 170,224.43 | 527,424 | N/A | 0.90× |
| 7 | sonic-rs (rust) | 735.57 | 5,736 | 174,332.09 | 319,209 | 2,121 | 0.88× |
| 8 | Utf8Json (csharp) | 638.11 | 4,976 | 200,959.21 | 538,152 | N/A | 0.77× |
| 9 | bytedance/sonic (golang) | 605.75 | 4,724 | 211,693.00 | 310,647 | 1,105 | 0.73× |
| 10 | System.Text.Json (csharp) | 510.65 | 3,982 | 251,118.71 | 622,480 | N/A | 0.61× |
| 11 | STJ source-gen (csharp) | 508.67 | 3,967 | 252,098.14 | 622,480 | N/A | 0.61× |
| 12 | go-faster/jx (golang) | 482.49 | 3,763 | 265,775.00 | 354,003 | 3,448 | 0.58× |
| 13 | goccy/go-json (golang) | 466.38 | 3,637 | 274,954.00 | 285,077 | 2,519 | 0.56× |
| 14 | mailru/easyjson (golang) | 373.42 | 2,912 | 343,404.00 | 271,250 | 2,506 | 0.45× |
| 15 | segmentio/encoding/json (golang) | 306.97 | 2,394 | 417,740.00 | 286,074 | 2,607 | 0.37× |
| 16 | json-iterator/go (golang) | 281.21 | 2,193 | 456,012.00 | 477,470 | 16,335 | 0.34× |
| 17 | encoding/json/v2 (golang) | 255.47 | 1,992 | 501,949.00 | 283,246 | 1,966 | 0.31× |
| 18 | Newtonsoft.Json (csharp) | 249.93 | 1,949 | 513,070.56 | 835,670 | N/A | 0.30× |
| 19 | francoispqt/gojay (golang) | 237.57 | 1,853 | 539,771.00 | 410,315 | 5,669 | 0.28× |
| 20 | encoding/json (golang) | 211.85 | 1,652 | 605,319.00 | 283,244 | 1,966 | 0.25× |
| 21 | Google.Protobuf (csharp) | 149.90 | 1,169 | 855,465.11 | 2,576,870 | N/A | 0.18× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### ValueTypes JSON encode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON encode MB/s 排行榜](charts/valuetypes_json_encode.svg)

![ValueTypes JSON encode ops/s 排行榜](charts/valuetypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 4,990.96 | 21,512,779 | 46.48 | 0 | 0 | 1.69× |
| 2 | **BaoHuLu (csharp)** | 3,268.18 | 14,086,997 | 70.99 | 0 | N/A | 1.11× |
| 3 | **BaoHuLu (golang)（基线）** | 2,953.53 | 12,730,745 | 78.55 | 0 | 0 | 1.00× |
| 4 | sonic-rs (rust) | 2,950.38 | 12,717,145 | 78.63 | 0 | 0 | 1.00× |
| 5 | goccy/go-json (golang) | 2,033.30 | 8,764,242 | 114.10 | 240 | 1 | 0.69× |
| 6 | SpanJson (csharp) | 1,763.11 | 7,599,615 | 131.59 | 0 | N/A | 0.60× |
| 7 | System.Text.Json (csharp) | 1,644.31 | 7,087,522 | 141.09 | 0 | N/A | 0.56× |
| 8 | STJ source-gen (csharp) | 1,639.42 | 7,066,449 | 141.51 | 0 | N/A | 0.56× |
| 9 | segmentio/encoding/json (golang) | 1,602.21 | 6,906,077 | 144.80 | 240 | 1 | 0.54× |
| 10 | Utf8Json (csharp) | 1,567.24 | 6,755,332 | 148.03 | 0 | N/A | 0.53× |
| 11 | simd-json (rust) | 1,414.31 | 6,096,148 | 164.04 | 0 | 0 | 0.48× |
| 12 | mailru/easyjson (golang) | 1,175.87 | 5,068,424 | 197.30 | 576 | 3 | 0.40× |
| 13 | go-faster/jx (golang) | 944.24 | 4,070,004 | 245.70 | 0 | 0 | 0.32× |
| 14 | bytedance/sonic (golang) | 854.20 | 3,681,885 | 271.60 | 260 | 2 | 0.29× |
| 15 | francoispqt/gojay (golang) | 689.66 | 2,972,652 | 336.40 | 0 | 0 | 0.23× |
| 16 | encoding/json/v2 (golang) | 640.00 | 2,758,621 | 362.50 | 352 | 2 | 0.22× |
| 17 | encoding/json (golang) | 618.67 | 2,666,667 | 375.00 | 352 | 2 | 0.21× |
| 18 | Newtonsoft.Json (csharp) | 616.53 | 2,657,468 | 376.30 | 824 | N/A | 0.21× |
| 19 | json-iterator/go (golang) | 363.58 | 1,567,152 | 638.10 | 240 | 1 | 0.12× |
| 20 | Google.Protobuf (csharp) | 296.05 | 1,276,068 | 783.66 | 584 | N/A | 0.10× |

### ValueTypes JSON decode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON decode MB/s 排行榜](charts/valuetypes_json_decode.svg)

![ValueTypes JSON decode ops/s 排行榜](charts/valuetypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 3,034.35 | 13,079,076 | 76.46 | 0 | 0 | 1.08× |
| 2 | **BaoHuLu (golang)（基线）** | 2,820.67 | 12,158,055 | 82.25 | 0 | 0 | 1.00× |
| 3 | simdjson v5.5.0 (c++) | 2,178.02 | 9,387,997 | 106.52 | N/A | N/A | 0.77× |
| 4 | **BaoHuLu (csharp)** | 2,004.21 | 8,638,837 | 115.76 | 0 | N/A | 0.71× |
| 5 | sonic-rs (rust) | 1,838.77 | 7,925,752 | 126.17 | 0 | 0 | 0.65× |
| 6 | goccy/go-json (golang) | 1,838.35 | 7,923,930 | 126.20 | 0 | 0 | 0.65× |
| 7 | simd-json (rust) | 1,513.00 | 6,521,541 | 153.34 | 1,368 | 1 | 0.54× |
| 8 | SpanJson (csharp) | 1,480.69 | 6,382,300 | 156.68 | 96 | N/A | 0.52× |
| 9 | segmentio/encoding/json (golang) | 1,191.58 | 5,136,107 | 194.70 | 0 | 0 | 0.42× |
| 10 | go-faster/jx (golang) | 1,093.82 | 4,714,757 | 212.10 | 0 | 0 | 0.39× |
| 11 | francoispqt/gojay (golang) | 926.15 | 3,992,016 | 250.50 | 240 | 1 | 0.33× |
| 12 | Utf8Json (csharp) | 891.13 | 3,841,063 | 260.34 | 96 | N/A | 0.32× |
| 13 | System.Text.Json (csharp) | 744.10 | 3,207,308 | 311.79 | 96 | N/A | 0.26× |
| 14 | STJ source-gen (csharp) | 741.57 | 3,196,421 | 312.85 | 96 | N/A | 0.26× |
| 15 | mailru/easyjson (golang) | 718.93 | 3,098,853 | 322.70 | 0 | 0 | 0.25× |
| 16 | bytedance/sonic (golang) | 634.75 | 2,735,978 | 365.50 | 417 | 3 | 0.23× |
| 17 | encoding/json/v2 (golang) | 438.73 | 1,891,074 | 528.80 | 0 | 0 | 0.16× |
| 18 | json-iterator/go (golang) | 433.81 | 1,869,858 | 534.80 | 208 | 14 | 0.15× |
| 19 | encoding/json (golang) | 360.53 | 1,554,002 | 643.50 | 0 | 0 | 0.13× |
| 20 | Newtonsoft.Json (csharp) | 240.81 | 1,037,976 | 963.41 | 6,120 | N/A | 0.09× |
| 21 | Google.Protobuf (csharp) | 176.36 | 760,153 | 1,315.53 | 6,360 | N/A | 0.06× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### AllTypes Protobuf encode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf encode MB/s 排行榜](charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf encode ops/s 排行榜](charts/alltypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 9,249.97 | 114,425 | 8,739.38 | 0 | 0 | 4.62× |
| 2 | **BaoHuLu (csharp)** | 2,283.76 | 28,251 | 35,397.26 | 0 | N/A | 1.14× |
| 3 | quick-protobuf (rust) | 2,270.58 | 28,088 | 35,602.73 | 0 | 0 | 1.13× |
| 4 | **BaoHuLu (golang)（基线）** | 2,004.14 | 24,792 | 40,336.00 | 0 | 0 | 1.00× |
| 5 | prost (rust) | 1,368.71 | 16,931 | 59,062.15 | 0 | 0 | 0.68× |
| 6 | planetscale/vtprotobuf (golang) | 1,129.83 | 13,976 | 71,550.00 | 0 | 0 | 0.56× |
| 7 | gogo/protobuf (golang) | 1,060.56 | 13,119 | 76,223.00 | 3,072 | 3 | 0.53× |
| 8 | protobuf-net (csharp) | 757.29 | 9,368 | 106,747.25 | 1,720 | N/A | 0.38× |
| 9 | LightProto (csharp) | 748.80 | 9,263 | 107,958.24 | 4,520 | N/A | 0.37× |
| 10 | cloudwego/fastpb (golang) | 739.20 | 9,144 | 109,360.00 | 0 | 0 | 0.37× |
| 11 | Google.Protobuf (csharp) | 710.48 | 8,789 | 113,780.26 | 2,288 | N/A | 0.35× |
| 12 | google.golang.org/protobuf (golang) | 265.84 | 3,288 | 304,092.00 | 130,897 | 16,364 | 0.13× |

### AllTypes Protobuf decode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf decode MB/s 排行榜](charts/alltypes_protobuf_decode.svg)

![AllTypes Protobuf decode ops/s 排行榜](charts/alltypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 2,247.76 | 27,805 | 35,964.28 | 0 | 0 | 1.95× |
| 2 | **BaoHuLu (golang)（基线）** | 1,155.44 | 14,293 | 69,964.00 | 129,805 | 62 | 1.00× |
| 3 | **BaoHuLu (csharp)** | 1,069.94 | 13,235 | 75,554.83 | 394,956 | N/A | 0.93× |
| 4 | LightProto (csharp) | 684.38 | 8,466 | 118,120.51 | 525,976 | N/A | 0.59× |
| 5 | quick-protobuf (rust) | 631.49 | 7,812 | 128,014.11 | 318,020 | 2,117 | 0.55× |
| 6 | gogo/protobuf (golang) | 591.46 | 7,317 | 136,677.00 | 283,849 | 2,506 | 0.51× |
| 7 | planetscale/vtprotobuf (golang) | 580.45 | 7,180 | 139,269.00 | 288,697 | 2,506 | 0.50× |
| 8 | prost (rust) | 505.26 | 6,250 | 159,995.21 | 328,221 | 2,423 | 0.44× |
| 9 | Google.Protobuf (csharp) | 491.01 | 6,074 | 164,639.56 | 810,288 | N/A | 0.42× |
| 10 | protobuf-net (csharp) | 465.82 | 5,762 | 173,540.68 | 523,816 | N/A | 0.40× |
| 11 | cloudwego/fastpb (golang) | 419.10 | 5,184 | 192,889.00 | 290,498 | 2,524 | 0.36× |
| 12 | google.golang.org/protobuf (golang) | 185.58 | 2,296 | 435,600.00 | 378,114 | 11,900 | 0.16× |

### ValueTypes Protobuf encode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf encode MB/s 排行榜](charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf encode ops/s 排行榜](charts/valuetypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 18,611.99 | 315,457,413 | 3.17 | 0 | 0 | 1.44× |
| 2 | **BaoHuLu (golang)（基线）** | 12,887.72 | 218,435,998 | 4.58 | 0 | 0 | 1.00× |
| 3 | **BaoHuLu (csharp)** | 9,619.38 | 163,040,358 | 6.13 | 0 | N/A | 0.75× |
| 4 | planetscale/vtprotobuf (golang) | 5,051.37 | 85,616,438 | 11.68 | 0 | 0 | 0.39× |
| 5 | gogo/protobuf (golang) | 5,038.43 | 85,397,096 | 11.71 | 0 | 0 | 0.39× |
| 6 | prost (rust) | 3,673.49 | 62,262,624 | 16.06 | 0 | 0 | 0.29× |
| 7 | Google.Protobuf (csharp) | 3,631.44 | 61,549,843 | 16.25 | 0 | N/A | 0.28× |
| 8 | LightProto (csharp) | 2,773.36 | 47,006,075 | 21.27 | 0 | N/A | 0.22× |
| 9 | quick-protobuf (rust) | 2,411.61 | 40,874,719 | 24.46 | 0 | 0 | 0.19× |
| 10 | cloudwego/fastpb (golang) | 1,619.99 | 27,457,441 | 36.42 | 0 | 0 | 0.13× |
| 11 | google.golang.org/protobuf (golang) | 824.02 | 13,966,480 | 71.60 | 0 | 0 | 0.06× |
| 12 | protobuf-net (csharp) | 703.91 | 11,930,674 | 83.82 | 0 | N/A | 0.05× |

### ValueTypes Protobuf decode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf decode MB/s 排行榜](charts/valuetypes_protobuf_decode.svg)

![ValueTypes Protobuf decode ops/s 排行榜](charts/valuetypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 5,518.14 | 93,527,871 | 10.69 | 0 | 0 | 1.40× |
| 2 | **BaoHuLu (golang)（基线）** | 3,951.77 | 66,979,236 | 14.93 | 0 | 0 | 1.00× |
| 3 | **BaoHuLu (csharp)** | 3,669.18 | 62,189,442 | 16.08 | 0 | N/A | 0.93× |
| 4 | gogo/protobuf (golang) | 3,294.25 | 55,834,729 | 17.91 | 0 | 0 | 0.83× |
| 5 | planetscale/vtprotobuf (golang) | 3,294.25 | 55,834,729 | 17.91 | 0 | 0 | 0.83× |
| 6 | quick-protobuf (rust) | 2,819.46 | 47,787,441 | 20.93 | 0 | 0 | 0.71× |
| 7 | prost (rust) | 2,282.31 | 38,683,223 | 25.85 | 0 | 0 | 0.58× |
| 8 | Google.Protobuf (csharp) | 1,622.03 | 27,492,001 | 36.37 | 104 | N/A | 0.41× |
| 9 | LightProto (csharp) | 1,427.24 | 24,190,484 | 41.34 | 96 | N/A | 0.36× |
| 10 | cloudwego/fastpb (golang) | 1,053.01 | 17,847,582 | 56.03 | 0 | 0 | 0.27× |
| 11 | google.golang.org/protobuf (golang) | 879.15 | 14,900,909 | 67.11 | 0 | 0 | 0.22× |
| 12 | protobuf-net (csharp) | 524.46 | 8,889,129 | 112.50 | 104 | N/A | 0.13× |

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

- **AllTypes JSON encode**：第一名 BaoHuLu (rust)（4,034.86 MB/s），BaoHuLu (golang) 第 3/20（1,692.61 MB/s，为第一名的 0.42×）；BaoHuLu (csharp) 第 4。
- **AllTypes JSON decode**：第一名 BaoHuLu (rust)（1,851.38 MB/s；与第 2 名 simdjson v5.5.0 (c++) 只差 0.17%，属于测量误差范围内的并列），BaoHuLu (golang) 第 4/21（833.77 MB/s，为第一名的 0.45×）；BaoHuLu (csharp) 第 3。
- **ValueTypes JSON encode**：第一名 BaoHuLu (rust)（4,990.96 MB/s），BaoHuLu (golang) 第 3/20（2,953.53 MB/s，为第一名的 0.59×）；BaoHuLu (csharp) 第 2。
- **ValueTypes JSON decode**：第一名 BaoHuLu (rust)（3,034.35 MB/s），BaoHuLu (golang) 第 2/21（2,820.67 MB/s，为第一名的 0.93×）；BaoHuLu (csharp) 第 4。
- **AllTypes Protobuf encode**：第一名 BaoHuLu (rust)（9,249.97 MB/s），BaoHuLu (golang) 第 4/12（2,004.14 MB/s，为第一名的 0.22×）；BaoHuLu (csharp) 第 2。
- **AllTypes Protobuf decode**：第一名 BaoHuLu (rust)（2,247.76 MB/s），BaoHuLu (golang) 第 2/12（1,155.44 MB/s，为第一名的 0.51×）；BaoHuLu (csharp) 第 3。
- **ValueTypes Protobuf encode**：第一名 BaoHuLu (rust)（18,611.99 MB/s），BaoHuLu (golang) 第 2/12（12,887.72 MB/s，为第一名的 0.69×）；BaoHuLu (csharp) 第 3。
- **ValueTypes Protobuf decode**：第一名 BaoHuLu (rust)（5,518.14 MB/s），BaoHuLu (golang) 第 2/12（3,951.77 MB/s，为第一名的 0.72×）；BaoHuLu (csharp) 第 3。

- **JSON encode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、sonic-rs (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **JSON decode 超过 BaoHuLu (golang) 的库**：simdjson v5.5.0 (c++)、BaoHuLu (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **Protobuf encode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、quick-protobuf (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **Protobuf decode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。

- **AllTypes Protobuf decode 的分配优势**：BaoHuLu (golang) 为 62 allocs/op，对比 google.golang.org/protobuf (golang) 11,900、planetscale/vtprotobuf (golang) 2,506、cloudwego/fastpb (golang) 2,524、gogo/protobuf (golang) 2,506、BaoHuLu (rust) 0、prost (rust) 2,423、quick-protobuf (rust) 2,117；这来自 `Readonly*` + `Reset()` 对 map/slice 容量的复用（字符串 arena 在 `Reset()` 后重建）。
- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。
- **Rust 库对比**：JSON 方面，sonic-rs 的 AllTypes 编码为 BaoHuLu 的 1.26×、ValueTypes 编码为 1.00×；AllTypes 解码 simd-json 为 BaoHuLu 的 0.99×、sonic-rs 为 0.88×，ValueTypes 解码 sonic-rs 为 0.65×、simd-json 为 0.54×（BaoHuLu 的 JSON 解码用单遍读取器 `jsonscan`），但 AllTypes 解码要 1,878～2,121 allocs/op（BaoHuLu 62）。Protobuf 方面，quick-protobuf 的 AllTypes 编码为 BaoHuLu 的 1.13×、prost 为 0.68×；其余 3 个 Protobuf 维度 BaoHuLu 领先：ValueTypes 编码 4.6 ns/op（prost 16.1、quick-protobuf 24.5），AllTypes 解码 69,964.0 ns/op（quick-protobuf 128,014.1、prost 159,995.2；即使是零拷贝 `Cow` 版本 114,563.5、hashbrown 版本 100,612.7 ns/op 也仍落后）。这与 BaoHuLu `Readonly*` + `Reset()` 复用 map/slice 容量的 设计一致（62 allocs/op），而 Rust 库在“每次新建对象”的口径下要逐条分配。Rust 编码领先的主因是 map 迭代：2026-12-26 Apple M5 拆解实验中，遍历一个 map entry Go 需要 4.24 ns（每个元素一次非内联的 `runtime.mapIterNext`），Rust 只要 0.51 ns；2026-12-31 的 profile 中 BaoHuLu AllTypes Protobuf 编码（约 40 µs）61% 的时间花在 map 迭代上，写字节约 15 µs，已少于 quick-protobuf（≈30 µs），而 quick-protobuf 遍历 map 的次数反而多 1.8 倍。JSON 编码的 profile 中 map 迭代也约占 BaoHuLu 的 21%。剩下可做的是减少 map 遍历次数：`next`/`children` 这类含 map 的嵌套消息仍先 `ProtobufSize()` 再写入（约占 28%），改为先预留长度前缀、写完后回填即可省掉第二遍。

完整原始结果见 [results.json](results.json)，原始 `go test` / native / Rust / BenchmarkDotNet 输出见 [`raw/`](raw/)。
