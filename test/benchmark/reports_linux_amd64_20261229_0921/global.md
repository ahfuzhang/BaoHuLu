# BaoHuLu 序列化/反序列化性能对比报告

本报告把 BaoHuLu 的 3 个实现（BaoHuLu (golang)、BaoHuLu (rust)、BaoHuLu (csharp)）与其它 JSON/protobuf 库放在一起比较，共 21 个库（golang 14 个、rust 5 个、csharp 1 个、c++ 1 个），覆盖 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode，共 8 个核心维度。所有代码位于 [`test/benchmark/`](..)。

**库名后的括号是实现语言**（golang / rust / csharp / c++）。所有比值都以 **BaoHuLu (golang)** 为基线；正文中不带语言后缀的“BaoHuLu”也指 golang 版。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-29T09:41:15+08:00 |
| 操作系统 | Linux 6.14.0-37-generic |
| 架构 | x86_64 |
| CPU | Intel(R) Core(TM) Ultra 7 265KF (20 logical CPUs) |
| 报告目录 | `test/benchmark/reports_linux_amd64_20261229_0921` |
| Go | go version go1.27.5 linux/amd64 (linux/amd64) |
| C++ 编译器 | Ubuntu clang version 18.1.3 (1ubuntu1) |
| Rust | rustc 1.99.0 (b940084d7 2026-09-28)；`RUSTFLAGS=-C target-cpu=native`；release + `lto="fat"` + `codegen-units=1`；crates（Cargo.lock）：hashbrown 0.17.2、pb-rs 0.10.0、prost 0.14.6、prost-build 0.14.6、quick-protobuf 0.8.1、serde 1.0.230、simd-json 0.19.0、sonic-rs 0.5.12 |
| .NET | .NET 10.0.11 (10.0.11, 10.0.1126.37416)（RyuJIT）；SDK 10.0.400；BenchmarkDotNet 0.15.8；Release；job：launchCount=5、warmupCount=5、iterationCount=10、iterationTime=250ms |
| CPU 绑定 | `8-19`（E-core；本机 P-core: `0-7`，E-core: `8-19`）；GOMAXPROCS=12。`go test` 测试进程、C++ simdjson、Rust benchmark、C# BenchmarkDotNet 进程都继承该 CPU 亲和性 |
| 系统负载 | loadavg（1/5/15 分钟）开始 `2.71 2.17 1.84`，结束 `2.66 2.50 2.34`；机器为多用户共享，未绑定的其它进程不受限制 |
| 调频 | governor `powersave`，EPP `balance_performance`，绑定核心最高 4.6 GHz |
| 命令 | `go test <package> -run '^$' -bench . -benchmem -benchtime=1s -count=5`；Rust：`./rust/run.sh --libs <ids> --samples 5 --duration-ms 1000`；C#（`csharp/` 目录）：`dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.<Class>.*' --launchCount 5 --warmupCount 5 --iterationCount 10 --iterationTime 250`；C++ simdjson 使用 `-O3 -std=c++17 -march=native -DNDEBUG -DSIMDJSON_EXCEPTIONS=0` |
| 采样 | benchtime `1s`，`-count=5`；表中取中位数；C# 为 BenchmarkDotNet 全部 launch 的实际迭代取中位数 |
| 复现 | `python3 scripts/bench_report.py --cpus 8-19 --reports-dir reports_linux_amd64_20261229_0921 --benchtime 1s --count 5` |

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
| AllTypes JSON encode | 1,151.34 MB/s（第 3/14） | **2,743.76 MB/s（第 1/14，2.38×）** | 824.17 MB/s（第 7/14，0.72×） |
| AllTypes JSON decode | 451.95 MB/s（第 5/15） | **1,285.52 MB/s（第 1/15，2.84×）** | 781.47 MB/s（第 3/15，1.73×） |
| ValueTypes JSON encode | 2,292.49 MB/s（第 2/14） | **2,827.13 MB/s（第 1/14，1.23×）** | 1,646.35 MB/s（第 4/14，0.72×） |
| ValueTypes JSON decode | **2,180.45 MB/s（第 1/15）** | 2,170.72 MB/s（第 2/15，1.00×） | 1,647.93 MB/s（第 3/15，0.76×） |
| AllTypes Protobuf encode | 882.18 MB/s（第 5/9） | **6,615.81 MB/s（第 1/9，7.50×）** | 1,490.67 MB/s（第 3/9，1.69×） |
| AllTypes Protobuf decode | 706.67 MB/s（第 3/9） | **1,211.17 MB/s（第 1/9，1.71×）** | 749.24 MB/s（第 2/9，1.06×） |
| ValueTypes Protobuf encode | **9,838.25 MB/s（第 1/9）** | 7,788.78 MB/s（第 2/9，0.79×） | 7,378.51 MB/s（第 3/9，0.75×） |
| ValueTypes Protobuf decode | 2,450.17 MB/s（第 2/9） | **2,672.83 MB/s（第 1/9，1.09×）** | 2,139.95 MB/s（第 3/9，0.87×） |

