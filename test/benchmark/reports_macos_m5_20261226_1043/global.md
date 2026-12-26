# BaoHuLu 序列化/反序列化性能对比报告

本报告比较 BaoHuLu 与 17 个 JSON/protobuf 库（其中 4 个 Rust 库：sonic-rs、simd-json、prost、quick-protobuf）在 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode 性能，共 8 个核心维度。所有代码位于 [`test/benchmark/`](..)。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-26T10:51:02+08:00 |
| 操作系统 | Darwin 27.0.0 |
| 架构 | arm64 |
| CPU | Apple M5 (10 logical CPUs) |
| P/E 核 | P 核（perflevel0 / Super）: 4 核；E 核（perflevel1 / Efficiency）: 6 核 |
| CPU 绑定 | taskpolicy -t 0 -l 0 (P-core QoS) + GOMAXPROCS=4 |
| 报告目录 | `test/benchmark/reports_macos_m5_20261226_1043` |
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

### goccy/go-json

- **ValueTypes JSON decode**：本库 1,598.90 MB/s，BaoHuLu 902.72 MB/s，快 **1.77×**。
  - goccy/go-json 对 14 个标量字段的简单结构体走直接字节扫描/反射缓存路径，不需要像 BaoHuLu 那样先把整个 JSON 解析成 `fastjson` 的 Value/Object 缓存再第二遍 `Object.Visit` 写字段；同时该用例 0 allocs/op，固定开销更低。

### segmentio/encoding/json

- **ValueTypes JSON decode**：本库 1,155.38 MB/s，BaoHuLu 902.72 MB/s，快 **1.28×**。
  - segmentio/encoding/json 的手写扫描器配合反射字段缓存，可以直接把 232 字节 JSON 写入 14 个标量字段，避免 BaoHuLu 的 `fastjson` AST 构建和第二次遍历；小消息上固定开销更低。

### go-faster/jx

- **ValueTypes JSON decode**：本库 1,032.95 MB/s，BaoHuLu 902.72 MB/s，快 **1.14×**。
  - ValueTypes 只有 14 个标量字段；jx 的专用扫描器不需要 AST，直接读取字段并写入零值结构体，固定开销低于 BaoHuLu 的 `fastjson` AST 构建 + `Object.Visit` 路径。

### planetscale/vtprotobuf

- **ValueTypes Protobuf decode**：本库 3,060.17 MB/s，BaoHuLu 2,691.61 MB/s，快 **1.14×**。
  - vtprotobuf 的 `UnmarshalVT` 生成一个直接按字段号分派的 switch，fixed 字段直接使用 `binary.LittleEndian.Uint64/Uint32`，每字段只做必要边界检查；BaoHuLu 的 `FromProtobuf` 保留了 varint/fixed 编码的 wire type 兼容分支、截断检查和统一的错误处理。对 14 个标量字段的小消息，这些通用分支带来额外固定开销；在 AllTypes 上，BaoHuLu 的 `Readonly*` + `Reset()` 复用（map/slice 容量与 parser cache）则反过来使它大幅领先。

### gogo/protobuf

- **ValueTypes Protobuf decode**：本库 3,053.83 MB/s，BaoHuLu 2,691.61 MB/s，快 **1.13×**。
  - gogo 的 `Unmarshal` 生成单个字段号 switch，按严格 wire type 直接读取 fixed/varint 字段；BaoHuLu 的 `FromProtobuf` 为兼容 varint/fixed 编码保留了额外分支和安全检查，因此 14 个标量字段的小消息上固定开销更高。

### simdjson (minio/simdjson-go + C++ simdjson)

- **AllTypes JSON decode**：本库 1,709.12 MB/s，BaoHuLu 583.10 MB/s，快 **2.93×**。
  - C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近（ValueTypes 上 on-demand 更快）。
- **ValueTypes JSON decode**：本库 2,014.33 MB/s，BaoHuLu 902.72 MB/s，快 **2.23×**。
  - ValueTypes 只有 232 字节；simdjson 的 SIMD 结构索引固定开销极低，DOM parse + 遍历只读取 14 个标量，不物化 Go 结构体。相比 BaoHuLu 的 `fastjson` AST 构建，simdjson 更接近“解析并读取全部值”的下限。

### sonic-rs (Rust)

