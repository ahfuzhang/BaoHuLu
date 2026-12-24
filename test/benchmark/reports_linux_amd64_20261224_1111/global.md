# BaoHuLu 序列化/反序列化性能对比报告

本报告比较 BaoHuLu 与 13 个 JSON/protobuf 库在 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode 性能，共 8 个核心维度。所有代码位于 [`test/benchmark/`](..)。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-24T11:20:26+08:00 |
| 操作系统 | Linux 6.14.0-37-generic |
| 架构 | x86_64 |
| CPU | Intel(R) Core(TM) Ultra 7 265KF (20 logical CPUs) |
| 报告目录 | `test/benchmark/reports_linux_amd64_20261224_1111` |
| Go | go version go1.27.0 linux/amd64 (linux/amd64) |
| C++ 编译器 | Ubuntu clang version 18.1.3 (1ubuntu1) |
| CPU 绑定 | `8-19`（E-core；本机 P-core: `0-7`，E-core: `8-19`）；GOMAXPROCS=12。`go test` 测试进程与 C++ simdjson 进程都继承该 CPU 亲和性 |
| 系统负载 | loadavg（1/5/15 分钟）开始 `2.73 2.00 3.00`，结束 `2.58 2.45 2.80`；机器为多用户共享，未绑定的其它进程不受限制 |
| 调频 | governor `powersave`，EPP `balance_performance`，绑定核心最高 4.6 GHz |
| 命令 | `go test <package> -run '^$' -bench . -benchmem -benchtime=1s -count=5`；C++ simdjson 使用 `-O3 -std=c++17 -march=native -DNDEBUG -DSIMDJSON_EXCEPTIONS=0` |
| 采样 | benchtime `1s`，`-count=5`；表中取中位数 |
| 复现 | `python3 scripts/bench_report.py --cpus 8-19 --reports-dir reports_linux_amd64_20261224_1111 --benchtime 1s --count 5` |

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
- map 迭代顺序不确定，但所有编码器的 protobuf/JSON 字节长度一致（除上面 24 字节转义差异），语义一致性由各包测试验证。
- `simdjson` 的 Go 包（minio/simdjson-go）在本机 amd64 AVX2+CLMUL 上已运行，结果见 [simdjson 报告](simdjson.md)，但不计入排行榜；C++ simdjson v5.5.0 在同一台机器上运行。全局榜单使用 DOM parse + 全量遍历作为主指标（最接近 decode 全部字段），on-demand 和 parse-only 放在附录；它不物化 Go struct。

## 超过 BaoHuLu 的库及原因

### goccy/go-json

- **ValueTypes JSON decode**：本库 1,136.70 MB/s，BaoHuLu 678.56 MB/s，快 **1.68×**。
  - goccy/go-json 对 14 个标量字段的简单结构体走直接字节扫描/反射缓存路径，不需要像 BaoHuLu 那样先把整个 JSON 解析成 `fastjson` 的 Value/Object 缓存再第二遍 `Object.Visit` 写字段；同时该用例 0 allocs/op，固定开销更低。

### segmentio/encoding/json

- **ValueTypes JSON decode**：本库 867.61 MB/s，BaoHuLu 678.56 MB/s，快 **1.28×**。
  - segmentio/encoding/json 的手写扫描器配合反射字段缓存，可以直接把 232 字节 JSON 写入 14 个标量字段，避免 BaoHuLu 的 `fastjson` AST 构建和第二次遍历；小消息上固定开销更低。

### go-faster/jx

- **AllTypes JSON decode**：本库 488.86 MB/s，BaoHuLu 411.71 MB/s，快 **1.19×**。
  - jx 是流式低层解码器；本 benchmark 的 `internal/jxcodec` 直接按字段扫描并写入复用状态，map 清空但保留容量、字符串/字节使用可复用 arena，达到 0 allocs/op。BaoHuLu 的 `ReadonlyAllTypes.FromJSON` 仍要构建 `fastjson` AST，且每次 `Reset` 后都会释放并重建字符串 arena，加上 parser/map 相关分配约 62 allocs/op，因此在 AllTypes 解码上被 jx 超过。
