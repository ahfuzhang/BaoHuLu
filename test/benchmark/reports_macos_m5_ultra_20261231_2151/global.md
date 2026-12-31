# BaoHuLu 序列化/反序列化性能对比报告

本报告把 BaoHuLu 的 3 个实现（BaoHuLu (golang)、BaoHuLu (rust)、BaoHuLu (csharp)）与其它 JSON/protobuf 库放在一起比较，共 21 个库（golang 14 个、rust 5 个、csharp 1 个、c++ 1 个），覆盖 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode，共 8 个核心维度。所有代码位于 [`test/benchmark/`](..)。

**库名后的括号是实现语言**（golang / rust / csharp / c++）。所有比值都以 **BaoHuLu (golang)** 为基线；正文中不带语言后缀的“BaoHuLu”也指 golang 版。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-31T22:04:03+08:00 |
| 操作系统 | Darwin 27.2.0 |
| 架构 | arm64 |
| CPU | Apple M5 Ultra (36 logical CPUs) |
| P/E 核 | P 核（perflevel0 / Super）: 12 核；E 核（perflevel1 / Performance）: 24 核 |
| CPU 绑定 | taskpolicy -t 0 -l 0 (P-core QoS) + GOMAXPROCS=12 |
| 报告目录 | `test/benchmark/reports_macos_m5_ultra_20261231_2151` |
| Go | go version go1.27.5 darwin/arm64 (darwin/arm64) |
| C++ 编译器 | Apple clang version 21.0.0 (clang-2100.4.1.1) |
| Rust | rustc 1.100.1 (20ddd0171 2026-11-25)；`RUSTFLAGS=-C target-cpu=native`；release + `lto="fat"` + `codegen-units=1`；crates（Cargo.lock）：hashbrown 0.17.2、pb-rs 0.10.0、prost 0.14.6、prost-build 0.14.6、quick-protobuf 0.8.1、serde 1.0.230、simd-json 0.19.0、sonic-rs 0.5.12 |
| .NET | .NET 10.0.16 (10.0.16, 10.0.1626.57010)（RyuJIT）；SDK 10.0.405；BenchmarkDotNet 0.15.8；Release；job：launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms |
| 系统负载 | loadavg（1/5/15 分钟）开始 `1.47 1.30 1.31`，结束 `1.38 1.64 1.56`；机器为多用户共享，未绑定的其它进程不受限制 |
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
- **C# 库**（标注 `(csharp)`）：目前只有 BaoHuLu (csharp)，即 `csharp/` 下 BenchmarkDotNet 项目（.NET 10，Release）中的 `BaoHuLuBenchmarks` 类；运行前先执行 `verify` 校验编码输出和解码结果。口径与 golang 版相同：编码复用调用方的 `RentedBuffer`，解码复用 `Readonly*` 并在每次解码后 `Reset()`。B/op 为 `MemoryDiagnoser` 统计的托管堆分配；.NET 不提供分配次数，allocs/op 记为 N/A。C# 版 JSON 把 64 位整数写成带引号的字符串（AllTypes 多 3,060 字节、ValueTypes 多 10 字节），MB/s 仍按 canonical 大小计算。与 System.Text.Json、SpanJson、Google.Protobuf 等 C# 库的对比见 C# 报告（`csharp/scripts/bench_report.py`）。

## BaoHuLu 三种语言实现对比

同一份 schema（`proto/bench.proto`）分别由 `builtin:golang`、`builtin:rust`、`builtin:csharp` 模板生成，三者的 API 形状相同：编码追加到调用方复用的 buffer，解码复用只读对象、每次之后 `Reset()`（rust 为 `reset()`）。括号中的“第 N/M”是在下文排行榜（所有语言的库一起排）中的名次，倍数为相对 BaoHuLu (golang) 的 MB/s 比值；每行最快的实现加粗。

![BaoHuLu 三种语言实现对比](charts/baohulu_languages.svg)

| 维度 | BaoHuLu (golang) | BaoHuLu (rust) | BaoHuLu (csharp) |
|---|---:|---:|---:|
| AllTypes JSON encode | 1,657.22 MB/s（第 3/14） | **3,899.18 MB/s（第 1/14，2.35×）** | 1,438.79 MB/s（第 4/14，0.87×） |
| AllTypes JSON decode | 840.14 MB/s（第 4/15） | **1,806.04 MB/s（第 2/15，2.15×）** | 964.27 MB/s（第 3/15，1.15×） |
| ValueTypes JSON encode | 2,930.77 MB/s（第 3/14） | **4,770.91 MB/s（第 1/14，1.63×）** | 3,232.41 MB/s（第 2/14，1.10×） |
| ValueTypes JSON decode | 2,853.28 MB/s（第 2/15） | **2,988.69 MB/s（第 1/15，1.05×）** | 1,980.42 MB/s（第 4/15，0.69×） |
| AllTypes Protobuf encode | 1,398.07 MB/s（第 5/9） | **9,086.01 MB/s（第 1/9，6.50×）** | 2,265.86 MB/s（第 2/9，1.62×） |
| AllTypes Protobuf decode | 1,149.70 MB/s（第 2/9） | **2,178.61 MB/s（第 1/9，1.89×）** | 1,069.59 MB/s（第 3/9，0.93×） |
| ValueTypes Protobuf encode | 12,715.52 MB/s（第 2/9） | **18,535.97 MB/s（第 1/9，1.46×）** | 9,580.03 MB/s（第 3/9，0.75×） |
| ValueTypes Protobuf decode | 2,966.31 MB/s（第 5/9） | **5,543.03 MB/s（第 1/9，1.87×）** | 3,645.08 MB/s（第 2/9，1.23×） |

