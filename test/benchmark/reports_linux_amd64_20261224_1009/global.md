# BaoHuLu 序列化/反序列化性能对比报告

本报告比较 BaoHuLu 与 13 个 JSON/protobuf 库在 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode 性能，共 8 个核心维度。所有代码位于 [`test/benchmark/`](..)。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-24T10:18:05+08:00 |
| 操作系统 | Linux 6.14.0-37-generic |
| 架构 | x86_64 |
| CPU | Intel(R) Core(TM) Ultra 7 265KF (20 logical CPUs) |
| 报告目录 | `test/benchmark/reports_linux_amd64_20261224_1009` |
| Go | go version go1.27.0 linux/amd64 (linux/amd64) |
| C++ 编译器 | Ubuntu clang version 18.1.3 (1ubuntu1) |
| CPU 绑定 | `8-19`（E-core；本机 P-core: `0-7`，E-core: `8-19`）；GOMAXPROCS=12。`go test` 测试进程与 C++ simdjson 进程都继承该 CPU 亲和性 |
| 系统负载 | loadavg（1/5/15 分钟）开始 `6.43 5.10 3.84`，结束 `3.26 3.94 4.07`；机器为多用户共享，未绑定的其它进程不受限制 |
| 调频 | governor `powersave`，EPP `balance_performance`，绑定核心最高 4.6 GHz |
| 命令 | `go test <package> -run '^$' -bench . -benchmem -benchtime=1s -count=5`；C++ simdjson 使用 `-O3 -std=c++17 -march=native -DNDEBUG -DSIMDJSON_EXCEPTIONS=0` |
| 采样 | benchtime `1s`，`-count=5`；表中取中位数 |
| 复现 | `python3 scripts/bench_report.py --cpus 8-19 --reports-dir reports_linux_amd64_20261224_1009 --benchtime 1s --count 5` |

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

- **ValueTypes JSON decode**：本库 1,138.37 MB/s，BaoHuLu 688.63 MB/s，快 **1.65×**。
  - goccy/go-json 对 14 个标量字段的简单结构体走直接字节扫描/反射缓存路径，不需要像 BaoHuLu 那样先把整个 JSON 解析成 `fastjson` 的 Value/Object 缓存再第二遍 `Object.Visit` 写字段；同时该用例 0 allocs/op，固定开销更低。

### segmentio/encoding/json

- **ValueTypes JSON decode**：本库 867.61 MB/s，BaoHuLu 688.63 MB/s，快 **1.26×**。
  - segmentio/encoding/json 的手写扫描器配合反射字段缓存，可以直接把 232 字节 JSON 写入 14 个标量字段，避免 BaoHuLu 的 `fastjson` AST 构建和第二次遍历；小消息上固定开销更低。

### go-faster/jx

- **AllTypes JSON decode**：本库 488.12 MB/s，BaoHuLu 402.74 MB/s，快 **1.21×**。
  - jx 是流式低层解码器；本 benchmark 的 `internal/jxcodec` 直接按字段扫描并写入复用状态，map 清空但保留容量、字符串/字节使用可复用 arena，达到 0 allocs/op。BaoHuLu 的 `ReadonlyAllTypes.FromJSON` 仍要构建 `fastjson` AST，且每次 `Reset` 后都会释放并重建字符串 arena，加上 parser/map 相关分配约 62 allocs/op，因此在 AllTypes 解码上被 jx 超过。
- **ValueTypes JSON decode**：本库 745.26 MB/s，BaoHuLu 688.63 MB/s，快 **1.08×**。
  - ValueTypes 只有 14 个标量字段；jx 的专用扫描器不需要 AST，直接读取字段并写入复用结构体，固定开销低于 BaoHuLu 的 `fastjson` AST 构建 + `Object.Visit` 路径。

### simdjson (minio/simdjson-go + C++ simdjson)

- **AllTypes JSON decode**：本库 1,230.27 MB/s，BaoHuLu 402.74 MB/s，快 **3.05×**。
  - C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近。
- **ValueTypes JSON decode**：本库 1,415.73 MB/s，BaoHuLu 688.63 MB/s，快 **2.06×**。
  - ValueTypes 只有 232 字节；simdjson 的 SIMD 结构索引固定开销极低，DOM parse + 遍历只读取 14 个标量，不物化 Go 结构体。相比 BaoHuLu 的 `fastjson` AST 构建，simdjson 更接近“解析并读取全部值”的下限。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON encode MB/s 排行榜](charts/alltypes_json_encode.svg)

