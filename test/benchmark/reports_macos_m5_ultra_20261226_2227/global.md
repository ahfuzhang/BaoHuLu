# BaoHuLu 序列化/反序列化性能对比报告

本报告把 BaoHuLu 的 3 个实现（BaoHuLu (golang)、BaoHuLu (rust)、BaoHuLu (csharp)）与其它 JSON/protobuf 库放在一起比较，共 20 个库（golang 13 个、rust 5 个、csharp 1 个、c++ 1 个），覆盖 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode，共 8 个核心维度。所有代码位于 [`test/benchmark/`](..)。

**库名后的括号是实现语言**（golang / rust / csharp / c++）。所有比值都以 **BaoHuLu (golang)** 为基线；正文中不带语言后缀的“BaoHuLu”也指 golang 版。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-26T22:38:55+08:00 |
| 操作系统 | Darwin 27.2.0 |
| 架构 | arm64 |
| CPU | Apple M5 Ultra (36 logical CPUs) |
| P/E 核 | P 核（perflevel0 / Super）: 12 核；E 核（perflevel1 / Performance）: 24 核 |
| CPU 绑定 | taskpolicy -t 0 -l 0 (P-core QoS) + GOMAXPROCS=12 |
| 报告目录 | `test/benchmark/reports_macos_m5_ultra_20261226_2227` |
| Go | go version go1.27.5 darwin/arm64 (darwin/arm64) |
| C++ 编译器 | Apple clang version 21.0.0 (clang-2100.4.1.1) |
| Rust | rustc 1.100.1 (20ddd0171 2026-11-25)；`RUSTFLAGS=-C target-cpu=native`；release + `lto="fat"` + `codegen-units=1`；crates（Cargo.lock）：hashbrown 0.17.2、pb-rs 0.10.0、prost 0.14.6、prost-build 0.14.6、quick-protobuf 0.8.1、serde 1.0.230、simd-json 0.19.0、sonic-rs 0.5.12 |
| .NET | .NET 10.0.16 (10.0.16, 10.0.1626.57010)（RyuJIT）；SDK 10.0.405；BenchmarkDotNet 0.15.8；Release；job：launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms |
| 系统负载 | loadavg（1/5/15 分钟）开始 `22.28 24.13 27.73`，结束 `13.00 10.88 19.02`；机器为多用户共享，未绑定的其它进程不受限制 |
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
- Decode 每个迭代都会重置目标对象：BaoHuLu 复用 `Readonly*` 并在每次解码后调用 `Reset()`（保留 map/slice 容量与 parser cache；字符串 arena 在 `Reset()` 时释放、下次解码重建），其它库使用零值结构体（BaoHuLu 的复用是其 API 设计的一部分，因此 AllTypes decode 分配显著更低；这不是遗漏 reset）。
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
| AllTypes JSON encode | 1,493.58 MB/s（第 3/13） | **3,899.88 MB/s（第 1/13，2.61×）** | 1,412.58 MB/s（第 4/13，0.95×） |
| AllTypes JSON decode | 585.94 MB/s（第 6/14） | **1,790.85 MB/s（第 2/14，3.06×）** | 1,064.53 MB/s（第 3/14，1.82×） |
| ValueTypes JSON encode | 2,590.44 MB/s（第 4/13） | **4,902.48 MB/s（第 1/13，1.89×）** | 3,088.84 MB/s（第 2/13，1.19×） |
| ValueTypes JSON decode | 896.45 MB/s（第 9/14） | **2,973.86 MB/s（第 1/14，3.32×）** | 2,028.32 MB/s（第 3/14，2.26×） |
| AllTypes Protobuf encode | 1,355.74 MB/s（第 5/9） | **9,100.97 MB/s（第 1/9，6.71×）** | 2,256.86 MB/s（第 2/9，1.66×） |
| AllTypes Protobuf decode | 1,127.07 MB/s（第 2/9） | **2,039.20 MB/s（第 1/9，1.81×）** | 1,052.88 MB/s（第 3/9，0.93×） |
| ValueTypes Protobuf encode | 12,356.02 MB/s（第 2/9） | **17,835.55 MB/s（第 1/9，1.44×）** | 9,313.95 MB/s（第 3/9，0.75×） |
| ValueTypes Protobuf decode | 2,722.66 MB/s（第 5/9） | **5,222.63 MB/s（第 1/9，1.92×）** | 3,622.64 MB/s（第 2/9，1.33×） |

每次操作的耗时 · B/op · allocs/op（.NET 不提供分配次数，记为 N/A）：