每次操作的耗时 · B/op · allocs/op（.NET 不提供分配次数，记为 N/A）：

| 维度 | BaoHuLu (golang) | BaoHuLu (rust) | BaoHuLu (csharp) |
|---|---:|---:|---:|
| AllTypes JSON encode | 111.38 µs · 0 B · 0 | 46.74 µs · 0 B · 0 | 155.59 µs · 0 B · N/A |
| AllTypes JSON decode | 283.73 µs · 182,311 B · 62 | 99.75 µs · 0 B · 0 | 164.09 µs · 370,040 B · N/A |
| ValueTypes JSON encode | 101.20 ns · 0 B · 0 | 82.06 ns · 0 B · 0 | 140.92 ns · 0 B · N/A |
| ValueTypes JSON decode | 106.40 ns · 0 B · 0 | 106.88 ns · 0 B · 0 | 140.78 ns · 0 B · N/A |
| AllTypes Protobuf encode | 91.64 µs · 0 B · 0 | 12.22 µs · 0 B · 0 | 54.23 µs · 0 B · N/A |
| AllTypes Protobuf decode | 114.39 µs · 133,650 B · 62 | 66.74 µs · 0 B · 0 | 107.89 µs · 394,952 B · N/A |
| ValueTypes Protobuf encode | 6.00 ns · 0 B · 0 | 7.58 ns · 0 B · 0 | 8.00 ns · 0 B · N/A |
| ValueTypes Protobuf decode | 24.08 ns · 0 B · 0 | 22.07 ns · 0 B · 0 | 27.57 ns · 0 B · N/A |

- **BaoHuLu (golang)**：在全部库中排第 1 的维度 2/8 个（其中 ValueTypes JSON decode：与第 2 名 BaoHuLu (rust) 只差 0.45%，属于测量误差范围内的并列）。
- **BaoHuLu (rust)**：在全部库中排第 1 的维度 6/8 个；相对 golang 版：6 个维度更快，1 个维度更慢（ValueTypes Protobuf encode 0.79×），1 个维度持平（ValueTypes JSON decode 1.00×）。
- **BaoHuLu (csharp)**：在全部库中排第 1 的维度 0/8 个；相对 golang 版：3 个维度更快，5 个维度更慢（AllTypes JSON encode 0.72×、ValueTypes JSON encode 0.72×、ValueTypes JSON decode 0.76×、ValueTypes Protobuf encode 0.75×、ValueTypes Protobuf decode 0.87×）。

慢于 golang 版的维度：

- **BaoHuLu (rust) · ValueTypes Protobuf encode**（0.79×）：这次运行使用的是优化前的 rust 版：顶层编码以 `&mut Writer` 调用非内联的 `write_pb`，4 个字的游标每次经栈内存传递（约 2 ns）；`Writer::new` 把 buffer 基址和长度合成一条 `ldp`，紧跟在调用方 `buf.clear()` 之后读到刚写入的长度，store-to-load forwarding 失败（约 1.3 ns）。之后改为每个 message 一个非内联的 `pb::encode`（内联 `write_fields`）并新增 `Writer::with_reserve`，同机约 3.5～4.0 ns，快于 Go 版（见 CHANGE_LOG）。
- **BaoHuLu (csharp) · AllTypes JSON encode**（0.72×）：C# 版把 64 位整数写成带引号的字符串，AllTypes 输出 131,294 字节（比 canonical 多 3,060 字节，MB/s 仍按 canonical 计算）；其余写法与 Go 版相同（逐字段追加到复用 buffer）。
- **BaoHuLu (csharp) · ValueTypes JSON decode**（0.76×）：两者都是单遍读取、0 B/op。差别在字段名匹配：Go 版按 ToJSON 顺序预测下一个字段名，两次 8 字节比较即可确认，不扫描 key；C# 版 `NextMember` 先扫出成员名，再依次与各字段名 `SequenceEqual`（第 k 个字段要比较 k 次）。
- **BaoHuLu (csharp) · ValueTypes Protobuf encode**（0.75×）：两者都按最大长度一次预留后写入 14 个标量；Go 版的写入全部使用无边界检查的 `PutVarintNoCheck` / `PutFixed*NoCheck`。

rust / csharp 版快于 golang 版的维度及原因见下一节；各实现的完整结果和附录见 [baohulu.md](baohulu.md)、[baohulu_rust.md](baohulu_rust.md)、[baohulu_csharp.md](baohulu_csharp.md)。

