# BaoHuLu 序列化/反序列化性能对比报告

本报告把 BaoHuLu 的 3 个实现（BaoHuLu (golang)、BaoHuLu (rust)、BaoHuLu (csharp)）与其它 JSON/protobuf 库放在一起比较，共 21 个库（golang 14 个、rust 5 个、csharp 1 个、c++ 1 个），覆盖 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode，共 8 个核心维度。所有代码位于 [`test/benchmark/`](..)。

**库名后的括号是实现语言**（golang / rust / csharp / c++）。所有比值都以 **BaoHuLu (golang)** 为基线；正文中不带语言后缀的“BaoHuLu”也指 golang 版。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-31T14:11:31+08:00 |
| 操作系统 | Linux 6.14.0-37-generic |
| 架构 | x86_64 |
| CPU | Intel(R) Core(TM) Ultra 7 265KF (20 logical CPUs) |
| 报告目录 | `test/benchmark/reports_linux_amd64_20261231_1352` |
| Go | go version go1.27.5 linux/amd64 (linux/amd64) |
| C++ 编译器 | Ubuntu clang version 18.1.3 (1ubuntu1) |
| Rust | rustc 1.99.0 (b940084d7 2026-09-28)；`RUSTFLAGS=-C target-cpu=native`；release + `lto="fat"` + `codegen-units=1`；crates（Cargo.lock）：hashbrown 0.17.2、pb-rs 0.10.0、prost 0.14.6、prost-build 0.14.6、quick-protobuf 0.8.1、serde 1.0.230、simd-json 0.19.0、sonic-rs 0.5.12 |
| .NET | .NET 10.0.11 (10.0.11, 10.0.1126.37416)（RyuJIT）；SDK 10.0.400；BenchmarkDotNet 0.15.8；Release；job：launchCount=5、warmupCount=5、iterationCount=10、iterationTime=250ms |
| CPU 绑定 | `8-19`（E-core；本机 P-core: `0-7`，E-core: `8-19`）；GOMAXPROCS=12。`go test` 测试进程、C++ simdjson、Rust benchmark、C# BenchmarkDotNet 进程都继承该 CPU 亲和性 |
| 系统负载 | loadavg（1/5/15 分钟）开始 `11.72 22.42 15.47`，结束 `2.56 2.95 6.38`；机器为多用户共享，未绑定的其它进程不受限制 |
| 调频 | governor `powersave`，EPP `balance_performance`，绑定核心最高 4.6 GHz |
| 命令 | `go test <package> -run '^$' -bench . -benchmem -benchtime=1s -count=5`；Rust：`./rust/run.sh --libs <ids> --samples 5 --duration-ms 1000`；C#（`csharp/` 目录）：`dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.<Class>.*' --launchCount 5 --warmupCount 5 --iterationCount 10 --iterationTime 250`；C++ simdjson 使用 `-O3 -std=c++17 -march=native -DNDEBUG -DSIMDJSON_EXCEPTIONS=0` |
| 采样 | benchtime `1s`，`-count=5`；表中取中位数；C# 为 BenchmarkDotNet 全部 launch 的实际迭代取中位数 |
| 复现 | `python3 scripts/bench_report.py --cpus 8-19 --reports-dir reports_linux_amd64_20261231_1352 --benchtime 1s --count 5` |

## 数据与口径

| 消息 | JSON 字节 | Protobuf 字节 |
|---|---:|---:|
| AllTypes | 128,234 | 80,839 |
| ValueTypes | 232 | 59 |