| 维度 | BaoHuLu (golang) | BaoHuLu (rust) | BaoHuLu (csharp) |
|---|---:|---:|---:|
| AllTypes JSON encode | 85.86 µs · 0 B · 0 | 32.88 µs · 0 B · 0 | 90.78 µs · 0 B · N/A |
| AllTypes JSON decode | 218.85 µs · 182,059 B · 62 | 71.61 µs · 0 B · 0 | 120.46 µs · 370,040 B · N/A |
| ValueTypes JSON encode | 89.56 ns · 0 B · 0 | 47.32 ns · 0 B · 0 | 75.11 ns · 0 B · N/A |
| ValueTypes JSON decode | 258.80 ns · 0 B · 0 | 78.01 ns · 0 B · 0 | 114.38 ns · 0 B · N/A |
| AllTypes Protobuf encode | 59.63 µs · 0 B · 0 | 8.88 µs · 0 B · 0 | 35.82 µs · 2 B · N/A |
| AllTypes Protobuf decode | 71.72 µs · 133,646 B · 62 | 39.64 µs · 0 B · 0 | 76.78 µs · 394,952 B · N/A |
| ValueTypes Protobuf encode | 4.78 ns · 0 B · 0 | 3.31 ns · 0 B · 0 | 6.33 ns · 0 B · N/A |
| ValueTypes Protobuf decode | 21.67 ns · 0 B · 0 | 11.30 ns · 0 B · 0 | 16.29 ns · 0 B · N/A |

- **BaoHuLu (golang)**：在全部库中排第 1 的维度 0/8 个。
- **BaoHuLu (rust)**：在全部库中排第 1 的维度 7/8 个；相对 golang 版：8 个维度更快。
- **BaoHuLu (csharp)**：在全部库中排第 1 的维度 0/8 个；相对 golang 版：5 个维度更快，3 个维度更慢（AllTypes JSON encode 0.95×、AllTypes Protobuf decode 0.93×、ValueTypes Protobuf encode 0.75×）。

慢于 golang 版的维度：

- **BaoHuLu (csharp) · AllTypes JSON encode**（0.95×）：C# 版把 64 位整数写成带引号的字符串，AllTypes 输出 131,294 字节（比 canonical 多 3,060 字节，MB/s 仍按 canonical 计算）；其余写法与 Go 版相同（逐字段追加到复用 buffer）。
- **BaoHuLu (csharp) · AllTypes Protobuf decode**（0.93×）：C# 版每个字符串/bytes 单独分配，`Reset()` 丢弃嵌套 wrapper，每次分配 395 KB；Go 版字符串集中分配在 arena 中（134 KB，62 allocs/op）。
- **BaoHuLu (csharp) · ValueTypes Protobuf encode**（0.75×）：两者都按最大长度一次预留后写入 14 个标量；Go 版的写入全部使用无边界检查的 `PutVarintNoCheck` / `PutFixed*NoCheck`。

rust / csharp 版快于 golang 版的维度及原因见下一节；各实现的完整结果和附录见 [baohulu.md](baohulu.md)、[baohulu_rust.md](baohulu_rust.md)、[baohulu_csharp.md](baohulu_csharp.md)。

## 超过 BaoHuLu (golang) 的库及原因

### goccy/go-json (golang)

- **ValueTypes JSON decode**：本库 1,644.22 MB/s，BaoHuLu (golang) 896.45 MB/s，快 **1.83×**。
  - goccy/go-json 对 14 个标量字段的简单结构体走直接字节扫描/反射缓存路径，不需要像 BaoHuLu 那样先把整个 JSON 解析成 `fastjson` 的 Value/Object 缓存再第二遍 `Object.Visit` 写字段；同时该用例 0 allocs/op，固定开销更低。

### segmentio/encoding/json (golang)

- **ValueTypes JSON decode**：本库 1,158.84 MB/s，BaoHuLu (golang) 896.45 MB/s，快 **1.29×**。
  - segmentio/encoding/json 的手写扫描器配合反射字段缓存，可以直接把 232 字节 JSON 写入 14 个标量字段，避免 BaoHuLu 的 `fastjson` AST 构建和第二次遍历；小消息上固定开销更低。

### go-faster/jx (golang)

- **ValueTypes JSON decode**：本库 1,005.64 MB/s，BaoHuLu (golang) 896.45 MB/s，快 **1.12×**。
  - ValueTypes 只有 14 个标量字段；jx 的专用扫描器不需要 AST，直接读取字段并写入零值结构体，固定开销低于 BaoHuLu 的 `fastjson` AST 构建 + `Object.Visit` 路径。

### planetscale/vtprotobuf (golang)

- **ValueTypes Protobuf decode**：本库 3,143.31 MB/s，BaoHuLu (golang) 2,722.66 MB/s，快 **1.15×**。

### gogo/protobuf (golang)

- **ValueTypes Protobuf decode**：本库 3,238.20 MB/s，BaoHuLu (golang) 2,722.66 MB/s，快 **1.19×**。

### simdjson (c++)

- **AllTypes JSON decode**：本库 1,825.68 MB/s，BaoHuLu (golang) 585.94 MB/s，快 **3.12×**。
  - C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近（ValueTypes 上 on-demand 更快）。
- **ValueTypes JSON decode**：本库 2,100.00 MB/s，BaoHuLu (golang) 896.45 MB/s，快 **2.34×**。
  - ValueTypes 只有 232 字节；simdjson 的 SIMD 结构索引固定开销极低，DOM parse + 遍历只读取 14 个标量，不物化 Go 结构体。相比 BaoHuLu 的 `fastjson` AST 构建，simdjson 更接近“解析并读取全部值”的下限。