- **AllTypes JSON encode**：本库 1,923.41 MB/s，BaoHuLu 1,515.64 MB/s，快 **1.27×**。
  - Apple M5（darwin/arm64）上的 CPU profile：BaoHuLu `AllTypes.ToJSON` 约 21% 时间在 Go 运行时 map 迭代（`runtime.mapIterNext`，每个元素一次非内联调用），约 25% 在 `strconv.AppendInt/AppendUint`（10 个整数 key map 的 key 和值），约 17% 在逐字节查表转义的 `utils.EncodeJSONString`。sonic-rs 的 serde 派生代码按具体类型单态化，`HashMap` 迭代和 itoa 整数格式化都内联进序列化代码，profile 热点只剩 SIMD 字符串转义（`serialize_str`）和 memcpy；输出用 `reserve_with` 预留后裸指针写入复用 buffer，0 allocs/op。
- **AllTypes JSON decode**：本库 670.62 MB/s，BaoHuLu 583.10 MB/s，快 **1.15×**。
  - sonic-rs 不建 AST/tape，SIMD 扫描字符串和空白后直接由 serde visitor 写入目标结构体；BaoHuLu 需要先构建 `fastjson` AST 再第二遍访问字段。sonic-rs 每次解码都要重新分配 map/字符串（2,121 allocs/op），但单遍解析省下的时间更多。
- **ValueTypes JSON decode**：本库 1,731.19 MB/s，BaoHuLu 902.72 MB/s，快 **1.92×**。
  - 232 字节的纯标量消息：serde 生成的字段匹配 + SIMD 空白/字符串扫描直接写入结构体，0 allocs/op，固定开销远低于 BaoHuLu 的 `fastjson` AST 构建 + `Object.Visit`。

### simd-json (Rust)

- **AllTypes JSON decode**：本库 770.67 MB/s，BaoHuLu 583.10 MB/s，快 **1.32×**。
  - stage 1 用 SIMD 一次性完成结构索引和 UTF-8 校验，字符串在输入缓冲内原地反转义；serde 单态化代码随后顺序遍历 tape 写入结构体。BaoHuLu 的 `fastjson` 逐字节构建 AST，再第二遍访问字段，因此即使 simd-json 每次要拷贝 128 KB 输入、为 map/字符串分配内存，整体仍更快。
- **ValueTypes JSON decode**：本库 1,287.29 MB/s，BaoHuLu 902.72 MB/s，快 **1.43×**。
  - 232 字节输入上 SIMD 结构索引和 serde 单态化字段匹配的固定开销很低；`Buffers` 复用后每次只分配 1 次 tape。

### prost (Rust)

- **AllTypes Protobuf encode**：本库 1,415.29 MB/s，BaoHuLu 1,288.85 MB/s，快 **1.10×**。
  - prost 同样享有 Rust `HashMap` 内联迭代的低成本（见 quick-protobuf 报告中的拆解：Go 4.24 ns/entry，Rust 0.51 ns/entry），但 Apple M5 上的 profile 显示它约 44% 时间在非内联的 `encode_varint`（逐字节 `BufMut::put_u8`），写字节部分明显慢于 quick-protobuf，把 map 迭代上的优势基本抵消，因此只比 BaoHuLu 略快；另外 prost 省略 map entry 中的默认 key，少写 122 字节。

### quick-protobuf (Rust)

- **AllTypes Protobuf encode**：本库 2,177.04 MB/s，BaoHuLu 1,288.85 MB/s，快 **1.69×**。
  - 两者做的是同一类工作（每个 map entry 都写 tag、长度、key、value），而且 quick-protobuf 做得更多：`get_size()` 先算整棵树，写 `next`/`children` 时 `Writer::write_message` 又各算一次，每次编码共遍历 map entry 12,726 次，BaoHuLu 只需 7,070 次（顶层 1 次，`next`、`children[0]` 各 2 次）。2026-12-26 在 Apple M5 上的拆解实验：只遍历一遍全部 4,243 个 map entry、不编码，Go 需要 18.0 µs（4.24 ns/entry，`for range` 每个元素一次非内联的 `runtime.mapIterNext` 调用），Rust 只要 2.18 µs（0.51 ns/entry，hashbrown 迭代器内联为按控制字节组的位掩码扫描）。按访问次数折算，map 迭代在 BaoHuLu 中约占 30 µs，在 quick-protobuf 中约 6.5 µs；扣除迭代后两者写字节的部分都约 30 µs，几乎相同。也就是说差距几乎全部来自 Go 的 map 迭代开销，而不是 quick-protobuf 少做了工作。（整棵树的 size 计算：quick-protobuf `get_size()` 4.45 µs，BaoHuLu `ProtobufSize()` 20.0 µs，差别同样主要来自 map 迭代。）

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON encode MB/s 排行榜](charts/alltypes_json_encode.svg)

