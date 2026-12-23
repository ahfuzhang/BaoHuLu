# BaoHuLu 序列化/反序列化性能对比报告

本报告比较 BaoHuLu 与 13 个 JSON/protobuf 库在 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode 性能，共 8 个核心维度。所有代码位于 [`test/benchmark/`](../..)。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-23T13:42:29+08:00 |
| 操作系统 | Linux 6.14.0-37-generic |
| 架构 | x86_64 |
| CPU | Intel(R) Core(TM) Ultra 7 265KF (20 logical CPUs) |
| Go | go version go1.27.5 linux/amd64 (linux/amd64) |
| C++ 编译器 | Ubuntu clang version 18.1.3 (1ubuntu1) |
| CPU 绑定 | `8-19`（E-core；本机 P-core: `0-7`，E-core: `8-19`）；GOMAXPROCS=12。`go test` 测试进程与 C++ simdjson 进程都继承该 CPU 亲和性 |
| 调频 | governor `powersave`，EPP `balance_performance`，绑定核心最高 4.6 GHz |
| 命令 | `go test <package> -run '^$' -bench . -benchmem -benchtime=1s -count=5`；C++ simdjson 使用 `-O3 -std=c++17 -march=native -DNDEBUG -DSIMDJSON_EXCEPTIONS=0 --gcc-install-dir=/usr/lib/gcc/x86_64-linux-gnu/13` |
| 采样 | benchtime `1s`，`-count=5`；表中取中位数 |
| 复现 | `python3 scripts/bench_report.py --cpus 8-19 --reports-dir reports/linux_amd64 --benchtime 1s --count 5` |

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

- **ValueTypes JSON decode**：本库 1,142.29 MB/s，BaoHuLu 686.80 MB/s，快 **1.66×**。
  - goccy/go-json 对 14 个标量字段的简单结构体走直接字节扫描/反射缓存路径，不需要像 BaoHuLu 那样先把整个 JSON 解析成 `fastjson` 的 Value/Object 缓存再第二遍 `Object.Visit` 写字段；同时该用例 0 allocs/op，固定开销更低。

### segmentio/encoding/json

- **ValueTypes JSON decode**：本库 871.53 MB/s，BaoHuLu 686.80 MB/s，快 **1.27×**。
  - segmentio/encoding/json 的手写扫描器配合反射字段缓存，可以直接把 232 字节 JSON 写入 14 个标量字段，避免 BaoHuLu 的 `fastjson` AST 构建和第二次遍历；小消息上固定开销更低。

### go-faster/jx

- **AllTypes JSON decode**：本库 460.27 MB/s，BaoHuLu 409.13 MB/s，快 **1.12×**。
  - jx 是流式低层解码器；本 benchmark 的 `internal/jxcodec` 直接按字段扫描并写入复用状态，map 清空但保留容量、字符串/字节使用可复用 arena，达到 0 allocs/op。BaoHuLu 的 `ReadonlyAllTypes.FromJSON` 仍要构建 `fastjson` AST，且每次 `Reset` 后都会释放并重建字符串 arena，加上 parser/map 相关分配约 62 allocs/op，因此在 AllTypes 解码上被 jx 超过。
- **ValueTypes JSON decode**：本库 748.15 MB/s，BaoHuLu 686.80 MB/s，快 **1.09×**。
  - ValueTypes 只有 14 个标量字段；jx 的专用扫描器不需要 AST，直接读取字段并写入复用结构体，固定开销低于 BaoHuLu 的 `fastjson` AST 构建 + `Object.Visit` 路径。

### planetscale/vtprotobuf

- **ValueTypes Protobuf encode**：本库 2,497.88 MB/s，BaoHuLu 2,143.12 MB/s，快 **1.17×**。
  - vtprotobuf 的 backward-fill 生成代码对 fixed32/fixed64/float/double 使用 `binary.LittleEndian.PutUint32/PutUint64`（amd64 上编译为单条 MOV），并对 varint 使用紧凑的内联循环；BaoHuLu 的 `ToProtobufVT` 对 fixed 字段逐字节移位写入，且保留更多通用安全/兼容分支。两者都包含 size 计算并复用 buffer，但 59 字节的纯标量消息只有 14 个字段，指令差异在单次调用中占比很高（amd64 E-core 上差距约 1.17×，小于 M5 上的 1.45×）。