### BaoHuLu (rust)

- **AllTypes JSON encode**：本库 3,899.88 MB/s，BaoHuLu (golang) 1,493.58 MB/s，快 **2.61×**。
  - 与 Go 版同样逐字段追加到复用 buffer，但：map 迭代被内联为 hashbrown 按控制字节组的位掩码扫描（Go 每个元素一次非内联的 `runtime.mapIterNext`，约占 Go `ToJSON` 的 21%）；整数格式化内联为两位查表；对象成员一律先写逗号、闭合时把第一个逗号改成 `{`，省去每个字段的“是否第一个成员”判断；写游标在整个函数内保存在寄存器中。
- **AllTypes JSON decode**：本库 1,790.85 MB/s，BaoHuLu (golang) 585.94 MB/s，快 **3.06×**。
  - 流式解析，不建 AST（Go 版先用 fastjson 建 AST 再第二遍 `Object.Visit`）；字段名按 8/4/2 字节字比较；字符串借用输入，只有含转义的字符串和 base64 bytes 才需要 owned 缓冲区，而 `reset()` 会把这些缓冲区还给每线程池供下次解码复用；`reset()` 同时保留 map 容量和嵌套 message 的容器，因此复用对象时为 0 allocs/op。
- **ValueTypes JSON encode**：本库 4,902.48 MB/s，BaoHuLu (golang) 2,590.44 MB/s，快 **1.89×**。
  - 14 个标量字段：整数两位查表格式化、浮点数用 ryu 最短表示（与 Go 输出逐字节一致），成员先写逗号最后回填 `{`，写游标在寄存器中，没有任何函数调用开销。
- **ValueTypes JSON decode**：本库 2,973.86 MB/s，BaoHuLu (golang) 896.45 MB/s，快 **3.32×**。
  - 单遍流式扫描直接写字段：读取器只有两个指针、整个循环在寄存器中；字段名字比较；整数逐位累加、浮点数走 Clinger 快速路径（尾数 < 2^53 且 |指数| ≤ 22 时一次乘/除即为正确舍入结果）。Go 版需要先构建 fastjson AST。
- **AllTypes Protobuf encode**：本库 9,100.97 MB/s，BaoHuLu (golang) 1,355.74 MB/s，快 **6.71×**。
  - 单遍正向写入：map entry 与嵌套 message 的长度前缀先占 1 字节、写完回填（≥128 字节时整体后移一次），不需要 Go 版对嵌套 message 先 `ProtobufSize()` 再写入的两遍遍历；tag 在编译期算出、一次写入；标量 map entry 的长度前缀永远是 1 字节，整条 entry 只做一次容量检查；hashbrown 迭代内联。
- **AllTypes Protobuf decode**：本库 2,039.20 MB/s，BaoHuLu (golang) 1,127.07 MB/s，快 **1.81×**。
  - 字符串和 bytes 零拷贝借用输入（Go 版要复制进 arena）；`reset()` 复用 map 容量和嵌套 message（`next`、`children` 值）的对象池；map 首次填充前数出紧邻的同字段 entry 个数一次性 reserve；tag 和 varint 的 1~2 字节快速路径内联，读取器在寄存器中。
- **ValueTypes Protobuf encode**：本库 17,835.55 MB/s，BaoHuLu (golang) 12,356.02 MB/s，快 **1.44×**。
  - 与 Go 版同形：`to_protobuf` 是每个 message 一个非内联函数（`pb::encode` 内联生成的 `write_fields`），游标是局部变量；14 个标量字段合成一组，最大编码长度在编译期由各 codec 求和，只做一次容量检查，随后无检查写入。比 Go 版快在 store 次数：小于 128 的 varint、fixed32/float 与 tag 合成一次 store，14 个字段约 28 次 store 减到 17 次；Go 版每个字段 tag 与值分开写。（2026-12-26 之前 rust 版为 7.4 ns、慢于 Go 版：`pb::encode` 以 `&mut Writer` 调用非内联的 `write_pb`，4 个字的游标每次经内存传递；`Writer::new` 把 buffer 基址与长度合成一条 `ldp`，读到 `buf.clear()` 刚写入的长度，store-to-load forwarding 失败。现在先 `reserve` 再单独读取基址。）
- **ValueTypes Protobuf decode**：本库 5,222.63 MB/s，BaoHuLu (golang) 2,722.66 MB/s，快 **1.92×**。
  - 按完整 tag 值（字段号 + wire type）一次 match 分派为跳转表，varint 单字节快速路径内联，读取器两个指针始终在寄存器中；Go 版每字段还要额外检查 wire type。

### sonic-rs (rust)

- **AllTypes JSON encode**：本库 1,909.25 MB/s，BaoHuLu (golang) 1,493.58 MB/s，快 **1.28×**。
  - Apple M5（darwin/arm64）上的 CPU profile：BaoHuLu `AllTypes.ToJSON` 约 21% 时间在 Go 运行时 map 迭代（`runtime.mapIterNext`，每个元素一次非内联调用），约 25% 在 `strconv.AppendInt/AppendUint`（10 个整数 key map 的 key 和值），约 17% 在逐字节查表转义的 `utils.EncodeJSONString`。sonic-rs 的 serde 派生代码按具体类型单态化，`HashMap` 迭代和 itoa 整数格式化都内联进序列化代码，profile 热点只剩 SIMD 字符串转义（`serialize_str`）和 memcpy；输出用 `reserve_with` 预留后裸指针写入复用 buffer，0 allocs/op。