## 超过 BaoHuLu (golang) 的库及原因

### simdjson (c++)

- **AllTypes JSON decode**：本库 1,238.68 MB/s，BaoHuLu (golang) 451.95 MB/s，快 **2.74×**。
  - C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近。

### BaoHuLu (rust)

- **AllTypes JSON encode**：本库 2,743.76 MB/s，BaoHuLu (golang) 1,151.34 MB/s，快 **2.38×**。
  - 与 Go 版同样逐字段追加到复用 buffer，但：map 迭代被内联为 hashbrown 按控制字节组的位掩码扫描（Go 每个元素一次非内联的 `runtime.mapIterNext`，约占 Go `ToJSON` 的 21%）；整数格式化内联为两位查表；对象成员一律先写逗号、闭合时把第一个逗号改成 `{`，省去每个字段的“是否第一个成员”判断；写游标在整个函数内保存在寄存器中。
- **AllTypes JSON decode**：本库 1,285.52 MB/s，BaoHuLu (golang) 451.95 MB/s，快 **2.84×**。
  - 流式解析，不建 AST（Go 版先用 fastjson 建 AST 再第二遍 `Object.Visit`）；字段名按 8/4/2 字节字比较；字符串借用输入，只有含转义的字符串和 base64 bytes 才需要 owned 缓冲区，而 `reset()` 会把这些缓冲区还给每线程池供下次解码复用；`reset()` 同时保留 map 容量和嵌套 message 的容器，因此复用对象时为 0 allocs/op。
- **ValueTypes JSON encode**：本库 2,827.13 MB/s，BaoHuLu (golang) 2,292.49 MB/s，快 **1.23×**。
  - 14 个标量字段：整数两位查表格式化、浮点数用 ryu 最短表示（与 Go 输出逐字节一致），成员先写逗号最后回填 `{`，写游标在寄存器中，没有任何函数调用开销。
- **AllTypes Protobuf encode**：本库 6,615.81 MB/s，BaoHuLu (golang) 882.18 MB/s，快 **7.50×**。
  - 单遍正向写入：map entry 与嵌套 message 的长度前缀先占 1 字节、写完回填（≥128 字节时整体后移一次），不需要 Go 版对嵌套 message 先 `ProtobufSize()` 再写入的两遍遍历；tag 在编译期算出、一次写入；标量 map entry 的长度前缀永远是 1 字节，整条 entry 只做一次容量检查；hashbrown 迭代内联。
- **AllTypes Protobuf decode**：本库 1,211.17 MB/s，BaoHuLu (golang) 706.67 MB/s，快 **1.71×**。
  - 字符串和 bytes 零拷贝借用输入（Go 版要复制进 arena）；`reset()` 复用 map 容量和嵌套 message（`next`、`children` 值）的对象池；map 首次填充前数出紧邻的同字段 entry 个数一次性 reserve；tag 和 varint 的 1~2 字节快速路径内联，读取器在寄存器中。
- **ValueTypes Protobuf decode**：本库 2,672.83 MB/s，BaoHuLu (golang) 2,450.17 MB/s，快 **1.09×**。
  - 按完整 tag 值（字段号 + wire type）一次 match 分派为跳转表，varint 单字节快速路径内联，读取器两个指针始终在寄存器中；Go 版每字段还要额外检查 wire type。

### sonic-rs (rust)

- **AllTypes JSON encode**：本库 1,385.75 MB/s，BaoHuLu (golang) 1,151.34 MB/s，快 **1.20×**。
  - Apple M5（darwin/arm64）上的 CPU profile：BaoHuLu `AllTypes.ToJSON` 约 21% 时间在 Go 运行时 map 迭代（`runtime.mapIterNext`，每个元素一次非内联调用），约 25% 在 `strconv.AppendInt/AppendUint`（10 个整数 key map 的 key 和值），约 17% 在逐字节查表转义的 `utils.EncodeJSONString`。sonic-rs 的 serde 派生代码按具体类型单态化，`HashMap` 迭代和 itoa 整数格式化都内联进序列化代码，profile 热点只剩 SIMD 字符串转义（`serialize_str`）和 memcpy；输出用 `reserve_with` 预留后裸指针写入复用 buffer，0 allocs/op。

### simd-json (rust)

- **AllTypes JSON decode**：本库 461.93 MB/s，BaoHuLu (golang) 451.95 MB/s，快 **1.02×**。
  - stage 1 用 SIMD 一次性完成结构索引和 UTF-8 校验，字符串在输入缓冲内原地反转义；serde 单态化代码随后顺序遍历 tape 写入结构体。BaoHuLu 的 `fastjson` 逐字节构建 AST，再第二遍访问字段，因此即使 simd-json 每次要拷贝 128 KB 输入、为 map/字符串分配内存，整体仍更快。