- `AllTypes` 包含所有 protobuf wire type、多个 101 项 map/slice（覆盖全部 map key 类型）、含转义字符的字符串、bytes、枚举、嵌套消息和递归字段；`ValueTypes` 只包含标量/枚举字段。
- 核心指标是每秒处理字节数（MB/s）：`bytes / (ns/op) * 10^9 / 10^6`。同时给出 ops/sec、ns/op、B/op、allocs/op。
- MB/s 使用 canonical payload 大小。`go-faster/jx`、`bytedance/sonic`、`json-iterator`、`easyjson` 在 AllTypes 上会把 `\b`/`\f` 写成 `\u0008`/`\u000c`，输出多 24 字节（0.019%）；为公平比较语义相同的数据，统一按 canonical 大小计算。
- JSON encode 主指标优先使用各库的复用 buffer/append API；`easyjson` 使用复用 `jwriter.Writer`，分配版在附录。Protobuf encode 主指标使用各库的安全复用 buffer API，并把必需的 size 计算计入计时：`vtprotobuf.MarshalToVT`、`gogo.MarshalTo`、`fastpb.Size+FastWrite`、`google MarshalAppend`、`BaoHuLu ToProtobuf`。
- Decode 每个迭代都会重置目标对象：BaoHuLu 复用 `Readonly*` 并在每次解码后调用 `Reset()`（保留 map/slice 容量与 parser cache；字符串 arena 在 `Reset()` 时释放、下次解码重建），其它库使用零值结构体（BaoHuLu 的复用是其 API 设计的一部分，因此 AllTypes decode 分配显著更低；这不是遗漏 reset）。
- map 迭代顺序不确定，但所有编码器的 protobuf/JSON 字节长度一致（除上面 24 字节转义差异，以及下文 prost 省略默认 map key 的 122 字节差异），语义一致性由各包测试验证。
- `simdjson` 的 Go 包（minio/simdjson-go）在本机 amd64 AVX2+CLMUL 上已运行，结果见 [simdjson 报告](simdjson.md)，但不计入排行榜；C++ simdjson v5.5.0 在同一台机器上运行。全局榜单使用 DOM parse + 全量遍历作为主指标（最接近 decode 全部字段），on-demand 和 parse-only 放在附录；它不物化 Go struct。
- **Rust 库**（标注 `(rust)`）：`rust/` 下的独立 crate，由 `rust/run.sh` 构建（release + LTO + `-C target-cpu=native`）并运行，读取同一份 canonical 数据，运行前先做正确性校验。编码输入与 Go 一样先在代码中构造结构体（`rust/src/benchdata.rs` 逐字段对应 `benchdata.NewAllTypes()`，并校验与 canonical 数据相等），再序列化该结构体；计时循环的输出经过 `black_box`，计时后再校验该输出。计时为“ramp 预热 + 固定迭代次数 × 样本数”取中位数；B/op、allocs/op 由计数 `GlobalAlloc`（包装默认 `System` 分配器）在计时之外单独统计。口径与 Go 第三方库一致：编码复用调用方 buffer（prost/quick-protobuf 的 size 计算计入计时），解码每次构造新对象，字符串/bytes/map key 从输入复制；map 一律使用库默认生成的 `std::collections::HashMap`（SipHash-1-3）。
- Rust JSON 库（sonic-rs、simd-json）通过 serde 驱动同一份手写模型（`rust/src/json_model.rs`），输出与 canonical 等长；simd-json 原地解析，主指标每次迭代把输入拷贝到复用 buffer（计入计时）并复用 `Buffers`。prost 省略 map entry 中等于默认值的 key（如 key 0），AllTypes 输出 80,717 字节（少 122 字节，语义一致），MB/s 仍按 canonical 大小计算。quick-protobuf 主指标使用 owned（`String`/`Vec<u8>`）生成代码，零拷贝 `Cow` 与 hashbrown map 版本见 [quick_protobuf 报告](quick_protobuf.md) 附录。Rust 解码计时包含上一次结果的 drop；Go 的 GC 由后台 worker 并发完成，两者回收成本的计入方式不同。
- **C# 库**（标注 `(csharp)`）：目前只有 BaoHuLu (csharp)，即 `csharp/` 下 BenchmarkDotNet 项目（.NET 10，Release）中的 `BaoHuLuBenchmarks` 类；运行前先执行 `verify` 校验编码输出和解码结果。口径与 golang 版相同：编码复用调用方的 `RentedBuffer`，解码复用 `Readonly*` 并在每次解码后 `Reset()`。B/op 为 `MemoryDiagnoser` 统计的托管堆分配；.NET 不提供分配次数，allocs/op 记为 N/A。C# 版 JSON 把 64 位整数写成带引号的字符串（AllTypes 多 3,060 字节、ValueTypes 多 10 字节），MB/s 仍按 canonical 大小计算。与 System.Text.Json、SpanJson、Google.Protobuf 等 C# 库的对比见 C# 报告（`csharp/scripts/bench_report.py`）。

## BaoHuLu 三种语言实现对比

同一份 schema（`proto/bench.proto`）分别由 `builtin:golang`、`builtin:rust`、`builtin:csharp` 模板生成，三者的 API 形状相同：编码追加到调用方复用的 buffer，解码复用只读对象、每次之后 `Reset()`（rust 为 `reset()`）。括号中的“第 N/M”是在下文排行榜（所有语言的库一起排）中的名次，倍数为相对 BaoHuLu (golang) 的 MB/s 比值；每行最快的实现加粗。

![BaoHuLu 三种语言实现对比](charts/baohulu_languages.svg)

| 维度 | BaoHuLu (golang) | BaoHuLu (rust) | BaoHuLu (csharp) |
|---|---:|---:|---:|
| AllTypes JSON encode | 1,182.98 MB/s（第 3/14） | **2,722.88 MB/s（第 1/14，2.30×）** | 819.68 MB/s（第 7/14，0.69×） |
| AllTypes JSON decode | 542.20 MB/s（第 4/15） | **1,286.30 MB/s（第 1/15，2.37×）** | 780.48 MB/s（第 3/15，1.44×） |
| ValueTypes JSON encode | 2,354.13 MB/s（第 2/14） | **2,825.89 MB/s（第 1/14，1.20×）** | 1,651.99 MB/s（第 3/14，0.70×） |
| ValueTypes JSON decode | 2,010.40 MB/s（第 2/15） | **2,192.55 MB/s（第 1/15，1.09×）** | 1,641.37 MB/s（第 3/15，0.82×） |
| AllTypes Protobuf encode | 883.89 MB/s（第 5/9） | **6,569.17 MB/s（第 1/9，7.43×）** | 1,491.22 MB/s（第 3/9，1.69×） |
| AllTypes Protobuf decode | 702.09 MB/s（第 3/9） | **1,262.84 MB/s（第 1/9，1.80×）** | 750.03 MB/s（第 2/9，1.07×） |
| ValueTypes Protobuf encode | **9,830.06 MB/s（第 1/9）** | 7,400.90 MB/s（第 3/9，0.75×） | 7,401.21 MB/s（第 2/9，0.75×） |
| ValueTypes Protobuf decode | 2,564.10 MB/s（第 2/9） | **2,671.86 MB/s（第 1/9，1.04×）** | 2,153.95 MB/s（第 3/9，0.84×） |

