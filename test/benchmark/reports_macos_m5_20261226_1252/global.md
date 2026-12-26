# BaoHuLu 序列化/反序列化性能对比报告

本报告比较 BaoHuLu 与 18 个 JSON/protobuf 库（其中 5 个 Rust 库：BaoHuLu、sonic-rs、simd-json、prost、quick-protobuf）在 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode 性能，共 8 个核心维度。所有代码位于 [`test/benchmark/`](..)。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-26T12:59:59+08:00 |
| 操作系统 | Darwin 27.0.0 |
| 架构 | arm64 |
| CPU | Apple M5 (10 logical CPUs) |
| P/E 核 | P 核（perflevel0 / Super）: 4 核；E 核（perflevel1 / Efficiency）: 6 核 |
| CPU 绑定 | taskpolicy -t 0 -l 0 (P-core QoS) + GOMAXPROCS=4 |
| 报告目录 | `test/benchmark/reports_macos_m5_20261226_1252` |
| Go | go version go1.27.0 darwin/arm64 (darwin/arm64) |
| C++ 编译器 | Apple clang version 21.0.0 (clang-2100.5.3.3) |
| Rust | rustc 1.92.0 (ded5c06cf 2025-12-08) (Homebrew)；`RUSTFLAGS=-C target-cpu=native`；release + `lto="fat"` + `codegen-units=1`；crates（Cargo.lock）：hashbrown 0.17.2、pb-rs 0.10.0、prost 0.14.6、prost-build 0.14.6、quick-protobuf 0.8.1、serde 1.0.230、simd-json 0.19.0、sonic-rs 0.5.12 |
| 命令 | `GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test <package> -run '^$' -bench . -benchmem -benchtime=1s -count=3`；Rust：`taskpolicy -t 0 -l 0 ./rust/run.sh --libs <ids> --samples 3 --duration-ms 1000`；C++ simdjson 使用 `-O3 -std=c++17 -march=native -DNDEBUG -DSIMDJSON_EXCEPTIONS=0` |
| 采样 | benchtime `1s`，`-count=3`；表中取中位数 |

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
- CPU 绑定：本机 macOS Apple Silicon 有 P/E 两类核；macOS 没有公开的硬亲和 API，因此使用 `taskpolicy -t 0 -l 0` 将任务提升到最高 latency/throughput QoS（调度器推荐 P 核），并设置 `GOMAXPROCS=4` 限制 Go runtime 到 P 核数量；C++ simdjson 和 Rust benchmark（单线程）同样通过 `taskpolicy -t 0 -l 0` 运行。
- map 迭代顺序不确定，但所有编码器的 protobuf/JSON 字节长度一致（除上面 24 字节转义差异，以及下文 prost 省略默认 map key 的 122 字节差异），语义一致性由各包测试验证。
- `simdjson` 的 Go 包只支持 amd64 AVX2+CLMUL，本机 arm64 上跳过；C++ simdjson v5.5.0 在同一台机器上运行。全局榜单使用 DOM parse + 全量遍历作为主指标（最接近 decode 全部字段），on-demand 和 parse-only 放在附录；它不物化 Go struct。
- **Rust 库**（标注 `(Rust)`）：`rust/` 下的独立 crate，由 `rust/run.sh` 构建（release + LTO + `-C target-cpu=native`）并运行，读取同一份 canonical 数据，运行前先做正确性校验。编码输入与 Go 一样先在代码中构造结构体（`rust/src/benchdata.rs` 逐字段对应 `benchdata.NewAllTypes()`，并校验与 canonical 数据相等），再序列化该结构体；计时循环的输出经过 `black_box`，计时后再校验该输出。计时为“ramp 预热 + 固定迭代次数 × 样本数”取中位数；B/op、allocs/op 由计数 `GlobalAlloc`（包装默认 `System` 分配器）在计时之外单独统计。口径与 Go 第三方库一致：编码复用调用方 buffer（prost/quick-protobuf 的 size 计算计入计时），解码每次构造新对象，字符串/bytes/map key 从输入复制；map 一律使用库默认生成的 `std::collections::HashMap`（SipHash-1-3）。
- Rust JSON 库（sonic-rs、simd-json）通过 serde 驱动同一份手写模型（`rust/src/json_model.rs`），输出与 canonical 等长；simd-json 原地解析，主指标每次迭代把输入拷贝到复用 buffer（计入计时）并复用 `Buffers`。prost 省略 map entry 中等于默认值的 key（如 key 0），AllTypes 输出 80,717 字节（少 122 字节，语义一致），MB/s 仍按 canonical 大小计算。quick-protobuf 主指标使用 owned（`String`/`Vec<u8>`）生成代码，零拷贝 `Cow` 与 hashbrown map 版本见 [quick_protobuf 报告](quick_protobuf.md) 附录。Rust 解码计时包含上一次结果的 drop；Go 的 GC 由后台 worker 并发完成，两者回收成本的计入方式不同。