### prost (rust)

- **AllTypes Protobuf encode**：本库 1,175.20 MB/s，BaoHuLu (golang) 882.18 MB/s，快 **1.33×**。
  - prost 同样享有 Rust `HashMap` 内联迭代的低成本（见 quick-protobuf 报告中的拆解：Go 4.24 ns/entry，Rust 0.51 ns/entry），但 Apple M5 上的 profile 显示它约 44% 时间在非内联的 `encode_varint`（逐字节 `BufMut::put_u8`），写字节部分明显慢于 quick-protobuf，把 map 迭代上的优势基本抵消，因此只比 BaoHuLu 略快；另外 prost 省略 map entry 中的默认 key，少写 122 字节。

### quick-protobuf (rust)

- **AllTypes Protobuf encode**：本库 1,978.60 MB/s，BaoHuLu (golang) 882.18 MB/s，快 **2.24×**。
  - 两者做的是同一类工作（每个 map entry 都写 tag、长度、key、value），而且 quick-protobuf 做得更多：`get_size()` 先算整棵树，写 `next`/`children` 时 `Writer::write_message` 又各算一次，每次编码共遍历 map entry 12,726 次，BaoHuLu 只需 7,070 次（顶层 1 次，`next`、`children[0]` 各 2 次）。2026-12-26 在 Apple M5 上的拆解实验：只遍历一遍全部 4,243 个 map entry、不编码，Go 需要 18.0 µs（4.24 ns/entry，`for range` 每个元素一次非内联的 `runtime.mapIterNext` 调用），Rust 只要 2.18 µs（0.51 ns/entry，hashbrown 迭代器内联为按控制字节组的位掩码扫描）。按访问次数折算，map 迭代在 BaoHuLu 中约占 30 µs，在 quick-protobuf 中约 6.5 µs；扣除迭代后两者写字节的部分都约 30 µs，几乎相同。也就是说差距几乎全部来自 Go 的 map 迭代开销，而不是 quick-protobuf 少做了工作。（整棵树的 size 计算：quick-protobuf `get_size()` 4.45 µs，BaoHuLu `ProtobufSize()` 20.0 µs，差别同样主要来自 map 迭代。）

### BaoHuLu (csharp)

- **AllTypes JSON decode**：本库 781.47 MB/s，BaoHuLu (golang) 451.95 MB/s，快 **1.73×**。
  - 单遍流式读取、直接写字段，不建 AST（Go 版先用 fastjson 建 AST，再第二遍 `Object.Visit`）；成员名按长度 + 字比较；数字直接在 UTF-8 字节上解析；map/list 由泛型 helper 读取（JIT 特化后内联）；短 ASCII 字符串（map key 等）经每线程缓存复用同一个 string 实例。代价是分配更多：370 KB/op，Go 版 182 KB/op。
- **AllTypes Protobuf encode**：本库 1,490.67 MB/s，BaoHuLu (golang) 882.18 MB/s，快 **1.69×**。
  - 与 Go 版算法相同（嵌套 message / map entry 先算 `ProtobufSize()` 再写入），差别在 map 遍历：Go 每个元素一次非内联的 `runtime.mapIterNext`（2026-12-26 Apple M5 实测 4.24 ns/entry，约占 Go 版 AllTypes protobuf 编码一半时间），而 .NET `Dictionary` 的 struct 枚举器是对内部 entries 数组的顺序扫描，可被 JIT 内联。
- **AllTypes Protobuf decode**：本库 749.24 MB/s，BaoHuLu (golang) 706.67 MB/s，快 **1.06×**。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON encode MB/s 排行榜](charts/alltypes_json_encode.svg)