每次操作的耗时 · B/op · allocs/op（.NET 不提供分配次数，记为 N/A）：

| 维度 | BaoHuLu (golang) | BaoHuLu (rust) | BaoHuLu (csharp) |
|---|---:|---:|---:|
| AllTypes JSON encode | 108.40 µs · 0 B · 0 | 47.10 µs · 0 B · 0 | 156.44 µs · 0 B · N/A |
| AllTypes JSON decode | 236.50 µs · 177,372 B · 62 | 99.69 µs · 0 B · 0 | 164.30 µs · 370,040 B · N/A |
| ValueTypes JSON encode | 98.55 ns · 0 B · 0 | 82.10 ns · 0 B · 0 | 140.44 ns · 0 B · N/A |
| ValueTypes JSON decode | 115.40 ns · 0 B · 0 | 105.81 ns · 0 B · 0 | 141.35 ns · 0 B · N/A |
| AllTypes Protobuf encode | 91.46 µs · 0 B · 0 | 12.31 µs · 0 B · 0 | 54.21 µs · 0 B · N/A |
| AllTypes Protobuf decode | 115.14 µs · 129,810 B · 62 | 64.01 µs · 0 B · 0 | 107.78 µs · 394,952 B · N/A |
| ValueTypes Protobuf encode | 6.00 ns · 0 B · 0 | 7.97 ns · 0 B · 0 | 7.97 ns · 0 B · N/A |
| ValueTypes Protobuf decode | 23.01 ns · 0 B · 0 | 22.08 ns · 0 B · 0 | 27.39 ns · 0 B · N/A |

- **BaoHuLu (golang)**：在全部库中排第 1 的维度 1/8 个。
- **BaoHuLu (rust)**：在全部库中排第 1 的维度 7/8 个；相对 golang 版：7 个维度更快，1 个维度更慢（ValueTypes Protobuf encode 0.75×）。
- **BaoHuLu (csharp)**：在全部库中排第 1 的维度 0/8 个；相对 golang 版：3 个维度更快，5 个维度更慢（AllTypes JSON encode 0.69×、ValueTypes JSON encode 0.70×、ValueTypes JSON decode 0.82×、ValueTypes Protobuf encode 0.75×、ValueTypes Protobuf decode 0.84×）。

慢于 golang 版的维度：

- **BaoHuLu (rust) · ValueTypes Protobuf encode**（0.75×）：这次运行使用的是优化前的 rust 版：顶层编码以 `&mut Writer` 调用非内联的 `write_pb`，4 个字的游标每次经栈内存传递（约 2 ns）；`Writer::new` 把 buffer 基址和长度合成一条 `ldp`，紧跟在调用方 `buf.clear()` 之后读到刚写入的长度，store-to-load forwarding 失败（约 1.3 ns）。之后改为每个 message 一个非内联的 `pb::encode`（内联 `write_fields`）并新增 `Writer::with_reserve`，同机约 3.5～4.0 ns，快于 Go 版（见 CHANGE_LOG）。
- **BaoHuLu (csharp) · AllTypes JSON encode**（0.69×）：C# 版把 64 位整数写成带引号的字符串，AllTypes 输出 131,294 字节（比 canonical 多 3,060 字节，MB/s 仍按 canonical 计算）；其余写法与 Go 版相同（逐字段追加到复用 buffer）。
- **BaoHuLu (csharp) · ValueTypes JSON decode**（0.82×）：两者都是单遍读取、0 B/op。差别在字段名匹配：Go 版按 ToJSON 顺序预测下一个字段名，两次 8 字节比较即可确认，不扫描 key；C# 版 `NextMember` 先扫出成员名，再依次与各字段名 `SequenceEqual`（第 k 个字段要比较 k 次）。
- **BaoHuLu (csharp) · ValueTypes Protobuf encode**（0.75×）：两者都按最大长度一次预留后写入 14 个标量；Go 版的写入全部使用无边界检查的 `PutVarintNoCheck` / `PutFixed*NoCheck`。

rust / csharp 版快于 golang 版的维度及原因见下一节；各实现的完整结果和附录见 [baohulu.md](baohulu.md)、[baohulu_rust.md](baohulu_rust.md)、[baohulu_csharp.md](baohulu_csharp.md)。

## 超过 BaoHuLu (golang) 的库及原因

### simdjson (c++)

- **AllTypes JSON decode**：本库 1,228.20 MB/s，BaoHuLu (golang) 542.20 MB/s，快 **2.27×**。
  - C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近。

### BaoHuLu (rust)

- **AllTypes JSON encode**：本库 2,722.88 MB/s，BaoHuLu (golang) 1,182.98 MB/s，快 **2.30×**。
  - 与 Go 版同样逐字段追加到复用 buffer，但：map 迭代被内联为 hashbrown 按控制字节组的位掩码扫描（Go 每个元素一次非内联的 `runtime.mapIterNext`，约占 Go `ToJSON` 的 21%）；整数格式化内联为两位查表；对象成员一律先写逗号、闭合时把第一个逗号改成 `{`，省去每个字段的“是否第一个成员”判断；写游标在整个函数内保存在寄存器中。