## 超过 BaoHuLu 的库及原因

### bytedance/sonic

- **AllTypes JSON decode**：本库 580.17 MB/s，BaoHuLu 566.54 MB/s，快 **1.02×**。
  - bytedance/sonic v1.16.0 在 arm64 上启用了原生汇编/优化 decoder（Go 1.20+），对字符串扫描、字段匹配和常见标量/集合类型直接写入目标结构体，不需要像 BaoHuLu 的 `fastjson` 路径那样先构建完整 AST 再第二次访问字段。虽然 sonic 仍为 map/slice 分配较多内存（约 1,105 allocs/op，而 BaoHuLu 约 62 allocs/op），但解析阶段本身更快，因此 AllTypes JSON decode 为 BaoHuLu 的 1.02×；BaoHuLu 在 JSON encode 和内存复用上仍明显占优。

### goccy/go-json

- **ValueTypes JSON decode**：本库 1,660.70 MB/s，BaoHuLu 879.79 MB/s，快 **1.89×**。
  - goccy/go-json 对 14 个标量字段的简单结构体走直接字节扫描/反射缓存路径，不需要像 BaoHuLu 那样先把整个 JSON 解析成 `fastjson` 的 Value/Object 缓存再第二遍 `Object.Visit` 写字段；同时该用例 0 allocs/op，固定开销更低。

### segmentio/encoding/json

- **ValueTypes JSON decode**：本库 1,102.66 MB/s，BaoHuLu 879.79 MB/s，快 **1.25×**。
  - segmentio/encoding/json 的手写扫描器配合反射字段缓存，可以直接把 232 字节 JSON 写入 14 个标量字段，避免 BaoHuLu 的 `fastjson` AST 构建和第二次遍历；小消息上固定开销更低。

### go-faster/jx

- **ValueTypes JSON decode**：本库 1,022.93 MB/s，BaoHuLu 879.79 MB/s，快 **1.16×**。
  - ValueTypes 只有 14 个标量字段；jx 的专用扫描器不需要 AST，直接读取字段并写入零值结构体，固定开销低于 BaoHuLu 的 `fastjson` AST 构建 + `Object.Visit` 路径。

### simdjson (minio/simdjson-go + C++ simdjson)

- **AllTypes JSON decode**：本库 1,735.45 MB/s，BaoHuLu 566.54 MB/s，快 **3.06×**。
  - C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近（ValueTypes 上 on-demand 更快）。
- **ValueTypes JSON decode**：本库 2,042.69 MB/s，BaoHuLu 879.79 MB/s，快 **2.32×**。
  - ValueTypes 只有 232 字节；simdjson 的 SIMD 结构索引固定开销极低，DOM parse + 遍历只读取 14 个标量，不物化 Go 结构体。相比 BaoHuLu 的 `fastjson` AST 构建，simdjson 更接近“解析并读取全部值”的下限。

### BaoHuLu (Rust)

- **AllTypes JSON encode**：本库 3,567.66 MB/s，BaoHuLu 1,533.02 MB/s，快 **2.33×**。
  - 与 Go 版同样逐字段追加到复用 buffer，但：map 迭代被内联为 hashbrown 按控制字节组的位掩码扫描（Go 每个元素一次非内联的 `runtime.mapIterNext`，约占 Go `ToJSON` 的 21%）；整数格式化内联为两位查表；对象成员一律先写逗号、闭合时把第一个逗号改成 `{`，省去每个字段的“是否第一个成员”判断；写游标在整个函数内保存在寄存器中。
- **AllTypes JSON decode**：本库 1,729.34 MB/s，BaoHuLu 566.54 MB/s，快 **3.05×**。
  - 流式解析，不建 AST（Go 版先用 fastjson 建 AST 再第二遍 `Object.Visit`）；字段名按 8/4/2 字节字比较；字符串借用输入，只有含转义的字符串和 base64 bytes 才需要 owned 缓冲区，而 `reset()` 会把这些缓冲区还给每线程池供下次解码复用；`reset()` 同时保留 map 容量和嵌套 message 的容器，因此复用对象时为 0 allocs/op。
- **ValueTypes JSON encode**：本库 4,711.43 MB/s，BaoHuLu 2,655.98 MB/s，快 **1.77×**。
  - 14 个标量字段：整数两位查表格式化、浮点数用 ryu 最短表示（与 Go 输出逐字节一致），成员先写逗号最后回填 `{`，写游标在寄存器中，没有任何函数调用开销。