- **ValueTypes Protobuf decode**：本库 1,927.47 MB/s，BaoHuLu 1,159.59 MB/s，快 **1.66×**。
  - vtprotobuf 的 `UnmarshalVT` 生成一个直接按字段号分派的 switch，fixed 字段直接使用 `binary.LittleEndian.Uint64/Uint32`，每字段只做必要边界检查；BaoHuLu 的 `FromProtobuf` 通过 `utils.ConsumeTag`/`utils.Read*` 辅助函数逐字段解析，并额外支持 wire type 兼容分支和统一的安全检查。对 14 个标量字段的小消息，这些通用逻辑带来额外开销；在 AllTypes 上，BaoHuLu 的 `Readonly*` + `Reset()` 复用（map/slice 容量与 parser cache）则反过来使它大幅领先。

### gogo/protobuf

- **ValueTypes Protobuf encode**：本库 2,425.99 MB/s，BaoHuLu 2,143.12 MB/s，快 **1.13×**。
  - gogo 生成的 backward-fill 编码器同样使用 `binary.LittleEndian` 写 fixed 字段，并生成直接、无反射的 varint 编码；它和 vtprotobuf 一样比 BaoHuLu 的逐字节 fixed 字段写入更紧凑。两者都包含 size 计算并复用 buffer，纯标量消息的指令差异占主导。
- **ValueTypes Protobuf decode**：本库 1,936.97 MB/s，BaoHuLu 1,159.59 MB/s，快 **1.67×**。
  - gogo 的 `Unmarshal` 生成单个字段号 switch，直接读取 fixed/varint 字段，避免 BaoHuLu `FromProtobuf` 中辅助函数调用和 wire type 兼容分支带来的固定开销。

### simdjson (minio/simdjson-go + C++ simdjson)

- **AllTypes JSON decode**：本库 1,226.25 MB/s，BaoHuLu 409.13 MB/s，快 **3.00×**。
  - C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近。
- **ValueTypes JSON decode**：本库 1,415.91 MB/s，BaoHuLu 686.80 MB/s，快 **2.06×**。
  - ValueTypes 只有 232 字节；simdjson 的 SIMD 结构索引固定开销极低，DOM parse + 遍历只读取 14 个标量，不物化 Go 结构体。相比 BaoHuLu 的 `fastjson` AST 构建，simdjson 更接近“解析并读取全部值”的下限。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

数据大小：128,234 bytes。柱图：