- **AllTypes JSON decode**：本库 1,286.30 MB/s，BaoHuLu (golang) 542.20 MB/s，快 **2.37×**。
  - 流式解析，不建 AST（Go 版同样单遍读取，用 `jsonscan`）；字段名按 8/4/2 字节字比较；字符串借用输入，只有含转义的字符串和 base64 bytes 才需要 owned 缓冲区，而 `reset()` 会把这些缓冲区还给每线程池供下次解码复用；`reset()` 同时保留 map 容量和嵌套 message 的容器，因此复用对象时为 0 allocs/op。
- **ValueTypes JSON encode**：本库 2,825.89 MB/s，BaoHuLu (golang) 2,354.13 MB/s，快 **1.20×**。
  - 14 个标量字段：整数两位查表格式化、浮点数用 ryu 最短表示（与 Go 输出逐字节一致），成员先写逗号最后回填 `{`，写游标在寄存器中，没有任何函数调用开销。
- **ValueTypes JSON decode**：本库 2,192.55 MB/s，BaoHuLu (golang) 2,010.40 MB/s，快 **1.09×**。
  - 单遍流式扫描直接写字段：读取器只有两个指针、整个循环在寄存器中；字段名字比较；整数逐位累加、浮点数走 Clinger 快速路径（尾数 < 2^53 且 |指数| ≤ 22 时一次乘/除即为正确舍入结果）。Go 版（`jsonscan`）同样单遍读取，并按 ToJSON 顺序预测字段名；差别在调用方式：Go 版每个成员调用一次非内联的 `Next` 和一个泛型 helper，游标经 `*Decoder` 在内存中读写。
- **AllTypes Protobuf encode**：本库 6,569.17 MB/s，BaoHuLu (golang) 883.89 MB/s，快 **7.43×**。
  - 单遍正向写入：map entry 与嵌套 message 的长度前缀先占 1 字节、写完回填（≥128 字节时整体后移一次），不需要 Go 版对嵌套 message 先 `ProtobufSize()` 再写入的两遍遍历；tag 在编译期算出、一次写入；标量 map entry 的长度前缀永远是 1 字节，整条 entry 只做一次容量检查；hashbrown 迭代内联。
- **AllTypes Protobuf decode**：本库 1,262.84 MB/s，BaoHuLu (golang) 702.09 MB/s，快 **1.80×**。
  - 字符串和 bytes 零拷贝借用输入（Go 版要复制进 arena）；`reset()` 复用 map 容量和嵌套 message（`next`、`children` 值）的对象池；map 首次填充前数出紧邻的同字段 entry 个数一次性 reserve；tag 和 varint 的 1~2 字节快速路径内联，读取器在寄存器中。
- **ValueTypes Protobuf decode**：本库 2,671.86 MB/s，BaoHuLu (golang) 2,564.10 MB/s，快 **1.04×**。
  - 按完整 tag 值（字段号 + wire type）一次 match 分派为跳转表，varint 单字节快速路径内联，读取器两个指针始终在寄存器中；Go 版每字段还要额外检查 wire type。

### sonic-rs (rust)

- **AllTypes JSON encode**：本库 1,360.36 MB/s，BaoHuLu (golang) 1,182.98 MB/s，快 **1.15×**。
  - Apple M5（darwin/arm64）上的 CPU profile：BaoHuLu `AllTypes.ToJSON` 约 21% 时间在 Go 运行时 map 迭代（`runtime.mapIterNext`，每个元素一次非内联调用），约 25% 在 `strconv.AppendInt/AppendUint`（10 个整数 key map 的 key 和值），约 17% 在逐字节查表转义的 `utils.EncodeJSONString`。sonic-rs 的 serde 派生代码按具体类型单态化，`HashMap` 迭代和 itoa 整数格式化都内联进序列化代码，profile 热点只剩 SIMD 字符串转义（`serialize_str`）和 memcpy；输出用 `reserve_with` 预留后裸指针写入复用 buffer，0 allocs/op。

### prost (rust)

- **AllTypes Protobuf encode**：本库 1,202.59 MB/s，BaoHuLu (golang) 883.89 MB/s，快 **1.36×**。
  - prost 同样享有 Rust `HashMap` 内联迭代的低成本（见 quick-protobuf 报告中的拆解：Go 4.24 ns/entry，Rust 0.51 ns/entry），但 Apple M5 上的 profile 显示它约 44% 时间在非内联的 `encode_varint`（逐字节 `BufMut::put_u8`），写字节部分明显慢于 quick-protobuf，把 map 迭代上的优势基本抵消，因此只比 BaoHuLu 略快；另外 prost 省略 map entry 中的默认 key，少写 122 字节。

### quick-protobuf (rust)

