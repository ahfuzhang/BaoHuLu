# BaoHuLu 序列化/反序列化性能对比报告

本报告比较 BaoHuLu 与 13 个 JSON/protobuf 库在 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode 性能，共 8 个核心维度。所有代码位于 [`test/benchmark/`](..)。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-23T14:55:17+08:00 |
| 操作系统 | Darwin 27.2.0 |
| 架构 | arm64 |
| CPU | Apple M5 Ultra (36 logical CPUs) |
| P/E 核 | P 核（perflevel0 / Super）: 12 核；E 核（perflevel1 / Performance）: 24 核 |
| CPU 绑定 | taskpolicy -t 0 -l 0 (P-core QoS) + GOMAXPROCS=12 |
| 报告目录 | `test/benchmark/reports_macos_m5_ultra_20261223_1449` |
| Go | go version go1.27.5 darwin/arm64 (darwin/arm64) |
| C++ 编译器 | Apple clang version 21.0.0 (clang-2100.4.1.1) |
| 命令 | `GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test <package> -run '^$' -bench . -benchmem -benchtime=1s -count=3`；C++ simdjson 使用 `-O3 -std=c++17 -march=native -DNDEBUG -DSIMDJSON_EXCEPTIONS=0` |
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
- CPU 绑定：本机 macOS Apple Silicon 有 P/E 两类核；macOS 没有公开的硬亲和 API，因此使用 `taskpolicy -t 0 -l 0` 将任务提升到最高 latency/throughput QoS（调度器推荐 P 核），并设置 `GOMAXPROCS=12` 限制 Go runtime 到 P 核数量；C++ simdjson 同样通过 `taskpolicy -t 0 -l 0` 运行。
- map 迭代顺序不确定，但所有编码器的 protobuf/JSON 字节长度一致（除上面 24 字节转义差异），语义一致性由各包测试验证。
- `simdjson` 的 Go 包只支持 amd64 AVX2+CLMUL，本机 arm64 上跳过；C++ simdjson v5.5.0 在同一台机器上运行。全局榜单使用 DOM parse + 全量遍历作为主指标（最接近 decode 全部字段），on-demand 和 parse-only 放在附录；它不物化 Go struct。

## 超过 BaoHuLu 的库及原因

### bytedance/sonic

- **AllTypes JSON decode**：本库 601.09 MB/s，BaoHuLu 593.67 MB/s，快 **1.01×**。
  - bytedance/sonic v1.16.0 在 arm64 上启用了原生汇编/优化 decoder（Go 1.20+），对字符串扫描、字段匹配和常见标量/集合类型直接写入目标结构体，不需要像 BaoHuLu 的 `fastjson` 路径那样先构建完整 AST 再第二次访问字段。虽然 sonic 仍为 map/slice 分配较多内存（约 1,105 allocs/op，而 BaoHuLu 约 62 allocs/op），但解析阶段本身更快，因此 AllTypes JSON decode 略快约 1%；BaoHuLu 在 JSON encode 和内存复用上仍明显占优。

### goccy/go-json

- **ValueTypes JSON decode**：本库 1,733.93 MB/s，BaoHuLu 902.72 MB/s，快 **1.92×**。
  - goccy/go-json 对 14 个标量字段的简单结构体走直接字节扫描/反射缓存路径，不需要像 BaoHuLu 那样先把整个 JSON 解析成 `fastjson` 的 Value/Object 缓存再第二遍 `Object.Visit` 写字段；同时该用例 0 allocs/op，固定开销更低。

### segmentio/encoding/json

- **ValueTypes JSON decode**：本库 1,169.35 MB/s，BaoHuLu 902.72 MB/s，快 **1.30×**。
  - segmentio/encoding/json 的手写扫描器配合反射字段缓存，可以直接把 232 字节 JSON 写入 14 个标量字段，避免 BaoHuLu 的 `fastjson` AST 构建和第二次遍历；小消息上固定开销更低。

### go-faster/jx

- **AllTypes JSON decode**：本库 695.40 MB/s，BaoHuLu 593.67 MB/s，快 **1.17×**。
  - jx 是流式低层解码器；本 benchmark 的 `internal/jxcodec` 直接按字段扫描并写入复用状态，map 清空但保留容量、字符串/字节使用可复用 arena，达到 0 allocs/op。BaoHuLu 的 `ReadonlyAllTypes.FromJSON` 仍要构建 `fastjson` AST，且每次 `Reset` 后都会释放并重建字符串 arena，加上 parser/map 相关分配约 62 allocs/op，因此在 AllTypes 解码上被 jx 超过。