每次操作的耗时 · B/op · allocs/op（.NET 不提供分配次数，记为 N/A）：

| 维度 | BaoHuLu (golang) | BaoHuLu (rust) | BaoHuLu (csharp) |
|---|---:|---:|---:|
| AllTypes JSON encode | 77.38 µs · 0 B · 0 | 32.89 µs · 0 B · 0 | 89.13 µs · 0 B · N/A |
| AllTypes JSON decode | 152.63 µs · 177,363 B · 62 | 71.00 µs · 0 B · 0 | 132.99 µs · 370,040 B · N/A |
| ValueTypes JSON encode | 79.16 ns · 0 B · 0 | 48.63 ns · 0 B · 0 | 71.77 ns · 0 B · N/A |
| ValueTypes JSON decode | 81.31 ns · 0 B · 0 | 77.63 ns · 0 B · 0 | 117.15 ns · 0 B · N/A |
| AllTypes Protobuf encode | 57.82 µs · 0 B · 0 | 8.90 µs · 0 B · 0 | 35.68 µs · 0 B · N/A |
| AllTypes Protobuf decode | 70.31 µs · 129,805 B · 62 | 37.11 µs · 0 B · 0 | 75.58 µs · 394,952 B · N/A |
| ValueTypes Protobuf encode | 4.64 ns · 0 B · 0 | 3.18 ns · 0 B · 0 | 6.16 ns · 0 B · N/A |
| ValueTypes Protobuf decode | 19.89 ns · 0 B · 0 | 10.64 ns · 0 B · 0 | 16.19 ns · 0 B · N/A |

- **BaoHuLu (golang)**：在全部库中排第 1 的维度 0/8 个。
- **BaoHuLu (rust)**：在全部库中排第 1 的维度 7/8 个；相对 golang 版：8 个维度更快。
- **BaoHuLu (csharp)**：在全部库中排第 1 的维度 0/8 个；相对 golang 版：4 个维度更快，4 个维度更慢（AllTypes JSON encode 0.87×、ValueTypes JSON decode 0.69×、AllTypes Protobuf decode 0.93×、ValueTypes Protobuf encode 0.75×）。

慢于 golang 版的维度：

- **BaoHuLu (csharp) · AllTypes JSON encode**（0.87×）：C# 版把 64 位整数写成带引号的字符串，AllTypes 输出 131,294 字节（比 canonical 多 3,060 字节，MB/s 仍按 canonical 计算）；其余写法与 Go 版相同（逐字段追加到复用 buffer）。
- **BaoHuLu (csharp) · ValueTypes JSON decode**（0.69×）：两者都是单遍读取、0 B/op。差别在字段名匹配：Go 版按 ToJSON 顺序预测下一个字段名，两次 8 字节比较即可确认，不扫描 key；C# 版 `NextMember` 先扫出成员名，再依次与各字段名 `SequenceEqual`（第 k 个字段要比较 k 次）。
- **BaoHuLu (csharp) · AllTypes Protobuf decode**（0.93×）：C# 版每个字符串/bytes 单独分配，`Reset()` 丢弃嵌套 wrapper，每次分配 395 KB；Go 版字符串集中分配在 arena 中（130 KB，62 allocs/op）。
- **BaoHuLu (csharp) · ValueTypes Protobuf encode**（0.75×）：两者都按最大长度一次预留后写入 14 个标量；Go 版的写入全部使用无边界检查的 `PutVarintNoCheck` / `PutFixed*NoCheck`。

rust / csharp 版快于 golang 版的维度及原因见下一节；各实现的完整结果和附录见 [baohulu.md](baohulu.md)、[baohulu_rust.md](baohulu_rust.md)、[baohulu_csharp.md](baohulu_csharp.md)。

## 超过 BaoHuLu (golang) 的库及原因

### planetscale/vtprotobuf (golang)

- **ValueTypes Protobuf decode**：本库 3,263.27 MB/s，BaoHuLu (golang) 2,966.31 MB/s，快 **1.10×**。

### gogo/protobuf (golang)