![AllTypes JSON encode ops/s 排行榜](charts/alltypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 2,743.76 | 21,397 | 46,736.60 | 0 | 0 | 2.38× |
| 2 | sonic-rs (rust) | 1,385.75 | 10,806 | 92,537.91 | 0 | 0 | 1.20× |
| 3 | **BaoHuLu (golang)（基线）** | 1,151.34 | 8,978 | 111,378.00 | 0 | 0 | 1.00× |
| 4 | bytedance/sonic (golang) | 1,037.63 | 8,092 | 123,583.00 | 140,744 | 46 | 0.90× |
| 5 | simd-json (rust) | 999.80 | 7,797 | 128,259.69 | 0 | 0 | 0.87× |
| 6 | mailru/easyjson (golang) | 841.15 | 6,559 | 152,451.00 | 1,199 | 13 | 0.73× |
| 7 | **BaoHuLu (csharp)** | 824.17 | 6,427 | 155,590.82 | 0 | N/A | 0.72× |
| 8 | francoispqt/gojay (golang) | 718.58 | 5,604 | 178,455.00 | 0 | 0 | 0.62× |
| 9 | go-faster/jx (golang) | 494.11 | 3,853 | 259,523.00 | 0 | 0 | 0.43× |
| 10 | json-iterator/go (golang) | 456.61 | 3,561 | 280,840.00 | 151,159 | 269 | 0.40× |
| 11 | encoding/json/v2 (golang) | 338.38 | 2,639 | 378,962.00 | 132,931 | 89 | 0.29× |
| 12 | goccy/go-json (golang) | 262.65 | 2,048 | 488,231.00 | 131,543 | 2 | 0.23× |
| 13 | encoding/json (golang) | 149.82 | 1,168 | 855,944.00 | 427,892 | 3,878 | 0.13× |
| 14 | segmentio/encoding/json (golang) | 136.86 | 1,067 | 936,960.00 | 308,859 | 8,354 | 0.12× |

### AllTypes JSON decode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON decode MB/s 排行榜](charts/alltypes_json_decode.svg)

![AllTypes JSON decode ops/s 排行榜](charts/alltypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 1,285.52 | 10,025 | 99,752.31 | 0 | 0 | 2.84× |
| 2 | simdjson v5.5.0 (c++) | 1,238.68 | 9,660 | 103,524.63 | N/A | N/A | 2.74× |
| 3 | **BaoHuLu (csharp)** | 781.47 | 6,094 | 164,093.71 | 370,040 | N/A | 1.73× |
| 4 | simd-json (rust) | 461.93 | 3,602 | 277,607.34 | 1,028,681 | 1,878 | 1.02× |
| 5 | **BaoHuLu (golang)（基线）** | 451.95 | 3,524 | 283,732.00 | 182,311 | 62 | 1.00× |
| 6 | sonic-rs (rust) | 421.55 | 3,287 | 304,194.35 | 321,233 | 2,121 | 0.93× |
| 7 | bytedance/sonic (golang) | 351.60 | 2,742 | 364,716.00 | 412,657 | 1,428 | 0.78× |
| 8 | go-faster/jx (golang) | 291.80 | 2,276 | 439,454.00 | 354,004 | 3,448 | 0.65× |
| 9 | goccy/go-json (golang) | 277.19 | 2,162 | 462,627.00 | 285,296 | 2,520 | 0.61× |
| 10 | mailru/easyjson (golang) | 251.62 | 1,962 | 509,640.00 | 271,250 | 2,506 | 0.56× |
| 11 | segmentio/encoding/json (golang) | 209.73 | 1,636 | 611,410.00 | 286,074 | 2,607 | 0.46× |
| 12 | json-iterator/go (golang) | 170.33 | 1,328 | 752,838.00 | 477,481 | 16,335 | 0.38× |
| 13 | encoding/json/v2 (golang) | 153.48 | 1,197 | 835,486.00 | 283,253 | 1,966 | 0.34× |
| 14 | francoispqt/gojay (golang) | 150.05 | 1,170 | 854,629.00 | 410,321 | 5,669 | 0.33× |
| 15 | encoding/json (golang) | 132.64 | 1,034 | 966,767.00 | 283,249 | 1,966 | 0.29× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 为 313.27 MB/s（不计入排名），详见 [simdjson 报告](simdjson.md)。

### ValueTypes JSON encode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON encode MB/s 排行榜](charts/valuetypes_json_encode.svg)

![ValueTypes JSON encode ops/s 排行榜](charts/valuetypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 2,827.13 | 12,185,908 | 82.06 | 0 | 0 | 1.23× |
| 2 | **BaoHuLu (golang)（基线）** | 2,292.49 | 9,881,423 | 101.20 | 0 | 0 | 1.00× |
| 3 | sonic-rs (rust) | 1,667.45 | 7,187,264 | 139.13 | 0 | 0 | 0.73× |
| 4 | **BaoHuLu (csharp)** | 1,646.35 | 7,096,327 | 140.92 | 0 | N/A | 0.72× |
| 5 | bytedance/sonic (golang) | 1,487.18 | 6,410,256 | 156.00 | 271 | 2 | 0.65× |
| 6 | goccy/go-json (golang) | 1,113.24 | 4,798,464 | 208.40 | 240 | 1 | 0.49× |
| 7 | segmentio/encoding/json (golang) | 1,075.57 | 4,636,069 | 215.70 | 240 | 1 | 0.47× |
| 8 | simd-json (rust) | 989.22 | 4,263,883 | 234.53 | 0 | 0 | 0.43× |
| 9 | francoispqt/gojay (golang) | 904.13 | 3,897,116 | 256.60 | 0 | 0 | 0.39× |
| 10 | mailru/easyjson (golang) | 817.19 | 3,522,367 | 283.90 | 576 | 3 | 0.36× |
| 11 | go-faster/jx (golang) | 628.73 | 2,710,027 | 369.00 | 0 | 0 | 0.27× |
| 12 | json-iterator/go (golang) | 495.62 | 2,136,296 | 468.10 | 240 | 1 | 0.22× |
| 13 | encoding/json (golang) | 425.38 | 1,833,517 | 545.40 | 352 | 2 | 0.19× |
| 14 | encoding/json/v2 (golang) | 384.74 | 1,658,375 | 603.00 | 352 | 2 | 0.17× |

### ValueTypes JSON decode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON decode MB/s 排行榜](charts/valuetypes_json_decode.svg)

![ValueTypes JSON decode ops/s 排行榜](charts/valuetypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (golang)（基线）** | 2,180.45 | 9,398,496 | 106.40 | 0 | 0 | 1.00× |
| 2 | **BaoHuLu (rust)** | 2,170.72 | 9,356,550 | 106.88 | 0 | 0 | 1.00× |
| 3 | **BaoHuLu (csharp)** | 1,647.93 | 7,103,128 | 140.78 | 0 | N/A | 0.76× |
| 4 | simdjson v5.5.0 (c++) | 1,424.10 | 6,138,359 | 162.91 | N/A | N/A | 0.65× |
| 5 | goccy/go-json (golang) | 1,141.17 | 4,918,839 | 203.30 | 0 | 0 | 0.52× |
| 6 | sonic-rs (rust) | 1,072.48 | 4,622,738 | 216.32 | 0 | 0 | 0.49× |
| 7 | segmentio/encoding/json (golang) | 874.15 | 3,767,898 | 265.40 | 0 | 0 | 0.40× |
| 8 | go-faster/jx (golang) | 749.84 | 3,232,062 | 309.40 | 0 | 0 | 0.34× |
| 9 | simd-json (rust) | 737.19 | 3,177,539 | 314.71 | 1,368 | 1 | 0.34× |
| 10 | francoispqt/gojay (golang) | 675.79 | 2,912,904 | 343.30 | 240 | 1 | 0.31× |
| 11 | bytedance/sonic (golang) | 669.36 | 2,885,170 | 346.60 | 281 | 2 | 0.31× |
| 12 | mailru/easyjson (golang) | 513.50 | 2,213,369 | 451.80 | 0 | 0 | 0.24× |
| 13 | json-iterator/go (golang) | 279.89 | 1,206,418 | 828.90 | 208 | 14 | 0.13× |
| 14 | encoding/json/v2 (golang) | 248.23 | 1,069,976 | 934.60 | 0 | 0 | 0.11× |
| 15 | encoding/json (golang) | 208.45 | 898,473 | 1,113.00 | 0 | 0 | 0.10× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 为 275.01 MB/s（不计入排名），详见 [simdjson 报告](simdjson.md)。

### AllTypes Protobuf encode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf encode MB/s 排行榜](charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf encode ops/s 排行榜](charts/alltypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 6,615.81 | 81,839 | 12,219.07 | 0 | 0 | 7.50× |
| 2 | quick-protobuf (rust) | 1,978.60 | 24,476 | 40,856.65 | 0 | 0 | 2.24× |
| 3 | **BaoHuLu (csharp)** | 1,490.67 | 18,440 | 54,230.11 | 0 | N/A | 1.69× |
| 4 | prost (rust) | 1,175.20 | 14,538 | 68,787.41 | 0 | 0 | 1.33× |
| 5 | **BaoHuLu (golang)（基线）** | 882.18 | 10,913 | 91,635.00 | 0 | 0 | 1.00× |
| 6 | planetscale/vtprotobuf (golang) | 637.93 | 7,891 | 126,721.00 | 0 | 0 | 0.72× |
| 7 | gogo/protobuf (golang) | 635.26 | 7,858 | 127,253.00 | 3,072 | 3 | 0.72× |
| 8 | cloudwego/fastpb (golang) | 439.90 | 5,442 | 183,768.00 | 0 | 0 | 0.50× |
| 9 | google.golang.org/protobuf (golang) | 155.80 | 1,927 | 518,857.00 | 130,897 | 16,364 | 0.18× |

### AllTypes Protobuf decode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf decode MB/s 排行榜](charts/alltypes_protobuf_decode.svg)

![AllTypes Protobuf decode ops/s 排行榜](charts/alltypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 1,211.17 | 14,983 | 66,744.28 | 0 | 0 | 1.71× |
| 2 | **BaoHuLu (csharp)** | 749.24 | 9,268 | 107,894.72 | 394,952 | N/A | 1.06× |
| 3 | **BaoHuLu (golang)（基线）** | 706.67 | 8,742 | 114,394.00 | 133,650 | 62 | 1.00× |
| 4 | quick-protobuf (rust) | 363.66 | 4,499 | 222,290.33 | 320,044 | 2,117 | 0.51× |
| 5 | planetscale/vtprotobuf (golang) | 342.61 | 4,238 | 235,952.00 | 288,698 | 2,506 | 0.48× |
| 6 | gogo/protobuf (golang) | 339.57 | 4,201 | 238,065.00 | 283,850 | 2,506 | 0.48× |
| 7 | prost (rust) | 317.61 | 3,929 | 254,520.90 | 330,245 | 2,423 | 0.45× |
| 8 | cloudwego/fastpb (golang) | 247.78 | 3,065 | 326,257.00 | 290,499 | 2,524 | 0.35× |
| 9 | google.golang.org/protobuf (golang) | 116.89 | 1,446 | 691,569.00 | 378,115 | 11,900 | 0.17× |

### ValueTypes Protobuf encode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf encode MB/s 排行榜](charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf encode ops/s 排行榜](charts/valuetypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (golang)（基线）** | 9,838.25 | 166,750,042 | 6.00 | 0 | 0 | 1.00× |
| 2 | **BaoHuLu (rust)** | 7,788.78 | 132,013,201 | 7.58 | 0 | 0 | 0.79× |
| 3 | **BaoHuLu (csharp)** | 7,378.51 | 125,059,474 | 8.00 | 0 | N/A | 0.75× |
| 4 | quick-protobuf (rust) | 3,249.97 | 55,084,279 | 18.15 | 0 | 0 | 0.33× |
| 5 | prost (rust) | 2,685.85 | 45,522,830 | 21.97 | 0 | 0 | 0.27× |
| 6 | planetscale/vtprotobuf (golang) | 2,498.94 | 42,354,934 | 23.61 | 0 | 0 | 0.25× |
| 7 | gogo/protobuf (golang) | 2,425.99 | 41,118,421 | 24.32 | 0 | 0 | 0.25× |
| 8 | cloudwego/fastpb (golang) | 838.31 | 14,208,582 | 70.38 | 0 | 0 | 0.09× |
| 9 | google.golang.org/protobuf (golang) | 459.14 | 7,782,101 | 128.50 | 0 | 0 | 0.05× |

### ValueTypes Protobuf decode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf decode MB/s 排行榜](charts/valuetypes_protobuf_decode.svg)

![ValueTypes Protobuf decode ops/s 排行榜](charts/valuetypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (rust)** | 2,672.83 | 45,302,165 | 22.07 | 0 | 0 | 1.09× |
| 2 | **BaoHuLu (golang)（基线）** | 2,450.17 | 41,528,239 | 24.08 | 0 | 0 | 1.00× |
| 3 | **BaoHuLu (csharp)** | 2,139.95 | 36,270,386 | 27.57 | 0 | N/A | 0.87× |
| 4 | gogo/protobuf (golang) | 1,962.09 | 33,255,737 | 30.07 | 0 | 0 | 0.80× |
| 5 | planetscale/vtprotobuf (golang) | 1,925.59 | 32,637,076 | 30.64 | 0 | 0 | 0.79× |
| 6 | quick-protobuf (rust) | 1,731.78 | 29,352,197 | 34.07 | 0 | 0 | 0.71× |
| 7 | prost (rust) | 1,299.99 | 22,033,712 | 45.38 | 0 | 0 | 0.53× |
| 8 | cloudwego/fastpb (golang) | 617.87 | 10,472,301 | 95.49 | 0 | 0 | 0.25× |
| 9 | google.golang.org/protobuf (golang) | 540.79 | 9,165,903 | 109.10 | 0 | 0 | 0.22× |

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

- **AllTypes JSON encode**：第一名 BaoHuLu (rust)（2,743.76 MB/s），BaoHuLu (golang) 第 3/14（1,151.34 MB/s，为第一名的 0.42×）；BaoHuLu (csharp) 第 7。
- **AllTypes JSON decode**：第一名 BaoHuLu (rust)（1,285.52 MB/s），BaoHuLu (golang) 第 5/15（451.95 MB/s，为第一名的 0.35×）；BaoHuLu (csharp) 第 3。
- **ValueTypes JSON encode**：第一名 BaoHuLu (rust)（2,827.13 MB/s），BaoHuLu (golang) 第 2/14（2,292.49 MB/s，为第一名的 0.81×）；BaoHuLu (csharp) 第 4。
- **ValueTypes JSON decode**：BaoHuLu (golang) 第 1（2,180.45 MB/s；与第 2 名 BaoHuLu (rust) 只差 0.45%，属于测量误差范围内的并列）；BaoHuLu (rust) 第 2、BaoHuLu (csharp) 第 3。
- **AllTypes Protobuf encode**：第一名 BaoHuLu (rust)（6,615.81 MB/s），BaoHuLu (golang) 第 5/9（882.18 MB/s，为第一名的 0.13×）；BaoHuLu (csharp) 第 3。
- **AllTypes Protobuf decode**：第一名 BaoHuLu (rust)（1,211.17 MB/s），BaoHuLu (golang) 第 3/9（706.67 MB/s，为第一名的 0.58×）；BaoHuLu (csharp) 第 2。
- **ValueTypes Protobuf encode**：BaoHuLu (golang) 第 1（9,838.25 MB/s）；BaoHuLu (rust) 第 2、BaoHuLu (csharp) 第 3。
- **ValueTypes Protobuf decode**：第一名 BaoHuLu (rust)（2,672.83 MB/s），BaoHuLu (golang) 第 2/9（2,450.17 MB/s，为第一名的 0.92×）；BaoHuLu (csharp) 第 3。

- **JSON encode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、sonic-rs (rust)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **JSON decode 超过 BaoHuLu (golang) 的库**：simdjson v5.5.0 (c++)、BaoHuLu (rust)、simd-json (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **Protobuf encode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、prost (rust)、quick-protobuf (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。
- **Protobuf decode 超过 BaoHuLu (golang) 的库**：BaoHuLu (rust)、BaoHuLu (csharp)；各维度具体倍数和原因见上文“超过 BaoHuLu (golang) 的库及原因”。

- **AllTypes Protobuf decode 的分配优势**：BaoHuLu (golang) 为 62 allocs/op，对比 google.golang.org/protobuf (golang) 11,900、planetscale/vtprotobuf (golang) 2,506、cloudwego/fastpb (golang) 2,524、gogo/protobuf (golang) 2,506、BaoHuLu (rust) 0、prost (rust) 2,423、quick-protobuf (rust) 2,117；这来自 `Readonly*` + `Reset()` 对 map/slice 容量和 parser cache 的复用（字符串 arena 在 `Reset()` 后重建）。
- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。
- **Rust 库对比**：JSON 方面，sonic-rs 的 AllTypes 编码为 BaoHuLu 的 1.20×、ValueTypes 编码为 0.73×；两个 Rust JSON 库的 AllTypes 解码都快于 BaoHuLu（simd-json 1.02×、sonic-rs 0.93×），ValueTypes 解码 sonic-rs 为 0.49×、simd-json 为 0.34×（BaoHuLu 对值类型 message 用单遍读取器 `jsonscan`），但 AllTypes 解码要 1,878～2,121 allocs/op（BaoHuLu 62）。Protobuf 方面，quick-protobuf 的 AllTypes 编码为 BaoHuLu 的 2.24×、prost 为 1.33×；其余 3 个 Protobuf 维度 BaoHuLu 领先：ValueTypes 编码 6.0 ns/op（prost 22.0、quick-protobuf 18.2），AllTypes 解码 114,394.0 ns/op（quick-protobuf 222,290.3、prost 254,520.9；即使是零拷贝 `Cow` 版本 174,228.9、hashbrown 版本 151,761.3 ns/op 也仍落后）。这与 BaoHuLu `Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache 的设计一致（62 allocs/op），而 Rust 库在“每次新建对象”的口径下要逐条分配。Rust 编码领先的主因是 map 迭代：2026-12-26 Apple M5 拆解实验中，遍历一个 map entry Go 需要 4.24 ns（每个元素一次非内联的 `runtime.mapIterNext`），Rust 只要 0.51 ns；BaoHuLu 的 AllTypes Protobuf 编码约一半时间（≈30 µs / 60 µs）花在 map 迭代上，扣除后与 quick-protobuf 写字节的成本（≈30 µs）几乎相同，而 quick-protobuf 遍历 map 的次数反而多 1.8 倍。JSON 编码的 profile 中 map 迭代也约占 BaoHuLu 的 21%。因此减少 map 遍历次数（例如嵌套消息先预留长度前缀、写完后回填，避免 `ProtobufSize` + 写入两遍遍历）是 BaoHuLu AllTypes 编码最直接的优化方向。

完整原始结果见 [results.json](results.json)，原始 `go test` / native / Rust / BenchmarkDotNet 输出见 [`raw/`](raw/)。