- **AllTypes JSON decode**：本库 713.74 MB/s，BaoHuLu (golang) 585.94 MB/s，快 **1.22×**。
  - sonic-rs 不建 AST/tape，SIMD 扫描字符串和空白后直接由 serde visitor 写入目标结构体；BaoHuLu 需要先构建 `fastjson` AST 再第二遍访问字段。sonic-rs 每次解码都要重新分配 map/字符串（2,121 allocs/op），但单遍解析省下的时间更多。
- **ValueTypes JSON encode**：本库 2,797.57 MB/s，BaoHuLu (golang) 2,590.44 MB/s，快 **1.08×**。
  - serde 单态化的序列化代码直接写入复用 buffer，14 个标量字段用 itoa/zmij 格式化，0 allocs/op。
- **ValueTypes JSON decode**：本库 1,863.81 MB/s，BaoHuLu (golang) 896.45 MB/s，快 **2.08×**。
  - 232 字节的纯标量消息：serde 生成的字段匹配 + SIMD 空白/字符串扫描直接写入结构体，0 allocs/op，固定开销远低于 BaoHuLu 的 `fastjson` AST 构建 + `Object.Visit`。

### simd-json (rust)

- **AllTypes JSON decode**：本库 801.95 MB/s，BaoHuLu (golang) 585.94 MB/s，快 **1.37×**。
  - stage 1 用 SIMD 一次性完成结构索引和 UTF-8 校验，字符串在输入缓冲内原地反转义；serde 单态化代码随后顺序遍历 tape 写入结构体。BaoHuLu 的 `fastjson` 逐字节构建 AST，再第二遍访问字段，因此即使 simd-json 每次要拷贝 128 KB 输入、为 map/字符串分配内存，整体仍更快。
- **ValueTypes JSON decode**：本库 1,401.08 MB/s，BaoHuLu (golang) 896.45 MB/s，快 **1.56×**。
  - 232 字节输入上 SIMD 结构索引和 serde 单态化字段匹配的固定开销很低；`Buffers` 复用后每次只分配 1 次 tape。

### prost (rust)

- **AllTypes Protobuf encode**：本库 1,529.54 MB/s，BaoHuLu (golang) 1,355.74 MB/s，快 **1.13×**。
  - prost 同样享有 Rust `HashMap` 内联迭代的低成本（见 quick-protobuf 报告中的拆解：Go 4.24 ns/entry，Rust 0.51 ns/entry），但 Apple M5 上的 profile 显示它约 44% 时间在非内联的 `encode_varint`（逐字节 `BufMut::put_u8`），写字节部分明显慢于 quick-protobuf，把 map 迭代上的优势基本抵消，因此只比 BaoHuLu 略快；另外 prost 省略 map entry 中的默认 key，少写 122 字节。

### quick-protobuf (rust)

- **AllTypes Protobuf encode**：本库 2,232.14 MB/s，BaoHuLu (golang) 1,355.74 MB/s，快 **1.65×**。
  - 两者做的是同一类工作（每个 map entry 都写 tag、长度、key、value），而且 quick-protobuf 做得更多：`get_size()` 先算整棵树，写 `next`/`children` 时 `Writer::write_message` 又各算一次，每次编码共遍历 map entry 12,726 次，BaoHuLu 只需 7,070 次（顶层 1 次，`next`、`children[0]` 各 2 次）。2026-12-26 在 Apple M5 上的拆解实验：只遍历一遍全部 4,243 个 map entry、不编码，Go 需要 18.0 µs（4.24 ns/entry，`for range` 每个元素一次非内联的 `runtime.mapIterNext` 调用），Rust 只要 2.18 µs（0.51 ns/entry，hashbrown 迭代器内联为按控制字节组的位掩码扫描）。按访问次数折算，map 迭代在 BaoHuLu 中约占 30 µs，在 quick-protobuf 中约 6.5 µs；扣除迭代后两者写字节的部分都约 30 µs，几乎相同。也就是说差距几乎全部来自 Go 的 map 迭代开销，而不是 quick-protobuf 少做了工作。（整棵树的 size 计算：quick-protobuf `get_size()` 4.45 µs，BaoHuLu `ProtobufSize()` 20.0 µs，差别同样主要来自 map 迭代。）

### BaoHuLu (csharp)

- **AllTypes JSON decode**：本库 1,064.53 MB/s，BaoHuLu (golang) 585.94 MB/s，快 **1.82×**。
  - 单遍流式读取、直接写字段，不建 AST（Go 版先用 fastjson 建 AST，再第二遍 `Object.Visit`）；成员名按长度 + 字比较；数字直接在 UTF-8 字节上解析；map/list 由泛型 helper 读取（JIT 特化后内联）；短 ASCII 字符串（map key 等）经每线程缓存复用同一个 string 实例。代价是分配更多：370 KB/op，Go 版 182 KB/op。