- **ValueTypes Protobuf decode**：本库 3,266.89 MB/s，BaoHuLu (golang) 2,966.31 MB/s，快 **1.10×**。

### simdjson (c++)

- **AllTypes JSON decode**：本库 1,819.35 MB/s，BaoHuLu (golang) 840.14 MB/s，快 **2.17×**。
  - C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近（ValueTypes 上 on-demand 更快）。

### BaoHuLu (rust)

- **AllTypes JSON encode**：本库 3,899.18 MB/s，BaoHuLu (golang) 1,657.22 MB/s，快 **2.35×**。
  - 与 Go 版同样逐字段追加到复用 buffer，但：map 迭代被内联为 hashbrown 按控制字节组的位掩码扫描（Go 每个元素一次非内联的 `runtime.mapIterNext`，约占 Go `ToJSON` 的 21%）；整数格式化内联为两位查表；对象成员一律先写逗号、闭合时把第一个逗号改成 `{`，省去每个字段的“是否第一个成员”判断；写游标在整个函数内保存在寄存器中。
- **AllTypes JSON decode**：本库 1,806.04 MB/s，BaoHuLu (golang) 840.14 MB/s，快 **2.15×**。
  - 流式解析，不建 AST（Go 版同样单遍读取，用 `jsonscan`）；字段名按 8/4/2 字节字比较；字符串借用输入，只有含转义的字符串和 base64 bytes 才需要 owned 缓冲区，而 `reset()` 会把这些缓冲区还给每线程池供下次解码复用；`reset()` 同时保留 map 容量和嵌套 message 的容器，因此复用对象时为 0 allocs/op。
- **ValueTypes JSON encode**：本库 4,770.91 MB/s，BaoHuLu (golang) 2,930.77 MB/s，快 **1.63×**。
  - 14 个标量字段：整数两位查表格式化、浮点数用 ryu 最短表示（与 Go 输出逐字节一致），成员先写逗号最后回填 `{`，写游标在寄存器中，没有任何函数调用开销。
- **ValueTypes JSON decode**：本库 2,988.69 MB/s，BaoHuLu (golang) 2,853.28 MB/s，快 **1.05×**。
  - 单遍流式扫描直接写字段：读取器只有两个指针、整个循环在寄存器中；字段名字比较；整数逐位累加、浮点数走 Clinger 快速路径（尾数 < 2^53 且 |指数| ≤ 22 时一次乘/除即为正确舍入结果）。Go 版（`jsonscan`）同样单遍读取，并按 ToJSON 顺序预测字段名；差别在调用方式：Go 版每个成员调用一次非内联的 `Next` 和一个泛型 helper，游标经 `*Decoder` 在内存中读写。
- **AllTypes Protobuf encode**：本库 9,086.01 MB/s，BaoHuLu (golang) 1,398.07 MB/s，快 **6.50×**。
  - 单遍正向写入：map entry 与嵌套 message 的长度前缀先占 1 字节、写完回填（≥128 字节时整体后移一次），不需要 Go 版对嵌套 message 先 `ProtobufSize()` 再写入的两遍遍历；tag 在编译期算出、一次写入；标量 map entry 的长度前缀永远是 1 字节，整条 entry 只做一次容量检查；hashbrown 迭代内联。
- **AllTypes Protobuf decode**：本库 2,178.61 MB/s，BaoHuLu (golang) 1,149.70 MB/s，快 **1.89×**。
  - 字符串和 bytes 零拷贝借用输入（Go 版要复制进 arena）；`reset()` 复用 map 容量和嵌套 message（`next`、`children` 值）的对象池；map 首次填充前数出紧邻的同字段 entry 个数一次性 reserve；tag 和 varint 的 1~2 字节快速路径内联，读取器在寄存器中。
- **ValueTypes Protobuf encode**：本库 18,535.97 MB/s，BaoHuLu (golang) 12,715.52 MB/s，快 **1.46×**。
  - 与 Go 版同形：`to_protobuf` 是每个 message 一个非内联函数（`pb::encode` 内联生成的 `write_fields`），游标是局部变量；14 个标量字段合成一组，最大编码长度在编译期由各 codec 求和，只做一次容量检查，随后无检查写入。比 Go 版快在 store 次数：小于 128 的 varint、fixed32/float 与 tag 合成一次 store，14 个字段约 28 次 store 减到 17 次；Go 版每个字段 tag 与值分开写。（2026-12-26 之前 rust 版为 7.4 ns、慢于 Go 版：`pb::encode` 以 `&mut Writer` 调用非内联的 `write_pb`，4 个字的游标每次经内存传递；`Writer::new` 把 buffer 基址与长度合成一条 `ldp`，读到 `buf.clear()` 刚写入的长度，store-to-load forwarding 失败。现在先 `reserve` 再单独读取基址。）