![AllTypes JSON encode 排行榜](charts/alltypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 1,134.35 | 8,846 | 113,046.00 | 0 | 0 | 1.00× |
| 2 | bytedance/sonic | 1,034.65 | 8,068 | 123,939.00 | 141,463 | 46 | 0.91× |
| 3 | mailru/easyjson | 842.61 | 6,571 | 152,187.00 | 1,188 | 13 | 0.74× |
| 4 | go-faster/jx | 494.43 | 3,856 | 259,358.00 | 0 | 0 | 0.44× |
| 5 | json-iterator/go | 459.35 | 3,582 | 279,163.00 | 151,411 | 269 | 0.40× |
| 6 | encoding/json/v2 | 336.74 | 2,626 | 380,806.00 | 132,603 | 89 | 0.30× |
| 7 | goccy/go-json | 262.77 | 2,049 | 488,005.00 | 131,742 | 2 | 0.23× |
| 8 | encoding/json | 149.98 | 1,170 | 854,979.00 | 427,845 | 3,878 | 0.13× |
| 9 | segmentio/encoding/json | 136.52 | 1,065 | 939,297.00 | 308,476 | 8,354 | 0.12× |

### AllTypes JSON decode

数据大小：128,234 bytes。柱图：

![AllTypes JSON decode 排行榜](charts/alltypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson (C++ v5.5.0) | 1,226.25 | 9,563 | 104,574.47 | N/A | N/A | 3.00× |
| 2 | go-faster/jx | 460.27 | 3,589 | 278,609.00 | 0 | 0 | 1.12× |
| 3 | **BaoHuLu（基线）** | 409.13 | 3,191 | 313,430.00 | 182,425 | 62 | 1.00× |
| 4 | bytedance/sonic | 349.06 | 2,722 | 367,370.00 | 413,442 | 1,428 | 0.85× |
| 5 | goccy/go-json | 274.80 | 2,143 | 466,652.00 | 285,320 | 2,520 | 0.67× |
| 6 | mailru/easyjson | 252.39 | 1,968 | 508,077.00 | 271,250 | 2,506 | 0.62× |
| 7 | segmentio/encoding/json | 208.85 | 1,629 | 614,000.00 | 286,074 | 2,607 | 0.51× |
| 8 | json-iterator/go | 170.81 | 1,332 | 750,734.00 | 477,478 | 16,335 | 0.42× |
| 9 | encoding/json/v2 | 156.69 | 1,222 | 818,386.00 | 283,251 | 1,966 | 0.38× |
| 10 | encoding/json | 134.70 | 1,050 | 951,992.00 | 283,252 | 1,966 | 0.33× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 为 312.63 MB/s（不计入排名），详见 [simdjson 报告](simdjson.md)。

### ValueTypes JSON encode

数据大小：232 bytes。柱图：

![ValueTypes JSON encode 排行榜](charts/valuetypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 2,299.31 | 9,910,803 | 100.90 | 0 | 0 | 1.00× |
| 2 | bytedance/sonic | 1,486.23 | 6,406,150 | 156.10 | 270 | 2 | 0.65× |
| 3 | goccy/go-json | 1,104.76 | 4,761,905 | 210.00 | 240 | 1 | 0.48× |
| 4 | segmentio/encoding/json | 1,076.57 | 4,640,371 | 215.50 | 240 | 1 | 0.47× |
| 5 | mailru/easyjson | 822.11 | 3,543,586 | 282.20 | 576 | 3 | 0.36× |
| 6 | go-faster/jx | 628.39 | 2,708,559 | 369.20 | 0 | 0 | 0.27× |
| 7 | json-iterator/go | 499.25 | 2,151,926 | 464.70 | 240 | 1 | 0.22× |
| 8 | encoding/json | 422.36 | 1,820,499 | 549.30 | 352 | 2 | 0.18× |
| 9 | encoding/json/v2 | 384.62 | 1,657,825 | 603.20 | 352 | 2 | 0.17× |

### ValueTypes JSON decode

数据大小：232 bytes。柱图：

![ValueTypes JSON decode 排行榜](charts/valuetypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson (C++ v5.5.0) | 1,415.91 | 6,103,069 | 163.85 | N/A | N/A | 2.06× |
| 2 | goccy/go-json | 1,142.29 | 4,923,683 | 203.10 | 0 | 0 | 1.66× |
| 3 | segmentio/encoding/json | 871.53 | 3,756,574 | 266.20 | 0 | 0 | 1.27× |
| 4 | go-faster/jx | 748.15 | 3,224,766 | 310.10 | 0 | 0 | 1.09× |
| 5 | **BaoHuLu（基线）** | 686.80 | 2,960,332 | 337.80 | 0 | 0 | 1.00× |
| 6 | bytedance/sonic | 670.71 | 2,891,009 | 345.90 | 280 | 2 | 0.98× |
| 7 | mailru/easyjson | 513.39 | 2,212,879 | 451.90 | 0 | 0 | 0.75× |
| 8 | json-iterator/go | 279.59 | 1,205,110 | 829.80 | 208 | 14 | 0.41× |
| 9 | encoding/json/v2 | 272.14 | 1,173,021 | 852.50 | 0 | 0 | 0.40× |
| 10 | encoding/json | 224.59 | 968,054 | 1,033.00 | 0 | 0 | 0.33× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 为 276.03 MB/s（不计入排名），详见 [simdjson 报告](simdjson.md)。

### AllTypes Protobuf encode

数据大小：80,839 bytes。柱图：

![AllTypes Protobuf encode 排行榜](charts/alltypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 824.28 | 10,197 | 98,072.00 | 0 | 0 | 1.00× |
| 2 | planetscale/vtprotobuf | 638.92 | 7,904 | 126,525.00 | 0 | 0 | 0.78× |
| 3 | gogo/protobuf | 634.29 | 7,846 | 127,448.00 | 3,072 | 3 | 0.77× |
| 4 | cloudwego/fastpb | 439.89 | 5,442 | 183,769.00 | 0 | 0 | 0.53× |
| 5 | google.golang.org/protobuf | 155.89 | 1,928 | 518,549.00 | 130,897 | 16,364 | 0.19× |

### AllTypes Protobuf decode

数据大小：80,839 bytes。柱图：

![AllTypes Protobuf decode 排行榜](charts/alltypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 598.44 | 7,403 | 135,084.00 | 133,652 | 62 | 1.00× |
| 2 | planetscale/vtprotobuf | 335.35 | 4,148 | 241,057.00 | 288,698 | 2,506 | 0.56× |
| 3 | gogo/protobuf | 331.37 | 4,099 | 243,955.00 | 283,851 | 2,506 | 0.55× |
| 4 | cloudwego/fastpb | 245.27 | 3,034 | 329,588.00 | 290,501 | 2,524 | 0.41× |
| 5 | google.golang.org/protobuf | 116.09 | 1,436 | 696,347.00 | 378,115 | 11,900 | 0.19× |

### ValueTypes Protobuf encode

数据大小：59 bytes。柱图：

![ValueTypes Protobuf encode 排行榜](charts/valuetypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | planetscale/vtprotobuf | 2,497.88 | 42,337,003 | 23.62 | 0 | 0 | 1.17× |
| 2 | gogo/protobuf | 2,425.99 | 41,118,421 | 24.32 | 0 | 0 | 1.13× |
| 3 | **BaoHuLu（基线）** | 2,143.12 | 36,324,010 | 27.53 | 0 | 0 | 1.00× |
| 4 | cloudwego/fastpb | 838.19 | 14,206,563 | 70.39 | 0 | 0 | 0.39× |
| 5 | google.golang.org/protobuf | 459.86 | 7,794,232 | 128.30 | 0 | 0 | 0.21× |

### ValueTypes Protobuf decode

数据大小：59 bytes。柱图：

![ValueTypes Protobuf decode 排行榜](charts/valuetypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | gogo/protobuf | 1,936.97 | 32,829,941 | 30.46 | 0 | 0 | 1.67× |
| 2 | planetscale/vtprotobuf | 1,927.47 | 32,669,062 | 30.61 | 0 | 0 | 1.66× |
| 3 | **BaoHuLu（基线）** | 1,159.59 | 19,654,088 | 50.88 | 0 | 0 | 1.00× |
| 4 | cloudwego/fastpb | 617.41 | 10,464,630 | 95.56 | 0 | 0 | 0.53× |
| 5 | google.golang.org/protobuf | 542.78 | 9,199,632 | 108.70 | 0 | 0 | 0.47× |

## 各库报告

| 库 | 版本 | 报告 | 主要特点 |
|---|---|---|---|
| BaoHuLu | local workspace (branch feat/benchmark-compare) | [baohulu.md](baohulu.md) | 生成代码：`ToJSON` / `FromJSON` / `ToProtobuf` / `FromProtobuf`，配合 `Readonly*` + `Reset()` 复用状态 |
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

- **AllTypes JSON encode**：BaoHuLu 第 1（1,134.35 MB/s）。
- **AllTypes JSON decode**：第一名 simdjson (C++ v5.5.0)（1,226.25 MB/s），BaoHuLu 第 3/10（409.13 MB/s，为第一名的 0.33×）。
- **ValueTypes JSON encode**：BaoHuLu 第 1（2,299.31 MB/s）。
- **ValueTypes JSON decode**：第一名 simdjson (C++ v5.5.0)（1,415.91 MB/s），BaoHuLu 第 5/10（686.80 MB/s，为第一名的 0.49×）。
- **AllTypes Protobuf encode**：BaoHuLu 第 1（824.28 MB/s）。
- **AllTypes Protobuf decode**：BaoHuLu 第 1（598.44 MB/s）。
- **ValueTypes Protobuf encode**：第一名 planetscale/vtprotobuf（2,497.88 MB/s），BaoHuLu 第 3/5（2,143.12 MB/s，为第一名的 0.86×）。
- **ValueTypes Protobuf decode**：第一名 gogo/protobuf（1,936.97 MB/s），BaoHuLu 第 3/5（1,159.59 MB/s，为第一名的 0.60×）。

- **JSON encode**：没有库超过 BaoHuLu（差异 >1% 视为超过）。
- **JSON decode 超过 BaoHuLu 的库**：goccy/go-json、segmentio/encoding/json、go-faster/jx、simdjson (C++ v5.5.0)；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。
- **Protobuf encode 超过 BaoHuLu 的库**：planetscale/vtprotobuf、gogo/protobuf；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。
- **Protobuf decode 超过 BaoHuLu 的库**：planetscale/vtprotobuf、gogo/protobuf；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。

- **AllTypes Protobuf decode 的分配优势**：BaoHuLu 为 62 allocs/op，对比 google.golang.org/protobuf 11,900、planetscale/vtprotobuf 2,506、cloudwego/fastpb 2,524、gogo/protobuf 2,506；这来自 `Readonly*` + `Reset()` 对 map/slice 容量和 parser cache 的复用（字符串 arena 在 `Reset()` 后重建）。
- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。

完整原始结果见 [results.json](results.json)，原始 `go test` 输出见 [`raw/`](raw/)。