- **ValueTypes JSON encode**：本库 3,088.84 MB/s，BaoHuLu (golang) 2,590.44 MB/s，快 **1.19×**。
- **ValueTypes JSON decode**：本库 2,028.32 MB/s，BaoHuLu (golang) 896.45 MB/s，快 **2.26×**。
  - 同样单遍流式读取 14 个标量字段：读取位置保存在局部变量中（.NET JIT 不会把经 `ref` 传入的结构体字段放进寄存器），`Peek` 对无空白的紧凑 JSON 有快速路径，0 B/op；Go 版要先建 fastjson AST。
- **AllTypes Protobuf encode**：本库 2,256.86 MB/s，BaoHuLu (golang) 1,355.74 MB/s，快 **1.66×**。
  - 与 Go 版算法相同（嵌套 message / map entry 先算 `ProtobufSize()` 再写入），差别在 map 遍历：Go 每个元素一次非内联的 `runtime.mapIterNext`（2026-12-26 Apple M5 实测 4.24 ns/entry，约占 Go 版 AllTypes protobuf 编码一半时间），而 .NET `Dictionary` 的 struct 枚举器是对内部 entries 数组的顺序扫描，可被 JIT 内联。
- **ValueTypes Protobuf decode**：本库 3,622.64 MB/s，BaoHuLu (golang) 2,722.66 MB/s，快 **1.33×**。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON encode MB/s 排行榜](charts/alltypes_json_encode.svg)