- **ValueTypes Protobuf decode**：本库 5,543.03 MB/s，BaoHuLu (golang) 2,966.31 MB/s，快 **1.87×**。
  - 按完整 tag 值（字段号 + wire type）一次 match 分派为跳转表，varint 单字节快速路径内联，读取器两个指针始终在寄存器中；Go 版每字段还要额外检查 wire type。

### sonic-rs (rust)

- **AllTypes JSON encode**：本库 2,153.49 MB/s，BaoHuLu (golang) 1,657.22 MB/s，快 **1.30×**。
  - Apple M5（darwin/arm64）上的 CPU profile：BaoHuLu `AllTypes.ToJSON` 约 21% 时间在 Go 运行时 map 迭代（`runtime.mapIterNext`，每个元素一次非内联调用），约 25% 在 `strconv.AppendInt/AppendUint`（10 个整数 key map 的 key 和值），约 17% 在逐字节查表转义的 `utils.EncodeJSONString`。sonic-rs 的 serde 派生代码按具体类型单态化，`HashMap` 迭代和 itoa 整数格式化都内联进序列化代码，profile 热点只剩 SIMD 字符串转义（`serialize_str`）和 memcpy；输出用 `reserve_with` 预留后裸指针写入复用 buffer，0 allocs/op。

### prost (rust)

- **AllTypes Protobuf encode**：本库 1,536.62 MB/s，BaoHuLu (golang) 1,398.07 MB/s，快 **1.10×**。
  - prost 同样享有 Rust `HashMap` 内联迭代的低成本（见 quick-protobuf 报告中的拆解：Go 4.24 ns/entry，Rust 0.51 ns/entry），但 Apple M5 上的 profile 显示它约 44% 时间在非内联的 `encode_varint`（逐字节 `BufMut::put_u8`），写字节部分明显慢于 quick-protobuf，把 map 迭代上的优势基本抵消，因此只比 BaoHuLu 略快；另外 prost 省略 map entry 中的默认 key，少写 122 字节。

### quick-protobuf (rust)

- **AllTypes Protobuf encode**：本库 2,258.78 MB/s，BaoHuLu (golang) 1,398.07 MB/s，快 **1.62×**。
  - 两者做的是同一类工作（每个 map entry 都写 tag、长度、key、value），而且 quick-protobuf 做得更多：`get_size()` 先算整棵树，写 `next`/`children` 时 `Writer::write_message` 又各算一次，每次编码共遍历 map entry 12,726 次，BaoHuLu 只需 7,070 次（顶层 1 次，`next`、`children[0]` 各 2 次）。2026-12-26 在 Apple M5 上的拆解实验：只遍历一遍全部 4,243 个 map entry、不编码，Go 需要 18.0 µs（4.24 ns/entry，`for range` 每个元素一次非内联的 `runtime.mapIterNext` 调用），Rust 只要 2.18 µs（0.51 ns/entry，hashbrown 迭代器内联为按控制字节组的位掩码扫描）。按访问次数折算，map 迭代在 BaoHuLu 中约占 30 µs，在 quick-protobuf 中约 6.5 µs；扣除迭代后两者写字节的部分都约 30 µs，几乎相同。也就是说差距几乎全部来自 Go 的 map 迭代开销，而不是 quick-protobuf 少做了工作。（整棵树的 size 计算：quick-protobuf `get_size()` 4.45 µs，BaoHuLu `ProtobufSize()` 20.0 µs，差别同样主要来自 map 迭代。）

### BaoHuLu (csharp)

- **AllTypes JSON decode**：本库 964.27 MB/s，BaoHuLu (golang) 840.14 MB/s，快 **1.15×**。
  - 单遍流式读取、直接写字段，不建 AST（Go 版同样单遍读取，用 `jsonscan`）；成员名按长度 + 字比较；数字直接在 UTF-8 字节上解析；map/list 由泛型 helper 读取（JIT 特化后内联）；短 ASCII 字符串（map key 等）经每线程缓存复用同一个 string 实例。代价是分配更多：370 KB/op，Go 版 177 KB/op。
- **ValueTypes JSON encode**：本库 3,232.41 MB/s，BaoHuLu (golang) 2,930.77 MB/s，快 **1.10×**。
- **AllTypes Protobuf encode**：本库 2,265.86 MB/s，BaoHuLu (golang) 1,398.07 MB/s，快 **1.62×**。
  - 与 Go 版算法相同（嵌套 message / map entry 先算 `ProtobufSize()` 再写入），差别在 map 遍历：Go 每个元素一次非内联的 `runtime.mapIterNext`（2026-12-26 Apple M5 实测 4.24 ns/entry，约占 Go 版 AllTypes protobuf 编码一半时间），而 .NET `Dictionary` 的 struct 枚举器是对内部 entries 数组的顺序扫描，可被 JIT 内联。
- **ValueTypes Protobuf decode**：本库 3,645.08 MB/s，BaoHuLu (golang) 2,966.31 MB/s，快 **1.23×**。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON encode MB/s 排行榜](charts/alltypes_json_encode.svg)