![AllTypes JSON encode ops/s 排行榜](charts/alltypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 1,150.66 | 8,973 | 111,444.00 | 0 | 0 | 1.00× |
| 2 | bytedance/sonic | 1,046.54 | 8,161 | 122,531.00 | 139,379 | 46 | 0.91× |
| 3 | mailru/easyjson | 839.19 | 6,544 | 152,806.00 | 1,196 | 13 | 0.73× |
| 4 | go-faster/jx | 494.83 | 3,859 | 259,147.00 | 0 | 0 | 0.43× |
| 5 | json-iterator/go | 457.17 | 3,565 | 280,495.00 | 151,038 | 269 | 0.40× |
| 6 | encoding/json/v2 | 342.71 | 2,673 | 374,180.00 | 132,604 | 89 | 0.30× |
| 7 | goccy/go-json | 252.34 | 1,968 | 508,174.00 | 131,541 | 2 | 0.22× |
| 8 | encoding/json | 151.44 | 1,181 | 846,753.00 | 427,872 | 3,878 | 0.13× |
| 9 | segmentio/encoding/json | 137.41 | 1,072 | 933,222.00 | 308,071 | 8,354 | 0.12× |

### AllTypes JSON decode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON decode MB/s 排行榜](charts/alltypes_json_decode.svg)

![AllTypes JSON decode ops/s 排行榜](charts/alltypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson (C++ v5.5.0) | 1,230.27 | 9,594 | 104,232.54 | N/A | N/A | 3.05× |
| 2 | go-faster/jx | 488.12 | 3,807 | 262,708.00 | 0 | 0 | 1.21× |
| 3 | **BaoHuLu（基线）** | 402.74 | 3,141 | 318,403.00 | 182,403 | 62 | 1.00× |
| 4 | bytedance/sonic | 339.23 | 2,645 | 378,016.00 | 414,360 | 1,428 | 0.84× |
| 5 | goccy/go-json | 277.95 | 2,168 | 461,353.00 | 285,260 | 2,520 | 0.69× |
| 6 | mailru/easyjson | 254.41 | 1,984 | 504,050.00 | 271,250 | 2,506 | 0.63× |
| 7 | segmentio/encoding/json | 208.44 | 1,626 | 615,195.00 | 286,074 | 2,607 | 0.52× |
| 8 | json-iterator/go | 170.70 | 1,331 | 751,217.00 | 477,477 | 16,335 | 0.42× |
| 9 | encoding/json/v2 | 155.85 | 1,215 | 822,815.00 | 283,249 | 1,966 | 0.39× |
| 10 | encoding/json | 131.90 | 1,029 | 972,201.00 | 283,249 | 1,966 | 0.33× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 为 314.10 MB/s（不计入排名），详见 [simdjson 报告](simdjson.md)。

### ValueTypes JSON encode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON encode MB/s 排行榜](charts/valuetypes_json_encode.svg)

![ValueTypes JSON encode ops/s 排行榜](charts/valuetypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 2,287.97 | 9,861,933 | 101.40 | 0 | 0 | 1.00× |
| 2 | bytedance/sonic | 1,473.95 | 6,353,240 | 157.40 | 271 | 2 | 0.64× |
| 3 | goccy/go-json | 1,111.64 | 4,791,567 | 208.70 | 240 | 1 | 0.49× |
| 4 | segmentio/encoding/json | 1,078.07 | 4,646,840 | 215.20 | 240 | 1 | 0.47× |
| 5 | mailru/easyjson | 813.18 | 3,505,082 | 285.30 | 576 | 3 | 0.36× |
| 6 | go-faster/jx | 627.37 | 2,704,164 | 369.80 | 0 | 0 | 0.27× |
| 7 | json-iterator/go | 491.42 | 2,118,195 | 472.10 | 240 | 1 | 0.21× |
| 8 | encoding/json | 430.91 | 1,857,355 | 538.40 | 352 | 2 | 0.19× |
| 9 | encoding/json/v2 | 389.26 | 1,677,852 | 596.00 | 352 | 2 | 0.17× |

### ValueTypes JSON decode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON decode MB/s 排行榜](charts/valuetypes_json_decode.svg)

![ValueTypes JSON decode ops/s 排行榜](charts/valuetypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson (C++ v5.5.0) | 1,415.73 | 6,102,287 | 163.87 | N/A | N/A | 2.06× |
| 2 | goccy/go-json | 1,138.37 | 4,906,771 | 203.80 | 0 | 0 | 1.65× |
| 3 | segmentio/encoding/json | 867.61 | 3,739,716 | 267.40 | 0 | 0 | 1.26× |
| 4 | go-faster/jx | 745.26 | 3,212,335 | 311.30 | 0 | 0 | 1.08× |
| 5 | **BaoHuLu（基线）** | 688.63 | 2,968,240 | 336.90 | 0 | 0 | 1.00× |
| 6 | bytedance/sonic | 607.33 | 2,617,801 | 382.00 | 279 | 2 | 0.88× |
| 7 | mailru/easyjson | 514.64 | 2,218,279 | 450.80 | 0 | 0 | 0.75× |
| 8 | json-iterator/go | 280.70 | 1,209,921 | 826.50 | 208 | 14 | 0.41× |
| 9 | encoding/json/v2 | 277.61 | 1,196,602 | 835.70 | 0 | 0 | 0.40× |
| 10 | encoding/json | 210.72 | 908,265 | 1,101.00 | 0 | 0 | 0.31× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 为 274.95 MB/s（不计入排名），详见 [simdjson 报告](simdjson.md)。

### AllTypes Protobuf encode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf encode MB/s 排行榜](charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf encode ops/s 排行榜](charts/alltypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 832.83 | 10,302 | 97,066.00 | 0 | 0 | 1.00× |
| 2 | planetscale/vtprotobuf | 637.49 | 7,886 | 126,808.00 | 0 | 0 | 0.77× |
| 3 | gogo/protobuf | 633.97 | 7,842 | 127,513.00 | 3,072 | 3 | 0.76× |
| 4 | cloudwego/fastpb | 440.51 | 5,449 | 183,511.00 | 0 | 0 | 0.53× |
| 5 | google.golang.org/protobuf | 155.66 | 1,926 | 519,334.00 | 130,897 | 16,364 | 0.19× |

### AllTypes Protobuf decode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf decode MB/s 排行榜](charts/alltypes_protobuf_decode.svg)

![AllTypes Protobuf decode ops/s 排行榜](charts/alltypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 703.98 | 8,708 | 114,831.00 | 133,651 | 62 | 1.00× |
| 2 | gogo/protobuf | 339.72 | 4,202 | 237,955.00 | 283,851 | 2,506 | 0.48× |
| 3 | planetscale/vtprotobuf | 324.65 | 4,016 | 249,005.00 | 288,700 | 2,506 | 0.46× |
| 4 | cloudwego/fastpb | 247.87 | 3,066 | 326,136.00 | 290,499 | 2,524 | 0.35× |
| 5 | google.golang.org/protobuf | 117.60 | 1,455 | 687,384.00 | 378,115 | 11,900 | 0.17× |

### ValueTypes Protobuf encode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf encode MB/s 排行榜](charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf encode ops/s 排行榜](charts/valuetypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 2,583.19 | 43,782,837 | 22.84 | 0 | 0 | 1.00× |
| 2 | planetscale/vtprotobuf | 2,497.88 | 42,337,003 | 23.62 | 0 | 0 | 0.97× |
| 3 | gogo/protobuf | 2,418.03 | 40,983,607 | 24.40 | 0 | 0 | 0.94× |
| 4 | cloudwego/fastpb | 836.76 | 14,182,385 | 70.51 | 0 | 0 | 0.32× |
| 5 | google.golang.org/protobuf | 463.47 | 7,855,460 | 127.30 | 0 | 0 | 0.18× |

### ValueTypes Protobuf decode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf decode MB/s 排行榜](charts/valuetypes_protobuf_decode.svg)

![ValueTypes Protobuf decode ops/s 排行榜](charts/valuetypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 2,392.54 | 40,551,500 | 24.66 | 0 | 0 | 1.00× |
| 2 | gogo/protobuf | 1,969.29 | 33,377,837 | 29.96 | 0 | 0 | 0.82× |
| 3 | planetscale/vtprotobuf | 1,953.00 | 33,101,622 | 30.21 | 0 | 0 | 0.82× |
| 4 | cloudwego/fastpb | 617.09 | 10,459,157 | 95.61 | 0 | 0 | 0.26× |
| 5 | google.golang.org/protobuf | 537.34 | 9,107,468 | 109.80 | 0 | 0 | 0.22× |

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

- **AllTypes JSON encode**：BaoHuLu 第 1（1,150.66 MB/s）。
- **AllTypes JSON decode**：第一名 simdjson (C++ v5.5.0)（1,230.27 MB/s），BaoHuLu 第 3/10（402.74 MB/s，为第一名的 0.33×）。
- **ValueTypes JSON encode**：BaoHuLu 第 1（2,287.97 MB/s）。
- **ValueTypes JSON decode**：第一名 simdjson (C++ v5.5.0)（1,415.73 MB/s），BaoHuLu 第 5/10（688.63 MB/s，为第一名的 0.49×）。
- **AllTypes Protobuf encode**：BaoHuLu 第 1（832.83 MB/s）。
- **AllTypes Protobuf decode**：BaoHuLu 第 1（703.98 MB/s）。
- **ValueTypes Protobuf encode**：BaoHuLu 第 1（2,583.19 MB/s）。
- **ValueTypes Protobuf decode**：BaoHuLu 第 1（2,392.54 MB/s）。

- **JSON encode**：没有库超过 BaoHuLu（差异 >1% 视为超过）。
- **JSON decode 超过 BaoHuLu 的库**：goccy/go-json、segmentio/encoding/json、go-faster/jx、simdjson (C++ v5.5.0)；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。
- **Protobuf encode**：没有库超过 BaoHuLu（差异 >1% 视为超过）。
- **Protobuf decode**：没有库超过 BaoHuLu（差异 >1% 视为超过）。

- **AllTypes Protobuf decode 的分配优势**：BaoHuLu 为 62 allocs/op，对比 google.golang.org/protobuf 11,900、planetscale/vtprotobuf 2,506、cloudwego/fastpb 2,524、gogo/protobuf 2,506；这来自 `Readonly*` + `Reset()` 对 map/slice 容量和 parser cache 的复用（字符串 arena 在 `Reset()` 后重建）。
- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。

完整原始结果见 [results.json](results.json)，原始 `go test` 输出见 [`raw/`](raw/)。
