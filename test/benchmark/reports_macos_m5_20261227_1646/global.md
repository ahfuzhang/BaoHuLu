# BaoHuLu 序列化/反序列化性能对比报告

本报告把 BaoHuLu 的 3 个实现（BaoHuLu (golang)、BaoHuLu (rust)、BaoHuLu (csharp)）与其它 JSON/protobuf 库放在一起比较，共 21 个库（golang 14 个、rust 5 个、csharp 1 个、c++ 1 个），覆盖 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode，共 8 个核心维度。所有代码位于 [`test/benchmark/`](..)。

**库名后的括号是实现语言**（golang / rust / csharp / c++）。所有比值都以 **BaoHuLu (golang)** 为基线；正文中不带语言后缀的“BaoHuLu”也指 golang 版。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-27T16:58:49+08:00 |
| 操作系统 | Darwin 27.0.0 |
| 架构 | arm64 |
| CPU | Apple M5 (10 logical CPUs) |
| P/E 核 | P 核（perflevel0 / Super）: 4 核；E 核（perflevel1 / Efficiency）: 6 核 |
| CPU 绑定 | taskpolicy -t 0 -l 0 (P-core QoS) + GOMAXPROCS=4 |
| 报告目录 | `test/benchmark/reports_macos_m5_20261227_1646` |
| Go | go version go1.27.0 darwin/arm64 (darwin/arm64) |
| C++ 编译器 | Apple clang version 21.0.0 (clang-2100.5.3.3) |
| Rust | rustc 1.92.0 (ded5c06cf 2025-12-08) (Homebrew)；`RUSTFLAGS=-C target-cpu=native`；release + `lto="fat"` + `codegen-units=1`；crates（Cargo.lock）：hashbrown 0.17.2、pb-rs 0.10.0、prost 0.14.6、prost-build 0.14.6、quick-protobuf 0.8.1、serde 1.0.230、simd-json 0.19.0、sonic-rs 0.5.12 |
| .NET | .NET 10.0.15 (10.0.15, 10.0.1526.53008)（RyuJIT）；SDK 10.0.404；BenchmarkDotNet 0.15.8；Release；job：launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms |
| 系统负载 | loadavg（1/5/15 分钟）开始 `7.19 5.29 5.25`，结束 `7.27 6.08 5.66`；机器为多用户共享，未绑定的其它进程不受限制 |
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
- Decode 每个迭代都会重置目标对象：BaoHuLu 复用 `Readonly*` 并在每次解码后调用 `Reset()`（保留 map/slice 容量与 parser cache；字符串 arena 在 `Reset()` 时释放、下次解码重建），其它库使用零值结构体（BaoHuLu 的复用是其 API 设计的一部分，因此 AllTypes decode 分配显著更低；这不是遗漏 reset）。
- CPU 绑定：本机 macOS Apple Silicon 有 P/E 两类核；macOS 没有公开的硬亲和 API，因此使用 `taskpolicy -t 0 -l 0` 将任务提升到最高 latency/throughput QoS（调度器推荐 P 核），并设置 `GOMAXPROCS=4` 限制 Go runtime 到 P 核数量；C++ simdjson、Rust benchmark（单线程）、C# BenchmarkDotNet（每次 launch 一个子进程）同样通过 `taskpolicy -t 0 -l 0` 运行。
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
| AllTypes JSON encode | 1,488.31 MB/s（第 3/14） | **3,468.33 MB/s（第 1/14，2.33×）** | 1,306.90 MB/s（第 4/14，0.88×） |
| AllTypes JSON decode | 588.28 MB/s（第 6/15） | **1,737.03 MB/s（第 1/15，2.95×）** | 999.35 MB/s（第 3/15，1.70×） |
| ValueTypes JSON encode | 2,732.95 MB/s（第 3/14） | **4,604.82 MB/s（第 1/14，1.68×）** | 2,931.25 MB/s（第 2/14，1.07×） |
| ValueTypes JSON decode | 2,803.96 MB/s（第 2/15） | **3,042.74 MB/s（第 1/15，1.09×）** | 1,839.92 MB/s（第 4/15，0.66×） |
| AllTypes Protobuf encode | 1,248.96 MB/s（第 5/9） | **8,574.96 MB/s（第 1/9，6.87×）** | 2,097.42 MB/s（第 3/9，1.68×） |
| AllTypes Protobuf decode | 1,049.75 MB/s（第 2/9） | **2,032.18 MB/s（第 1/9，1.94×）** | 1,001.57 MB/s（第 3/9，0.95×） |
| ValueTypes Protobuf encode | 11,849.77 MB/s（第 2/9） | **16,448.29 MB/s（第 1/9，1.39×）** | 8,520.34 MB/s（第 3/9，0.72×） |
| ValueTypes Protobuf decode | 3,250.69 MB/s（第 3/9） | **4,866.38 MB/s（第 1/9，1.50×）** | 3,409.80 MB/s（第 2/9，1.05×） |