![AllTypes JSON encode ops/s 排行榜](charts/alltypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | sonic-rs (Rust) | 1,923.41 | 14,999 | 66,670.08 | 0 | 0 | 1.27× |
| 2 | **BaoHuLu（基线）** | 1,515.64 | 11,819 | 84,607.00 | 0 | 0 | 1.00× |
| 3 | simd-json (Rust) | 1,218.10 | 9,499 | 105,274.18 | 0 | 0 | 0.80× |
| 4 | mailru/easyjson | 1,095.31 | 8,542 | 117,075.00 | 1,184 | 13 | 0.72× |
| 5 | go-faster/jx | 699.16 | 5,452 | 183,411.00 | 0 | 0 | 0.46× |
| 6 | bytedance/sonic | 608.53 | 4,745 | 210,726.00 | 135,825 | 46 | 0.40× |
| 7 | encoding/json/v2 | 510.29 | 3,979 | 251,297.00 | 132,543 | 89 | 0.34× |
| 8 | json-iterator/go | 417.04 | 3,252 | 307,484.00 | 150,970 | 269 | 0.28× |
| 9 | goccy/go-json | 386.70 | 3,016 | 331,607.00 | 132,554 | 2 | 0.26× |
| 10 | encoding/json | 219.85 | 1,714 | 583,273.00 | 427,385 | 3,878 | 0.15× |
| 11 | segmentio/encoding/json | 203.29 | 1,585 | 630,779.00 | 307,933 | 8,354 | 0.13× |

### AllTypes JSON decode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON decode MB/s 排行榜](charts/alltypes_json_decode.svg)

![AllTypes JSON decode ops/s 排行榜](charts/alltypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson (C++ v5.5.0) | 1,709.12 | 13,328 | 75,029.26 | N/A | N/A | 2.93× |
| 2 | simd-json (Rust) | 770.67 | 6,010 | 166,392.42 | 1,028,337 | 1,878 | 1.32× |
| 3 | sonic-rs (Rust) | 670.62 | 5,230 | 191,216.90 | 319,209 | 2,121 | 1.15× |
| 4 | **BaoHuLu（基线）** | 583.10 | 4,547 | 219,916.00 | 182,058 | 62 | 1.00× |
| 5 | bytedance/sonic | 582.51 | 4,543 | 220,141.00 | 306,620 | 1,105 | 1.00× |
| 6 | go-faster/jx | 454.62 | 3,545 | 282,066.00 | 354,002 | 3,448 | 0.78× |
| 7 | goccy/go-json | 447.82 | 3,492 | 286,351.00 | 282,356 | 2,517 | 0.77× |
| 8 | mailru/easyjson | 350.71 | 2,735 | 365,644.00 | 271,249 | 2,506 | 0.60× |
| 9 | segmentio/encoding/json | 291.50 | 2,273 | 439,907.00 | 286,073 | 2,607 | 0.50× |
| 10 | json-iterator/go | 262.41 | 2,046 | 488,678.00 | 477,254 | 16,335 | 0.45× |
| 11 | encoding/json/v2 | 236.05 | 1,841 | 543,239.00 | 283,119 | 1,966 | 0.40× |
| 12 | encoding/json | 202.91 | 1,582 | 631,961.00 | 283,119 | 1,966 | 0.35× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### ValueTypes JSON encode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON encode MB/s 排行榜](charts/valuetypes_json_encode.svg)

![ValueTypes JSON encode ops/s 排行榜](charts/valuetypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 2,722.05 | 11,732,958 | 85.23 | 0 | 0 | 1.00× |
| 2 | sonic-rs (Rust) | 2,535.08 | 10,927,051 | 91.52 | 0 | 0 | 0.93× |
| 3 | goccy/go-json | 2,038.66 | 8,787,346 | 113.80 | 240 | 1 | 0.75× |
| 4 | segmentio/encoding/json | 1,540.50 | 6,640,106 | 150.60 | 240 | 1 | 0.57× |
| 5 | simd-json (Rust) | 1,327.68 | 5,722,755 | 174.74 | 0 | 0 | 0.49× |
| 6 | mailru/easyjson | 1,151.36 | 4,962,779 | 201.50 | 576 | 3 | 0.42× |
| 7 | go-faster/jx | 880.46 | 3,795,066 | 263.50 | 0 | 0 | 0.32× |
| 8 | bytedance/sonic | 821.53 | 3,541,076 | 282.40 | 260 | 2 | 0.30× |
| 9 | encoding/json/v2 | 593.35 | 2,557,545 | 391.00 | 352 | 2 | 0.22× |
| 10 | encoding/json | 579.57 | 2,498,126 | 400.30 | 352 | 2 | 0.21× |
| 11 | json-iterator/go | 342.13 | 1,474,709 | 678.10 | 240 | 1 | 0.13× |

### ValueTypes JSON decode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON decode MB/s 排行榜](charts/valuetypes_json_decode.svg)

![ValueTypes JSON decode ops/s 排行榜](charts/valuetypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson (C++ v5.5.0) | 2,014.33 | 8,682,440 | 115.17 | N/A | N/A | 2.23× |
| 2 | sonic-rs (Rust) | 1,731.19 | 7,462,018 | 134.01 | 0 | 0 | 1.92× |
| 3 | goccy/go-json | 1,598.90 | 6,891,799 | 145.10 | 0 | 0 | 1.77× |
| 4 | simd-json (Rust) | 1,287.29 | 5,548,651 | 180.22 | 1,368 | 1 | 1.43× |
| 5 | segmentio/encoding/json | 1,155.38 | 4,980,080 | 200.80 | 0 | 0 | 1.28× |
| 6 | go-faster/jx | 1,032.95 | 4,452,360 | 224.60 | 0 | 0 | 1.14× |
| 7 | **BaoHuLu（基线）** | 902.72 | 3,891,051 | 257.00 | 0 | 0 | 1.00× |
| 8 | mailru/easyjson | 675.60 | 2,912,056 | 343.40 | 0 | 0 | 0.75× |
| 9 | bytedance/sonic | 631.46 | 2,721,829 | 367.40 | 388 | 3 | 0.70× |
| 10 | json-iterator/go | 407.73 | 1,757,469 | 569.00 | 208 | 14 | 0.45× |
| 11 | encoding/json/v2 | 400.55 | 1,726,519 | 579.20 | 0 | 0 | 0.44× |
| 12 | encoding/json | 336.87 | 1,452,011 | 688.70 | 0 | 0 | 0.37× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### AllTypes Protobuf encode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf encode MB/s 排行榜](charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf encode ops/s 排行榜](charts/alltypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | quick-protobuf (Rust) | 2,177.04 | 26,931 | 37,132.53 | 0 | 0 | 1.69× |
| 2 | prost (Rust) | 1,415.29 | 17,508 | 57,118.28 | 0 | 0 | 1.10× |
| 3 | **BaoHuLu（基线）** | 1,288.85 | 15,943 | 62,722.00 | 0 | 0 | 1.00× |
| 4 | planetscale/vtprotobuf | 984.04 | 12,173 | 82,150.00 | 0 | 0 | 0.76× |
| 5 | gogo/protobuf | 959.62 | 11,871 | 84,241.00 | 3,072 | 3 | 0.74× |
| 6 | cloudwego/fastpb | 686.29 | 8,490 | 117,791.00 | 0 | 0 | 0.53× |
| 7 | google.golang.org/protobuf | 247.97 | 3,067 | 326,004.00 | 130,897 | 16,364 | 0.19× |

### AllTypes Protobuf decode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf decode MB/s 排行榜](charts/alltypes_protobuf_decode.svg)

![AllTypes Protobuf decode ops/s 排行榜](charts/alltypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 1,110.85 | 13,742 | 72,772.00 | 133,646 | 62 | 1.00× |
| 2 | gogo/protobuf | 576.90 | 7,136 | 140,127.00 | 283,849 | 2,506 | 0.52× |
| 3 | planetscale/vtprotobuf | 572.10 | 7,077 | 141,303.00 | 288,697 | 2,506 | 0.52× |
| 4 | quick-protobuf (Rust) | 539.74 | 6,677 | 149,773.23 | 318,020 | 2,117 | 0.49× |
| 5 | prost (Rust) | 465.85 | 5,763 | 173,530.83 | 328,221 | 2,423 | 0.42× |
| 6 | cloudwego/fastpb | 400.25 | 4,951 | 201,972.00 | 290,497 | 2,524 | 0.36× |
| 7 | google.golang.org/protobuf | 172.73 | 2,137 | 468,019.00 | 378,114 | 11,900 | 0.16× |

### ValueTypes Protobuf encode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf encode MB/s 排行榜](charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf encode ops/s 排行榜](charts/valuetypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 12,124.95 | 205,507,604 | 4.87 | 0 | 0 | 1.00× |
| 2 | gogo/protobuf | 4,723.78 | 80,064,051 | 12.49 | 0 | 0 | 0.39× |
| 3 | planetscale/vtprotobuf | 4,664.03 | 79,051,383 | 12.65 | 0 | 0 | 0.38× |
| 4 | prost (Rust) | 3,415.54 | 57,890,471 | 17.27 | 0 | 0 | 0.28× |
| 5 | quick-protobuf (Rust) | 2,043.93 | 34,642,832 | 28.87 | 0 | 0 | 0.17× |
| 6 | cloudwego/fastpb | 1,461.12 | 24,764,735 | 40.38 | 0 | 0 | 0.12× |
| 7 | google.golang.org/protobuf | 816.04 | 13,831,259 | 72.30 | 0 | 0 | 0.07× |

### ValueTypes Protobuf decode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf decode MB/s 排行榜](charts/valuetypes_protobuf_decode.svg)

![ValueTypes Protobuf decode ops/s 排行榜](charts/valuetypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | planetscale/vtprotobuf | 3,060.17 | 51,867,220 | 19.28 | 0 | 0 | 1.14× |
| 2 | gogo/protobuf | 3,053.83 | 51,759,834 | 19.32 | 0 | 0 | 1.13× |
| 3 | **BaoHuLu（基线）** | 2,691.61 | 45,620,438 | 21.92 | 0 | 0 | 1.00× |
| 4 | quick-protobuf (Rust) | 2,621.64 | 44,434,570 | 22.50 | 0 | 0 | 0.97× |
| 5 | prost (Rust) | 2,094.06 | 35,492,458 | 28.18 | 0 | 0 | 0.78× |
| 6 | cloudwego/fastpb | 858.56 | 14,551,804 | 68.72 | 0 | 0 | 0.32× |
| 7 | google.golang.org/protobuf | 816.84 | 13,844,663 | 72.23 | 0 | 0 | 0.30× |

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
| sonic-rs (Rust) | 0.5.12 | [sonic_rs.md](sonic_rs.md) | `sonic_rs::to_writer(&mut Vec<u8>, &T)`（复用 buffer）/ `sonic_rs::from_slice::<T>`；serde 模型见 `rust/src/json_model.rs` |
| simd-json (Rust) | 0.19.0 | [simd_json.md](simd_json.md) | `simd_json::serde::to_writer`（复用 buffer）/ `simd_json::serde::from_slice_with_buffers`（复用 `Buffers`，每次拷贝输入） |
| prost (Rust) | 0.14.6（prost-build 0.14.6 生成代码） | [prost.md](prost.md) | `Message::encode(&mut Vec<u8>)`（内部 `encoded_len()` + 写入，复用 buffer）/ `Message::decode(&[u8])` |
| quick-protobuf (Rust) | 0.8.1（pb-rs 0.10.0 生成代码） | [quick_protobuf.md](quick_protobuf.md) | `get_size()` + `write_message(&mut Writer<BytesWriter>)`（复用 buffer）/ `MessageRead::from_reader(&mut BytesReader, &[u8])` |

## 结论

- **AllTypes JSON encode**：第一名 sonic-rs (Rust)（1,923.41 MB/s），BaoHuLu 第 2/11（1,515.64 MB/s，为第一名的 0.79×）。
- **AllTypes JSON decode**：第一名 simdjson (C++ v5.5.0)（1,709.12 MB/s），BaoHuLu 第 4/12（583.10 MB/s，为第一名的 0.34×）。
- **ValueTypes JSON encode**：BaoHuLu 第 1（2,722.05 MB/s）。
- **ValueTypes JSON decode**：第一名 simdjson (C++ v5.5.0)（2,014.33 MB/s），BaoHuLu 第 7/12（902.72 MB/s，为第一名的 0.45×）。
- **AllTypes Protobuf encode**：第一名 quick-protobuf (Rust)（2,177.04 MB/s），BaoHuLu 第 3/7（1,288.85 MB/s，为第一名的 0.59×）。
- **AllTypes Protobuf decode**：BaoHuLu 第 1（1,110.85 MB/s）。
- **ValueTypes Protobuf encode**：BaoHuLu 第 1（12,124.95 MB/s）。
- **ValueTypes Protobuf decode**：第一名 planetscale/vtprotobuf（3,060.17 MB/s），BaoHuLu 第 3/7（2,691.61 MB/s，为第一名的 0.88×）。

- **JSON encode 超过 BaoHuLu 的库**：sonic-rs (Rust)；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。
- **JSON decode 超过 BaoHuLu 的库**：goccy/go-json、segmentio/encoding/json、go-faster/jx、simdjson (C++ v5.5.0)、sonic-rs (Rust)、simd-json (Rust)；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。
- **Protobuf encode 超过 BaoHuLu 的库**：prost (Rust)、quick-protobuf (Rust)；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。
- **Protobuf decode 超过 BaoHuLu 的库**：planetscale/vtprotobuf、gogo/protobuf；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。

- **AllTypes Protobuf decode 的分配优势**：BaoHuLu 为 62 allocs/op，对比 google.golang.org/protobuf 11,900、planetscale/vtprotobuf 2,506、cloudwego/fastpb 2,524、gogo/protobuf 2,506、prost (Rust) 2,423、quick-protobuf (Rust) 2,117；这来自 `Readonly*` + `Reset()` 对 map/slice 容量和 parser cache 的复用（字符串 arena 在 `Reset()` 后重建）。
- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。
- **Rust 库对比**：JSON 方面，sonic-rs 的 AllTypes 编码为 BaoHuLu 的 1.27×、ValueTypes 编码为 0.93×；两个 Rust JSON 库的解码都快于 BaoHuLu（AllTypes：simd-json 1.32×、sonic-rs 1.15×；ValueTypes：sonic-rs 1.92×、simd-json 1.43×），但 AllTypes 解码要 1,878～2,121 allocs/op（BaoHuLu 62）。Protobuf 方面，quick-protobuf 的 AllTypes 编码为 BaoHuLu 的 1.69×、prost 为 1.10×；其余 3 个 Protobuf 维度 BaoHuLu 领先：ValueTypes 编码 4.9 ns/op（prost 17.3、quick-protobuf 28.9），AllTypes 解码 72,772.0 ns/op（quick-protobuf 149,773.2、prost 173,530.8；即使是零拷贝 `Cow` 版本 124,084.8、hashbrown 版本 119,063.5 ns/op 也仍落后）。这与 BaoHuLu `Readonly*` + `Reset()` 复用 map/slice 容量和 parser cache 的设计一致（62 allocs/op），而 Rust 库在“每次新建对象”的口径下要逐条分配。Rust 编码领先的主因是 map 迭代：2026-12-26 Apple M5 拆解实验中，遍历一个 map entry Go 需要 4.24 ns（每个元素一次非内联的 `runtime.mapIterNext`），Rust 只要 0.51 ns；BaoHuLu 的 AllTypes Protobuf 编码约一半时间（≈30 µs / 60 µs）花在 map 迭代上，扣除后与 quick-protobuf 写字节的成本（≈30 µs）几乎相同，而 quick-protobuf 遍历 map 的次数反而多 1.8 倍。JSON 编码的 profile 中 map 迭代也约占 BaoHuLu 的 21%。因此减少 map 遍历次数（例如嵌套消息先预留长度前缀、写完后回填，避免 `ProtobufSize` + 写入两遍遍历）是 BaoHuLu AllTypes 编码最直接的优化方向。

完整原始结果见 [results.json](results.json)，原始 `go test` / native / Rust 输出见 [`raw/`](raw/)。
