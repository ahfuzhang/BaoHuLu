# BaoHuLu 序列化/反序列化性能对比报告

本报告比较 BaoHuLu 与 13 个 JSON/protobuf 库在 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode 性能，共 8 个核心维度。所有代码位于 [`test/benchmark/`](..)。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-23T14:38:40+08:00 |
| 操作系统 | Linux 6.14.0-37-generic |
| 架构 | x86_64 |
| CPU | Intel(R) Core(TM) Ultra 7 265KF (20 logical CPUs) |
| Go | go version go1.27.5 linux/amd64 (linux/amd64) |
| C++ 编译器 | Ubuntu clang version 18.1.3 (1ubuntu1) |
| CPU 绑定 | `8-19`（E-core；本机 P-core: `0-7`，E-core: `8-19`）；GOMAXPROCS=12。`go test` 测试进程与 C++ simdjson 进程都继承该 CPU 亲和性 |
| 系统负载 | loadavg（1/5/15 分钟）开始 `2.69 2.68 3.40`，结束 `3.54 3.47 3.50`；机器为多用户共享，未绑定的其它进程不受限制 |
| 调频 | governor `powersave`，EPP `balance_performance`，绑定核心最高 4.6 GHz |
| 命令 | `go test <package> -run '^$' -bench . -benchmem -benchtime=1s -count=5`；C++ simdjson 使用 `-O3 -std=c++17 -march=native -DNDEBUG -DSIMDJSON_EXCEPTIONS=0 --gcc-install-dir=/usr/lib/gcc/x86_64-linux-gnu/13` |
| 采样 | benchtime `1s`，`-count=5`；表中取中位数 |
| 复现 | `python3 scripts/bench_report.py --cpus 8-19 --reports-dir reports_linux_amd64_20261223_1429 --benchtime 1s --count 5` |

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

- **ValueTypes JSON decode**：本库 1,140.05 MB/s，BaoHuLu 688.63 MB/s，快 **1.66×**。
  - goccy/go-json 对 14 个标量字段的简单结构体走直接字节扫描/反射缓存路径，不需要像 BaoHuLu 那样先把整个 JSON 解析成 `fastjson` 的 Value/Object 缓存再第二遍 `Object.Visit` 写字段；同时该用例 0 allocs/op，固定开销更低。

### segmentio/encoding/json

- **ValueTypes JSON decode**：本库 870.87 MB/s，BaoHuLu 688.63 MB/s，快 **1.26×**。
  - segmentio/encoding/json 的手写扫描器配合反射字段缓存，可以直接把 232 字节 JSON 写入 14 个标量字段，避免 BaoHuLu 的 `fastjson` AST 构建和第二次遍历；小消息上固定开销更低。

### go-faster/jx

- **AllTypes JSON decode**：本库 490.86 MB/s，BaoHuLu 403.01 MB/s，快 **1.22×**。
  - jx 是流式低层解码器；本 benchmark 的 `internal/jxcodec` 直接按字段扫描并写入复用状态，map 清空但保留容量、字符串/字节使用可复用 arena，达到 0 allocs/op。BaoHuLu 的 `ReadonlyAllTypes.FromJSON` 仍要构建 `fastjson` AST，且每次 `Reset` 后都会释放并重建字符串 arena，加上 parser/map 相关分配约 62 allocs/op，因此在 AllTypes 解码上被 jx 超过。
- **ValueTypes JSON decode**：本库 743.83 MB/s，BaoHuLu 688.63 MB/s，快 **1.08×**。
  - ValueTypes 只有 14 个标量字段；jx 的专用扫描器不需要 AST，直接读取字段并写入复用结构体，固定开销低于 BaoHuLu 的 `fastjson` AST 构建 + `Object.Visit` 路径。

### simdjson (minio/simdjson-go + C++ simdjson)