- **ValueTypes JSON decode**：本库 1,027.46 MB/s，BaoHuLu 902.72 MB/s，快 **1.14×**。
  - ValueTypes 只有 14 个标量字段；jx 的专用扫描器不需要 AST，直接读取字段并写入复用结构体，固定开销低于 BaoHuLu 的 `fastjson` AST 构建 + `Object.Visit` 路径。

### planetscale/vtprotobuf

- **ValueTypes Protobuf encode**：本库 4,872.01 MB/s，BaoHuLu 4,184.40 MB/s，快 **1.16×**。
  - vtprotobuf 的 backward-fill 生成代码对 fixed32/fixed64/float/double 使用 `binary.LittleEndian.PutUint32/PutUint64`（arm64 上可降为单条 store），并对 varint 使用紧凑的 `protohelpers.EncodeVarint`。BaoHuLu 当前也已改用 `binary.LittleEndian`，两者都包含 size 计算并复用 buffer；差距主要来自生成代码的字段布局、varint 辅助调用和额外边界/兼容检查的固定开销，在 59 字节纯标量消息上占比更高。
- **ValueTypes Protobuf decode**：本库 3,234.65 MB/s，BaoHuLu 2,910.71 MB/s，快 **1.11×**。
  - vtprotobuf 的 `UnmarshalVT` 生成一个直接按字段号分派的 switch，fixed 字段直接使用 `binary.LittleEndian.Uint64/Uint32`，每字段只做必要边界检查；BaoHuLu 的 `FromProtobuf` 保留了 varint/fixed 编码的 wire type 兼容分支、截断检查和统一的错误处理。对 14 个标量字段的小消息，这些通用分支带来额外固定开销；在 AllTypes 上，BaoHuLu 的 `Readonly*` + `Reset()` 复用（map/slice 容量与 parser cache）则反过来使它大幅领先。

### gogo/protobuf

- **ValueTypes Protobuf encode**：本库 4,880.07 MB/s，BaoHuLu 4,184.40 MB/s，快 **1.17×**。
  - gogo 生成的 backward-fill 编码器同样使用 `binary.LittleEndian` 写 fixed 字段，并生成直接、无反射的 varint 编码；BaoHuLu 当前也已改用 `binary.LittleEndian`，两者都包含 size 计算并复用 buffer，纯标量消息上的字段布局、varint 循环和兼容分支差异占主导。
- **ValueTypes Protobuf decode**：本库 3,247.11 MB/s，BaoHuLu 2,910.71 MB/s，快 **1.12×**。
  - gogo 的 `Unmarshal` 生成单个字段号 switch，按严格 wire type 直接读取 fixed/varint 字段；BaoHuLu 的 `FromProtobuf` 为兼容 varint/fixed 编码保留了额外分支和安全检查，因此 14 个标量字段的小消息上固定开销更高。

### simdjson (minio/simdjson-go + C++ simdjson)

- **AllTypes JSON decode**：本库 1,817.63 MB/s，BaoHuLu 593.67 MB/s，快 **3.06×**。
  - C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近（ValueTypes 上 on-demand 更快）。
- **ValueTypes JSON decode**：本库 2,144.81 MB/s，BaoHuLu 902.72 MB/s，快 **2.38×**。
  - ValueTypes 只有 232 字节；simdjson 的 SIMD 结构索引固定开销极低，DOM parse + 遍历只读取 14 个标量，不物化 Go 结构体。相比 BaoHuLu 的 `fastjson` AST 构建，simdjson 更接近“解析并读取全部值”的下限。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

数据大小：128,234 bytes。柱图：