![AllTypes JSON encode ops/s 排行榜](charts/alltypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 3,899.88 | 30,412 | 32,881.54 | 0 | 0 | 2.61× |
| 2 | sonic-rs (rust) | 1,909.25 | 14,889 | 67,164.67 | 0 | 0 | 1.28× |
| 3 | **BaoHuLu (golang)（基线）** | 1,493.58 | 11,647 | 85,857.00 | 0 | 0 | 1.00× |
| 4 | **BaoHuLu (csharp)** | 1,412.58 | 11,016 | 90,780.01 | 0 | N/A | 0.95× |
| 5 | simd-json (rust) | 1,229.20 | 9,586 | 104,322.98 | 0 | 0 | 0.82× |
| 6 | mailru/easyjson (golang) | 1,105.59 | 8,622 | 115,987.00 | 1,200 | 13 | 0.74× |
| 7 | go-faster/jx (golang) | 722.93 | 5,638 | 177,381.00 | 0 | 0 | 0.48× |
| 8 | bytedance/sonic (golang) | 603.07 | 4,703 | 212,635.00 | 137,878 | 46 | 0.40× |
| 9 | encoding/json/v2 (golang) | 541.66 | 4,224 | 236,741.00 | 132,913 | 89 | 0.36× |
| 10 | json-iterator/go (golang) | 411.90 | 3,212 | 311,322.00 | 151,900 | 269 | 0.28× |
| 11 | goccy/go-json (golang) | 385.27 | 3,004 | 332,845.00 | 133,238 | 2 | 0.26× |
| 12 | encoding/json (golang) | 227.18 | 1,772 | 564,452.00 | 428,764 | 3,878 | 0.15× |
| 13 | segmentio/encoding/json (golang) | 214.53 | 1,673 | 597,757.00 | 308,573 | 8,354 | 0.14× |

### AllTypes JSON decode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON decode MB/s 排行榜](charts/alltypes_json_decode.svg)

![AllTypes JSON decode ops/s 排行榜](charts/alltypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson v5.5.0 (c++) | 1,825.68 | 14,237 | 70,238.86 | N/A | N/A | 3.12× |
| 2 | **BaoHuLu (rust)** | 1,790.85 | 13,966 | 71,605.00 | 0 | 0 | 3.06× |
| 3 | **BaoHuLu (csharp)** | 1,064.53 | 8,301 | 120,460.61 | 370,040 | N/A | 1.82× |
| 4 | simd-json (rust) | 801.95 | 6,254 | 159,901.84 | 1,028,337 | 1,878 | 1.37× |
| 5 | sonic-rs (rust) | 713.74 | 5,566 | 179,664.50 | 319,209 | 2,121 | 1.22× |
| 6 | **BaoHuLu (golang)（基线）** | 585.94 | 4,569 | 218,852.00 | 182,059 | 62 | 1.00× |
| 7 | bytedance/sonic (golang) | 580.07 | 4,524 | 221,067.00 | 310,321 | 1,105 | 0.99× |
| 8 | go-faster/jx (golang) | 445.43 | 3,474 | 287,890.00 | 354,004 | 3,448 | 0.76× |
| 9 | goccy/go-json (golang) | 429.36 | 3,348 | 298,663.00 | 285,063 | 2,519 | 0.73× |
| 10 | mailru/easyjson (golang) | 339.46 | 2,647 | 377,755.00 | 271,250 | 2,506 | 0.58× |
| 11 | segmentio/encoding/json (golang) | 298.44 | 2,327 | 429,679.00 | 286,074 | 2,607 | 0.51× |
| 12 | json-iterator/go (golang) | 250.33 | 1,952 | 512,251.00 | 477,472 | 16,335 | 0.43× |
| 13 | encoding/json/v2 (golang) | 235.07 | 1,833 | 545,519.00 | 283,247 | 1,966 | 0.40× |
| 14 | encoding/json (golang) | 204.34 | 1,593 | 627,559.00 | 283,241 | 1,966 | 0.35× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### ValueTypes JSON encode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON encode MB/s 排行榜](charts/valuetypes_json_encode.svg)

![ValueTypes JSON encode ops/s 排行榜](charts/valuetypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 4,902.48 | 21,131,374 | 47.32 | 0 | 0 | 1.89× |
| 2 | **BaoHuLu (csharp)** | 3,088.84 | 13,313,981 | 75.11 | 0 | N/A | 1.19× |
| 3 | sonic-rs (rust) | 2,797.57 | 12,058,508 | 82.93 | 0 | 0 | 1.08× |
| 4 | **BaoHuLu (golang)（基线）** | 2,590.44 | 11,165,699 | 89.56 | 0 | 0 | 1.00× |
| 5 | goccy/go-json (golang) | 1,878.54 | 8,097,166 | 123.50 | 240 | 1 | 0.73× |
| 6 | segmentio/encoding/json (golang) | 1,651.25 | 7,117,438 | 140.50 | 240 | 1 | 0.64× |
| 7 | simd-json (rust) | 1,383.24 | 5,962,247 | 167.72 | 0 | 0 | 0.53× |
| 8 | mailru/easyjson (golang) | 1,085.63 | 4,679,457 | 213.70 | 576 | 3 | 0.42× |
| 9 | go-faster/jx (golang) | 948.10 | 4,086,637 | 244.70 | 0 | 0 | 0.37× |
| 10 | bytedance/sonic (golang) | 795.61 | 3,429,355 | 291.60 | 260 | 2 | 0.31× |
| 11 | encoding/json (golang) | 612.14 | 2,638,522 | 379.00 | 352 | 2 | 0.24× |
| 12 | encoding/json/v2 (golang) | 597.94 | 2,577,320 | 388.00 | 352 | 2 | 0.23× |
| 13 | json-iterator/go (golang) | 345.24 | 1,488,095 | 672.00 | 240 | 1 | 0.13× |

### ValueTypes JSON decode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON decode MB/s 排行榜](charts/valuetypes_json_decode.svg)

![ValueTypes JSON decode ops/s 排行榜](charts/valuetypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 2,973.86 | 12,818,376 | 78.01 | 0 | 0 | 3.32× |
| 2 | simdjson v5.5.0 (c++) | 2,100.00 | 9,051,740 | 110.48 | N/A | N/A | 2.34× |
| 3 | **BaoHuLu (csharp)** | 2,028.32 | 8,742,743 | 114.38 | 0 | N/A | 2.26× |
| 4 | sonic-rs (rust) | 1,863.81 | 8,033,677 | 124.48 | 0 | 0 | 2.08× |
| 5 | goccy/go-json (golang) | 1,644.22 | 7,087,172 | 141.10 | 0 | 0 | 1.83× |
| 6 | simd-json (rust) | 1,401.08 | 6,039,121 | 165.59 | 1,368 | 1 | 1.56× |
| 7 | segmentio/encoding/json (golang) | 1,158.84 | 4,995,005 | 200.20 | 0 | 0 | 1.29× |
| 8 | go-faster/jx (golang) | 1,005.64 | 4,334,634 | 230.70 | 0 | 0 | 1.12× |
| 9 | **BaoHuLu (golang)（基线）** | 896.45 | 3,863,988 | 258.80 | 0 | 0 | 1.00× |
| 10 | mailru/easyjson (golang) | 656.48 | 2,829,655 | 353.40 | 0 | 0 | 0.73× |
| 11 | bytedance/sonic (golang) | 623.66 | 2,688,172 | 372.00 | 427 | 3 | 0.70× |
| 12 | json-iterator/go (golang) | 415.25 | 1,789,869 | 558.70 | 208 | 14 | 0.46× |
| 13 | encoding/json/v2 (golang) | 398.01 | 1,715,560 | 582.90 | 0 | 0 | 0.44× |
| 14 | encoding/json (golang) | 334.20 | 1,440,507 | 694.20 | 0 | 0 | 0.37× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### AllTypes Protobuf encode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf encode MB/s 排行榜](charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf encode ops/s 排行榜](charts/alltypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 9,100.97 | 112,581 | 8,882.46 | 0 | 0 | 6.71× |
| 2 | **BaoHuLu (csharp)** | 2,256.86 | 27,918 | 35,819.22 | 2 | N/A | 1.66× |
| 3 | quick-protobuf (rust) | 2,232.14 | 27,612 | 36,215.97 | 0 | 0 | 1.65× |
| 4 | prost (rust) | 1,529.54 | 18,921 | 52,851.71 | 0 | 0 | 1.13× |
| 5 | **BaoHuLu (golang)（基线）** | 1,355.74 | 16,771 | 59,627.00 | 0 | 0 | 1.00× |
| 6 | gogo/protobuf (golang) | 1,041.74 | 12,887 | 77,600.00 | 3,072 | 3 | 0.77× |
| 7 | planetscale/vtprotobuf (golang) | 1,001.36 | 12,387 | 80,729.00 | 0 | 0 | 0.74× |
| 8 | cloudwego/fastpb (golang) | 716.09 | 8,858 | 112,890.00 | 0 | 0 | 0.53× |
| 9 | google.golang.org/protobuf (golang) | 244.37 | 3,023 | 330,802.00 | 130,897 | 16,364 | 0.18× |

### AllTypes Protobuf decode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf decode MB/s 排行榜](charts/alltypes_protobuf_decode.svg)

![AllTypes Protobuf decode ops/s 排行榜](charts/alltypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 2,039.20 | 25,225 | 39,642.58 | 0 | 0 | 1.81× |
| 2 | **BaoHuLu (golang)（基线）** | 1,127.07 | 13,942 | 71,725.00 | 133,646 | 62 | 1.00× |
| 3 | **BaoHuLu (csharp)** | 1,052.88 | 13,024 | 76,778.78 | 394,952 | N/A | 0.93× |
| 4 | quick-protobuf (rust) | 608.48 | 7,527 | 132,854.11 | 318,020 | 2,117 | 0.54× |
| 5 | gogo/protobuf (golang) | 590.80 | 7,308 | 136,830.00 | 283,849 | 2,506 | 0.52× |
| 6 | planetscale/vtprotobuf (golang) | 561.11 | 6,941 | 144,070.00 | 288,697 | 2,506 | 0.50× |
| 7 | prost (rust) | 506.48 | 6,265 | 159,609.73 | 328,221 | 2,423 | 0.45× |
| 8 | cloudwego/fastpb (golang) | 412.59 | 5,104 | 195,931.00 | 290,498 | 2,524 | 0.37× |
| 9 | google.golang.org/protobuf (golang) | 164.78 | 2,038 | 490,580.00 | 378,114 | 11,900 | 0.15× |

### ValueTypes Protobuf encode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf encode MB/s 排行榜](charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf encode ops/s 排行榜](charts/valuetypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 17,835.55 | 302,297,461 | 3.31 | 0 | 0 | 1.44× |
| 2 | **BaoHuLu (golang)（基线）** | 12,356.02 | 209,424,084 | 4.78 | 0 | 0 | 1.00× |
| 3 | **BaoHuLu (csharp)** | 9,313.95 | 157,863,563 | 6.33 | 0 | N/A | 0.75× |
| 4 | gogo/protobuf (golang) | 4,844.01 | 82,101,806 | 12.18 | 0 | 0 | 0.39× |
| 5 | planetscale/vtprotobuf (golang) | 4,627.45 | 78,431,373 | 12.75 | 0 | 0 | 0.37× |
| 6 | prost (rust) | 3,495.47 | 59,245,216 | 16.88 | 0 | 0 | 0.28× |
| 7 | quick-protobuf (rust) | 2,387.70 | 40,469,446 | 24.71 | 0 | 0 | 0.19× |
| 8 | cloudwego/fastpb (golang) | 1,510.88 | 25,608,195 | 39.05 | 0 | 0 | 0.12× |
| 9 | google.golang.org/protobuf (golang) | 755.44 | 12,804,097 | 78.10 | 0 | 0 | 0.06× |

### ValueTypes Protobuf decode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf decode MB/s 排行榜](charts/valuetypes_protobuf_decode.svg)

![ValueTypes Protobuf decode ops/s 排行榜](charts/valuetypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 5,222.63 | 88,519,076 | 11.30 | 0 | 0 | 1.92× |
| 2 | **BaoHuLu (csharp)** | 3,622.64 | 61,400,648 | 16.29 | 0 | N/A | 1.33× |
| 3 | gogo/protobuf (golang) | 3,238.20 | 54,884,742 | 18.22 | 0 | 0 | 1.19× |
| 4 | planetscale/vtprotobuf (golang) | 3,143.31 | 53,276,505 | 18.77 | 0 | 0 | 1.15× |
| 5 | **BaoHuLu (golang)（基线）** | 2,722.66 | 46,146,747 | 21.67 | 0 | 0 | 1.00× |
| 6 | quick-protobuf (rust) | 2,696.16 | 45,697,573 | 21.88 | 0 | 0 | 0.99× |
| 7 | prost (rust) | 2,238.41 | 37,939,146 | 26.36 | 0 | 0 | 0.82× |
| 8 | cloudwego/fastpb (golang) | 996.96 | 16,897,601 | 59.18 | 0 | 0 | 0.37× |
| 9 | google.golang.org/protobuf (golang) | 811.00 | 13,745,704 | 72.75 | 0 | 0 | 0.30× |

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

- **AllTypes JSON encode**：第一名 BaoHuLu (rust)（3,899.88 MB/s），BaoHuLu (golang) 第 3/13（1,493.58 MB/s，为第一名的 0.38×）；BaoHuLu (csharp) 第 4。
- **AllTypes JSON decode**：第一名 simdjson v5.5.0 (c++)（1,825.68 MB/s），BaoHuLu (golang) 第 6/14（585.94 MB/s，为第一名的 0.32×）；BaoHuLu (rust) 第 2、BaoHuLu (csharp) 第 3。
- **ValueTypes JSON encode**：第一名 BaoHuLu (rust)（4,902.48 MB/s），BaoHuLu (golang) 第 4/13（2,590.44 MB/s，为第一名的 0.53×）；BaoHuLu (csharp) 第 2。
- **ValueTypes JSON decode**：第一名 BaoHuLu (rust)（2,973.86 MB/s），BaoHuLu (golang) 第 9/14（896.45 MB/s，为第一名的 0.30×）；BaoHuLu (csharp) 第 3。
- **AllTypes Protobuf encode**：第一名 BaoHuLu (rust)（9,100.97 MB/s），BaoHuLu (golang) 第 5/9（1,355.74 MB/s，为第一名的 0.15×）；BaoHuLu (csharp) 第 2。
- **AllTypes Protobuf decode**：第一名 BaoHuLu (rust)（2,039.20 MB/s），BaoHuLu (golang) 第 2/9（1,127.07 MB/s，为第一名的 0.55×）；BaoHuLu (csharp) 第 3。
- **ValueTypes Protobuf encode**：第一名 BaoHuLu (rust)（17,835.55 MB/s），BaoHuLu (golang) 第 2/9（12,356.02 MB/s，为第一名的 0.69×）；BaoHuLu (csharp) 第 3。
- **ValueTypes Protobuf decode**：第一名 BaoHuLu (rust)（5,222.63 MB/s），BaoHuLu (golang) 第 5/9（2,722.66 MB/s，为第一名的 0.52×）；BaoHuLu (csharp) 第 2。

- **JSON encode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、sonic-rs (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **JSON decode 超过 BaoHuLu (golang) 的库**：goccy/go-json (golang)、segmentio/encoding/json (golang)、go-faster/jx (golang)、simdjson v5.5.0 (c++)、BaoHuLu (rust)、sonic-rs (rust)、simd-json (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **Protobuf encode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、prost (rust)、quick-protobuf (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **Protobuf decode 超过 BaoHuLu (golang) 的库**：planetscale/vtprotobuf (golang)、gogo/protobuf (golang)、BaoHuLu (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。

- **AllTypes Protobuf decode 的分配优势**：BaoHuLu (golang) 为 62 allocs/op，对比 google.golang.org/protobuf (golang) 11,900、planetscale/vtprotobuf (golang) 2,506、cloudwego/fastpb (golang) 2,524、gogo/protobuf (golang) 2,506、BaoHuLu (rust) 0、prost (rust) 2,423、quick-protobuf (rust) 2,117；这来自 `Readonly*` + `Reset()` 对 map/slice 容量和 parser cache 的复用（字符串 arena 在 `Reset()` 后重建）。
- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。
- **Rust 库对比**：JSON 方面，sonic-rs 的 AllTypes 编码为 BaoHuLu 的 1.28×、ValueTypes 编码为 1.08×；两个 Rust JSON 库的解码都快于 BaoHuLu（AllTypes：simd-json 1.37×、sonic-rs 1.22×；ValueTypes：sonic-rs 2.08×、simd-json 1.56×），但 AllTypes 解码要 1,878～2,121 allocs/op（BaoHuLu 62）。Protobuf 方面，quick-protobuf 的 AllTypes 编码为 BaoHuLu 的 1.65×、prost 为 1.13×；其余 3 个 Protobuf 维度 BaoHuLu 领先：ValueTypes 编码 4.8 ns/op（prost 16.9、quick-protobuf 24.7），AllTypes 解码 71,725.0 ns/op（quick-protobuf 132,854.1、prost 159,609.7；即使是零拷贝 `Cow` 版本 117,004.2、hashbrown 版本 105,431.0 ns/op 也仍落后）。这与 BaoHuLu `Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache 的设计一致（62 allocs/op），而 Rust 库在“每次新建对象”的口径下要逐条分配。Rust 编码领先的主因是 map 迭代：2026-12-26 Apple M5 拆解实验中，遍历一个 map entry Go 需要 4.24 ns（每个元素一次非内联的 `runtime.mapIterNext`），Rust 只要 0.51 ns；BaoHuLu 的 AllTypes Protobuf 编码约一半时间（≈30 µs / 60 µs）花在 map 迭代上，扣除后与 quick-protobuf 写字节的成本（≈30 µs）几乎相同，而 quick-protobuf 遍历 map 的次数反而多 1.8 倍。JSON 编码的 profile 中 map 迭代也约占 BaoHuLu 的 21%。因此减少 map 遍历次数（例如嵌套消息先预留长度前缀、写完后回填，避免 `ProtobufSize` + 写入两遍遍历）是 BaoHuLu AllTypes 编码最直接的优化方向。

完整原始结果见 [results.json](results.json)，原始 `go test` / native / Rust / BenchmarkDotNet 输出见 [`raw/`](raw/)。