- **AllTypes JSON decode**：本库 1,245.45 MB/s，BaoHuLu 403.01 MB/s，快 **3.09×**。
  - C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近。
- **ValueTypes JSON decode**：本库 1,426.57 MB/s，BaoHuLu 688.63 MB/s，快 **2.07×**。
  - ValueTypes 只有 232 字节；simdjson 的 SIMD 结构索引固定开销极低，DOM parse + 遍历只读取 14 个标量，不物化 Go 结构体。相比 BaoHuLu 的 `fastjson` AST 构建，simdjson 更接近“解析并读取全部值”的下限。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON encode MB/s 排行榜](charts/alltypes_json_encode.svg)

![AllTypes JSON encode ops/s 排行榜](charts/alltypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 1,144.93 | 8,928 | 112,002.00 | 0 | 0 | 1.00× |
| 2 | bytedance/sonic | 1,039.68 | 8,108 | 123,340.00 | 141,878 | 46 | 0.91× |
| 3 | mailru/easyjson | 841.00 | 6,558 | 152,478.00 | 1,188 | 13 | 0.73× |
| 4 | go-faster/jx | 494.15 | 3,853 | 259,505.00 | 0 | 0 | 0.43× |
| 5 | json-iterator/go | 455.35 | 3,551 | 281,618.00 | 151,408 | 269 | 0.40× |
| 6 | encoding/json/v2 | 338.17 | 2,637 | 379,197.00 | 132,603 | 89 | 0.30× |
| 7 | goccy/go-json | 250.31 | 1,952 | 512,305.00 | 131,543 | 2 | 0.22× |
| 8 | encoding/json | 149.40 | 1,165 | 858,303.00 | 427,853 | 3,878 | 0.13× |
| 9 | segmentio/encoding/json | 137.33 | 1,071 | 933,793.00 | 308,075 | 8,354 | 0.12× |

### AllTypes JSON decode

数据大小：128,234 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes JSON decode MB/s 排行榜](charts/alltypes_json_decode.svg)