- **AllTypes Protobuf encode**：本库 1,913.66 MB/s，BaoHuLu (golang) 883.89 MB/s，快 **2.17×**。
  - 两者做的是同一类工作（每个 map entry 都写 tag、长度、key、value），而且 quick-protobuf 做得更多：`get_size()` 先算整棵树，写 `next`/`children` 时 `Writer::write_message` 又各算一次，每次编码共遍历 map entry 12,726 次，BaoHuLu 只需 7,070 次（顶层 1 次，`next`、`children[0]` 各 2 次）。2026-12-26 在 Apple M5 上的拆解实验：只遍历一遍全部 4,243 个 map entry、不编码，Go 需要 18.0 µs（4.24 ns/entry，`for range` 每个元素一次非内联的 `runtime.mapIterNext` 调用），Rust 只要 2.18 µs（0.51 ns/entry，hashbrown 迭代器内联为按控制字节组的位掩码扫描）。按访问次数折算，map 迭代在 BaoHuLu 中约占 30 µs，在 quick-protobuf 中约 6.5 µs；扣除迭代后两者写字节的部分都约 30 µs，几乎相同。也就是说差距几乎全部来自 Go 的 map 迭代开销，而不是 quick-protobuf 少做了工作。（整棵树的 size 计算：quick-protobuf `get_size()` 4.45 µs，BaoHuLu `ProtobufSize()` 20.0 µs，差别同样主要来自 map 迭代。）

### BaoHuLu (csharp)

- **AllTypes JSON decode**：本库 780.48 MB/s，BaoHuLu (golang) 542.20 MB/s，快 **1.44×**。
  - 单遍流式读取、直接写字段，不建 AST（Go 版同样单遍读取，用 `jsonscan`）；成员名按长度 + 字比较；数字直接在 UTF-8 字节上解析；map/list 由泛型 helper 读取（JIT 特化后内联）；短 ASCII 字符串（map key 等）经每线程缓存复用同一个 string 实例。代价是分配更多：370 KB/op，Go 版 177 KB/op。
- **AllTypes Protobuf encode**：本库 1,491.22 MB/s，BaoHuLu (golang) 883.89 MB/s，快 **1.69×**。
  - 与 Go 版算法相同（嵌套 message / map entry 先算 `ProtobufSize()` 再写入），差别在 map 遍历：Go 每个元素一次非内联的 `runtime.mapIterNext`（2026-12-26 Apple M5 实测 4.24 ns/entry，约占 Go 版 AllTypes protobuf 编码一半时间），而 .NET `Dictionary` 的 struct 枚举器是对内部 entries 数组的顺序扫描，可被 JIT 内联。
- **AllTypes Protobuf decode**：本库 750.03 MB/s，BaoHuLu (golang) 702.09 MB/s，快 **1.07×**。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON encode MB/s 排行榜](charts/alltypes_json_encode.svg)