每次操作的耗时 · B/op · allocs/op（.NET 不提供分配次数，记为 N/A）：

| 维度 | BaoHuLu (golang) | BaoHuLu (rust) | BaoHuLu (csharp) |
|---|---:|---:|---:|
| AllTypes JSON encode | 86.16 µs · 0 B · 0 | 36.97 µs · 0 B · 0 | 98.12 µs · 0 B · N/A |
| AllTypes JSON decode | 217.98 µs · 182,052 B · 62 | 73.82 µs · 0 B · 0 | 128.32 µs · 370,040 B · N/A |
| ValueTypes JSON encode | 84.89 ns · 0 B · 0 | 50.38 ns · 0 B · 0 | 79.15 ns · 0 B · N/A |
| ValueTypes JSON decode | 82.74 ns · 0 B · 0 | 76.25 ns · 0 B · 0 | 126.09 ns · 0 B · N/A |
| AllTypes Protobuf encode | 64.72 µs · 0 B · 0 | 9.43 µs · 0 B · 0 | 38.54 µs · 0 B · N/A |
| AllTypes Protobuf decode | 77.01 µs · 133,646 B · 62 | 39.78 µs · 0 B · 0 | 80.71 µs · 394,952 B · N/A |
| ValueTypes Protobuf encode | 4.98 ns · 0 B · 0 | 3.59 ns · 0 B · 0 | 6.92 ns · 0 B · N/A |
| ValueTypes Protobuf decode | 18.15 ns · 0 B · 0 | 12.12 ns · 0 B · 0 | 17.30 ns · 0 B · N/A |

- **BaoHuLu (golang)**：在全部库中排第 1 的维度 0/8 个。
- **BaoHuLu (rust)**：在全部库中排第 1 的维度 8/8 个；相对 golang 版：8 个维度更快。
- **BaoHuLu (csharp)**：在全部库中排第 1 的维度 0/8 个；相对 golang 版：4 个维度更快，4 个维度更慢（AllTypes JSON encode 0.88×、ValueTypes JSON decode 0.66×、AllTypes Protobuf decode 0.95×、ValueTypes Protobuf encode 0.72×）。

慢于 golang 版的维度：

- **BaoHuLu (csharp) · AllTypes JSON encode**（0.88×）：C# 版把 64 位整数写成带引号的字符串，AllTypes 输出 131,294 字节（比 canonical 多 3,060 字节，MB/s 仍按 canonical 计算）；其余写法与 Go 版相同（逐字段追加到复用 buffer）。
- **BaoHuLu (csharp) · ValueTypes JSON decode**（0.66×）：两者都是单遍读取、0 B/op。差别在字段名匹配：Go 版按 ToJSON 顺序预测下一个字段名，两次 8 字节比较即可确认，不扫描 key；C# 版 `NextMember` 先扫出成员名，再依次与各字段名 `SequenceEqual`（第 k 个字段要比较 k 次）。
- **BaoHuLu (csharp) · AllTypes Protobuf decode**（0.95×）：C# 版每个字符串/bytes 单独分配，`Reset()` 丢弃嵌套 wrapper，每次分配 395 KB；Go 版字符串集中分配在 arena 中（134 KB，62 allocs/op）。
- **BaoHuLu (csharp) · ValueTypes Protobuf encode**（0.72×）：两者都按最大长度一次预留后写入 14 个标量；Go 版的写入全部使用无边界检查的 `PutVarintNoCheck` / `PutFixed*NoCheck`。

rust / csharp 版快于 golang 版的维度及原因见下一节；各实现的完整结果和附录见 [baohulu.md](baohulu.md)、[baohulu_rust.md](baohulu_rust.md)、[baohulu_csharp.md](baohulu_csharp.md)。

## 超过 BaoHuLu (golang) 的库及原因

### simdjson (c++)

- **AllTypes JSON decode**：本库 1,670.72 MB/s，BaoHuLu (golang) 588.28 MB/s，快 **2.84×**。
  - C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近（ValueTypes 上 on-demand 更快）。

### BaoHuLu (rust)

- **AllTypes JSON encode**：本库 3,468.33 MB/s，BaoHuLu (golang) 1,488.31 MB/s，快 **2.33×**。
  - 与 Go 版同样逐字段追加到复用 buffer，但：map 迭代被内联为 hashbrown 按控制字节组的位掩码扫描（Go 每个元素一次非内联的 `runtime.mapIterNext`，约占 Go `ToJSON` 的 21%）；整数格式化内联为两位查表；对象成员一律先写逗号、闭合时把第一个逗号改成 `{`，省去每个字段的“是否第一个成员”判断；写游标在整个函数内保存在寄存器中。
