# BaoHuLu 序列化/反序列化性能对比报告

本报告比较 BaoHuLu 与 13 个 JSON/protobuf 库在 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode 性能，共 8 个核心维度。所有代码位于 [`test/benchmark/`](..)。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-24T21:14:06+08:00 |
| 操作系统 | Darwin 27.0.0 |
| 架构 | arm64 |
| CPU | Apple M5 (10 logical CPUs) |
| P/E 核 | P 核（perflevel0 / Super）: 4 核；E 核（perflevel1 / Efficiency）: 6 核 |
| CPU 绑定 | taskpolicy -t 0 -l 0 (P-core QoS) + GOMAXPROCS=4 |
| 报告目录 | `test/benchmark/reports_macos_m5_20261224_2108` |
| Go | go version go1.27.0 darwin/arm64 (darwin/arm64) |
| C++ 编译器 | Apple clang version 21.0.0 (clang-2100.5.3.3) |
| 命令 | `GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test <package> -run '^$' -bench . -benchmem -benchtime=1s -count=3`；C++ simdjson 使用 `-O3 -std=c++17 -march=native -DNDEBUG -DSIMDJSON_EXCEPTIONS=0` |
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
- CPU 绑定：本机 macOS Apple Silicon 有 P/E 两类核；macOS 没有公开的硬亲和 API，因此使用 `taskpolicy -t 0 -l 0` 将任务提升到最高 latency/throughput QoS（调度器推荐 P 核），并设置 `GOMAXPROCS=4` 限制 Go runtime 到 P 核数量；C++ simdjson 同样通过 `taskpolicy -t 0 -l 0` 运行。
- map 迭代顺序不确定，但所有编码器的 protobuf/JSON 字节长度一致（除上面 24 字节转义差异），语义一致性由各包测试验证。
- `simdjson` 的 Go 包只支持 amd64 AVX2+CLMUL，本机 arm64 上跳过；C++ simdjson v5.5.0 在同一台机器上运行。全局榜单使用 DOM parse + 全量遍历作为主指标（最接近 decode 全部字段），on-demand 和 parse-only 放在附录；它不物化 Go struct。

## 超过 BaoHuLu 的库及原因

### goccy/go-json

- **ValueTypes JSON decode**：本库 1,620.11 MB/s，BaoHuLu 867.61 MB/s，快 **1.87×**。
  - goccy/go-json 对 14 个标量字段的简单结构体走直接字节扫描/反射缓存路径，不需要像 BaoHuLu 那样先把整个 JSON 解析成 `fastjson` 的 Value/Object 缓存再第二遍 `Object.Visit` 写字段；同时该用例 0 allocs/op，固定开销更低。

### segmentio/encoding/json

- **ValueTypes JSON decode**：本库 1,091.76 MB/s，BaoHuLu 867.61 MB/s，快 **1.26×**。
  - segmentio/encoding/json 的手写扫描器配合反射字段缓存，可以直接把 232 字节 JSON 写入 14 个标量字段，避免 BaoHuLu 的 `fastjson` AST 构建和第二次遍历；小消息上固定开销更低。

### go-faster/jx

- **ValueTypes JSON decode**：本库 1,006.07 MB/s，BaoHuLu 867.61 MB/s，快 **1.16×**。
  - ValueTypes 只有 14 个标量字段；jx 的专用扫描器不需要 AST，直接读取字段并写入零值结构体，固定开销低于 BaoHuLu 的 `fastjson` AST 构建 + `Object.Visit` 路径。

### planetscale/vtprotobuf

- **ValueTypes Protobuf decode**：本库 3,033.42 MB/s，BaoHuLu 2,885.09 MB/s，快 **1.05×**。
  - vtprotobuf 的 `UnmarshalVT` 生成一个直接按字段号分派的 switch，fixed 字段直接使用 `binary.LittleEndian.Uint64/Uint32`，每字段只做必要边界检查；BaoHuLu 的 `FromProtobuf` 保留了 varint/fixed 编码的 wire type 兼容分支、截断检查和统一的错误处理。对 14 个标量字段的小消息，这些通用分支带来额外固定开销；在 AllTypes 上，BaoHuLu 的 `Readonly*` + `Reset()` 复用（map/slice 容量与 parser cache）则反过来使它大幅领先。