![AllTypes JSON encode ops/s 排行榜](charts/alltypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 2,722.88 | 21,234 | 47,095.04 | 0 | 0 | 2.30× |
| 2 | sonic-rs (rust) | 1,360.36 | 10,608 | 94,264.71 | 0 | 0 | 1.15× |
| 3 | **BaoHuLu (golang)（基线）** | 1,182.98 | 9,225 | 108,399.00 | 0 | 0 | 1.00× |
| 4 | bytedance/sonic (golang) | 1,043.67 | 8,139 | 122,868.00 | 140,200 | 46 | 0.88× |
| 5 | simd-json (rust) | 999.48 | 7,794 | 128,301.35 | 0 | 0 | 0.84× |
| 6 | mailru/easyjson (golang) | 843.15 | 6,575 | 152,089.00 | 1,188 | 13 | 0.71× |
| 7 | **BaoHuLu (csharp)** | 819.68 | 6,392 | 156,444.13 | 0 | N/A | 0.69× |
| 8 | francoispqt/gojay (golang) | 717.15 | 5,592 | 178,811.00 | 0 | 0 | 0.61× |
| 9 | go-faster/jx (golang) | 493.98 | 3,852 | 259,592.00 | 0 | 0 | 0.42× |
| 10 | json-iterator/go (golang) | 465.95 | 3,634 | 275,210.00 | 151,039 | 269 | 0.39× |
| 11 | encoding/json/v2 (golang) | 339.51 | 2,648 | 377,701.00 | 132,602 | 89 | 0.29× |
| 12 | goccy/go-json (golang) | 263.86 | 2,058 | 485,984.00 | 131,541 | 2 | 0.22× |
| 13 | encoding/json (golang) | 150.12 | 1,171 | 854,229.00 | 427,829 | 3,878 | 0.13× |
| 14 | segmentio/encoding/json (golang) | 137.64 | 1,073 | 931,693.00 | 308,075 | 8,354 | 0.12× |

### AllTypes JSON decode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON decode MB/s 排行榜](charts/alltypes_json_decode.svg)

![AllTypes JSON decode ops/s 排行榜](charts/alltypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 1,286.30 | 10,031 | 99,692.32 | 0 | 0 | 2.37× |
| 2 | simdjson v5.5.0 (c++) | 1,228.20 | 9,578 | 104,408.16 | N/A | N/A | 2.27× |
| 3 | **BaoHuLu (csharp)** | 780.48 | 6,086 | 164,301.34 | 370,040 | N/A | 1.44× |
| 4 | **BaoHuLu (golang)（基线）** | 542.20 | 4,228 | 236,505.00 | 177,372 | 62 | 1.00× |
| 5 | simd-json (rust) | 450.26 | 3,511 | 284,801.54 | 1,028,681 | 1,878 | 0.83× |
| 6 | sonic-rs (rust) | 416.24 | 3,246 | 308,078.40 | 321,233 | 2,121 | 0.77× |
| 7 | bytedance/sonic (golang) | 346.88 | 2,705 | 369,682.00 | 412,995 | 1,428 | 0.64× |
| 8 | go-faster/jx (golang) | 290.06 | 2,262 | 442,102.00 | 354,004 | 3,448 | 0.53× |
| 9 | goccy/go-json (golang) | 279.27 | 2,178 | 459,168.00 | 285,283 | 2,520 | 0.52× |
| 10 | mailru/easyjson (golang) | 254.41 | 1,984 | 504,037.00 | 271,250 | 2,506 | 0.47× |
| 11 | segmentio/encoding/json (golang) | 209.28 | 1,632 | 612,733.00 | 286,074 | 2,607 | 0.39× |
| 12 | json-iterator/go (golang) | 170.61 | 1,330 | 751,617.00 | 477,477 | 16,335 | 0.31× |
| 13 | encoding/json/v2 (golang) | 154.44 | 1,204 | 830,312.00 | 283,250 | 1,966 | 0.28× |
| 14 | francoispqt/gojay (golang) | 150.66 | 1,175 | 851,145.00 | 410,322 | 5,669 | 0.28× |
| 15 | encoding/json (golang) | 132.59 | 1,034 | 967,141.00 | 283,250 | 1,966 | 0.24× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 为 313.81 MB/s（不计入排名），详见 [simdjson 报告](simdjson.md)。

### ValueTypes JSON encode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON encode MB/s 排行榜](charts/valuetypes_json_encode.svg)

![ValueTypes JSON encode ops/s 排行榜](charts/valuetypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 2,825.89 | 12,180,565 | 82.10 | 0 | 0 | 1.20× |
| 2 | **BaoHuLu (golang)（基线）** | 2,354.13 | 10,147,133 | 98.55 | 0 | 0 | 1.00× |
| 3 | **BaoHuLu (csharp)** | 1,651.99 | 7,120,647 | 140.44 | 0 | N/A | 0.70× |
| 4 | sonic-rs (rust) | 1,595.82 | 6,878,525 | 145.38 | 0 | 0 | 0.68× |
| 5 | bytedance/sonic (golang) | 1,483.38 | 6,393,862 | 156.40 | 271 | 2 | 0.63× |
| 6 | goccy/go-json (golang) | 1,106.87 | 4,770,992 | 209.60 | 240 | 1 | 0.47× |
| 7 | segmentio/encoding/json (golang) | 1,081.59 | 4,662,005 | 214.50 | 240 | 1 | 0.46× |
| 8 | simd-json (rust) | 988.62 | 4,261,303 | 234.67 | 0 | 0 | 0.42× |
| 9 | francoispqt/gojay (golang) | 885.16 | 3,815,338 | 262.10 | 0 | 0 | 0.38× |
| 10 | mailru/easyjson (golang) | 819.79 | 3,533,569 | 283.00 | 576 | 3 | 0.35× |
| 11 | go-faster/jx (golang) | 628.05 | 2,707,093 | 369.40 | 0 | 0 | 0.27× |
| 12 | json-iterator/go (golang) | 492.36 | 2,122,241 | 471.20 | 240 | 1 | 0.21× |
| 13 | encoding/json (golang) | 427.10 | 1,840,943 | 543.20 | 352 | 2 | 0.18× |
| 14 | encoding/json/v2 (golang) | 385.45 | 1,661,406 | 601.90 | 352 | 2 | 0.16× |

### ValueTypes JSON decode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON decode MB/s 排行榜](charts/valuetypes_json_decode.svg)

![ValueTypes JSON decode ops/s 排行榜](charts/valuetypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 2,192.55 | 9,450,635 | 105.81 | 0 | 0 | 1.09× |
| 2 | **BaoHuLu (golang)（基线）** | 2,010.40 | 8,665,511 | 115.40 | 0 | 0 | 1.00× |
| 3 | **BaoHuLu (csharp)** | 1,641.37 | 7,074,883 | 141.35 | 0 | N/A | 0.82× |
| 4 | simdjson v5.5.0 (c++) | 1,341.35 | 5,781,684 | 172.96 | N/A | N/A | 0.67× |
| 5 | goccy/go-json (golang) | 1,138.93 | 4,909,180 | 203.70 | 0 | 0 | 0.57× |
| 6 | sonic-rs (rust) | 1,071.13 | 4,616,954 | 216.59 | 0 | 0 | 0.53× |
| 7 | segmentio/encoding/json (golang) | 872.51 | 3,760,812 | 265.90 | 0 | 0 | 0.43× |
| 8 | go-faster/jx (golang) | 743.35 | 3,204,101 | 312.10 | 0 | 0 | 0.37× |
| 9 | simd-json (rust) | 715.13 | 3,082,443 | 324.42 | 1,368 | 1 | 0.36× |
| 10 | francoispqt/gojay (golang) | 689.25 | 2,970,885 | 336.60 | 240 | 1 | 0.34× |
| 11 | bytedance/sonic (golang) | 607.65 | 2,619,172 | 381.80 | 278 | 2 | 0.30× |
| 12 | mailru/easyjson (golang) | 513.16 | 2,211,900 | 452.10 | 0 | 0 | 0.26× |
| 13 | json-iterator/go (golang) | 286.31 | 1,234,111 | 810.30 | 208 | 14 | 0.14× |
| 14 | encoding/json/v2 (golang) | 248.95 | 1,073,077 | 931.90 | 0 | 0 | 0.12× |
| 15 | encoding/json (golang) | 208.26 | 897,666 | 1,114.00 | 0 | 0 | 0.10× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 为 276.12 MB/s（不计入排名），详见 [simdjson 报告](simdjson.md)。

### AllTypes Protobuf encode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf encode MB/s 排行榜](charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf encode ops/s 排行榜](charts/alltypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 6,569.17 | 81,262 | 12,305.81 | 0 | 0 | 7.43× |
| 2 | quick-protobuf (rust) | 1,913.66 | 23,672 | 42,243.22 | 0 | 0 | 2.17× |
| 3 | **BaoHuLu (csharp)** | 1,491.22 | 18,447 | 54,210.01 | 0 | N/A | 1.69× |
| 4 | prost (rust) | 1,202.59 | 14,876 | 67,220.82 | 0 | 0 | 1.36× |
| 5 | **BaoHuLu (golang)（基线）** | 883.89 | 10,934 | 91,458.00 | 0 | 0 | 1.00× |
| 6 | planetscale/vtprotobuf (golang) | 637.51 | 7,886 | 126,805.00 | 0 | 0 | 0.72× |
| 7 | gogo/protobuf (golang) | 636.23 | 7,870 | 127,060.00 | 3,072 | 3 | 0.72× |
| 8 | cloudwego/fastpb (golang) | 440.36 | 5,447 | 183,573.00 | 0 | 0 | 0.50× |
| 9 | google.golang.org/protobuf (golang) | 156.29 | 1,933 | 517,221.00 | 130,897 | 16,364 | 0.18× |

### AllTypes Protobuf decode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf decode MB/s 排行榜](charts/alltypes_protobuf_decode.svg)

![AllTypes Protobuf decode ops/s 排行榜](charts/alltypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 1,262.84 | 15,622 | 64,013.78 | 0 | 0 | 1.80× |
| 2 | **BaoHuLu (csharp)** | 750.03 | 9,278 | 107,781.22 | 394,952 | N/A | 1.07× |
| 3 | **BaoHuLu (golang)（基线）** | 702.09 | 8,685 | 115,140.00 | 129,810 | 62 | 1.00× |
| 4 | quick-protobuf (rust) | 368.21 | 4,555 | 219,544.80 | 320,044 | 2,117 | 0.52× |
| 5 | gogo/protobuf (golang) | 345.63 | 4,275 | 233,892.00 | 283,851 | 2,506 | 0.49× |
| 6 | planetscale/vtprotobuf (golang) | 344.10 | 4,257 | 234,927.00 | 288,699 | 2,506 | 0.49× |
| 7 | prost (rust) | 317.44 | 3,927 | 254,663.01 | 330,245 | 2,423 | 0.45× |
| 8 | cloudwego/fastpb (golang) | 248.36 | 3,072 | 325,492.00 | 290,499 | 2,524 | 0.35× |
| 9 | google.golang.org/protobuf (golang) | 116.45 | 1,441 | 694,184.00 | 378,114 | 11,900 | 0.17× |

### ValueTypes Protobuf encode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf encode MB/s 排行榜](charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf encode ops/s 排行榜](charts/valuetypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (golang)（基线）** | 9,830.06 | 166,611,130 | 6.00 | 0 | 0 | 1.00× |
| 2 | **BaoHuLu (csharp)** | 7,401.21 | 125,444,187 | 7.97 | 0 | N/A | 0.75× |
| 3 | **BaoHuLu (rust)** | 7,400.90 | 125,439,037 | 7.97 | 0 | 0 | 0.75× |
| 4 | quick-protobuf (rust) | 3,278.14 | 55,561,729 | 18.00 | 0 | 0 | 0.33× |
| 5 | prost (rust) | 2,713.77 | 45,996,044 | 21.74 | 0 | 0 | 0.28× |
| 6 | planetscale/vtprotobuf (golang) | 2,498.94 | 42,354,934 | 23.61 | 0 | 0 | 0.25× |
| 7 | gogo/protobuf (golang) | 2,423.00 | 41,067,762 | 24.35 | 0 | 0 | 0.25× |
| 8 | cloudwego/fastpb (golang) | 837.35 | 14,192,450 | 70.46 | 0 | 0 | 0.09× |
| 9 | google.golang.org/protobuf (golang) | 459.14 | 7,782,101 | 128.50 | 0 | 0 | 0.05× |

### ValueTypes Protobuf decode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf decode MB/s 排行榜](charts/valuetypes_protobuf_decode.svg)

![ValueTypes Protobuf decode ops/s 排行榜](charts/valuetypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 2,671.86 | 45,285,753 | 22.08 | 0 | 0 | 1.04× |
| 2 | **BaoHuLu (golang)（基线）** | 2,564.10 | 43,459,365 | 23.01 | 0 | 0 | 1.00× |
| 3 | **BaoHuLu (csharp)** | 2,153.95 | 36,507,547 | 27.39 | 0 | N/A | 0.84× |
| 4 | gogo/protobuf (golang) | 1,950.41 | 33,057,851 | 30.25 | 0 | 0 | 0.76× |
| 5 | planetscale/vtprotobuf (golang) | 1,945.27 | 32,970,656 | 30.33 | 0 | 0 | 0.76× |
| 6 | quick-protobuf (rust) | 1,559.61 | 26,434,047 | 37.83 | 0 | 0 | 0.61× |
| 7 | prost (rust) | 1,304.44 | 22,109,220 | 45.23 | 0 | 0 | 0.51× |
| 8 | cloudwego/fastpb (golang) | 616.45 | 10,448,229 | 95.71 | 0 | 0 | 0.24× |
| 9 | google.golang.org/protobuf (golang) | 543.28 | 9,208,103 | 108.60 | 0 | 0 | 0.21× |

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

- **AllTypes JSON encode**：第一名 BaoHuLu (rust)（2,722.88 MB/s），BaoHuLu (golang) 第 3/14（1,182.98 MB/s，为第一名的 0.43×）；BaoHuLu (csharp) 第 7。
- **AllTypes JSON decode**：第一名 BaoHuLu (rust)（1,286.30 MB/s），BaoHuLu (golang) 第 4/15（542.20 MB/s，为第一名的 0.42×）；BaoHuLu (csharp) 第 3。
- **ValueTypes JSON encode**：第一名 BaoHuLu (rust)（2,825.89 MB/s），BaoHuLu (golang) 第 2/14（2,354.13 MB/s，为第一名的 0.83×）；BaoHuLu (csharp) 第 3。
- **ValueTypes JSON decode**：第一名 BaoHuLu (rust)（2,192.55 MB/s），BaoHuLu (golang) 第 2/15（2,010.40 MB/s，为第一名的 0.92×）；BaoHuLu (csharp) 第 3。
- **AllTypes Protobuf encode**：第一名 BaoHuLu (rust)（6,569.17 MB/s），BaoHuLu (golang) 第 5/9（883.89 MB/s，为第一名的 0.13×）；BaoHuLu (csharp) 第 3。
- **AllTypes Protobuf decode**：第一名 BaoHuLu (rust)（1,262.84 MB/s），BaoHuLu (golang) 第 3/9（702.09 MB/s，为第一名的 0.56×）；BaoHuLu (csharp) 第 2。
- **ValueTypes Protobuf encode**：BaoHuLu (golang) 第 1（9,830.06 MB/s）；BaoHuLu (csharp) 第 2、BaoHuLu (rust) 第 3。
- **ValueTypes Protobuf decode**：第一名 BaoHuLu (rust)（2,671.86 MB/s），BaoHuLu (golang) 第 2/9（2,564.10 MB/s，为第一名的 0.96×）；BaoHuLu (csharp) 第 3。

- **JSON encode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、sonic-rs (rust)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **JSON decode 超过 BaoHuLu (golang) 的库**：simdjson v5.5.0 (c++)、BaoHuLu (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **Protobuf encode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、prost (rust)、quick-protobuf (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **Protobuf decode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。

- **AllTypes Protobuf decode 的分配优势**：BaoHuLu (golang) 为 62 allocs/op，对比 google.golang.org/protobuf (golang) 11,900、planetscale/vtprotobuf (golang) 2,506、cloudwego/fastpb (golang) 2,524、gogo/protobuf (golang) 2,506、BaoHuLu (rust) 0、prost (rust) 2,423、quick-protobuf (rust) 2,117；这来自 `Readonly*` + `Reset()` 对 map/slice 容量和 parser cache 的复用（字符串 arena 在 `Reset()` 后重建）。
- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。
- **Rust 库对比**：JSON 方面，sonic-rs 的 AllTypes 编码为 BaoHuLu 的 1.15×、ValueTypes 编码为 0.68×；两个 Rust JSON 库的 AllTypes 解码都快于 BaoHuLu（simd-json 0.83×、sonic-rs 0.77×），ValueTypes 解码 sonic-rs 为 0.53×、simd-json 为 0.36×（BaoHuLu 对值类型 message 用单遍读取器 `jsonscan`），但 AllTypes 解码要 1,878～2,121 allocs/op（BaoHuLu 62）。Protobuf 方面，quick-protobuf 的 AllTypes 编码为 BaoHuLu 的 2.17×、prost 为 1.36×；其余 3 个 Protobuf 维度 BaoHuLu 领先：ValueTypes 编码 6.0 ns/op（prost 21.7、quick-protobuf 18.0），AllTypes 解码 115,140.0 ns/op（quick-protobuf 219,544.8、prost 254,663.0；即使是零拷贝 `Cow` 版本 173,915.8、hashbrown 版本 153,395.3 ns/op 也仍落后）。这与 BaoHuLu `Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache 的设计一致（62 allocs/op），而 Rust 库在“每次新建对象”的口径下要逐条分配。Rust 编码领先的主因是 map 迭代：2026-12-26 Apple M5 拆解实验中，遍历一个 map entry Go 需要 4.24 ns（每个元素一次非内联的 `runtime.mapIterNext`），Rust 只要 0.51 ns；BaoHuLu 的 AllTypes Protobuf 编码约一半时间（≈30 µs / 60 µs）花在 map 迭代上，扣除后与 quick-protobuf 写字节的成本（≈30 µs）几乎相同，而 quick-protobuf 遍历 map 的次数反而多 1.8 倍。JSON 编码的 profile 中 map 迭代也约占 BaoHuLu 的 21%。因此减少 map 遍历次数（例如嵌套消息先预留长度前缀、写完后回填，避免 `ProtobufSize` + 写入两遍遍历）是 BaoHuLu AllTypes 编码最直接的优化方向。

完整原始结果见 [results.json](results.json)，原始 `go test` / native / Rust / BenchmarkDotNet 输出见 [`raw/`](raw/)。