- **ValueTypes JSON decode**：本库 2,956.24 MB/s，BaoHuLu 879.79 MB/s，快 **3.36×**。
  - 单遍流式扫描直接写字段：读取器只有两个指针、整个循环在寄存器中；字段名字比较；整数逐位累加、浮点数走 Clinger 快速路径（尾数 < 2^53 且 |指数| ≤ 22 时一次乘/除即为正确舍入结果）。Go 版需要先构建 fastjson AST。
- **AllTypes Protobuf encode**：本库 8,157.29 MB/s，BaoHuLu 1,337.46 MB/s，快 **6.10×**。
  - 单遍正向写入：map entry 与嵌套 message 的长度前缀先占 1 字节、写完回填（≥128 字节时整体后移一次），不需要 Go 版对嵌套 message 先 `ProtobufSize()` 再写入的两遍遍历；tag 在编译期算出、一次写入；标量 map entry 的长度前缀永远是 1 字节，整条 entry 只做一次容量检查；hashbrown 迭代内联。
- **AllTypes Protobuf decode**：本库 2,011.99 MB/s，BaoHuLu 1,110.79 MB/s，快 **1.81×**。
  - 字符串和 bytes 零拷贝借用输入（Go 版要复制进 arena）；`reset()` 复用 map 容量和嵌套 message（`next`、`children` 值）的对象池；map 首次填充前数出紧邻的同字段 entry 个数一次性 reserve；tag 和 varint 的 1~2 字节快速路径内联，读取器在寄存器中。
- **ValueTypes Protobuf decode**：本库 5,091.91 MB/s，BaoHuLu 3,079.33 MB/s，快 **1.65×**。
  - 按完整 tag 值（字段号 + wire type）一次 match 分派为跳转表，varint 单字节快速路径内联，读取器两个指针始终在寄存器中；Go 版每字段还要额外检查 wire type。

### sonic-rs (Rust)

- **AllTypes JSON encode**：本库 1,889.40 MB/s，BaoHuLu 1,533.02 MB/s，快 **1.23×**。
  - Apple M5（darwin/arm64）上的 CPU profile：BaoHuLu `AllTypes.ToJSON` 约 21% 时间在 Go 运行时 map 迭代（`runtime.mapIterNext`，每个元素一次非内联调用），约 25% 在 `strconv.AppendInt/AppendUint`（10 个整数 key map 的 key 和值），约 17% 在逐字节查表转义的 `utils.EncodeJSONString`。sonic-rs 的 serde 派生代码按具体类型单态化，`HashMap` 迭代和 itoa 整数格式化都内联进序列化代码，profile 热点只剩 SIMD 字符串转义（`serialize_str`）和 memcpy；输出用 `reserve_with` 预留后裸指针写入复用 buffer，0 allocs/op。
- **AllTypes JSON decode**：本库 671.79 MB/s，BaoHuLu 566.54 MB/s，快 **1.19×**。
  - sonic-rs 不建 AST/tape，SIMD 扫描字符串和空白后直接由 serde visitor 写入目标结构体；BaoHuLu 需要先构建 `fastjson` AST 再第二遍访问字段。sonic-rs 每次解码都要重新分配 map/字符串（2,121 allocs/op），但单遍解析省下的时间更多。
- **ValueTypes JSON decode**：本库 1,745.63 MB/s，BaoHuLu 879.79 MB/s，快 **1.98×**。
  - 232 字节的纯标量消息：serde 生成的字段匹配 + SIMD 空白/字符串扫描直接写入结构体，0 allocs/op，固定开销远低于 BaoHuLu 的 `fastjson` AST 构建 + `Object.Visit`。

### simd-json (Rust)

- **AllTypes JSON decode**：本库 770.19 MB/s，BaoHuLu 566.54 MB/s，快 **1.36×**。
  - stage 1 用 SIMD 一次性完成结构索引和 UTF-8 校验，字符串在输入缓冲内原地反转义；serde 单态化代码随后顺序遍历 tape 写入结构体。BaoHuLu 的 `fastjson` 逐字节构建 AST，再第二遍访问字段，因此即使 simd-json 每次要拷贝 128 KB 输入、为 map/字符串分配内存，整体仍更快。
- **ValueTypes JSON decode**：本库 1,407.65 MB/s，BaoHuLu 879.79 MB/s，快 **1.60×**。
  - 232 字节输入上 SIMD 结构索引和 serde 单态化字段匹配的固定开销很低；`Buffers` 复用后每次只分配 1 次 tape。