![AllTypes JSON encode 排行榜](charts/alltypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 1,541.85 | 12,024 | 83,169.00 | 0 | 0 | 1.00× |
| 2 | mailru/easyjson | 1,170.06 | 9,124 | 109,596.00 | 1,203 | 13 | 0.76× |
| 3 | go-faster/jx | 736.64 | 5,744 | 174,080.00 | 0 | 0 | 0.48× |
| 4 | bytedance/sonic | 615.78 | 4,802 | 208,245.00 | 138,827 | 46 | 0.40× |
| 5 | encoding/json/v2 | 532.82 | 4,155 | 240,671.00 | 132,705 | 89 | 0.35× |
| 6 | json-iterator/go | 435.61 | 3,397 | 294,381.00 | 151,290 | 269 | 0.28× |
| 7 | goccy/go-json | 404.63 | 3,155 | 316,919.00 | 133,783 | 2 | 0.26× |
| 8 | encoding/json | 218.73 | 1,706 | 586,271.00 | 429,008 | 3,878 | 0.14× |
| 9 | segmentio/encoding/json | 213.80 | 1,667 | 599,788.00 | 308,572 | 8,354 | 0.14× |

### AllTypes JSON decode

数据大小：128,234 bytes。柱图：

![AllTypes JSON decode 排行榜](charts/alltypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson (C++ v5.5.0) | 1,817.63 | 14,174 | 70,550.20 | N/A | N/A | 3.06× |
| 2 | go-faster/jx | 695.40 | 5,423 | 184,403.00 | 0 | 0 | 1.17× |
| 3 | bytedance/sonic | 601.09 | 4,687 | 213,335.00 | 310,696 | 1,105 | 1.01× |
| 4 | **BaoHuLu（基线）** | 593.67 | 4,630 | 216,002.00 | 182,067 | 62 | 1.00× |
| 5 | goccy/go-json | 458.80 | 3,578 | 279,500.00 | 285,068 | 2,519 | 0.77× |
| 6 | mailru/easyjson | 365.33 | 2,849 | 351,009.00 | 271,250 | 2,506 | 0.62× |
| 7 | segmentio/encoding/json | 299.59 | 2,336 | 428,027.00 | 286,074 | 2,607 | 0.50× |
| 8 | json-iterator/go | 272.75 | 2,127 | 470,145.00 | 477,468 | 16,335 | 0.46× |
| 9 | encoding/json/v2 | 243.32 | 1,897 | 527,014.00 | 283,243 | 1,966 | 0.41× |
| 10 | encoding/json | 206.38 | 1,609 | 621,341.00 | 283,244 | 1,966 | 0.35× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### ValueTypes JSON encode

数据大小：232 bytes。柱图：

![ValueTypes JSON encode 排行榜](charts/valuetypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 2,630.09 | 11,336,583 | 88.21 | 0 | 0 | 1.00× |
| 2 | goccy/go-json | 2,060.39 | 8,880,995 | 112.60 | 240 | 1 | 0.78× |
| 3 | segmentio/encoding/json | 1,608.88 | 6,934,813 | 144.20 | 240 | 1 | 0.61× |
| 4 | mailru/easyjson | 1,157.68 | 4,990,020 | 200.40 | 576 | 3 | 0.44× |
| 5 | go-faster/jx | 938.89 | 4,046,945 | 247.10 | 0 | 0 | 0.36× |
| 6 | bytedance/sonic | 832.44 | 3,588,088 | 278.70 | 260 | 2 | 0.32× |
| 7 | encoding/json/v2 | 614.57 | 2,649,007 | 377.50 | 352 | 2 | 0.23× |
| 8 | encoding/json | 613.76 | 2,645,503 | 378.00 | 352 | 2 | 0.23× |
| 9 | json-iterator/go | 359.75 | 1,550,628 | 644.90 | 240 | 1 | 0.14× |

### ValueTypes JSON decode

数据大小：232 bytes。柱图：

![ValueTypes JSON decode 排行榜](charts/valuetypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson (C++ v5.5.0) | 2,144.81 | 9,244,878 | 108.17 | N/A | N/A | 2.38× |
| 2 | goccy/go-json | 1,733.93 | 7,473,842 | 133.80 | 0 | 0 | 1.92× |
| 3 | segmentio/encoding/json | 1,169.35 | 5,040,323 | 198.40 | 0 | 0 | 1.30× |
| 4 | go-faster/jx | 1,027.46 | 4,428,698 | 225.80 | 0 | 0 | 1.14× |
| 5 | **BaoHuLu（基线）** | 902.72 | 3,891,051 | 257.00 | 0 | 0 | 1.00× |
| 6 | mailru/easyjson | 707.10 | 3,047,851 | 328.10 | 0 | 0 | 0.78× |
| 7 | bytedance/sonic | 628.22 | 2,707,826 | 369.30 | 419 | 3 | 0.70× |
| 8 | json-iterator/go | 452.33 | 1,949,698 | 512.90 | 208 | 14 | 0.50× |
| 9 | encoding/json/v2 | 405.03 | 1,745,810 | 572.80 | 0 | 0 | 0.45× |
| 10 | encoding/json | 342.13 | 1,474,709 | 678.10 | 0 | 0 | 0.38× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### AllTypes Protobuf encode

数据大小：80,839 bytes。柱图：

![AllTypes Protobuf encode 排行榜](charts/alltypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 1,276.84 | 15,795 | 63,312.00 | 0 | 0 | 1.00× |
| 2 | planetscale/vtprotobuf | 1,095.97 | 13,557 | 73,760.00 | 0 | 0 | 0.86× |
| 3 | gogo/protobuf | 1,077.32 | 13,327 | 75,037.00 | 3,072 | 3 | 0.84× |
| 4 | cloudwego/fastpb | 733.55 | 9,074 | 110,202.00 | 0 | 0 | 0.57× |
| 5 | google.golang.org/protobuf | 257.61 | 3,187 | 313,809.00 | 130,897 | 16,364 | 0.20× |

### AllTypes Protobuf decode

数据大小：80,839 bytes。柱图：

![AllTypes Protobuf decode 排行榜](charts/alltypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 1,128.23 | 13,957 | 71,651.00 | 133,646 | 62 | 1.00× |
| 2 | gogo/protobuf | 583.57 | 7,219 | 138,524.00 | 283,849 | 2,506 | 0.52× |
| 3 | planetscale/vtprotobuf | 575.31 | 7,117 | 140,513.00 | 288,697 | 2,506 | 0.51× |
| 4 | cloudwego/fastpb | 419.32 | 5,187 | 192,786.00 | 290,498 | 2,524 | 0.37× |
| 5 | google.golang.org/protobuf | 181.37 | 2,244 | 445,709.00 | 378,114 | 11,900 | 0.16× |

### ValueTypes Protobuf encode

数据大小：59 bytes。柱图：

![ValueTypes Protobuf encode 排行榜](charts/valuetypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | gogo/protobuf | 4,880.07 | 82,712,986 | 12.09 | 0 | 0 | 1.17× |
| 2 | planetscale/vtprotobuf | 4,872.01 | 82,576,383 | 12.11 | 0 | 0 | 1.16× |
| 3 | **BaoHuLu（基线）** | 4,184.40 | 70,921,986 | 14.10 | 0 | 0 | 1.00× |
| 4 | cloudwego/fastpb | 1,550.59 | 26,281,209 | 38.05 | 0 | 0 | 0.37× |
| 5 | google.golang.org/protobuf | 792.80 | 13,437,248 | 74.42 | 0 | 0 | 0.19× |

### ValueTypes Protobuf decode

数据大小：59 bytes。柱图：

![ValueTypes Protobuf decode 排行榜](charts/valuetypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | gogo/protobuf | 3,247.11 | 55,035,773 | 18.17 | 0 | 0 | 1.12× |
| 2 | planetscale/vtprotobuf | 3,234.65 | 54,824,561 | 18.24 | 0 | 0 | 1.11× |
| 3 | **BaoHuLu（基线）** | 2,910.71 | 49,333,991 | 20.27 | 0 | 0 | 1.00× |
| 4 | cloudwego/fastpb | 949.77 | 16,097,875 | 62.12 | 0 | 0 | 0.33× |
| 5 | google.golang.org/protobuf | 848.19 | 14,376,078 | 69.56 | 0 | 0 | 0.29× |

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

## 结论

- **AllTypes JSON encode**：BaoHuLu 第 1（1,541.85 MB/s）。
- **AllTypes JSON decode**：第一名 simdjson (C++ v5.5.0)（1,817.63 MB/s），BaoHuLu 第 4/10（593.67 MB/s，为第一名的 0.33×）。
- **ValueTypes JSON encode**：BaoHuLu 第 1（2,630.09 MB/s）。
- **ValueTypes JSON decode**：第一名 simdjson (C++ v5.5.0)（2,144.81 MB/s），BaoHuLu 第 5/10（902.72 MB/s，为第一名的 0.42×）。
- **AllTypes Protobuf encode**：BaoHuLu 第 1（1,276.84 MB/s）。
- **AllTypes Protobuf decode**：BaoHuLu 第 1（1,128.23 MB/s）。
- **ValueTypes Protobuf encode**：第一名 gogo/protobuf（4,880.07 MB/s），BaoHuLu 第 3/5（4,184.40 MB/s，为第一名的 0.86×）。
- **ValueTypes Protobuf decode**：第一名 gogo/protobuf（3,247.11 MB/s），BaoHuLu 第 3/5（2,910.71 MB/s，为第一名的 0.90×）。

- **JSON encode**：没有库超过 BaoHuLu（差异 >1% 视为超过）。
- **JSON decode 超过 BaoHuLu 的库**：bytedance/sonic、goccy/go-json、segmentio/encoding/json、go-faster/jx、simdjson (C++ v5.5.0)；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。
- **Protobuf encode 超过 BaoHuLu 的库**：planetscale/vtprotobuf、gogo/protobuf；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。
- **Protobuf decode 超过 BaoHuLu 的库**：planetscale/vtprotobuf、gogo/protobuf；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。

- **AllTypes Protobuf decode 的分配优势**：BaoHuLu 为 62 allocs/op，对比 google.golang.org/protobuf 11,900、planetscale/vtprotobuf 2,506、cloudwego/fastpb 2,524、gogo/protobuf 2,506；这来自 `Readonly*` + `Reset()` 对 map/slice 容量和 parser cache 的复用（字符串 arena 在 `Reset()` 后重建）。
- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。

完整原始结果见 [results.json](results.json)，原始 `go test` 输出见 [`raw/`](raw/)。
