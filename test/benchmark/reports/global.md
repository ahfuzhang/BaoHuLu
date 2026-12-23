# BaoHuLu 序列化/反序列化性能对比报告

本报告比较 BaoHuLu 与 13 个 JSON/protobuf 库在 `AllTypes`、`ValueTypes` 两种消息上的 JSON/protobuf encode/decode 性能，共 8 个核心维度。所有代码位于 [`test/benchmark/`](..)。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-23T11:38:07+08:00 |
| 操作系统 | Darwin 27.2.0 |
| 架构 | arm64 |
| CPU | Apple M5 Ultra (36 logical CPUs) |
| Go | go version go1.27.5 darwin/arm64 (darwin/arm64) |
| C++ 编译器 | Apple clang version 21.0.0 (clang-2100.4.1.1) |
| 命令 | `go test <package> -run '^$' -bench . -benchmem -benchtime=1s -count=3`；C++ simdjson 使用 `-O3 -std=c++17 -march=native -DNDEBUG -DSIMDJSON_EXCEPTIONS=0` |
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
- map 迭代顺序不确定，但所有编码器的 protobuf/JSON 字节长度一致（除上面 24 字节转义差异），语义一致性由各包测试验证。
- `simdjson` 的 Go 包只支持 amd64 AVX2+CLMUL，本机 arm64 上跳过；C++ simdjson v5.5.0 在同一台机器上运行。全局榜单使用 DOM parse + 全量遍历作为主指标（最接近 decode 全部字段），on-demand 和 parse-only 放在附录；它不物化 Go struct。

## 超过 BaoHuLu 的库及原因

### bytedance/sonic

- **AllTypes JSON decode**：本库 586.89 MB/s，BaoHuLu 575.42 MB/s，快 **1.02×**。
  - bytedance/sonic v1.16.0 在 arm64 上启用了原生汇编/优化 decoder（Go 1.20+），对字符串扫描、字段匹配和常见标量/集合类型直接写入目标结构体，不需要像 BaoHuLu 的 `fastjson` 路径那样先构建完整 AST 再第二次访问字段。虽然 sonic 仍为 map/slice 分配较多内存（约 1,105 allocs/op，而 BaoHuLu 约 62 allocs/op），但解析阶段本身更快，因此 AllTypes JSON decode 略快约 2%；BaoHuLu 在 JSON encode 和内存复用上仍明显占优。

### goccy/go-json

- **ValueTypes JSON decode**：本库 1,723.63 MB/s，BaoHuLu 898.53 MB/s，快 **1.92×**。
  - goccy/go-json 对 14 个标量字段的简单结构体走直接字节扫描/反射缓存路径，不需要像 BaoHuLu 那样先把整个 JSON 解析成 `fastjson` 的 Value/Object 缓存再第二遍 `Object.Visit` 写字段；同时该用例 0 allocs/op，固定开销更低。

### segmentio/encoding/json

- **ValueTypes JSON decode**：本库 1,175.87 MB/s，BaoHuLu 898.53 MB/s，快 **1.31×**。
  - segmentio/encoding/json 的手写扫描器配合反射字段缓存，可以直接把 232 字节 JSON 写入 14 个标量字段，避免 BaoHuLu 的 `fastjson` AST 构建和第二次遍历；小消息上固定开销更低。

### go-faster/jx

- **AllTypes JSON decode**：本库 688.26 MB/s，BaoHuLu 575.42 MB/s，快 **1.20×**。
  - jx 是流式低层解码器；本 benchmark 的 `internal/jxcodec` 直接按字段扫描并写入复用状态，map 清空但保留容量、字符串/字节使用可复用 arena，达到 0 allocs/op。BaoHuLu 的 `ReadonlyAllTypes.FromJSON` 仍要构建 `fastjson` AST，且每次 `Reset` 后都会释放并重建字符串 arena，加上 parser/map 相关分配约 62 allocs/op，因此在 AllTypes 解码上被 jx 超过。
- **ValueTypes JSON decode**：本库 1,040.83 MB/s，BaoHuLu 898.53 MB/s，快 **1.16×**。
  - ValueTypes 只有 14 个标量字段；jx 的专用扫描器不需要 AST，直接读取字段并写入复用结构体，固定开销低于 BaoHuLu 的 `fastjson` AST 构建 + `Object.Visit` 路径。

### planetscale/vtprotobuf

- **ValueTypes Protobuf encode**：本库 4,904.41 MB/s，BaoHuLu 3,375.29 MB/s，快 **1.45×**。
  - vtprotobuf 的 backward-fill 生成代码对 fixed32/fixed64/float/double 使用 `binary.LittleEndian.PutUint32/PutUint64`（arm64 上可降为单条 store），并对 varint 使用紧凑的内联循环；BaoHuLu 的 `ToProtobufVT` 对 fixed 字段逐字节移位写入，且保留更多通用安全/兼容分支。两者都包含 size 计算并复用 buffer，但 59 字节的纯标量消息只有 14 个字段，指令差异在单次调用中占比很高。