### quick-protobuf (Rust)

- **AllTypes Protobuf encode**：本库 2,170.63 MB/s，BaoHuLu 1,337.46 MB/s，快 **1.62×**。
  - 两者做的是同一类工作（每个 map entry 都写 tag、长度、key、value），而且 quick-protobuf 做得更多：`get_size()` 先算整棵树，写 `next`/`children` 时 `Writer::write_message` 又各算一次，每次编码共遍历 map entry 12,726 次，BaoHuLu 只需 7,070 次（顶层 1 次，`next`、`children[0]` 各 2 次）。2026-12-26 在 Apple M5 上的拆解实验：只遍历一遍全部 4,243 个 map entry、不编码，Go 需要 18.0 µs（4.24 ns/entry，`for range` 每个元素一次非内联的 `runtime.mapIterNext` 调用），Rust 只要 2.18 µs（0.51 ns/entry，hashbrown 迭代器内联为按控制字节组的位掩码扫描）。按访问次数折算，map 迭代在 BaoHuLu 中约占 30 µs，在 quick-protobuf 中约 6.5 µs；扣除迭代后两者写字节的部分都约 30 µs，几乎相同。也就是说差距几乎全部来自 Go 的 map 迭代开销，而不是 quick-protobuf 少做了工作。（整棵树的 size 计算：quick-protobuf `get_size()` 4.45 µs，BaoHuLu `ProtobufSize()` 20.0 µs，差别同样主要来自 map 迭代。）

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON encode MB/s 排行榜](charts/alltypes_json_encode.svg)