- **AllTypes JSON decode**：本库 1,737.03 MB/s，BaoHuLu (golang) 588.28 MB/s，快 **2.95×**。
  - 流式解析，不建 AST（Go 版先用 fastjson 建 AST 再第二遍 `Object.Visit`）；字段名按 8/4/2 字节字比较；字符串借用输入，只有含转义的字符串和 base64 bytes 才需要 owned 缓冲区，而 `reset()` 会把这些缓冲区还给每线程池供下次解码复用；`reset()` 同时保留 map 容量和嵌套 message 的容器，因此复用对象时为 0 allocs/op。
- **ValueTypes JSON encode**：本库 4,604.82 MB/s，BaoHuLu (golang) 2,732.95 MB/s，快 **1.68×**。
  - 14 个标量字段：整数两位查表格式化、浮点数用 ryu 最短表示（与 Go 输出逐字节一致），成员先写逗号最后回填 `{`，写游标在寄存器中，没有任何函数调用开销。
- **ValueTypes JSON decode**：本库 3,042.74 MB/s，BaoHuLu (golang) 2,803.96 MB/s，快 **1.09×**。
  - 单遍流式扫描直接写字段：读取器只有两个指针、整个循环在寄存器中；字段名字比较；整数逐位累加、浮点数走 Clinger 快速路径（尾数 < 2^53 且 |指数| ≤ 22 时一次乘/除即为正确舍入结果）。Go 版（`jsonscan`）同样单遍读取，并按 ToJSON 顺序预测字段名；差别在调用方式：Go 版每个成员调用一次非内联的 `Next` 和一个泛型 helper，游标经 `*Decoder` 在内存中读写。
- **AllTypes Protobuf encode**：本库 8,574.96 MB/s，BaoHuLu (golang) 1,248.96 MB/s，快 **6.87×**。
  - 单遍正向写入：map entry 与嵌套 message 的长度前缀先占 1 字节、写完回填（≥128 字节时整体后移一次），不需要 Go 版对嵌套 message 先 `ProtobufSize()` 再写入的两遍遍历；tag 在编译期算出、一次写入；标量 map entry 的长度前缀永远是 1 字节，整条 entry 只做一次容量检查；hashbrown 迭代内联。
- **AllTypes Protobuf decode**：本库 2,032.18 MB/s，BaoHuLu (golang) 1,049.75 MB/s，快 **1.94×**。
  - 字符串和 bytes 零拷贝借用输入（Go 版要复制进 arena）；`reset()` 复用 map 容量和嵌套 message（`next`、`children` 值）的对象池；map 首次填充前数出紧邻的同字段 entry 个数一次性 reserve；tag 和 varint 的 1~2 字节快速路径内联，读取器在寄存器中。
- **ValueTypes Protobuf encode**：本库 16,448.29 MB/s，BaoHuLu (golang) 11,849.77 MB/s，快 **1.39×**。
  - 与 Go 版同形：`to_protobuf` 是每个 message 一个非内联函数（`pb::encode` 内联生成的 `write_fields`），游标是局部变量；14 个标量字段合成一组，最大编码长度在编译期由各 codec 求和，只做一次容量检查，随后无检查写入。比 Go 版快在 store 次数：小于 128 的 varint、fixed32/float 与 tag 合成一次 store，14 个字段约 28 次 store 减到 17 次；Go 版每个字段 tag 与值分开写。（2026-12-26 之前 rust 版为 7.4 ns、慢于 Go 版：`pb::encode` 以 `&mut Writer` 调用非内联的 `write_pb`，4 个字的游标每次经内存传递；`Writer::new` 把 buffer 基址与长度合成一条 `ldp`，读到 `buf.clear()` 刚写入的长度，store-to-load forwarding 失败。现在先 `reserve` 再单独读取基址。）
- **ValueTypes Protobuf decode**：本库 4,866.38 MB/s，BaoHuLu (golang) 3,250.69 MB/s，快 **1.50×**。
  - 按完整 tag 值（字段号 + wire type）一次 match 分派为跳转表，varint 单字节快速路径内联，读取器两个指针始终在寄存器中；Go 版每字段还要额外检查 wire type。

### sonic-rs (rust)

- **AllTypes JSON encode**：本库 1,880.76 MB/s，BaoHuLu (golang) 1,488.31 MB/s，快 **1.26×**。
  - Apple M5（darwin/arm64）上的 CPU profile：BaoHuLu `AllTypes.ToJSON` 约 21% 时间在 Go 运行时 map 迭代（`runtime.mapIterNext`，每个元素一次非内联调用），约 25% 在 `strconv.AppendInt/AppendUint`（10 个整数 key map 的 key 和值），约 17% 在逐字节查表转义的 `utils.EncodeJSONString`。sonic-rs 的 serde 派生代码按具体类型单态化，`HashMap` 迭代和 itoa 整数格式化都内联进序列化代码，profile 热点只剩 SIMD 字符串转义（`serialize_str`）和 memcpy；输出用 `reserve_with` 预留后裸指针写入复用 buffer，0 allocs/op。