- **ValueTypes Protobuf decode**：本库 3,257.87 MB/s，BaoHuLu 1,824.37 MB/s，快 **1.79×**。
  - vtprotobuf 的 `UnmarshalVT` 生成一个直接按字段号分派的 switch，fixed 字段直接使用 `binary.LittleEndian.Uint64/Uint32`，每字段只做必要边界检查；BaoHuLu 的 `FromProtobuf` 通过 `utils.ConsumeTag`/`utils.Read*` 辅助函数逐字段解析，并额外支持 wire type 兼容分支和统一的安全检查。对 14 个标量字段的小消息，这些通用逻辑带来额外开销；在 AllTypes 上，BaoHuLu 的 `Readonly*` + `Reset()` 复用（map/slice 容量与 parser cache）则反过来使它大幅领先。

### gogo/protobuf

- **ValueTypes Protobuf encode**：本库 4,844.01 MB/s，BaoHuLu 3,375.29 MB/s，快 **1.44×**。
  - gogo 生成的 backward-fill 编码器同样使用 `binary.LittleEndian` 写 fixed 字段，并生成直接、无反射的 varint 编码；它和 vtprotobuf 一样比 BaoHuLu 的逐字节 fixed 字段写入更紧凑。两者都包含 size 计算并复用 buffer，纯标量消息的指令差异占主导。
- **ValueTypes Protobuf decode**：本库 3,268.70 MB/s，BaoHuLu 1,824.37 MB/s，快 **1.79×**。
  - gogo 的 `Unmarshal` 生成单个字段号 switch，直接读取 fixed/varint 字段，避免 BaoHuLu `FromProtobuf` 中辅助函数调用和 wire type 兼容分支带来的固定开销。

### simdjson (minio/simdjson-go + C++ simdjson)

- **AllTypes JSON decode**：本库 1,805.82 MB/s，BaoHuLu 575.42 MB/s，快 **3.14×**。
  - C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近（ValueTypes 上 on-demand 更快）。
- **ValueTypes JSON decode**：本库 2,127.46 MB/s，BaoHuLu 898.53 MB/s，快 **2.37×**。
  - ValueTypes 只有 232 字节；simdjson 的 SIMD 结构索引固定开销极低，DOM parse + 遍历只读取 14 个标量，不物化 Go 结构体。相比 BaoHuLu 的 `fastjson` AST 构建，simdjson 更接近“解析并读取全部值”的下限。

## 8 个维度的排行榜与柱图

### AllTypes JSON encode

数据大小：128,234 bytes。柱图：