![AllTypes JSON encode ops/s 排行榜](charts/alltypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | BaoHuLu (Rust) | 3,567.66 | 27,821 | 35,943.45 | 0 | 0 | 2.33× |
| 2 | sonic-rs (Rust) | 1,889.40 | 14,734 | 67,870.25 | 0 | 0 | 1.23× |
| 3 | **BaoHuLu（基线）** | 1,533.02 | 11,955 | 83,648.00 | 0 | 0 | 1.00× |
| 4 | simd-json (Rust) | 1,179.86 | 9,201 | 108,685.35 | 0 | 0 | 0.77× |
| 5 | mailru/easyjson | 1,095.42 | 8,542 | 117,064.00 | 1,190 | 13 | 0.71× |
| 6 | go-faster/jx | 710.25 | 5,539 | 180,548.00 | 0 | 0 | 0.46× |
| 7 | bytedance/sonic | 613.65 | 4,785 | 208,970.00 | 135,829 | 46 | 0.40× |
| 8 | encoding/json/v2 | 513.32 | 4,003 | 249,811.00 | 132,543 | 89 | 0.33× |
| 9 | json-iterator/go | 414.21 | 3,230 | 309,586.00 | 151,101 | 269 | 0.27× |
| 10 | goccy/go-json | 389.86 | 3,040 | 328,923.00 | 131,633 | 2 | 0.25× |
| 11 | encoding/json | 222.11 | 1,732 | 577,333.00 | 427,387 | 3,878 | 0.14× |
| 12 | segmentio/encoding/json | 205.98 | 1,606 | 622,555.00 | 307,937 | 8,354 | 0.13× |

### AllTypes JSON decode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON decode MB/s 排行榜](charts/alltypes_json_decode.svg)

![AllTypes JSON decode ops/s 排行榜](charts/alltypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson (C++ v5.5.0) | 1,735.45 | 13,533 | 73,890.96 | N/A | N/A | 3.06× |
| 2 | BaoHuLu (Rust) | 1,729.34 | 13,486 | 74,152.13 | 0 | 0 | 3.05× |
| 3 | simd-json (Rust) | 770.19 | 6,006 | 166,496.07 | 1,028,337 | 1,878 | 1.36× |
| 4 | sonic-rs (Rust) | 671.79 | 5,239 | 190,884.99 | 319,209 | 2,121 | 1.19× |
| 5 | bytedance/sonic | 580.17 | 4,524 | 221,027.00 | 308,157 | 1,105 | 1.02× |
| 6 | **BaoHuLu（基线）** | 566.54 | 4,418 | 226,344.00 | 182,082 | 62 | 1.00× |
| 7 | go-faster/jx | 461.96 | 3,602 | 277,589.00 | 354,003 | 3,448 | 0.82× |
| 8 | goccy/go-json | 450.38 | 3,512 | 284,723.00 | 282,398 | 2,518 | 0.79× |
| 9 | mailru/easyjson | 358.08 | 2,792 | 358,115.00 | 271,249 | 2,506 | 0.63× |
| 10 | segmentio/encoding/json | 292.07 | 2,278 | 439,052.00 | 286,073 | 2,607 | 0.52× |
| 11 | json-iterator/go | 264.84 | 2,065 | 484,196.00 | 477,256 | 16,335 | 0.47× |
| 12 | encoding/json/v2 | 237.22 | 1,850 | 540,571.00 | 283,116 | 1,966 | 0.42× |
| 13 | encoding/json | 205.02 | 1,599 | 625,463.00 | 283,119 | 1,966 | 0.36× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### ValueTypes JSON encode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON encode MB/s 排行榜](charts/valuetypes_json_encode.svg)

![ValueTypes JSON encode ops/s 排行榜](charts/valuetypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | BaoHuLu (Rust) | 4,711.43 | 20,307,867 | 49.24 | 0 | 0 | 1.77× |
| 2 | **BaoHuLu（基线）** | 2,655.98 | 11,448,197 | 87.35 | 0 | 0 | 1.00× |
| 3 | sonic-rs (Rust) | 2,565.86 | 11,059,745 | 90.42 | 0 | 0 | 0.97× |
| 4 | goccy/go-json | 2,020.91 | 8,710,801 | 114.80 | 240 | 1 | 0.76× |
| 5 | segmentio/encoding/json | 1,568.63 | 6,761,325 | 147.90 | 240 | 1 | 0.59× |
| 6 | simd-json (Rust) | 1,356.46 | 5,846,791 | 171.03 | 0 | 0 | 0.51× |
| 7 | mailru/easyjson | 1,169.94 | 5,042,864 | 198.30 | 576 | 3 | 0.44× |
| 8 | go-faster/jx | 895.75 | 3,861,004 | 259.00 | 0 | 0 | 0.34× |
| 9 | bytedance/sonic | 842.41 | 3,631,082 | 275.40 | 260 | 2 | 0.32× |
| 10 | encoding/json/v2 | 611.49 | 2,635,741 | 379.40 | 352 | 2 | 0.23× |
| 11 | encoding/json | 596.55 | 2,571,355 | 388.90 | 352 | 2 | 0.22× |
| 12 | json-iterator/go | 333.62 | 1,438,021 | 695.40 | 240 | 1 | 0.13× |

### ValueTypes JSON decode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON decode MB/s 排行榜](charts/valuetypes_json_decode.svg)

![ValueTypes JSON decode ops/s 排行榜](charts/valuetypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | BaoHuLu (Rust) | 2,956.24 | 12,742,425 | 78.48 | 0 | 0 | 3.36× |
| 2 | simdjson (C++ v5.5.0) | 2,042.69 | 8,804,677 | 113.58 | N/A | N/A | 2.32× |
| 3 | sonic-rs (Rust) | 1,745.63 | 7,524,285 | 132.90 | 0 | 0 | 1.98× |
| 4 | goccy/go-json | 1,660.70 | 7,158,196 | 139.70 | 0 | 0 | 1.89× |
| 5 | simd-json (Rust) | 1,407.65 | 6,067,446 | 164.81 | 1,368 | 1 | 1.60× |
| 6 | segmentio/encoding/json | 1,102.66 | 4,752,852 | 210.40 | 0 | 0 | 1.25× |
| 7 | go-faster/jx | 1,022.93 | 4,409,171 | 226.80 | 0 | 0 | 1.16× |
| 8 | **BaoHuLu（基线）** | 879.79 | 3,792,188 | 263.70 | 0 | 0 | 1.00× |
| 9 | mailru/easyjson | 686.19 | 2,957,705 | 338.10 | 0 | 0 | 0.78× |
| 10 | bytedance/sonic | 600.41 | 2,587,992 | 386.40 | 396 | 3 | 0.68× |
| 11 | json-iterator/go | 421.28 | 1,815,871 | 550.70 | 208 | 14 | 0.48× |
| 12 | encoding/json/v2 | 397.74 | 1,714,384 | 583.30 | 0 | 0 | 0.45× |
| 13 | encoding/json | 338.83 | 1,460,494 | 684.70 | 0 | 0 | 0.39× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### AllTypes Protobuf encode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf encode MB/s 排行榜](charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf encode ops/s 排行榜](charts/alltypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | BaoHuLu (Rust) | 8,157.29 | 100,908 | 9,910.03 | 0 | 0 | 6.10× |
| 2 | quick-protobuf (Rust) | 2,170.63 | 26,851 | 37,242.14 | 0 | 0 | 1.62× |
| 3 | **BaoHuLu（基线）** | 1,337.46 | 16,545 | 60,442.00 | 0 | 0 | 1.00× |
| 4 | prost (Rust) | 1,284.97 | 15,895 | 62,911.08 | 0 | 0 | 0.96× |
| 5 | planetscale/vtprotobuf | 984.40 | 12,177 | 82,120.00 | 0 | 0 | 0.74× |
| 6 | gogo/protobuf | 952.62 | 11,784 | 84,860.00 | 3,072 | 3 | 0.71× |
| 7 | cloudwego/fastpb | 698.45 | 8,640 | 115,740.00 | 0 | 0 | 0.52× |
| 8 | google.golang.org/protobuf | 246.42 | 3,048 | 328,053.00 | 130,897 | 16,364 | 0.18× |

### AllTypes Protobuf decode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf decode MB/s 排行榜](charts/alltypes_protobuf_decode.svg)

![AllTypes Protobuf decode ops/s 排行榜](charts/alltypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | BaoHuLu (Rust) | 2,011.99 | 24,889 | 40,178.59 | 0 | 0 | 1.81× |
| 2 | **BaoHuLu（基线）** | 1,110.79 | 13,741 | 72,776.00 | 133,647 | 62 | 1.00× |
| 3 | planetscale/vtprotobuf | 573.91 | 7,099 | 140,856.00 | 288,697 | 2,506 | 0.52× |
| 4 | gogo/protobuf | 573.66 | 7,096 | 140,918.00 | 283,849 | 2,506 | 0.52× |
| 5 | quick-protobuf (Rust) | 544.67 | 6,738 | 148,417.88 | 318,020 | 2,117 | 0.49× |
| 6 | prost (Rust) | 466.75 | 5,774 | 173,194.58 | 328,221 | 2,423 | 0.42× |
| 7 | cloudwego/fastpb | 401.20 | 4,963 | 201,493.00 | 290,497 | 2,524 | 0.36× |
| 8 | google.golang.org/protobuf | 175.36 | 2,169 | 460,985.00 | 378,114 | 11,900 | 0.16× |

### ValueTypes Protobuf encode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf encode MB/s 排行榜](charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf encode ops/s 排行榜](charts/valuetypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 12,035.90 | 203,998,368 | 4.90 | 0 | 0 | 1.00× |
| 2 | BaoHuLu (Rust) | 8,043.63 | 136,332,652 | 7.33 | 0 | 0 | 0.67× |
| 3 | gogo/protobuf | 4,769.60 | 80,840,744 | 12.37 | 0 | 0 | 0.40× |
| 4 | planetscale/vtprotobuf | 4,727.56 | 80,128,205 | 12.48 | 0 | 0 | 0.39× |
| 5 | prost (Rust) | 3,426.65 | 58,078,755 | 17.22 | 0 | 0 | 0.28× |
| 6 | quick-protobuf (Rust) | 2,057.83 | 34,878,449 | 28.67 | 0 | 0 | 0.17× |
| 7 | cloudwego/fastpb | 1,498.22 | 25,393,601 | 39.38 | 0 | 0 | 0.12× |
| 8 | google.golang.org/protobuf | 802.18 | 13,596,193 | 73.55 | 0 | 0 | 0.07× |

### ValueTypes Protobuf decode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf decode MB/s 排行榜](charts/valuetypes_protobuf_decode.svg)

![ValueTypes Protobuf decode ops/s 排行榜](charts/valuetypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | BaoHuLu (Rust) | 5,091.91 | 86,303,616 | 11.59 | 0 | 0 | 1.65× |
| 2 | gogo/protobuf | 3,084.16 | 52,273,915 | 19.13 | 0 | 0 | 1.00× |
| 3 | **BaoHuLu（基线）** | 3,079.33 | 52,192,067 | 19.16 | 0 | 0 | 1.00× |
| 4 | planetscale/vtprotobuf | 3,066.53 | 51,975,052 | 19.24 | 0 | 0 | 1.00× |
| 5 | quick-protobuf (Rust) | 2,781.31 | 47,140,904 | 21.21 | 0 | 0 | 0.90× |
| 6 | prost (Rust) | 2,114.01 | 35,830,736 | 27.91 | 0 | 0 | 0.69× |
| 7 | cloudwego/fastpb | 913.88 | 15,489,467 | 64.56 | 0 | 0 | 0.30× |
| 8 | google.golang.org/protobuf | 840.58 | 14,247,044 | 70.19 | 0 | 0 | 0.27× |

## 各库报告

| 库 | 版本 | 报告 | 主要特点 |
|---|---|---|---|
| BaoHuLu | local workspace (current checkout) | [baohulu.md](baohulu.md) | 生成代码：`ToJSON` / `FromJSON` / `ToProtobuf` / `FromProtobuf`，配合 `Readonly*` + `Reset()` 复用状态 |
| encoding/json | Go stdlib (Go 1.27.5) | [encoding_json.md](encoding_json.md) | `json.Marshal` / `json.Unmarshal` |
| encoding/json/v2 | Go stdlib (Go 1.27.5) | [encoding_json_v2.md](encoding_json_v2.md) | `jsonv2.Marshal` / `jsonv2.Unmarshal` |
| bytedance/sonic | v1.16.0 | [sonic.md](sonic.md) | `sonic.Marshal` / `sonic.Unmarshal` |
| goccy/go-json | v0.12.0 | [goccy_go_json.md](goccy_go_json.md) | `goccyjson.Marshal` / `goccyjson.Unmarshal` |
| json-iterator/go | v1.1.12 | [json_iterator.md](json_iterator.md) | `jsoniter.Marshal` / `jsoniter.Unmarshal`（默认 ConfigDefault） |
| segmentio/encoding/json | v0.5.4 | [segmentio_encoding_json.md](segmentio_encoding_json.md) | `segmentiojson.Marshal` / `segmentiojson.Unmarshal` |
| go-faster/jx | v1.2.0 | [go_faster_jx.md](go_faster_jx.md) | `jx.Encoder` / `jx.Decoder` + `internal/jxcodec` 手写 schema 专用编解码 |
| mailru/easyjson | v0.9.2 | [easyjson.md](easyjson.md) | easyjson 生成的 `MarshalEasyJSON` / `UnmarshalJSON`；编码主指标复用 `jwriter.Writer` 与 buffer |
| google.golang.org/protobuf | v1.36.11 | [google_protobuf.md](google_protobuf.md) | `proto.MarshalOptions{}.MarshalAppend` / `proto.Unmarshal` |
| planetscale/vtprotobuf | v0.6.0 | [vtprotobuf.md](vtprotobuf.md) | `MarshalToVT`（内部计算 `SizeVT` + backward-fill）/ `UnmarshalVT` |
| cloudwego/fastpb | v0.0.6 | [cloudwego_fastpb.md](cloudwego_fastpb.md) | `FastWrite(buf)`（调用方先 `Size()`）/ `fastpb.ReadMessage` |
| gogo/protobuf | v1.3.2 (protoc-gen-gofast v1.3.2) | [gogo_protobuf.md](gogo_protobuf.md) | `MarshalTo(buf)`（内部计算 `Size` + backward-fill）/ `Unmarshal` |
| simdjson (minio/simdjson-go + C++ simdjson) | minio/simdjson-go v0.4.5；C++ simdjson v5.5.0 | [simdjson.md](simdjson.md) | Go: `simdjson.Parse` + 遍历；C++: `dom::parser::parse` + 遍历 / `ondemand::parser::iterate` |
| BaoHuLu (Rust) | local workspace（`templates/rust` + `dependencies/rust/baohulu`） | [baohulu_rust.md](baohulu_rust.md) | 生成代码：`to_json` / `to_protobuf`（追加到复用 `Vec<u8>`）/ `ReadonlyX::from_json` / `from_protobuf`，配合 `reset()` 复用 |
| sonic-rs (Rust) | 0.5.12 | [sonic_rs.md](sonic_rs.md) | `sonic_rs::to_writer(&mut Vec<u8>, &T)`（复用 buffer）/ `sonic_rs::from_slice::<T>`；serde 模型见 `rust/src/json_model.rs` |
| simd-json (Rust) | 0.19.0 | [simd_json.md](simd_json.md) | `simd_json::serde::to_writer`（复用 buffer）/ `simd_json::serde::from_slice_with_buffers`（复用 `Buffers`，每次拷贝输入） |
| prost (Rust) | 0.14.6（prost-build 0.14.6 生成代码） | [prost.md](prost.md) | `Message::encode(&mut Vec<u8>)`（内部 `encoded_len()` + 写入，复用 buffer）/ `Message::decode(&[u8])` |
| quick-protobuf (Rust) | 0.8.1（pb-rs 0.10.0 生成代码） | [quick_protobuf.md](quick_protobuf.md) | `get_size()` + `write_message(&mut Writer<BytesWriter>)`（复用 buffer）/ `MessageRead::from_reader(&mut BytesReader, &[u8])` |

## 结论

- **AllTypes JSON encode**：第一名 BaoHuLu (Rust)（3,567.66 MB/s），BaoHuLu 第 3/12（1,533.02 MB/s，为第一名的 0.43×）。
- **AllTypes JSON decode**：第一名 simdjson (C++ v5.5.0)（1,735.45 MB/s），BaoHuLu 第 6/13（566.54 MB/s，为第一名的 0.33×）。
- **ValueTypes JSON encode**：第一名 BaoHuLu (Rust)（4,711.43 MB/s），BaoHuLu 第 2/12（2,655.98 MB/s，为第一名的 0.56×）。
- **ValueTypes JSON decode**：第一名 BaoHuLu (Rust)（2,956.24 MB/s），BaoHuLu 第 8/13（879.79 MB/s，为第一名的 0.30×）。
- **AllTypes Protobuf encode**：第一名 BaoHuLu (Rust)（8,157.29 MB/s），BaoHuLu 第 3/8（1,337.46 MB/s，为第一名的 0.16×）。
- **AllTypes Protobuf decode**：第一名 BaoHuLu (Rust)（2,011.99 MB/s），BaoHuLu 第 2/8（1,110.79 MB/s，为第一名的 0.55×）。
- **ValueTypes Protobuf encode**：BaoHuLu 第 1（12,035.90 MB/s）。
- **ValueTypes Protobuf decode**：第一名 BaoHuLu (Rust)（5,091.91 MB/s），BaoHuLu 第 3/8（3,079.33 MB/s，为第一名的 0.60×）。

- **JSON encode 超过 BaoHuLu 的库**：BaoHuLu (Rust)、sonic-rs (Rust)；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。
- **JSON decode 超过 BaoHuLu 的库**：bytedance/sonic、goccy/go-json、segmentio/encoding/json、go-faster/jx、simdjson (C++ v5.5.0)、BaoHuLu (Rust)、sonic-rs (Rust)、simd-json (Rust)；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。
- **Protobuf encode 超过 BaoHuLu 的库**：BaoHuLu (Rust)、quick-protobuf (Rust)；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。
- **Protobuf decode 超过 BaoHuLu 的库**：BaoHuLu (Rust)；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。

- **AllTypes Protobuf decode 的分配优势**：BaoHuLu 为 62 allocs/op，对比 google.golang.org/protobuf 11,900、planetscale/vtprotobuf 2,506、cloudwego/fastpb 2,524、gogo/protobuf 2,506、BaoHuLu (Rust) 0、prost (Rust) 2,423、quick-protobuf (Rust) 2,117；这来自 `Readonly*` + `Reset()` 对 map/slice 容量和 parser cache 的复用（字符串 arena 在 `Reset()` 后重建）。
- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。
- **Rust 库对比**：JSON 方面，sonic-rs 的 AllTypes 编码为 BaoHuLu 的 1.23×、ValueTypes 编码为 0.97×；两个 Rust JSON 库的解码都快于 BaoHuLu（AllTypes：simd-json 1.36×、sonic-rs 1.19×；ValueTypes：sonic-rs 1.98×、simd-json 1.60×），但 AllTypes 解码要 1,878～2,121 allocs/op（BaoHuLu 62）。Protobuf 方面，quick-protobuf 的 AllTypes 编码为 BaoHuLu 的 1.62×、prost 为 0.96×；其余 3 个 Protobuf 维度 BaoHuLu 领先：ValueTypes 编码 4.9 ns/op（prost 17.2、quick-protobuf 28.7），AllTypes 解码 72,776.0 ns/op（quick-protobuf 148,417.9、prost 173,194.6；即使是零拷贝 `Cow` 版本 124,751.6、hashbrown 版本 126,927.4 ns/op 也仍落后）。这与 BaoHuLu `Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache 的设计一致（62 allocs/op），而 Rust 库在“每次新建对象”的口径下要逐条分配。Rust 编码领先的主因是 map 迭代：2026-12-26 Apple M5 拆解实验中，遍历一个 map entry Go 需要 4.24 ns（每个元素一次非内联的 `runtime.mapIterNext`），Rust 只要 0.51 ns；BaoHuLu 的 AllTypes Protobuf 编码约一半时间（≈30 µs / 60 µs）花在 map 迭代上，扣除后与 quick-protobuf 写字节的成本（≈30 µs）几乎相同，而 quick-protobuf 遍历 map 的次数反而多 1.8 倍。JSON 编码的 profile 中 map 迭代也约占 BaoHuLu 的 21%。因此减少 map 遍历次数（例如嵌套消息先预留长度前缀、写完后回填，避免 `ProtobufSize` + 写入两遍遍历）是 BaoHuLu AllTypes 编码最直接的优化方向。

完整原始结果见 [results.json](results.json)，原始 `go test` / native / Rust 输出见 [`raw/`](raw/)。