- **ValueTypes JSON decode**：本库 747.90 MB/s，BaoHuLu 678.56 MB/s，快 **1.10×**。
  - ValueTypes 只有 14 个标量字段；jx 的专用扫描器不需要 AST，直接读取字段并写入复用结构体，固定开销低于 BaoHuLu 的 `fastjson` AST 构建 + `Object.Visit` 路径。

### simdjson (minio/simdjson-go + C++ simdjson)

- **AllTypes JSON decode**：本库 1,236.13 MB/s，BaoHuLu 411.71 MB/s，快 **3.00×**。
  - C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近。
- **ValueTypes JSON decode**：本库 1,419.12 MB/s，BaoHuLu 678.56 MB/s，快 **2.09×**。
  - ValueTypes 只有 232 字节；simdjson 的 SIMD 结构索引固定开销极低，DOM parse + 遍历只读取 14 个标量，不物化 Go 结构体。相比 BaoHuLu 的 `fastjson` AST 构建，simdjson 更接近“解析并读取全部值”的下限。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON encode MB/s 排行榜](charts/alltypes_json_encode.svg)

![AllTypes JSON encode ops/s 排行榜](charts/alltypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 1,143.95 | 8,921 | 112,098.00 | 0 | 0 | 1.00× |
| 2 | bytedance/sonic | 1,053.69 | 8,217 | 121,700.00 | 140,274 | 46 | 0.92× |
| 3 | mailru/easyjson | 838.64 | 6,540 | 152,907.00 | 1,197 | 13 | 0.73× |
| 4 | go-faster/jx | 494.68 | 3,858 | 259,225.00 | 0 | 0 | 0.43× |
| 5 | json-iterator/go | 459.91 | 3,586 | 278,826.00 | 151,040 | 269 | 0.40× |
| 6 | encoding/json/v2 | 343.05 | 2,675 | 373,809.00 | 132,602 | 89 | 0.30× |
| 7 | goccy/go-json | 263.69 | 2,056 | 486,304.00 | 131,543 | 2 | 0.23× |
| 8 | encoding/json | 151.35 | 1,180 | 847,291.00 | 427,837 | 3,878 | 0.13× |
| 9 | segmentio/encoding/json | 136.72 | 1,066 | 937,945.00 | 308,071 | 8,354 | 0.12× |

### AllTypes JSON decode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON decode MB/s 排行榜](charts/alltypes_json_decode.svg)

![AllTypes JSON decode ops/s 排行榜](charts/alltypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson (C++ v5.5.0) | 1,236.13 | 9,640 | 103,738.01 | N/A | N/A | 3.00× |
| 2 | go-faster/jx | 488.86 | 3,812 | 262,311.00 | 0 | 0 | 1.19× |
| 3 | **BaoHuLu（基线）** | 411.71 | 3,211 | 311,464.00 | 182,406 | 62 | 1.00× |
| 4 | bytedance/sonic | 349.99 | 2,729 | 366,396.00 | 413,377 | 1,428 | 0.85× |
| 5 | goccy/go-json | 276.91 | 2,159 | 463,083.00 | 285,316 | 2,520 | 0.67× |
| 6 | mailru/easyjson | 253.30 | 1,975 | 506,259.00 | 271,250 | 2,506 | 0.62× |
| 7 | segmentio/encoding/json | 209.41 | 1,633 | 612,370.00 | 286,074 | 2,607 | 0.51× |
| 8 | json-iterator/go | 171.55 | 1,338 | 747,519.00 | 477,475 | 16,335 | 0.42× |
| 9 | encoding/json/v2 | 153.00 | 1,193 | 838,148.00 | 283,248 | 1,966 | 0.37× |
| 10 | encoding/json | 134.36 | 1,048 | 954,393.00 | 283,247 | 1,966 | 0.33× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 为 313.90 MB/s（不计入排名），详见 [simdjson 报告](simdjson.md)。

### ValueTypes JSON encode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON encode MB/s 排行榜](charts/valuetypes_json_encode.svg)

![ValueTypes JSON encode ops/s 排行榜](charts/valuetypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 2,294.76 | 9,891,197 | 101.10 | 0 | 0 | 1.00× |
| 2 | bytedance/sonic | 1,495.81 | 6,447,453 | 155.10 | 270 | 2 | 0.65× |
| 3 | goccy/go-json | 1,114.31 | 4,803,074 | 208.20 | 240 | 1 | 0.49× |
| 4 | segmentio/encoding/json | 1,079.07 | 4,651,163 | 215.00 | 240 | 1 | 0.47× |
| 5 | mailru/easyjson | 815.75 | 3,516,174 | 284.40 | 576 | 3 | 0.36× |
| 6 | go-faster/jx | 627.54 | 2,704,896 | 369.70 | 0 | 0 | 0.27× |
| 7 | json-iterator/go | 489.25 | 2,108,815 | 474.20 | 240 | 1 | 0.21× |
| 8 | encoding/json | 430.67 | 1,856,321 | 538.70 | 352 | 2 | 0.19× |
| 9 | encoding/json/v2 | 390.97 | 1,685,204 | 593.40 | 352 | 2 | 0.17× |

### ValueTypes JSON decode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON decode MB/s 排行榜](charts/valuetypes_json_decode.svg)

![ValueTypes JSON decode ops/s 排行榜](charts/valuetypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson (C++ v5.5.0) | 1,419.12 | 6,116,881 | 163.48 | N/A | N/A | 2.09× |
| 2 | goccy/go-json | 1,136.70 | 4,899,559 | 204.10 | 0 | 0 | 1.68× |
| 3 | segmentio/encoding/json | 867.61 | 3,739,716 | 267.40 | 0 | 0 | 1.28× |
| 4 | go-faster/jx | 747.90 | 3,223,727 | 310.20 | 0 | 0 | 1.10× |
| 5 | **BaoHuLu（基线）** | 678.56 | 2,924,832 | 341.90 | 0 | 0 | 1.00× |
| 6 | bytedance/sonic | 649.31 | 2,798,769 | 357.30 | 278 | 2 | 0.96× |
| 7 | mailru/easyjson | 514.98 | 2,219,756 | 450.50 | 0 | 0 | 0.76× |
| 8 | json-iterator/go | 288.99 | 1,245,640 | 802.80 | 208 | 14 | 0.43× |
| 9 | encoding/json/v2 | 254.33 | 1,096,251 | 912.20 | 0 | 0 | 0.37× |
| 10 | encoding/json | 221.37 | 954,198 | 1,048.00 | 0 | 0 | 0.33× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 为 275.34 MB/s（不计入排名），详见 [simdjson 报告](simdjson.md)。

### AllTypes Protobuf encode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf encode MB/s 排行榜](charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf encode ops/s 排行榜](charts/alltypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 877.93 | 10,860 | 92,079.00 | 0 | 0 | 1.00× |
| 2 | planetscale/vtprotobuf | 638.64 | 7,900 | 126,579.00 | 0 | 0 | 0.73× |
| 3 | gogo/protobuf | 635.67 | 7,863 | 127,171.00 | 3,072 | 3 | 0.72× |
| 4 | cloudwego/fastpb | 440.37 | 5,448 | 183,569.00 | 0 | 0 | 0.50× |
| 5 | google.golang.org/protobuf | 155.62 | 1,925 | 519,456.00 | 130,897 | 16,364 | 0.18× |

### AllTypes Protobuf decode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf decode MB/s 排行榜](charts/alltypes_protobuf_decode.svg)

![AllTypes Protobuf decode ops/s 排行榜](charts/alltypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 704.13 | 8,710 | 114,807.00 | 133,651 | 62 | 1.00× |
| 2 | gogo/protobuf | 345.73 | 4,277 | 233,821.00 | 283,851 | 2,506 | 0.49× |
| 3 | planetscale/vtprotobuf | 339.69 | 4,202 | 237,981.00 | 288,699 | 2,506 | 0.48× |
| 4 | cloudwego/fastpb | 246.76 | 3,052 | 327,605.00 | 290,499 | 2,524 | 0.35× |
| 5 | google.golang.org/protobuf | 115.96 | 1,435 | 697,105.00 | 378,115 | 11,900 | 0.16× |

### ValueTypes Protobuf encode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf encode MB/s 排行榜](charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf encode ops/s 排行榜](charts/valuetypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 9,818.61 | 166,417,041 | 6.01 | 0 | 0 | 1.00× |
| 2 | planetscale/vtprotobuf | 2,495.77 | 42,301,184 | 23.64 | 0 | 0 | 0.25× |
| 3 | gogo/protobuf | 2,425.99 | 41,118,421 | 24.32 | 0 | 0 | 0.25× |
| 4 | cloudwego/fastpb | 836.05 | 14,170,327 | 70.57 | 0 | 0 | 0.09× |
| 5 | google.golang.org/protobuf | 464.20 | 7,867,821 | 127.10 | 0 | 0 | 0.05× |

### ValueTypes Protobuf decode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf decode MB/s 排行榜](charts/valuetypes_protobuf_decode.svg)

![ValueTypes Protobuf decode ops/s 排行榜](charts/valuetypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 2,447.12 | 41,476,566 | 24.11 | 0 | 0 | 1.00× |
| 2 | gogo/protobuf | 2,004.76 | 33,978,933 | 29.43 | 0 | 0 | 0.82× |
| 3 | planetscale/vtprotobuf | 1,926.85 | 32,658,393 | 30.62 | 0 | 0 | 0.79× |
| 4 | cloudwego/fastpb | 617.80 | 10,471,204 | 95.50 | 0 | 0 | 0.25× |
| 5 | google.golang.org/protobuf | 540.79 | 9,165,903 | 109.10 | 0 | 0 | 0.22× |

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

- **AllTypes JSON encode**：BaoHuLu 第 1（1,143.95 MB/s）。
- **AllTypes JSON decode**：第一名 simdjson (C++ v5.5.0)（1,236.13 MB/s），BaoHuLu 第 3/10（411.71 MB/s，为第一名的 0.33×）。
- **ValueTypes JSON encode**：BaoHuLu 第 1（2,294.76 MB/s）。
- **ValueTypes JSON decode**：第一名 simdjson (C++ v5.5.0)（1,419.12 MB/s），BaoHuLu 第 5/10（678.56 MB/s，为第一名的 0.48×）。
- **AllTypes Protobuf encode**：BaoHuLu 第 1（877.93 MB/s）。
- **AllTypes Protobuf decode**：BaoHuLu 第 1（704.13 MB/s）。
- **ValueTypes Protobuf encode**：BaoHuLu 第 1（9,818.61 MB/s）。
- **ValueTypes Protobuf decode**：BaoHuLu 第 1（2,447.12 MB/s）。

- **JSON encode**：没有库超过 BaoHuLu（差异 >1% 视为超过）。
- **JSON decode 超过 BaoHuLu 的库**：goccy/go-json、segmentio/encoding/json、go-faster/jx、simdjson (C++ v5.5.0)；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。
- **Protobuf encode**：没有库超过 BaoHuLu（差异 >1% 视为超过）。
- **Protobuf decode**：没有库超过 BaoHuLu（差异 >1% 视为超过）。

- **AllTypes Protobuf decode 的分配优势**：BaoHuLu 为 62 allocs/op，对比 google.golang.org/protobuf 11,900、planetscale/vtprotobuf 2,506、cloudwego/fastpb 2,524、gogo/protobuf 2,506；这来自 `Readonly*` + `Reset()` 对 map/slice 容量和 parser cache 的复用（字符串 arena 在 `Reset()` 后重建）。
- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。

完整原始结果见 [results.json](results.json)，原始 `go test` 输出见 [`raw/`](raw/)。