![AllTypes JSON encode 排行榜](charts/alltypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 1,538.96 | 12,001 | 83,325.00 | 0 | 0 | 1.00× |
| 2 | mailru/easyjson | 1,143.15 | 8,915 | 112,176.00 | 1,215 | 13 | 0.74× |
| 3 | go-faster/jx | 754.60 | 5,885 | 169,937.00 | 0 | 0 | 0.49× |
| 4 | bytedance/sonic | 602.74 | 4,700 | 212,751.00 | 144,423 | 46 | 0.39× |
| 5 | encoding/json/v2 | 515.08 | 4,017 | 248,959.00 | 135,708 | 89 | 0.33× |
| 6 | json-iterator/go | 430.84 | 3,360 | 297,634.00 | 154,837 | 269 | 0.28× |
| 7 | goccy/go-json | 394.06 | 3,073 | 325,418.00 | 136,149 | 2 | 0.26× |
| 8 | encoding/json | 217.37 | 1,695 | 589,937.00 | 440,219 | 3,879 | 0.14× |
| 9 | segmentio/encoding/json | 211.40 | 1,649 | 606,581.00 | 313,071 | 8,354 | 0.14× |

### AllTypes JSON decode

数据大小：128,234 bytes。柱图：

![AllTypes JSON decode 排行榜](charts/alltypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson (C++ v5.5.0) | 1,805.82 | 14,082 | 71,011.42 | N/A | N/A | 3.14× |
| 2 | go-faster/jx | 688.26 | 5,367 | 186,316.00 | 0 | 0 | 1.20× |
| 3 | bytedance/sonic | 586.89 | 4,577 | 218,497.00 | 332,685 | 1,105 | 1.02× |
| 4 | **BaoHuLu（基线）** | 575.42 | 4,487 | 222,853.00 | 182,090 | 62 | 1.00× |
| 5 | goccy/go-json | 422.28 | 3,293 | 303,674.00 | 294,106 | 2,521 | 0.73× |
| 6 | mailru/easyjson | 359.47 | 2,803 | 356,728.00 | 271,250 | 2,506 | 0.62× |
| 7 | segmentio/encoding/json | 296.61 | 2,313 | 432,333.00 | 286,074 | 2,607 | 0.52× |
| 8 | json-iterator/go | 263.07 | 2,051 | 487,449.00 | 478,100 | 16,335 | 0.46× |
| 9 | encoding/json/v2 | 236.71 | 1,846 | 541,733.00 | 283,602 | 1,966 | 0.41× |
| 10 | encoding/json | 196.42 | 1,532 | 652,864.00 | 283,605 | 1,966 | 0.34× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### ValueTypes JSON encode

数据大小：232 bytes。柱图：

![ValueTypes JSON encode 排行榜](charts/valuetypes_json_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 2,604.40 | 11,225,864 | 89.08 | 0 | 0 | 1.00× |
| 2 | goccy/go-json | 1,946.31 | 8,389,262 | 119.20 | 240 | 1 | 0.75× |
| 3 | segmentio/encoding/json | 1,448.19 | 6,242,197 | 160.20 | 240 | 1 | 0.56× |
| 4 | mailru/easyjson | 1,065.69 | 4,593,477 | 217.70 | 576 | 3 | 0.41× |
| 5 | go-faster/jx | 967.07 | 4,168,404 | 239.90 | 0 | 0 | 0.37× |
| 6 | bytedance/sonic | 816.04 | 3,517,411 | 284.30 | 263 | 2 | 0.31× |
| 7 | encoding/json/v2 | 592.44 | 2,553,626 | 391.60 | 352 | 2 | 0.23× |
| 8 | encoding/json | 582.62 | 2,511,301 | 398.20 | 352 | 2 | 0.22× |
| 9 | json-iterator/go | 348.98 | 1,504,212 | 664.80 | 240 | 1 | 0.13× |

### ValueTypes JSON decode

数据大小：232 bytes。柱图：

![ValueTypes JSON decode 排行榜](charts/valuetypes_json_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | simdjson (C++ v5.5.0) | 2,127.46 | 9,170,105 | 109.05 | N/A | N/A | 2.37× |
| 2 | goccy/go-json | 1,723.63 | 7,429,421 | 134.60 | 0 | 0 | 1.92× |
| 3 | segmentio/encoding/json | 1,175.87 | 5,068,424 | 197.30 | 0 | 0 | 1.31× |
| 4 | go-faster/jx | 1,040.83 | 4,486,317 | 222.90 | 0 | 0 | 1.16× |
| 5 | **BaoHuLu（基线）** | 898.53 | 3,872,967 | 258.20 | 0 | 0 | 1.00× |
| 6 | mailru/easyjson | 699.64 | 3,015,682 | 331.60 | 0 | 0 | 0.78× |
| 7 | bytedance/sonic | 600.10 | 2,586,653 | 386.60 | 425 | 3 | 0.67× |
| 8 | json-iterator/go | 427.26 | 1,841,621 | 543.00 | 208 | 14 | 0.48× |
| 9 | encoding/json/v2 | 397.74 | 1,714,384 | 583.30 | 0 | 0 | 0.44× |
| 10 | encoding/json | 336.82 | 1,451,800 | 688.80 | 0 | 0 | 0.37× |

> `simdjson` 行为 C++ v5.5.0 的 DOM parse + 全量遍历；`minio/simdjson-go v0.4.5` 在 arm64 上跳过，详见 [simdjson 报告](simdjson.md)。

### AllTypes Protobuf encode

数据大小：80,839 bytes。柱图：

![AllTypes Protobuf encode 排行榜](charts/alltypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 1,233.83 | 15,263 | 65,519.00 | 0 | 0 | 1.00× |
| 2 | planetscale/vtprotobuf | 1,089.34 | 13,475 | 74,209.00 | 0 | 0 | 0.88× |
| 3 | gogo/protobuf | 1,054.61 | 13,046 | 76,653.00 | 3,072 | 3 | 0.85× |
| 4 | cloudwego/fastpb | 721.02 | 8,919 | 112,118.00 | 0 | 0 | 0.58× |
| 5 | google.golang.org/protobuf | 254.47 | 3,148 | 317,677.00 | 130,898 | 16,364 | 0.21× |

### AllTypes Protobuf decode

数据大小：80,839 bytes。柱图：

![AllTypes Protobuf decode 排行榜](charts/alltypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu（基线）** | 924.55 | 11,437 | 87,436.00 | 133,648 | 62 | 1.00× |
| 2 | gogo/protobuf | 530.91 | 6,567 | 152,265.00 | 283,850 | 2,506 | 0.57× |
| 3 | planetscale/vtprotobuf | 529.79 | 6,554 | 152,586.00 | 288,698 | 2,506 | 0.57× |
| 4 | cloudwego/fastpb | 392.12 | 4,851 | 206,157.00 | 290,499 | 2,524 | 0.42× |
| 5 | google.golang.org/protobuf | 175.16 | 2,167 | 461,511.00 | 378,115 | 11,900 | 0.19× |

### ValueTypes Protobuf encode

数据大小：59 bytes。柱图：

![ValueTypes Protobuf encode 排行榜](charts/valuetypes_protobuf_encode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | planetscale/vtprotobuf | 4,904.41 | 83,125,520 | 12.03 | 0 | 0 | 1.45× |
| 2 | gogo/protobuf | 4,844.01 | 82,101,806 | 12.18 | 0 | 0 | 1.44× |
| 3 | **BaoHuLu（基线）** | 3,375.29 | 57,208,238 | 17.48 | 0 | 0 | 1.00× |
| 4 | cloudwego/fastpb | 1,567.07 | 26,560,425 | 37.65 | 0 | 0 | 0.46× |
| 5 | google.golang.org/protobuf | 767.73 | 13,012,362 | 76.85 | 0 | 0 | 0.23× |

### ValueTypes Protobuf decode

数据大小：59 bytes。柱图：

![ValueTypes Protobuf decode 排行榜](charts/valuetypes_protobuf_decode.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | gogo/protobuf | 3,268.70 | 55,401,662 | 18.05 | 0 | 0 | 1.79× |
| 2 | planetscale/vtprotobuf | 3,257.87 | 55,218,112 | 18.11 | 0 | 0 | 1.79× |
| 3 | **BaoHuLu（基线）** | 1,824.37 | 30,921,459 | 32.34 | 0 | 0 | 1.00× |
| 4 | cloudwego/fastpb | 1,024.31 | 17,361,111 | 57.60 | 0 | 0 | 0.56× |
| 5 | google.golang.org/protobuf | 842.50 | 14,279,594 | 70.03 | 0 | 0 | 0.46× |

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

- **AllTypes JSON encode**：BaoHuLu 第 1（1,538.96 MB/s）。
- **AllTypes JSON decode**：第一名 simdjson (C++ v5.5.0)（1,805.82 MB/s），BaoHuLu 第 4/10（575.42 MB/s，为第一名的 0.32×）。
- **ValueTypes JSON encode**：BaoHuLu 第 1（2,604.40 MB/s）。
- **ValueTypes JSON decode**：第一名 simdjson (C++ v5.5.0)（2,127.46 MB/s），BaoHuLu 第 5/10（898.53 MB/s，为第一名的 0.42×）。
- **AllTypes Protobuf encode**：BaoHuLu 第 1（1,233.83 MB/s）。
- **AllTypes Protobuf decode**：BaoHuLu 第 1（924.55 MB/s）。
- **ValueTypes Protobuf encode**：第一名 planetscale/vtprotobuf（4,904.41 MB/s），BaoHuLu 第 3/5（3,375.29 MB/s，为第一名的 0.69×）。
- **ValueTypes Protobuf decode**：第一名 gogo/protobuf（3,268.70 MB/s），BaoHuLu 第 3/5（1,824.37 MB/s，为第一名的 0.56×）。

- **JSON encode**：没有库超过 BaoHuLu（差异 >1% 视为超过）。
- **JSON decode 超过 BaoHuLu 的库**：bytedance/sonic、goccy/go-json、segmentio/encoding/json、go-faster/jx、simdjson (C++ v5.5.0)；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。
- **Protobuf encode 超过 BaoHuLu 的库**：planetscale/vtprotobuf、gogo/protobuf；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。
- **Protobuf decode 超过 BaoHuLu 的库**：planetscale/vtprotobuf、gogo/protobuf；各维度具体倍数和原因见上文“超过 BaoHuLu 的库及原因”。

- **AllTypes Protobuf decode 的分配优势**：BaoHuLu 为 62 allocs/op，对比 google.golang.org/protobuf 11,900、planetscale/vtprotobuf 2,506、cloudwego/fastpb 2,524、gogo/protobuf 2,506；这来自 `Readonly*` + `Reset()` 对 map/slice 容量和 parser cache 的复用（字符串 arena 在 `Reset()` 后重建）。
- **通用性 vs 专用性**：BaoHuLu 同时覆盖 JSON 与 Protobuf，并通过生成代码和可复用状态减少分配；simdjson 等解析器不物化 Go struct，vtprotobuf/gogo 侧重纯标量 Protobuf，因此应按实际使用场景选择。

完整原始结果见 [results.json](results.json)，原始 `go test` 输出见 [`raw/`](raw/)。