![AllTypes JSON encode ops/s 排行榜](charts/alltypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 3,899.18 | 30,407 | 32,887.46 | 0 | 0 | 2.35× |
| 2 | sonic-rs (rust) | 2,153.49 | 16,793 | 59,547.08 | 0 | 0 | 1.30× |
| 3 | **BaoHuLu (golang)（基线）** | 1,657.22 | 12,923 | 77,379.00 | 0 | 0 | 1.00× |
| 4 | **BaoHuLu (csharp)** | 1,438.79 | 11,220 | 89,126.39 | 0 | N/A | 0.87× |
| 5 | simd-json (rust) | 1,273.64 | 9,932 | 100,682.90 | 0 | 0 | 0.77× |
| 6 | mailru/easyjson (golang) | 1,163.64 | 9,074 | 110,201.00 | 1,190 | 13 | 0.70× |
| 7 | go-faster/jx (golang) | 754.24 | 5,882 | 170,017.00 | 0 | 0 | 0.46× |
| 8 | francoispqt/gojay (golang) | 626.64 | 4,887 | 204,639.00 | 0 | 0 | 0.38× |
| 9 | bytedance/sonic (golang) | 622.31 | 4,853 | 206,060.00 | 137,524 | 46 | 0.38× |
| 10 | encoding/json/v2 (golang) | 541.84 | 4,225 | 236,663.00 | 132,906 | 89 | 0.33× |
| 11 | json-iterator/go (golang) | 437.00 | 3,408 | 293,444.00 | 151,165 | 269 | 0.26× |
| 12 | goccy/go-json (golang) | 408.13 | 3,183 | 314,200.00 | 133,014 | 2 | 0.25× |
| 13 | encoding/json (golang) | 229.21 | 1,787 | 559,471.00 | 428,514 | 3,878 | 0.14× |
| 14 | segmentio/encoding/json (golang) | 218.51 | 1,704 | 586,869.00 | 308,318 | 8,354 | 0.13× |

### AllTypes JSON decode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON decode MB/s 排行榜](charts/alltypes_json_decode.svg)

![AllTypes JSON decode ops/s 排行榜](charts/alltypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson v5.5.0 (c++) | 1,819.35 | 14,188 | 70,483.52 | N/A | N/A | 2.17× |
| 2 | **BaoHuLu (rust)** | 1,806.04 | 14,084 | 71,002.96 | 0 | 0 | 2.15× |
| 3 | **BaoHuLu (csharp)** | 964.27 | 7,520 | 132,985.22 | 370,040 | N/A | 1.15× |
| 4 | **BaoHuLu (golang)（基线）** | 840.14 | 6,552 | 152,634.00 | 177,363 | 62 | 1.00× |
| 5 | simd-json (rust) | 829.32 | 6,467 | 154,625.18 | 1,028,337 | 1,878 | 0.99× |
| 6 | sonic-rs (rust) | 730.78 | 5,699 | 175,475.59 | 319,209 | 2,121 | 0.87× |
| 7 | bytedance/sonic (golang) | 608.20 | 4,743 | 210,843.00 | 310,597 | 1,105 | 0.72× |
| 8 | go-faster/jx (golang) | 477.09 | 3,720 | 268,783.00 | 354,004 | 3,448 | 0.57× |
| 9 | goccy/go-json (golang) | 463.50 | 3,615 | 276,662.00 | 285,067 | 2,519 | 0.55× |
| 10 | mailru/easyjson (golang) | 375.72 | 2,930 | 341,299.00 | 271,250 | 2,506 | 0.45× |
| 11 | segmentio/encoding/json (golang) | 304.75 | 2,376 | 420,787.00 | 286,074 | 2,607 | 0.36× |
| 12 | json-iterator/go (golang) | 280.53 | 2,188 | 457,106.00 | 477,471 | 16,335 | 0.33× |
| 13 | encoding/json/v2 (golang) | 249.09 | 1,942 | 514,819.00 | 283,245 | 1,966 | 0.30× |
| 14 | francoispqt/gojay (golang) | 239.77 | 1,870 | 534,813.00 | 410,315 | 5,669 | 0.29× |
| 15 | encoding/json (golang) | 212.57 | 1,658 | 603,258.00 | 283,244 | 1,966 | 0.25× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### ValueTypes JSON encode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON encode MB/s 排行榜](charts/valuetypes_json_encode.svg)

![ValueTypes JSON encode ops/s 排行榜](charts/valuetypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 4,770.91 | 20,564,284 | 48.63 | 0 | 0 | 1.63× |
| 2 | **BaoHuLu (csharp)** | 3,232.41 | 13,932,785 | 71.77 | 0 | N/A | 1.10× |
| 3 | **BaoHuLu (golang)（基线）** | 2,930.77 | 12,632,643 | 79.16 | 0 | 0 | 1.00× |
| 4 | sonic-rs (rust) | 2,903.88 | 12,516,741 | 79.89 | 0 | 0 | 0.99× |
| 5 | goccy/go-json (golang) | 2,062.22 | 8,888,889 | 112.50 | 240 | 1 | 0.70× |
| 6 | segmentio/encoding/json (golang) | 1,606.65 | 6,925,208 | 144.40 | 240 | 1 | 0.55× |
| 7 | simd-json (rust) | 1,423.19 | 6,134,442 | 163.01 | 0 | 0 | 0.49× |
| 8 | mailru/easyjson (golang) | 1,184.28 | 5,104,645 | 195.90 | 576 | 3 | 0.40× |
| 9 | go-faster/jx (golang) | 964.26 | 4,156,276 | 240.60 | 0 | 0 | 0.33× |
| 10 | bytedance/sonic (golang) | 858.62 | 3,700,962 | 270.20 | 260 | 2 | 0.29× |
| 11 | francoispqt/gojay (golang) | 671.10 | 2,892,682 | 345.70 | 0 | 0 | 0.23× |
| 12 | encoding/json/v2 (golang) | 638.41 | 2,751,789 | 363.40 | 352 | 2 | 0.22× |
| 13 | encoding/json (golang) | 617.19 | 2,660,282 | 375.90 | 352 | 2 | 0.21× |
| 14 | json-iterator/go (golang) | 356.87 | 1,538,225 | 650.10 | 240 | 1 | 0.12× |

### ValueTypes JSON decode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON decode MB/s 排行榜](charts/valuetypes_json_decode.svg)

![ValueTypes JSON decode ops/s 排行榜](charts/valuetypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 2,988.69 | 12,882,282 | 77.63 | 0 | 0 | 1.05× |
| 2 | **BaoHuLu (golang)（基线）** | 2,853.28 | 12,298,610 | 81.31 | 0 | 0 | 1.00× |
| 3 | simdjson v5.5.0 (c++) | 2,142.26 | 9,233,866 | 108.30 | N/A | N/A | 0.75× |
| 4 | **BaoHuLu (csharp)** | 1,980.42 | 8,536,281 | 117.15 | 0 | N/A | 0.69× |
| 5 | sonic-rs (rust) | 1,823.93 | 7,861,759 | 127.20 | 0 | 0 | 0.64× |
| 6 | goccy/go-json (golang) | 1,818.18 | 7,836,991 | 127.60 | 0 | 0 | 0.64× |
| 7 | simd-json (rust) | 1,439.88 | 6,206,400 | 161.12 | 1,368 | 1 | 0.50× |
| 8 | segmentio/encoding/json (golang) | 1,177.66 | 5,076,142 | 197.00 | 0 | 0 | 0.41× |
| 9 | go-faster/jx (golang) | 1,078.07 | 4,646,840 | 215.20 | 0 | 0 | 0.38× |
| 10 | francoispqt/gojay (golang) | 1,019.33 | 4,393,673 | 227.60 | 240 | 1 | 0.36× |
| 11 | mailru/easyjson (golang) | 720.72 | 3,106,555 | 321.90 | 0 | 0 | 0.25× |
| 12 | bytedance/sonic (golang) | 637.19 | 2,746,498 | 364.10 | 426 | 3 | 0.22× |
| 13 | json-iterator/go (golang) | 432.27 | 1,863,238 | 536.70 | 208 | 14 | 0.15× |
| 14 | encoding/json/v2 (golang) | 415.18 | 1,789,549 | 558.80 | 0 | 0 | 0.15× |
| 15 | encoding/json (golang) | 345.19 | 1,487,874 | 672.10 | 0 | 0 | 0.12× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### AllTypes Protobuf encode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf encode MB/s 排行榜](charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf encode ops/s 排行榜](charts/alltypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 9,086.01 | 112,396 | 8,897.08 | 0 | 0 | 6.50× |
| 2 | **BaoHuLu (csharp)** | 2,265.86 | 28,029 | 35,676.95 | 0 | N/A | 1.62× |
| 3 | quick-protobuf (rust) | 2,258.78 | 27,942 | 35,788.81 | 0 | 0 | 1.62× |
| 4 | prost (rust) | 1,536.62 | 19,008 | 52,608.21 | 0 | 0 | 1.10× |
| 5 | **BaoHuLu (golang)（基线）** | 1,398.07 | 17,294 | 57,822.00 | 0 | 0 | 1.00× |
| 6 | planetscale/vtprotobuf (golang) | 1,089.65 | 13,479 | 74,188.00 | 0 | 0 | 0.78× |
| 7 | gogo/protobuf (golang) | 1,085.79 | 13,431 | 74,452.00 | 3,072 | 3 | 0.78× |
| 8 | cloudwego/fastpb (golang) | 734.64 | 9,088 | 110,039.00 | 0 | 0 | 0.53× |
| 9 | google.golang.org/protobuf (golang) | 262.16 | 3,243 | 308,352.00 | 130,897 | 16,364 | 0.19× |

### AllTypes Protobuf decode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf decode MB/s 排行榜](charts/alltypes_protobuf_decode.svg)

![AllTypes Protobuf decode ops/s 排行榜](charts/alltypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 2,178.61 | 26,950 | 37,105.80 | 0 | 0 | 1.89× |
| 2 | **BaoHuLu (golang)（基线）** | 1,149.70 | 14,222 | 70,313.00 | 129,805 | 62 | 1.00× |
| 3 | **BaoHuLu (csharp)** | 1,069.59 | 13,231 | 75,579.23 | 394,952 | N/A | 0.93× |
| 4 | quick-protobuf (rust) | 624.40 | 7,724 | 129,467.16 | 318,020 | 2,117 | 0.54× |
| 5 | gogo/protobuf (golang) | 586.97 | 7,261 | 137,723.00 | 283,849 | 2,506 | 0.51× |
| 6 | planetscale/vtprotobuf (golang) | 580.83 | 7,185 | 139,178.00 | 288,697 | 2,506 | 0.51× |
| 7 | prost (rust) | 505.78 | 6,257 | 159,830.59 | 328,221 | 2,423 | 0.44× |
| 8 | cloudwego/fastpb (golang) | 416.68 | 5,154 | 194,009.00 | 290,499 | 2,524 | 0.36× |
| 9 | google.golang.org/protobuf (golang) | 182.88 | 2,262 | 442,022.00 | 378,114 | 11,900 | 0.16× |

### ValueTypes Protobuf encode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf encode MB/s 排行榜](charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf encode ops/s 排行榜](charts/valuetypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 18,535.97 | 314,169,023 | 3.18 | 0 | 0 | 1.46× |
| 2 | **BaoHuLu (golang)（基线）** | 12,715.52 | 215,517,241 | 4.64 | 0 | 0 | 1.00× |
| 3 | **BaoHuLu (csharp)** | 9,580.03 | 162,373,404 | 6.16 | 0 | N/A | 0.75× |
| 4 | planetscale/vtprotobuf (golang) | 4,983.11 | 84,459,459 | 11.84 | 0 | 0 | 0.39× |
| 5 | gogo/protobuf (golang) | 4,920.77 | 83,402,836 | 11.99 | 0 | 0 | 0.39× |
| 6 | prost (rust) | 3,691.19 | 62,562,563 | 15.98 | 0 | 0 | 0.29× |
| 7 | quick-protobuf (rust) | 2,389.05 | 40,492,387 | 24.70 | 0 | 0 | 0.19× |
| 8 | cloudwego/fastpb (golang) | 1,593.30 | 27,005,131 | 37.03 | 0 | 0 | 0.13× |
| 9 | google.golang.org/protobuf (golang) | 822.76 | 13,945,056 | 71.71 | 0 | 0 | 0.06× |

### ValueTypes Protobuf decode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf decode MB/s 排行榜](charts/valuetypes_protobuf_decode.svg)

![ValueTypes Protobuf decode ops/s 排行榜](charts/valuetypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 5,543.03 | 93,949,643 | 10.64 | 0 | 0 | 1.87× |
| 2 | **BaoHuLu (csharp)** | 3,645.08 | 61,781,023 | 16.19 | 0 | N/A | 1.23× |
| 3 | gogo/protobuf (golang) | 3,266.89 | 55,370,986 | 18.06 | 0 | 0 | 1.10× |
| 4 | planetscale/vtprotobuf (golang) | 3,263.27 | 55,309,735 | 18.08 | 0 | 0 | 1.10× |
| 5 | **BaoHuLu (golang)（基线）** | 2,966.31 | 50,276,521 | 19.89 | 0 | 0 | 1.00× |
| 6 | quick-protobuf (rust) | 2,805.78 | 47,555,640 | 21.03 | 0 | 0 | 0.95× |
| 7 | prost (rust) | 2,228.10 | 37,764,350 | 26.48 | 0 | 0 | 0.75× |
| 8 | cloudwego/fastpb (golang) | 1,065.56 | 18,060,321 | 55.37 | 0 | 0 | 0.36× |
| 9 | google.golang.org/protobuf (golang) | 856.31 | 14,513,788 | 68.90 | 0 | 0 | 0.29× |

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

## 结论

- **AllTypes JSON encode**：第一名 BaoHuLu (rust)（3,899.18 MB/s），BaoHuLu (golang) 第 3/14（1,657.22 MB/s，为第一名的 0.43×）；BaoHuLu (csharp) 第 4。
- **AllTypes JSON decode**：第一名 simdjson v5.5.0 (c++)（1,819.35 MB/s；与第 2 名 BaoHuLu (rust) 只差 0.74%，属于测量误差范围内的并列），BaoHuLu (golang) 第 4/15（840.14 MB/s，为第一名的 0.46×）；BaoHuLu (rust) 第 2、BaoHuLu (csharp) 第 3。
- **ValueTypes JSON encode**：第一名 BaoHuLu (rust)（4,770.91 MB/s），BaoHuLu (golang) 第 3/14（2,930.77 MB/s，为第一名的 0.61×）；BaoHuLu (csharp) 第 2。
- **ValueTypes JSON decode**：第一名 BaoHuLu (rust)（2,988.69 MB/s），BaoHuLu (golang) 第 2/15（2,853.28 MB/s，为第一名的 0.95×）；BaoHuLu (csharp) 第 4。
- **AllTypes Protobuf encode**：第一名 BaoHuLu (rust)（9,086.01 MB/s），BaoHuLu (golang) 第 5/9（1,398.07 MB/s，为第一名的 0.15×）；BaoHuLu (csharp) 第 2。
- **AllTypes Protobuf decode**：第一名 BaoHuLu (rust)（2,178.61 MB/s），BaoHuLu (golang) 第 2/9（1,149.70 MB/s，为第一名的 0.53×）；BaoHuLu (csharp) 第 3。
- **ValueTypes Protobuf encode**：第一名 BaoHuLu (rust)（18,535.97 MB/s），BaoHuLu (golang) 第 2/9（12,715.52 MB/s，为第一名的 0.69×）；BaoHuLu (csharp) 第 3。
- **ValueTypes Protobuf decode**：第一名 BaoHuLu (rust)（5,543.03 MB/s），BaoHuLu (golang) 第 5/9（2,966.31 MB/s，为第一名的 0.54×）；BaoHuLu (csharp) 第 2。

- **JSON encode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、sonic-rs (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **JSON decode 超过 BaoHuLu (golang) 的库**：simdjson v5.5.0 (c++)、BaoHuLu (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **Protobuf encode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、prost (rust)、quick-protobuf (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **Protobuf decode 超过 BaoHuLu (golang) 的库**：planetscale/vtprotobuf (golang)、gogo/protobuf (golang)、BaoHuLu (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。

- **AllTypes Protobuf decode 的分配优势**：BaoHuLu (golang) 为 62 allocs/op，对比 google.golang.org/protobuf (golang) 11,900、planetscale/vtprotobuf (golang) 2,506、cloudwego/fastpb (golang) 2,524、gogo/protobuf (golang) 2,506、BaoHuLu (rust) 0、prost (rust) 2,423、quick-protobuf (rust) 2,117；这来自 `Readonly*` + `Reset()` 对 map/slice 容量的复用（字符串 arena 在 `Reset()` 后重建）。
- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。
- **Rust 库对比**：JSON 方面，sonic-rs 的 AllTypes 编码为 BaoHuLu 的 1.30×、ValueTypes 编码为 0.99×；AllTypes 解码 simd-json 为 BaoHuLu 的 0.99×、sonic-rs 为 0.87×，ValueTypes 解码 sonic-rs 为 0.64×、simd-json 为 0.50×（BaoHuLu 的 JSON 解码用单遍读取器 `jsonscan`），但 AllTypes 解码要 1,878～2,121 allocs/op（BaoHuLu 62）。Protobuf 方面，quick-protobuf 的 AllTypes 编码为 BaoHuLu 的 1.62×、prost 为 1.10×；其余 3 个 Protobuf 维度 BaoHuLu 领先：ValueTypes 编码 4.6 ns/op（prost 16.0、quick-protobuf 24.7），AllTypes 解码 70,313.0 ns/op（quick-protobuf 129,467.2、prost 159,830.6；即使是零拷贝 `Cow` 版本 115,146.5、hashbrown 版本 104,578.8 ns/op 也仍落后）。这与 BaoHuLu `Readonly*` + `Reset()` 复用 map/slice 容量的 设计一致（62 allocs/op），而 Rust 库在“每次新建对象”的口径下要逐条分配。Rust 编码领先的主因是 map 迭代：2026-12-26 Apple M5 拆解实验中，遍历一个 map entry Go 需要 4.24 ns（每个元素一次非内联的 `runtime.mapIterNext`），Rust 只要 0.51 ns；BaoHuLu 的 AllTypes Protobuf 编码约一半时间（≈30 µs / 60 µs）花在 map 迭代上，扣除后与 quick-protobuf 写字节的成本（≈30 µs）几乎相同，而 quick-protobuf 遍历 map 的次数反而多 1.8 倍。JSON 编码的 profile 中 map 迭代也约占 BaoHuLu 的 21%。因此减少 map 遍历次数（例如嵌套消息先预留长度前缀、写完后回填，避免 `ProtobufSize` + 写入两遍遍历）是 BaoHuLu AllTypes 编码最直接的优化方向。

完整原始结果见 [results.json](results.json)，原始 `go test` / native / Rust / BenchmarkDotNet 输出见 [`raw/`](raw/)。