![AllTypes JSON decode ops/s 排行榜](charts/alltypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson (C++ v5.5.0) | 1,245.45 | 9,712 | 102,962.16 | N/A | N/A | 3.09× |
| 2 | go-faster/jx | 490.86 | 3,828 | 261,244.00 | 0 | 0 | 1.22× |
| 3 | **BaoHuLu（基线）** | 403.01 | 3,143 | 318,189.00 | 182,459 | 62 | 1.00× |
| 4 | bytedance/sonic | 348.46 | 2,717 | 367,997.00 | 413,149 | 1,428 | 0.86× |
| 5 | goccy/go-json | 276.95 | 2,160 | 463,029.00 | 285,353 | 2,520 | 0.69× |
| 6 | mailru/easyjson | 253.26 | 1,975 | 506,340.00 | 271,250 | 2,506 | 0.63× |
| 7 | segmentio/encoding/json | 209.88 | 1,637 | 610,998.00 | 286,074 | 2,607 | 0.52× |
| 8 | json-iterator/go | 169.70 | 1,323 | 755,643.00 | 477,479 | 16,335 | 0.42× |
| 9 | encoding/json/v2 | 155.56 | 1,213 | 824,349.00 | 283,251 | 1,966 | 0.39× |
| 10 | encoding/json | 131.94 | 1,029 | 971,909.00 | 283,249 | 1,966 | 0.33× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 为 312.60 MB/s（不计入排名），详见 [simdjson 报告](simdjson.md)。

### ValueTypes JSON encode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON encode MB/s 排行榜](charts/valuetypes_json_encode.svg)

![ValueTypes JSON encode ops/s 排行榜](charts/valuetypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 2,290.23 | 9,871,668 | 101.30 | 0 | 0 | 1.00× |
| 2 | bytedance/sonic | 1,489.09 | 6,418,485 | 155.80 | 271 | 2 | 0.65× |
| 3 | goccy/go-json | 1,113.24 | 4,798,464 | 208.40 | 240 | 1 | 0.49× |
| 4 | segmentio/encoding/json | 1,086.14 | 4,681,648 | 213.60 | 240 | 1 | 0.47× |
| 5 | mailru/easyjson | 820.66 | 3,537,319 | 282.70 | 576 | 3 | 0.36× |
| 6 | go-faster/jx | 628.39 | 2,708,559 | 369.20 | 0 | 0 | 0.27× |
| 7 | json-iterator/go | 498.28 | 2,147,766 | 465.60 | 240 | 1 | 0.22× |
| 8 | encoding/json | 425.22 | 1,832,845 | 545.60 | 352 | 2 | 0.19× |
| 9 | encoding/json/v2 | 384.17 | 1,655,903 | 603.90 | 352 | 2 | 0.17× |

### ValueTypes JSON decode

数据大小：232 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes JSON decode MB/s 排行榜](charts/valuetypes_json_decode.svg)

![ValueTypes JSON decode ops/s 排行榜](charts/valuetypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson (C++ v5.5.0) | 1,426.57 | 6,149,003 | 162.63 | N/A | N/A | 2.07× |
| 2 | goccy/go-json | 1,140.05 | 4,914,005 | 203.50 | 0 | 0 | 1.66× |
| 3 | segmentio/encoding/json | 870.87 | 3,753,754 | 266.40 | 0 | 0 | 1.26× |
| 4 | go-faster/jx | 743.83 | 3,206,156 | 311.90 | 0 | 0 | 1.08× |
| 5 | **BaoHuLu（基线）** | 688.63 | 2,968,240 | 336.90 | 0 | 0 | 1.00× |
| 6 | bytedance/sonic | 650.77 | 2,805,049 | 356.50 | 279 | 2 | 0.95× |
| 7 | mailru/easyjson | 513.50 | 2,213,369 | 451.80 | 0 | 0 | 0.75× |
| 8 | json-iterator/go | 281.96 | 1,215,362 | 822.80 | 208 | 14 | 0.41× |
| 9 | encoding/json/v2 | 271.63 | 1,170,823 | 854.10 | 0 | 0 | 0.39× |
| 10 | encoding/json | 203.51 | 877,193 | 1,140.00 | 0 | 0 | 0.30× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 为 275.76 MB/s（不计入排名），详见 [simdjson 报告](simdjson.md)。

### AllTypes Protobuf encode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf encode MB/s 排行榜](charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf encode ops/s 排行榜](charts/alltypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 834.57 | 10,324 | 96,863.00 | 0 | 0 | 1.00× |
| 2 | planetscale/vtprotobuf | 637.13 | 7,881 | 126,880.00 | 0 | 0 | 0.76× |
| 3 | gogo/protobuf | 633.89 | 7,841 | 127,529.00 | 3,072 | 3 | 0.76× |
| 4 | cloudwego/fastpb | 440.20 | 5,445 | 183,643.00 | 0 | 0 | 0.53× |
| 5 | google.golang.org/protobuf | 156.03 | 1,930 | 518,101.00 | 130,897 | 16,364 | 0.19× |

### AllTypes Protobuf decode

数据大小：80,839 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![AllTypes Protobuf decode MB/s 排行榜](charts/alltypes_protobuf_decode.svg)

![AllTypes Protobuf decode ops/s 排行榜](charts/alltypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 702.49 | 8,690 | 115,075.00 | 133,651 | 62 | 1.00× |
| 2 | gogo/protobuf | 340.41 | 4,211 | 237,473.00 | 283,851 | 2,506 | 0.48× |
| 3 | planetscale/vtprotobuf | 338.80 | 4,191 | 238,603.00 | 288,699 | 2,506 | 0.48× |
| 4 | cloudwego/fastpb | 244.40 | 3,023 | 330,768.00 | 290,500 | 2,524 | 0.35× |
| 5 | google.golang.org/protobuf | 117.53 | 1,454 | 687,805.00 | 378,115 | 11,900 | 0.17× |

### ValueTypes Protobuf encode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf encode MB/s 排行榜](charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf encode ops/s 排行榜](charts/valuetypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 2,584.32 | 43,802,015 | 22.83 | 0 | 0 | 1.00× |
| 2 | planetscale/vtprotobuf | 2,497.88 | 42,337,003 | 23.62 | 0 | 0 | 0.97× |
| 3 | gogo/protobuf | 2,424.99 | 41,101,521 | 24.33 | 0 | 0 | 0.94× |
| 4 | cloudwego/fastpb | 838.43 | 14,210,601 | 70.37 | 0 | 0 | 0.32× |
| 5 | google.golang.org/protobuf | 459.86 | 7,794,232 | 128.30 | 0 | 0 | 0.18× |

### ValueTypes Protobuf decode

数据大小：59 bytes。柱图（上：每秒处理字节数 MB/s；下：每秒处理次数 ops/s）：

![ValueTypes Protobuf decode MB/s 排行榜](charts/valuetypes_protobuf_decode.svg)

![ValueTypes Protobuf decode ops/s 排行榜](charts/valuetypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 2,380.95 | 40,355,125 | 24.78 | 0 | 0 | 1.00× |
| 2 | gogo/protobuf | 1,938.88 | 32,862,307 | 30.43 | 0 | 0 | 0.81× |
| 3 | planetscale/vtprotobuf | 1,926.85 | 32,658,393 | 30.62 | 0 | 0 | 0.81× |
| 4 | cloudwego/fastpb | 617.22 | 10,461,345 | 95.59 | 0 | 0 | 0.26× |
| 5 | google.golang.org/protobuf | 543.28 | 9,208,103 | 108.60 | 0 | 0 | 0.23× |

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

- **AllTypes JSON encode**：BaoHuLu 第 1（1,144.93 MB/s）。
- **AllTypes JSON decode**：第一名 simdjson (C++ v5.5.0)（1,245.45 MB/s），BaoHuLu 第 3/10（403.01 MB/s，为第一名的 0.32×）。
- **ValueTypes JSON encode**：BaoHuLu 第 1（2,290.23 MB/s）。
- **ValueTypes JSON decode**：第一名 simdjson (C++ v5.5.0)（1,426.57 MB/s），BaoHuLu 第 5/10（688.63 MB/s，为第一名的 0.48×）。
- **AllTypes Protobuf encode**：BaoHuLu 第 1（834.57 MB/s）。
- **AllTypes Protobuf decode**：BaoHuLu 第 1（702.49 MB/s）。
- **ValueTypes Protobuf encode**：BaoHuLu 第 1（2,584.32 MB/s）。
- **ValueTypes Protobuf decode**：BaoHuLu 第 1（2,380.95 MB/s）。

- **JSON encode**：没有库超过 BaoHuLu（差异 >1% 视为超过）。
- **JSON decode 超过 BaoHuLu 的库**：goccy/go-json、segmentio/encoding/json、go-faster/jx、simdjson (C++ v5.5.0)；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。
- **Protobuf encode**：没有库超过 BaoHuLu（差异 >1% 视为超过）。
- **Protobuf decode**：没有库超过 BaoHuLu（差异 >1% 视为超过）。

- **AllTypes Protobuf decode 的分配优势**：BaoHuLu 为 62 allocs/op，对比 google.golang.org/protobuf 11,900、planetscale/vtprotobuf 2,506、cloudwego/fastpb 2,524、gogo/protobuf 2,506；这来自 `Readonly*` + `Reset()` 对 map/slice 容量和 parser cache 的复用（字符串 arena 在 `Reset()` 后重建）。
- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。

完整原始结果见 [results.json](results.json)，原始 `go test` 输出见 [`raw/`](raw/)。