- **AllTypes JSON decode**：本库 668.04 MB/s，BaoHuLu (golang) 588.28 MB/s，快 **1.14×**。
  - sonic-rs 不建 AST/tape，SIMD 扫描字符串和空白后直接由 serde visitor 写入目标结构体；BaoHuLu 需要先构建 `fastjson` AST 再第二遍访问字段。sonic-rs 每次解码都要重新分配 map/字符串（2,121 allocs/op），但单遍解析省下的时间更多。

### simd-json (rust)

- **AllTypes JSON decode**：本库 768.50 MB/s，BaoHuLu (golang) 588.28 MB/s，快 **1.31×**。
  - stage 1 用 SIMD 一次性完成结构索引和 UTF-8 校验，字符串在输入缓冲内原地反转义；serde 单态化代码随后顺序遍历 tape 写入结构体。BaoHuLu 的 `fastjson` 逐字节构建 AST，再第二遍访问字段，因此即使 simd-json 每次要拷贝 128 KB 输入、为 map/字符串分配内存，整体仍更快。

### prost (rust)

- **AllTypes Protobuf encode**：本库 1,356.90 MB/s，BaoHuLu (golang) 1,248.96 MB/s，快 **1.09×**。
  - prost 同样享有 Rust `HashMap` 内联迭代的低成本（见 quick-protobuf 报告中的拆解：Go 4.24 ns/entry，Rust 0.51 ns/entry），但 Apple M5 上的 profile 显示它约 44% 时间在非内联的 `encode_varint`（逐字节 `BufMut::put_u8`），写字节部分明显慢于 quick-protobuf，把 map 迭代上的优势基本抵消，因此只比 BaoHuLu 略快；另外 prost 省略 map entry 中的默认 key，少写 122 字节。

### quick-protobuf (rust)

- **AllTypes Protobuf encode**：本库 2,121.60 MB/s，BaoHuLu (golang) 1,248.96 MB/s，快 **1.70×**。
  - 两者做的是同一类工作（每个 map entry 都写 tag、长度、key、value），而且 quick-protobuf 做得更多：`get_size()` 先算整棵树，写 `next`/`children` 时 `Writer::write_message` 又各算一次，每次编码共遍历 map entry 12,726 次，BaoHuLu 只需 7,070 次（顶层 1 次，`next`、`children[0]` 各 2 次）。2026-12-26 在 Apple M5 上的拆解实验：只遍历一遍全部 4,243 个 map entry、不编码，Go 需要 18.0 µs（4.24 ns/entry，`for range` 每个元素一次非内联的 `runtime.mapIterNext` 调用），Rust 只要 2.18 µs（0.51 ns/entry，hashbrown 迭代器内联为按控制字节组的位掩码扫描）。按访问次数折算，map 迭代在 BaoHuLu 中约占 30 µs，在 quick-protobuf 中约 6.5 µs；扣除迭代后两者写字节的部分都约 30 µs，几乎相同。也就是说差距几乎全部来自 Go 的 map 迭代开销，而不是 quick-protobuf 少做了工作。（整棵树的 size 计算：quick-protobuf `get_size()` 4.45 µs，BaoHuLu `ProtobufSize()` 20.0 µs，差别同样主要来自 map 迭代。）

### BaoHuLu (csharp)

- **AllTypes JSON decode**：本库 999.35 MB/s，BaoHuLu (golang) 588.28 MB/s，快 **1.70×**。
  - 单遍流式读取、直接写字段，不建 AST（Go 版先用 fastjson 建 AST，再第二遍 `Object.Visit`）；成员名按长度 + 字比较；数字直接在 UTF-8 字节上解析；map/list 由泛型 helper 读取（JIT 特化后内联）；短 ASCII 字符串（map key 等）经每线程缓存复用同一个 string 实例。代价是分配更多：370 KB/op，Go 版 182 KB/op。
- **ValueTypes JSON encode**：本库 2,931.25 MB/s，BaoHuLu (golang) 2,732.95 MB/s，快 **1.07×**。
- **AllTypes Protobuf encode**：本库 2,097.42 MB/s，BaoHuLu (golang) 1,248.96 MB/s，快 **1.68×**。
  - 与 Go 版算法相同（嵌套 message / map entry 先算 `ProtobufSize()` 再写入），差别在 map 遍历：Go 每个元素一次非内联的 `runtime.mapIterNext`（2026-12-26 Apple M5 实测 4.24 ns/entry，约占 Go 版 AllTypes protobuf 编码一半时间），而 .NET `Dictionary` 的 struct 枚举器是对内部 entries 数组的顺序扫描，可被 JIT 内联。