### gogo/protobuf

- **ValueTypes Protobuf decode**：本库 3,030.30 MB/s，BaoHuLu 2,885.09 MB/s，快 **1.05×**。
  - gogo 的 `Unmarshal` 生成单个字段号 switch，按严格 wire type 直接读取 fixed/varint 字段；BaoHuLu 的 `FromProtobuf` 为兼容 varint/fixed 编码保留了额外分支和安全检查，因此 14 个标量字段的小消息上固定开销更高。

### simdjson (minio/simdjson-go + C++ simdjson)

- **AllTypes JSON decode**：本库 1,646.16 MB/s，BaoHuLu 561.55 MB/s，快 **2.93×**。
  - C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近（ValueTypes 上 on-demand 更快）。
- **ValueTypes JSON decode**：本库 2,026.27 MB/s，BaoHuLu 867.61 MB/s，快 **2.34×**。
  - ValueTypes 只有 232 字节；simdjson 的 SIMD 结构索引固定开销极低，DOM parse + 遍历只读取 14 个标量，不物化 Go 结构体。相比 BaoHuLu 的 `fastjson` AST 构建，simdjson 更接近“解析并读取全部值”的下限。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON encode MB/s 排行榜](charts/alltypes_json_encode.svg)

![AllTypes JSON encode ops/s 排行榜](charts/alltypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 1,514.12 | 11,807 | 84,692.00 | 0 | 0 | 1.00× |
| 2 | mailru/easyjson | 1,094.43 | 8,535 | 117,170.00 | 1,186 | 13 | 0.72× |
| 3 | go-faster/jx | 704.15 | 5,491 | 182,113.00 | 0 | 0 | 0.47× |
| 4 | bytedance/sonic | 590.57 | 4,605 | 217,136.00 | 135,825 | 46 | 0.39× |
| 5 | encoding/json/v2 | 515.80 | 4,022 | 248,610.00 | 132,544 | 89 | 0.34× |
| 6 | json-iterator/go | 414.49 | 3,232 | 309,376.00 | 151,101 | 269 | 0.27× |
| 7 | goccy/go-json | 385.84 | 3,009 | 332,354.00 | 132,093 | 2 | 0.25× |
| 8 | encoding/json | 214.99 | 1,677 | 596,478.00 | 427,404 | 3,878 | 0.14× |
| 9 | segmentio/encoding/json | 198.80 | 1,550 | 645,055.00 | 308,201 | 8,354 | 0.13× |

### AllTypes JSON decode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON decode MB/s 排行榜](charts/alltypes_json_decode.svg)

![AllTypes JSON decode ops/s 排行榜](charts/alltypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson (C++ v5.5.0) | 1,646.16 | 12,837 | 77,898.84 | N/A | N/A | 2.93× |
| 2 | bytedance/sonic | 563.88 | 4,397 | 227,413.00 | 307,020 | 1,105 | 1.00× |
| 3 | **BaoHuLu（基线）** | 561.55 | 4,379 | 228,357.00 | 182,085 | 62 | 1.00× |
| 4 | go-faster/jx | 453.12 | 3,534 | 283,002.00 | 354,003 | 3,448 | 0.81× |
| 5 | goccy/go-json | 436.28 | 3,402 | 293,927.00 | 282,417 | 2,518 | 0.78× |
| 6 | mailru/easyjson | 346.64 | 2,703 | 369,936.00 | 271,249 | 2,506 | 0.62× |
| 7 | segmentio/encoding/json | 279.59 | 2,180 | 458,642.00 | 286,074 | 2,607 | 0.50× |
| 8 | json-iterator/go | 263.77 | 2,057 | 486,164.00 | 477,256 | 16,335 | 0.47× |
| 9 | encoding/json/v2 | 235.04 | 1,833 | 545,579.00 | 283,115 | 1,966 | 0.42× |
| 10 | encoding/json | 200.99 | 1,567 | 638,004.00 | 283,120 | 1,966 | 0.36× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### ValueTypes JSON encode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON encode MB/s 排行榜](charts/valuetypes_json_encode.svg)

![ValueTypes JSON encode ops/s 排行榜](charts/valuetypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 2,829.27 | 12,195,122 | 82.00 | 0 | 0 | 1.00× |
| 2 | goccy/go-json | 2,024.43 | 8,726,003 | 114.60 | 240 | 1 | 0.72× |
| 3 | segmentio/encoding/json | 1,471.15 | 6,341,154 | 157.70 | 240 | 1 | 0.52× |
| 4 | mailru/easyjson | 1,125.12 | 4,849,661 | 206.20 | 576 | 3 | 0.40× |
| 5 | go-faster/jx | 856.09 | 3,690,037 | 271.00 | 0 | 0 | 0.30× |
| 6 | bytedance/sonic | 835.43 | 3,601,008 | 277.70 | 260 | 2 | 0.30× |
| 7 | encoding/json/v2 | 580.44 | 2,501,876 | 399.70 | 352 | 2 | 0.21× |
| 8 | encoding/json | 568.77 | 2,451,581 | 407.90 | 352 | 2 | 0.20× |
| 9 | json-iterator/go | 333.24 | 1,436,369 | 696.20 | 240 | 1 | 0.12× |

### ValueTypes JSON decode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON decode MB/s 排行榜](charts/valuetypes_json_decode.svg)

![ValueTypes JSON decode ops/s 排行榜](charts/valuetypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson (C++ v5.5.0) | 2,026.27 | 8,733,930 | 114.50 | N/A | N/A | 2.34× |
| 2 | goccy/go-json | 1,620.11 | 6,983,240 | 143.20 | 0 | 0 | 1.87× |
| 3 | segmentio/encoding/json | 1,091.76 | 4,705,882 | 212.50 | 0 | 0 | 1.26× |
| 4 | go-faster/jx | 1,006.07 | 4,336,513 | 230.60 | 0 | 0 | 1.16× |
| 5 | **BaoHuLu（基线）** | 867.61 | 3,739,716 | 267.40 | 0 | 0 | 1.00× |
| 6 | mailru/easyjson | 678.96 | 2,926,544 | 341.70 | 0 | 0 | 0.78× |
| 7 | bytedance/sonic | 611.33 | 2,635,046 | 379.50 | 399 | 3 | 0.70× |
| 8 | json-iterator/go | 421.74 | 1,817,851 | 550.10 | 208 | 14 | 0.49× |
| 9 | encoding/json/v2 | 393.69 | 1,696,929 | 589.30 | 0 | 0 | 0.45× |
| 10 | encoding/json | 336.09 | 1,448,646 | 690.30 | 0 | 0 | 0.39× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### AllTypes Protobuf encode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf encode MB/s 排行榜](charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf encode ops/s 排行榜](charts/alltypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 1,298.31 | 16,060 | 62,265.00 | 0 | 0 | 1.00× |
| 2 | planetscale/vtprotobuf | 988.34 | 12,226 | 81,793.00 | 0 | 0 | 0.76× |
| 3 | gogo/protobuf | 973.58 | 12,043 | 83,033.00 | 3,072 | 3 | 0.75× |
| 4 | cloudwego/fastpb | 689.80 | 8,533 | 117,192.00 | 0 | 0 | 0.53× |
| 5 | google.golang.org/protobuf | 243.30 | 3,010 | 332,258.00 | 130,897 | 16,364 | 0.19× |

### AllTypes Protobuf decode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf decode MB/s 排行榜](charts/alltypes_protobuf_decode.svg)

![AllTypes Protobuf decode ops/s 排行榜](charts/alltypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 1,075.33 | 13,302 | 75,176.00 | 133,646 | 62 | 1.00× |
| 2 | gogo/protobuf | 563.18 | 6,967 | 143,540.00 | 283,849 | 2,506 | 0.52× |
| 3 | planetscale/vtprotobuf | 561.32 | 6,944 | 144,016.00 | 288,697 | 2,506 | 0.52× |
| 4 | cloudwego/fastpb | 396.54 | 4,905 | 203,861.00 | 290,497 | 2,524 | 0.37× |
| 5 | google.golang.org/protobuf | 171.22 | 2,118 | 472,126.00 | 378,114 | 11,900 | 0.16× |

### ValueTypes Protobuf encode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf encode MB/s 排行榜](charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf encode ops/s 排行榜](charts/valuetypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 12,021.19 | 203,748,981 | 4.91 | 0 | 0 | 1.00× |
| 2 | gogo/protobuf | 4,645.67 | 78,740,157 | 12.70 | 0 | 0 | 0.39× |
| 3 | planetscale/vtprotobuf | 4,631.08 | 78,492,936 | 12.74 | 0 | 0 | 0.39× |
| 4 | cloudwego/fastpb | 1,492.16 | 25,290,845 | 39.54 | 0 | 0 | 0.12× |
| 5 | google.golang.org/protobuf | 747.50 | 12,669,454 | 78.93 | 0 | 0 | 0.06× |

### ValueTypes Protobuf decode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf decode MB/s 排行榜](charts/valuetypes_protobuf_decode.svg)

![ValueTypes Protobuf decode ops/s 排行榜](charts/valuetypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | planetscale/vtprotobuf | 3,033.42 | 51,413,882 | 19.45 | 0 | 0 | 1.05× |
| 2 | gogo/protobuf | 3,030.30 | 51,361,068 | 19.47 | 0 | 0 | 1.05× |
| 3 | **BaoHuLu（基线）** | 2,885.09 | 48,899,756 | 20.45 | 0 | 0 | 1.00× |
| 4 | cloudwego/fastpb | 947.49 | 16,059,097 | 62.27 | 0 | 0 | 0.33× |
| 5 | google.golang.org/protobuf | 789.93 | 13,388,673 | 74.69 | 0 | 0 | 0.27× |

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

- **AllTypes JSON encode**：BaoHuLu 第 1（1,514.12 MB/s）。
- **AllTypes JSON decode**：第一名 simdjson (C++ v5.5.0)（1,646.16 MB/s），BaoHuLu 第 3/10（561.55 MB/s，为第一名的 0.34×）。
- **ValueTypes JSON encode**：BaoHuLu 第 1（2,829.27 MB/s）。
- **ValueTypes JSON decode**：第一名 simdjson (C++ v5.5.0)（2,026.27 MB/s），BaoHuLu 第 5/10（867.61 MB/s，为第一名的 0.43×）。
- **AllTypes Protobuf encode**：BaoHuLu 第 1（1,298.31 MB/s）。
- **AllTypes Protobuf decode**：BaoHuLu 第 1（1,075.33 MB/s）。
- **ValueTypes Protobuf encode**：BaoHuLu 第 1（12,021.19 MB/s）。
- **ValueTypes Protobuf decode**：第一名 planetscale/vtprotobuf（3,033.42 MB/s），BaoHuLu 第 3/5（2,885.09 MB/s，为第一名的 0.95×）。

- **JSON encode**：没有库超过 BaoHuLu（差异 >1% 视为超过）。
- **JSON decode 超过 BaoHuLu 的库**：goccy/go-json、segmentio/encoding/json、go-faster/jx、simdjson (C++ v5.5.0)；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。
- **Protobuf encode**：没有库超过 BaoHuLu（差异 >1% 视为超过）。
- **Protobuf decode 超过 BaoHuLu 的库**：planetscale/vtprotobuf、gogo/protobuf；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。

- **AllTypes Protobuf decode 的分配优势**：BaoHuLu 为 62 allocs/op，对比 google.golang.org/protobuf 11,900、planetscale/vtprotobuf 2,506、cloudwego/fastpb 2,524、gogo/protobuf 2,506；这来自 `Readonly*` + `Reset()` 对 map/slice 容量和 parser cache 的复用（字符串 arena 在 `Reset()` 后重建）。
- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。

完整原始结果见 [results.json](results.json)，原始 `go test` 输出见 [`raw/`](raw/)。