- **ValueTypes Protobuf decode**：本库 3,409.80 MB/s，BaoHuLu (golang) 3,250.69 MB/s，快 **1.05×**。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON encode MB/s 排行榜](charts/alltypes_json_encode.svg)

![AllTypes JSON encode ops/s 排行榜](charts/alltypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 3,468.33 | 27,047 | 36,972.88 | 0 | 0 | 2.33× |
| 2 | sonic-rs (rust) | 1,880.76 | 14,667 | 68,181.86 | 0 | 0 | 1.26× |
| 3 | **BaoHuLu (golang)（基线）** | 1,488.31 | 11,606 | 86,161.00 | 0 | 0 | 1.00× |
| 4 | **BaoHuLu (csharp)** | 1,306.90 | 10,191 | 98,121.06 | 0 | N/A | 0.88× |
| 5 | simd-json (rust) | 1,169.88 | 9,123 | 109,613.37 | 0 | 0 | 0.79× |
| 6 | mailru/easyjson (golang) | 1,092.33 | 8,518 | 117,395.00 | 1,189 | 13 | 0.73× |
| 7 | go-faster/jx (golang) | 666.21 | 5,195 | 192,484.00 | 0 | 0 | 0.45× |
| 8 | bytedance/sonic (golang) | 599.00 | 4,671 | 214,080.00 | 135,694 | 46 | 0.40× |
| 9 | francoispqt/gojay (golang) | 584.42 | 4,557 | 219,421.00 | 0 | 0 | 0.39× |
| 10 | encoding/json/v2 (golang) | 515.00 | 4,016 | 249,000.00 | 132,543 | 89 | 0.35× |
| 11 | json-iterator/go (golang) | 385.39 | 3,005 | 332,741.00 | 151,113 | 269 | 0.26× |
| 12 | goccy/go-json (golang) | 378.54 | 2,952 | 338,756.00 | 131,635 | 2 | 0.25× |
| 13 | encoding/json (golang) | 219.73 | 1,713 | 583,601.00 | 427,644 | 3,878 | 0.15× |
| 14 | segmentio/encoding/json (golang) | 191.95 | 1,497 | 668,069.00 | 307,933 | 8,354 | 0.13× |

### AllTypes JSON decode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON decode MB/s 排行榜](charts/alltypes_json_decode.svg)

![AllTypes JSON decode ops/s 排行榜](charts/alltypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 1,737.03 | 13,546 | 73,823.92 | 0 | 0 | 2.95× |
| 2 | simdjson v5.5.0 (c++) | 1,670.72 | 13,029 | 76,753.80 | N/A | N/A | 2.84× |
| 3 | **BaoHuLu (csharp)** | 999.35 | 7,793 | 128,317.89 | 370,040 | N/A | 1.70× |
| 4 | simd-json (rust) | 768.50 | 5,993 | 166,861.71 | 1,028,337 | 1,878 | 1.31× |
| 5 | sonic-rs (rust) | 668.04 | 5,210 | 191,955.20 | 319,209 | 2,121 | 1.14× |
| 6 | **BaoHuLu (golang)（基线）** | 588.28 | 4,588 | 217,980.00 | 182,052 | 62 | 1.00× |
| 7 | bytedance/sonic (golang) | 563.54 | 4,395 | 227,552.00 | 309,221 | 1,105 | 0.96× |
| 8 | go-faster/jx (golang) | 456.03 | 3,556 | 281,199.00 | 354,003 | 3,448 | 0.78× |
| 9 | goccy/go-json (golang) | 441.13 | 3,440 | 290,695.00 | 282,396 | 2,518 | 0.75× |
| 10 | mailru/easyjson (golang) | 353.15 | 2,754 | 363,116.00 | 271,249 | 2,506 | 0.60× |
| 11 | segmentio/encoding/json (golang) | 277.75 | 2,166 | 461,683.00 | 286,073 | 2,607 | 0.47× |
| 12 | json-iterator/go (golang) | 248.49 | 1,938 | 516,063.00 | 477,257 | 16,335 | 0.42× |
| 13 | encoding/json/v2 (golang) | 234.30 | 1,827 | 547,310.00 | 283,119 | 1,966 | 0.40× |
| 14 | francoispqt/gojay (golang) | 225.82 | 1,761 | 567,854.00 | 410,132 | 5,669 | 0.38× |
| 15 | encoding/json (golang) | 202.06 | 1,576 | 634,619.00 | 283,119 | 1,966 | 0.34× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### ValueTypes JSON encode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON encode MB/s 排行榜](charts/valuetypes_json_encode.svg)

![ValueTypes JSON encode ops/s 排行榜](charts/valuetypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 4,604.82 | 19,848,359 | 50.38 | 0 | 0 | 1.68× |
| 2 | **BaoHuLu (csharp)** | 2,931.25 | 12,634,692 | 79.15 | 0 | N/A | 1.07× |
| 3 | **BaoHuLu (golang)（基线）** | 2,732.95 | 11,779,951 | 84.89 | 0 | 0 | 1.00× |
| 4 | sonic-rs (rust) | 2,456.53 | 10,588,509 | 94.44 | 0 | 0 | 0.90× |
| 5 | goccy/go-json (golang) | 1,964.44 | 8,467,401 | 118.10 | 240 | 1 | 0.72× |
| 6 | segmentio/encoding/json (golang) | 1,517.33 | 6,540,222 | 152.90 | 240 | 1 | 0.56× |
| 7 | simd-json (rust) | 1,363.78 | 5,878,376 | 170.12 | 0 | 0 | 0.50× |
| 8 | mailru/easyjson (golang) | 1,181.26 | 5,091,650 | 196.40 | 576 | 3 | 0.43× |
| 9 | go-faster/jx (golang) | 887.53 | 3,825,555 | 261.40 | 0 | 0 | 0.32× |
| 10 | bytedance/sonic (golang) | 826.21 | 3,561,254 | 280.80 | 260 | 2 | 0.30× |
| 11 | francoispqt/gojay (golang) | 638.77 | 2,753,304 | 363.20 | 0 | 0 | 0.23× |
| 12 | encoding/json (golang) | 592.14 | 2,552,323 | 391.80 | 352 | 2 | 0.22× |
| 13 | encoding/json/v2 (golang) | 589.73 | 2,541,942 | 393.40 | 352 | 2 | 0.22× |
| 14 | json-iterator/go (golang) | 318.90 | 1,374,570 | 727.50 | 240 | 1 | 0.12× |

### ValueTypes JSON decode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON decode MB/s 排行榜](charts/valuetypes_json_decode.svg)

![ValueTypes JSON decode ops/s 排行榜](charts/valuetypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 3,042.74 | 13,115,270 | 76.25 | 0 | 0 | 1.09× |
| 2 | **BaoHuLu (golang)（基线）** | 2,803.96 | 12,086,053 | 82.74 | 0 | 0 | 1.00× |
| 3 | simdjson v5.5.0 (c++) | 2,050.03 | 8,836,342 | 113.17 | N/A | N/A | 0.73× |
| 4 | **BaoHuLu (csharp)** | 1,839.92 | 7,930,677 | 126.09 | 0 | N/A | 0.66× |
| 5 | sonic-rs (rust) | 1,741.18 | 7,505,085 | 133.24 | 0 | 0 | 0.62× |
| 6 | goccy/go-json (golang) | 1,609.99 | 6,939,625 | 144.10 | 0 | 0 | 0.57× |
| 7 | simd-json (rust) | 1,308.01 | 5,637,996 | 177.37 | 1,368 | 1 | 0.47× |
| 8 | segmentio/encoding/json (golang) | 1,068.63 | 4,606,172 | 217.10 | 0 | 0 | 0.38× |
| 9 | go-faster/jx (golang) | 1,018.88 | 4,391,744 | 227.70 | 0 | 0 | 0.36× |
| 10 | francoispqt/gojay (golang) | 884.82 | 3,813,883 | 262.20 | 240 | 1 | 0.32× |
| 11 | mailru/easyjson (golang) | 679.95 | 2,930,832 | 341.20 | 0 | 0 | 0.24× |
| 12 | bytedance/sonic (golang) | 623.82 | 2,688,895 | 371.90 | 394 | 3 | 0.22× |
| 13 | encoding/json/v2 (golang) | 412.96 | 1,779,993 | 561.80 | 0 | 0 | 0.15× |
| 14 | json-iterator/go (golang) | 408.74 | 1,761,804 | 567.60 | 208 | 14 | 0.15× |
| 15 | encoding/json (golang) | 331.90 | 1,430,615 | 699.00 | 0 | 0 | 0.12× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### AllTypes Protobuf encode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf encode MB/s 排行榜](charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf encode ops/s 排行榜](charts/alltypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 8,574.96 | 106,075 | 9,427.33 | 0 | 0 | 6.87× |
| 2 | quick-protobuf (rust) | 2,121.60 | 26,245 | 38,102.90 | 0 | 0 | 1.70× |
| 3 | **BaoHuLu (csharp)** | 2,097.42 | 25,946 | 38,542.07 | 0 | N/A | 1.68× |
| 4 | prost (rust) | 1,356.90 | 16,785 | 59,576.14 | 0 | 0 | 1.09× |
| 5 | **BaoHuLu (golang)（基线）** | 1,248.96 | 15,450 | 64,725.00 | 0 | 0 | 1.00× |
| 6 | planetscale/vtprotobuf (golang) | 1,005.64 | 12,440 | 80,386.00 | 0 | 0 | 0.81× |
| 7 | gogo/protobuf (golang) | 958.66 | 11,859 | 84,325.00 | 3,072 | 3 | 0.77× |
| 8 | cloudwego/fastpb (golang) | 689.61 | 8,531 | 117,224.00 | 0 | 0 | 0.55× |
| 9 | google.golang.org/protobuf (golang) | 249.84 | 3,091 | 323,558.00 | 130,897 | 16,364 | 0.20× |

### AllTypes Protobuf decode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf decode MB/s 排行榜](charts/alltypes_protobuf_decode.svg)

![AllTypes Protobuf decode ops/s 排行榜](charts/alltypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 2,032.18 | 25,139 | 39,779.37 | 0 | 0 | 1.94× |
| 2 | **BaoHuLu (golang)（基线）** | 1,049.75 | 12,986 | 77,008.00 | 133,646 | 62 | 1.00× |
| 3 | **BaoHuLu (csharp)** | 1,001.57 | 12,390 | 80,712.13 | 394,952 | N/A | 0.95× |
| 4 | gogo/protobuf (golang) | 575.27 | 7,116 | 140,524.00 | 283,849 | 2,506 | 0.55× |
| 5 | planetscale/vtprotobuf (golang) | 571.37 | 7,068 | 141,483.00 | 288,699 | 2,506 | 0.54× |
| 6 | quick-protobuf (rust) | 540.21 | 6,683 | 149,642.35 | 318,020 | 2,117 | 0.51× |
| 7 | prost (rust) | 448.98 | 5,554 | 180,051.89 | 328,221 | 2,423 | 0.43× |
| 8 | cloudwego/fastpb (golang) | 400.42 | 4,953 | 201,883.00 | 290,497 | 2,524 | 0.38× |
| 9 | google.golang.org/protobuf (golang) | 173.38 | 2,145 | 466,244.00 | 378,114 | 11,900 | 0.17× |

### ValueTypes Protobuf encode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf encode MB/s 排行榜](charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf encode ops/s 排行榜](charts/valuetypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 16,448.29 | 278,784,500 | 3.59 | 0 | 0 | 1.39× |
| 2 | **BaoHuLu (golang)（基线）** | 11,849.77 | 200,843,543 | 4.98 | 0 | 0 | 1.00× |
| 3 | **BaoHuLu (csharp)** | 8,520.34 | 144,412,573 | 6.92 | 0 | N/A | 0.72× |
| 4 | gogo/protobuf (golang) | 4,667.72 | 79,113,924 | 12.64 | 0 | 0 | 0.39× |
| 5 | planetscale/vtprotobuf (golang) | 4,634.72 | 78,554,595 | 12.73 | 0 | 0 | 0.39× |
| 6 | prost (rust) | 3,348.28 | 56,750,468 | 17.62 | 0 | 0 | 0.28× |
| 7 | quick-protobuf (rust) | 2,039.83 | 34,573,365 | 28.92 | 0 | 0 | 0.17× |
| 8 | cloudwego/fastpb (golang) | 1,480.55 | 25,094,103 | 39.85 | 0 | 0 | 0.12× |
| 9 | google.golang.org/protobuf (golang) | 804.47 | 13,635,124 | 73.34 | 0 | 0 | 0.07× |

### ValueTypes Protobuf decode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf decode MB/s 排行榜](charts/valuetypes_protobuf_decode.svg)

![ValueTypes Protobuf decode ops/s 排行榜](charts/valuetypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 4,866.38 | 82,481,029 | 12.12 | 0 | 0 | 1.50× |
| 2 | **BaoHuLu (csharp)** | 3,409.80 | 57,793,168 | 17.30 | 0 | N/A | 1.05× |
| 3 | **BaoHuLu (golang)（基线）** | 3,250.69 | 55,096,419 | 18.15 | 0 | 0 | 1.00× |
| 4 | planetscale/vtprotobuf (golang) | 3,049.10 | 51,679,587 | 19.35 | 0 | 0 | 0.94× |
| 5 | gogo/protobuf (golang) | 3,010.20 | 51,020,408 | 19.60 | 0 | 0 | 0.93× |
| 6 | quick-protobuf (rust) | 2,652.28 | 44,953,922 | 22.25 | 0 | 0 | 0.82× |
| 7 | prost (rust) | 2,137.68 | 36,231,884 | 27.60 | 0 | 0 | 0.66× |
| 8 | cloudwego/fastpb (golang) | 879.02 | 14,898,689 | 67.12 | 0 | 0 | 0.27× |
| 9 | google.golang.org/protobuf (golang) | 825.87 | 13,997,760 | 71.44 | 0 | 0 | 0.25× |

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

- **AllTypes JSON encode**：第一名 BaoHuLu (rust)（3,468.33 MB/s），BaoHuLu (golang) 第 3/14（1,488.31 MB/s，为第一名的 0.43×）；BaoHuLu (csharp) 第 4。
- **AllTypes JSON decode**：第一名 BaoHuLu (rust)（1,737.03 MB/s），BaoHuLu (golang) 第 6/15（588.28 MB/s，为第一名的 0.34×）；BaoHuLu (csharp) 第 3。
- **ValueTypes JSON encode**：第一名 BaoHuLu (rust)（4,604.82 MB/s），BaoHuLu (golang) 第 3/14（2,732.95 MB/s，为第一名的 0.59×）；BaoHuLu (csharp) 第 2。
- **ValueTypes JSON decode**：第一名 BaoHuLu (rust)（3,042.74 MB/s），BaoHuLu (golang) 第 2/15（2,803.96 MB/s，为第一名的 0.92×）；BaoHuLu (csharp) 第 4。
- **AllTypes Protobuf encode**：第一名 BaoHuLu (rust)（8,574.96 MB/s），BaoHuLu (golang) 第 5/9（1,248.96 MB/s，为第一名的 0.15×）；BaoHuLu (csharp) 第 3。
- **AllTypes Protobuf decode**：第一名 BaoHuLu (rust)（2,032.18 MB/s），BaoHuLu (golang) 第 2/9（1,049.75 MB/s，为第一名的 0.52×）；BaoHuLu (csharp) 第 3。
- **ValueTypes Protobuf encode**：第一名 BaoHuLu (rust)（16,448.29 MB/s），BaoHuLu (golang) 第 2/9（11,849.77 MB/s，为第一名的 0.72×）；BaoHuLu (csharp) 第 3。
- **ValueTypes Protobuf decode**：第一名 BaoHuLu (rust)（4,866.38 MB/s），BaoHuLu (golang) 第 3/9（3,250.69 MB/s，为第一名的 0.67×）；BaoHuLu (csharp) 第 2。

- **JSON encode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、sonic-rs (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **JSON decode 超过 BaoHuLu (golang) 的库**：simdjson v5.5.0 (c++)、BaoHuLu (rust)、sonic-rs (rust)、simd-json (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **Protobuf encode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、prost (rust)、quick-protobuf (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **Protobuf decode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。

- **AllTypes Protobuf decode 的分配优势**：BaoHuLu (golang) 为 62 allocs/op，对比 google.golang.org/protobuf (golang) 11,900、planetscale/vtprotobuf (golang) 2,506、cloudwego/fastpb (golang) 2,524、gogo/protobuf (golang) 2,506、BaoHuLu (rust) 0、prost (rust) 2,423、quick-protobuf (rust) 2,117；这来自 `Readonly*` + `Reset()` 对 map/slice 容量和 parser cache 的复用（字符串 arena 在 `Reset()` 后重建）。
- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。
- **Rust 库对比**：JSON 方面，sonic-rs 的 AllTypes 编码为 BaoHuLu 的 1.26×、ValueTypes 编码为 0.90×；两个 Rust JSON 库的 AllTypes 解码都快于 BaoHuLu（simd-json 1.31×、sonic-rs 1.14×），ValueTypes 解码 sonic-rs 为 0.62×、simd-json 为 0.47×（BaoHuLu 对值类型 message 用单遍读取器 `jsonscan`），但 AllTypes 解码要 1,878～2,121 allocs/op（BaoHuLu 62）。Protobuf 方面，quick-protobuf 的 AllTypes 编码为 BaoHuLu 的 1.70×、prost 为 1.09×；其余 3 个 Protobuf 维度 BaoHuLu 领先：ValueTypes 编码 5.0 ns/op（prost 17.6、quick-protobuf 28.9），AllTypes 解码 77,008.0 ns/op（quick-protobuf 149,642.4、prost 180,051.9；即使是零拷贝 `Cow` 版本 127,508.8、hashbrown 版本 122,025.9 ns/op 也仍落后）。这与 BaoHuLu `Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache 的设计一致（62 allocs/op），而 Rust 库在“每次新建对象”的口径下要逐条分配。Rust 编码领先的主因是 map 迭代：2026-12-26 Apple M5 拆解实验中，遍历一个 map entry Go 需要 4.24 ns（每个元素一次非内联的 `runtime.mapIterNext`），Rust 只要 0.51 ns；BaoHuLu 的 AllTypes Protobuf 编码约一半时间（≈30 µs / 60 µs）花在 map 迭代上，扣除后与 quick-protobuf 写字节的成本（≈30 µs）几乎相同，而 quick-protobuf 遍历 map 的次数反而多 1.8 倍。JSON 编码的 profile 中 map 迭代也约占 BaoHuLu 的 21%。因此减少 map 遍历次数（例如嵌套消息先预留长度前缀、写完后回填，避免 `ProtobufSize` + 写入两遍遍历）是 BaoHuLu AllTypes 编码最直接的优化方向。

完整原始结果见 [results.json](results.json)，原始 `go test` / native / Rust / BenchmarkDotNet 输出见 [`raw/`](raw/)。
