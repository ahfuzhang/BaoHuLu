# BaoHuLu 序列化/反序列化性能对比

本目录是 `doc/compare.md` 要求的独立 benchmark 套件，用于对比 BaoHuLu 与 JSON / protobuf
生态中的常用库（Go 库、C++ simdjson，Rust 生态中 JSON 和 Protobuf 各两个最快的库：
sonic-rs、simd-json、prost、quick-protobuf，以及 C# 的系统库和常用库：System.Text.Json（反射 / source generator）、
Newtonsoft.Json、SpanJson、Utf8Json、Google.Protobuf、protobuf-net、LightProto）。BaoHuLu 的三个实现——Go 模板（`baohulu`，基线）、
Rust 模板（`baohulu_rust`，与 4 个 Rust 库在同一个进程中同口径运行）和 C# 模板（`baohulu_csharp`，
与 8 个 C# 库一起由 `csharp/` 下的 BenchmarkDotNet 项目运行）——放在同一份报告里对比。所有库都在同一份 canonical 输入上测试
`AllTypes` 与 `ValueTypes` 两种消息，覆盖 2 种格式 × 2 种操作 = 8 个核心维度。

报告中**每个库名后面的括号是实现语言**：`(golang)`、`(rust)`、`(csharp)`、`(c++)`；全局报告另有
“BaoHuLu 三种语言实现对比”一节（表格 + `charts/baohulu_languages.svg`），把三个实现在 8 个维度上的
MB/s、在全部库中的名次、耗时与分配并排列出。

最终结果、排行榜、柱图和每个库的详细报告在 [`reports/`](reports/) 下：

- [`reports/global.md`](reports/global.md)：全局报告（环境、口径、排行榜、柱图、结论）
- `reports/<library>.md`：每个库的单独报告
- [`reports/results.json`](reports/results.json)：标准化结果（中位数、原始样本、环境）
- `reports/charts/*.svg`：8 个维度的柱状图
- `reports/raw/`：原始 `go test -bench` 输出和 native simdjson JSONL 输出

以上为 darwin/arm64（Apple M5 Ultra）的结果。Linux/amd64（Intel Core Ultra 7 265KF，全程绑定 E-core）
的同结构报告放在 `reports_linux_amd64_<YYYYMMDD_HHMM>/` 目录下（目录名为运行时间），例如：

- [`reports_linux_amd64_20261223_1351/`](reports_linux_amd64_20261223_1351/global.md)：基线（`ac71629`）
- [`reports_linux_amd64_20261223_1403/`](reports_linux_amd64_20261223_1403/global.md)：fixed64/32/double 编码优化后（`1fa9ff9`）
- [`reports_linux_amd64_20261223_1429/`](reports_linux_amd64_20261223_1429/global.md)：Protobuf 解码 tag/varint 内联优化后（`3c9109b`）
- [`reports_linux_amd64_20261224_1009/`](reports_linux_amd64_20261224_1009/global.md)：基线（`1161966`）
- [`reports_linux_amd64_20261224_1111/`](reports_linux_amd64_20261224_1111/global.md)：纯值类型消息的 Protobuf 编码改为“按生成期已知的最大长度一次预留 + 单遍正向写入”后

macOS Apple M5（4 P 核 + 6 E 核）上加入 Rust 库后的完整报告：

- [`reports_macos_m5_20261226_1043/`](reports_macos_m5_20261226_1043/global.md)：全部 Go 库 + C++ simdjson + 4 个 Rust 库
  （sonic-rs、simd-json、prost、quick-protobuf）
- [`reports_macos_m5_20261226_1252/`](reports_macos_m5_20261226_1252/global.md)：同上，另加 BaoHuLu Rust 模板生成的代码（`baohulu_rust`）
- [`reports_rust_macos_m5_20261226_1249/`](reports_rust_macos_m5_20261226_1249/global.md)：Rust 生态报告，BaoHuLu (Rust) 为基线
  （`scripts/rust_report.py`），8 个维度均为第一
- [`reports_csharp_macos_m5_20261226_1212/`](reports_csharp_macos_m5_20261226_1212/global.md)：C# 套件，`FromJSON` 改用
  QiWa.Common 流式读取器后，BaoHuLu C# 8 个维度均为第一
- [`reports_macos_m5_20261226_2002/`](reports_macos_m5_20261226_2002/global.md)：多语言总报告，BaoHuLu 的 golang / rust / csharp
  三个实现与全部 Go 库、C++ simdjson、4 个 Rust 库放在一起，库名带语言后缀
- [`reports_macos_m5_20261227_1224/`](reports_macos_m5_20261227_1224/global.md)：同上，新增 francoispqt/gojay (golang)
  （`internal/gojaycodec` 手写 `UnmarshalerJSONObject`/`MarshalerJSONObject`）
- [`reports_macos_m5_20261227_1646/`](reports_macos_m5_20261227_1646/global.md)：Go 模板的值类型 message 改用单遍读取器
  `jsonscan` 解码后（`d0ed4a4`）：BaoHuLu (golang) ValueTypes JSON 解码 261.5 ns → 82.7 ns，第 10/15 → 第 2/15
  （仅次于 BaoHuLu (rust) 的 76.3 ns）；其余维度不变
- [`reports_macos_m5_20261231_1247/`](reports_macos_m5_20261231_1247/global.md)：Go 模板的 JSON 解码全部改用 `jsonscan`、
  删除 fastjson 后（分支 `feat/go-json-jsonscan`）：BaoHuLu (golang) AllTypes JSON 解码 588.3 → 738.2 MB/s，第 5/15，
  Go 库中第一（sonic 578.1 MB/s）；ValueTypes JSON 解码 2,682.4 MB/s（第 2/15，比 12-27 低 4%，来自 12-31 的严格校验）
- [`reports_macos_m5_20261231_1336/`](reports_macos_m5_20261231_1336/global.md)：同上，新增 8 个 C# 库：System.Text.Json（反射 / source-gen）、
  Newtonsoft.Json、SpanJson、Utf8Json、Google.Protobuf（含官方 `JsonFormatter`/`JsonParser`）、protobuf-net、LightProto，共 29 个库。
  只看 C# 库时 BaoHuLu (csharp) 8 个维度均为第一（领先第二名 1.10×～2.93×）；没有 C# 第三方库在任何维度超过 BaoHuLu (golang)
  （最接近的是 SpanJson 的 AllTypes JSON 解码 0.93×、System.Text.Json 的 AllTypes JSON 编码 0.77×）
- [`reports_macos_m5_ultra_20261231_2151/`](reports_macos_m5_ultra_20261231_2151/global.md)：Apple M5 Ultra（12 P 核）上，
  `jsonscan` 原地反转义后（`6e99c28`，Go 1.27.5）：与 [`reports_macos_m5_ultra_20261226_2227/`](reports_macos_m5_ultra_20261226_2227/global.md)
  相比，BaoHuLu (golang) AllTypes JSON 解码 585.9 → 840.1 MB/s（第 6/14 → 第 4/15，Go 库中第一），ValueTypes JSON 解码
  896.5 → 2,853.3 MB/s（第 9/14 → 第 2/15，仅次于 BaoHuLu (rust) 的 2,988.7 MB/s）；JSON 编码 +11%/+13%，
  Protobuf 四个维度 +2%～+9%
- [`reports_macos_m5_ultra_20261231_2216/`](reports_macos_m5_ultra_20261231_2216/global.md)：同一台机器、同一份代码，总报告新增 8 个 C# 库
  （System.Text.Json 反射 / source gen、Newtonsoft.Json、SpanJson、Utf8Json、Google.Protobuf、protobuf-net、LightProto），共 29 个库。
  BaoHuLu (csharp) 在 8 个维度上都是 C# 库中第一；AllTypes JSON 编码 1,378.6 MB/s（第 4/20），之后是 STJ source-gen 1,307.9 MB/s、
  System.Text.Json 1,276.8 MB/s；AllTypes JSON 解码 1,014.1 MB/s（第 3/21），C# 第二名 SpanJson 755.0 MB/s
- [`reports_macos_m5_ultra_20261231_2241/`](reports_macos_m5_ultra_20261231_2241/global.md)：Go 模板 Protobuf 编码优化后
  （tag 在生成时展开为字节常量、`AppendVarint` 只保留可内联的 1 字节快路径；ValueTypes 这类定长标量嵌套 message 单遍写入、
  写完回填长度前缀，不再先调用 `ProtobufSize()`）：与 `_2216` 相比，BaoHuLu (golang) AllTypes Protobuf 编码 58.6 → 40.3 µs
  （1,378 → 2,004 MB/s，−31%），第 4/12，Go 库中第一（vtprotobuf 71.6 µs）；与 BaoHuLu (csharp) 的比值（Go ÷ C# 吞吐）从 0.63× 提高到 0.88×。
  其余 7 个维度在 ±2% 以内，ValueTypes Protobuf 解码 17.2 → 14.9 ns（这次没有改解码代码，原因未查）
- [`reports_macos_m5_ultra_20270101_1229/`](reports_macos_m5_ultra_20270101_1229/global.md)：C# 模板 Protobuf 编码改为永远成功、
  不抛异常（传入 `default(RentedBuffer)`、字段被并发替换时都改为扩容而不是抛异常），连续标量字段每段只检查一次剩余空间、
  经 `ref byte` 直接写入：与 `_2241` 相比，BaoHuLu (csharp) ValueTypes Protobuf 编码 6.1 → 3.15 ns（−49%，18,714 MB/s，
  第 2/12，与第 1 名 BaoHuLu (rust) 3.15 ns 相差 0.02%），AllTypes Protobuf 编码 35.4 → 32.0 µs（−10%，2,530 MB/s，第 2/12）。
  C# 其余 6 个维度在 ±2% 以内。这次没有改 Go 代码，但 BaoHuLu (golang) ValueTypes Protobuf 解码从 14.9 ns 变成 20.0 ns，
  在 Protobuf 解码里排到 Go 库第 3（gogo 17.9、vtprotobuf 18.1）。这是进程地址布局（ASLR）带来的波动，不是代码变慢：
  同一个测试二进制连续启动 20 个进程，结果在 14.9～19.0 ns 之间（中位数 16.9 ns），之前还测到过 20.3 ns；同一进程内几乎不变，
  而 `go test -count=3` 的 3 个样本都来自同一个进程，所以报告里 3 个样本都是 20.0 ns。
  用 `posix_spawn` 关闭 ASLR 后，8 个进程都是 16.8～17.1 ns。gogo、vtprotobuf 在 ASLR 下一直稳定在 18.0～18.2 ns。
  Go 其余维度在 ±3% 以内（ValueTypes JSON 编码 +6%）

C# 库（BaoHuLu C# 生成代码、System.Text.Json / Newtonsoft.Json / SpanJson / Utf8Json /
Google.Protobuf / protobuf-net / LightProto）的 benchmark 代码位于 [`csharp/`](csharp/)，使用同一份 canonical 输入和
同样的 8 个维度。`scripts/bench_report.py` 把它们全部放进多语言总报告（以 BaoHuLu (golang) 为基线）；
`csharp/scripts/bench_report.py` 另外生成以 BaoHuLu C# 为基线的 C# 生态报告，见 [`csharp/reports/global.md`](csharp/reports/global.md)。

## 目录结构

```text
test/benchmark/
├── proto/
│   ├── bench.proto              # BaoHuLu + google protobuf/vtproto/fastpb 共用
│   └── bench_gogo.proto         # gogo/protobuf 独立 package，避免注册冲突
├── gen/
│   ├── baohulu/                 # BaoHuLu 生成代码
│   ├── protobuf/                # google.golang.org/protobuf + vtproto + fastpb
│   ├── gogo/                    # gogo/protobuf 生成代码
│   └── easyjson/                # easyjson 模型与生成代码
├── internal/
│   ├── benchdata/               # 共享的 AllTypes/ValueTypes 数据与构造函数
│   ├── benchutil/               # JSON 语义相等校验
│   ├── jxcodec/                 # go-faster/jx 的 schema 专用手写编解码器
│   └── gojaycodec/              # francoispqt/gojay 的 (Un)MarshalerJSONObject 手写实现
├── baohulu/                     # 每个待测库一个目录，内含 bench_test.go
├── encoding_json/
├── encoding_json_v2/
├── sonic/
├── goccy_go_json/
├── json_iterator/
├── segmentio_encoding_json/
├── go_faster_jx/
├── gojay/
├── easyjson/
├── google_protobuf/
├── vtprotobuf/
├── cloudwego_fastpb/
├── gogo_protobuf/
├── simdjson/                    # minio/simdjson-go + native C++ simdjson
│   └── native/
│       ├── main.cpp             # C++ simdjson DOM/on-demand benchmark
│       └── run.sh               # 下载 single-header、编译并运行
├── gen/baohulu_rust/            # BaoHuLu Rust 模板生成的代码（hulu -template.dir=builtin:rust）
├── rust/                        # Rust 库：BaoHuLu (Rust)、sonic-rs、simd-json（JSON）、prost、quick-protobuf（Protobuf）
│   ├── Cargo.toml / Cargo.lock  # 依赖版本由 Cargo.lock 固定
│   ├── build.rs                 # 用 prost-build / pb-rs 从 proto/bench.proto 生成代码
│   ├── src/json_model.rs        # sonic-rs 与 simd-json 共用的 serde 模型
│   ├── src/benchdata.rs         # 编码输入构造（对应 Go 的 benchdata.NewAllTypes/NewValueTypes）
│   ├── src/main.rs              # 计时 harness + 计数分配器 + 正确性校验
│   └── run.sh                   # cargo build --release 并运行，输出 JSONL
├── cmd/gendata/                 # 重新生成 canonical 数据并做一致性校验
├── scripts/bench_report.py      # 运行 benchmark（Go、C++ simdjson、Rust、C#）、解析结果、生成 Markdown/SVG
├── scripts/rust_report.py       # Rust 生态报告：BaoHuLu (Rust) 为基线，对比 4 个 Rust 库
├── reports/
└── csharp/                      # C# 版 benchmark 套件（BenchmarkDotNet），见 csharp/README.md
```

## 测试库

| 库（报告中的名称） | 版本 | 覆盖维度 |
|---|---|---|
| BaoHuLu (golang) | 当前工作区 | JSON + Protobuf（8 个维度） |
| encoding/json (golang) | Go 1.27.5 stdlib | JSON |
| encoding/json/v2 (golang) | Go 1.27.5 stdlib | JSON |
| bytedance/sonic (golang) | v1.16.0 | JSON |
| goccy/go-json (golang) | v0.12.0 | JSON |
| json-iterator/go (golang) | v1.1.12 | JSON（默认 ConfigDefault） |
| segmentio/encoding/json (golang) | v0.5.4 | JSON |
| go-faster/jx (golang) | v1.2.0 | JSON（通过 `internal/jxcodec` 手写 schema 专用编解码） |
| francoispqt/gojay (golang) | v1.2.13 | JSON（通过 `internal/gojaycodec` 手写 `UnmarshalerJSONObject`/`MarshalerJSONObject`） |
| mailru/easyjson (golang) | v0.9.2 | JSON |
| google.golang.org/protobuf (golang) | v1.36.11 | Protobuf |
| planetscale/vtprotobuf (golang) | v0.6.0 | Protobuf |
| cloudwego/fastpb (golang) | v0.0.6 | Protobuf |
| gogo/protobuf (golang) | v1.3.2（protoc-gen-gofast v1.3.2） | Protobuf |
| simdjson (c++) | minio/simdjson-go v0.4.5 + C++ simdjson v5.5.0 | JSON decode（解析 + 全量遍历） |
| BaoHuLu (rust) | 当前工作区（`templates/rust` + `dependencies/rust/baohulu`） | JSON + Protobuf（8 个维度） |
| sonic-rs (rust) | 0.5.12 | JSON（serde） |
| simd-json (rust) | 0.19.0 | JSON（serde） |
| prost (rust) | 0.14.6（prost-build 0.14.6） | Protobuf |
| quick-protobuf (rust) | 0.8.1（pb-rs 0.10.0） | Protobuf |
| BaoHuLu (csharp) | 当前工作区（`templates/csharp`）+ QiWa.Common 0.3.0（NuGet） | JSON + Protobuf（8 个维度），BenchmarkDotNet |
| System.Text.Json (csharp) | .NET 10 内置（反射元数据） | JSON |
| System.Text.Json source-gen (csharp) | .NET 10 内置（source generator） | JSON |
| Newtonsoft.Json (csharp) | 13.0.4 | JSON（UTF-16 API，经 UTF-8 `StreamWriter`/`StreamReader`，转码计入） |
| SpanJson (csharp) | 4.2.1 | JSON |
| Utf8Json (csharp) | 1.3.7（2018 年后停止维护） | JSON |
| Google.Protobuf (csharp) | 3.37.1（Grpc.Tools 2.86.0 生成） | Protobuf + JSON（官方 `JsonFormatter`/`JsonParser`，proto3 JSON 映射） |
| protobuf-net (csharp) | 3.4.68（protobuf-net.BuildTools 3.3.8 生成） | Protobuf |
| LightProto (csharp) | 1.4.1（lightproto-gen 0.3.0 生成） | Protobuf |

Rust 库的选择：JSON 选 SIMD 加速、serde 兼容的两个最快实现 sonic-rs（CloudWeGo）和 simd-json
（simdjson 的 Rust 移植）；Protobuf 选 Rust 生态事实标准 prost（tonic 默认）和以速度为目标、
支持零拷贝的 quick-protobuf。

## 指标与数据口径

核心指标是每秒处理字节数（MB/s）：

```text
MB/s = payload_bytes × 10^9 ÷ ns_per_op ÷ 10^6
```

其中 `payload_bytes` 是 canonical 输入文件的大小，`ns_per_op` 是多次运行的 ns/op 中位数。
同时报告：

- `MB/s`：每秒处理字节数（核心指标，十进制 MB）
- `ops/sec`：每秒处理次数
- `ns/op`：每次操作耗时
- `B/op`：每次操作分配字节数
- `allocs/op`：每次操作分配次数
- `相对 BaoHuLu`：本库 MB/s ÷ BaoHuLu MB/s

Canonical 输入由 `cmd/gendata` 生成并嵌入 `internal/benchdata/data/`：

| 消息 | JSON 字节 | Protobuf 字节 |
|---|---:|---:|
| AllTypes | 128,234 | 80,839 |
| ValueTypes | 232 | 59 |

`AllTypes` 包含全部 protobuf wire type、多个 101 项 map/slice（覆盖全部 map key 类型）、含转义字符的字符串、bytes、
枚举、嵌套消息、递归字段和大字段号；`ValueTypes` 只包含标量/枚举字段。

## 运行方式

环境要求：

- Go 1.27.5（`go.mod` 使用 Go 1.27；`encoding/json/v2` 需要该版本）
- Python 3（报告脚本只用标准库）
- 运行 native simdjson 时需要 `clang++`、`curl`、`unzip`，以及首次下载 single-header 的网络
- 运行 Rust 库时需要 Rust 工具链（`cargo`/`rustc`，本次使用 1.92.0）和 `protoc`（prost-build 需要）；
  首次构建需要从 crates.io 下载依赖
- 运行 C# 库时需要 .NET 10 SDK；运行库 QiWa.Common 0.3.0 从 NuGet 获取
  （如需改用本地源码，构建时传 `-p:QiWaCommonProject=<QiWa.Common.csproj 路径>`）

在仓库根目录执行：

```bash
cd test/benchmark
export PATH=/tmp/go1.27.5/bin:$PATH   # 如果 go 不在 PATH 中
```

运行全部库并生成报告：

```bash
python3 scripts/bench_report.py --benchtime 1s --count 3
```

在 macOS Apple Silicon（P 核 + E 核）上，建议显式启用 P 核优先绑定，并把结果写到带时间戳的独立目录：

```bash
TS=$(date +%Y%m%d_%H%M)
python3 scripts/bench_report.py \
  --benchtime 1s \
  --count 3 \
  --bind-pcores on \
  --output-dir "reports_macos_m5_ultra_${TS}"
```

`--bind-pcores` 支持 `auto`（默认）、`on`、`off`。macOS 没有公开的硬 CPU affinity API，因此脚本在 Apple Silicon 上使用
`taskpolicy -t 0 -l 0` 将进程提升到最高 latency/throughput QoS（调度器优先放到 P 核），并为 Go benchmark 设置
`GOMAXPROCS=<P 核数>`。核数来自 `hw.perflevel0.logicalcpu`（P 核）与 `hw.perflevel1.logicalcpu`（E 核）；
在 M5 Ultra 上为 12 P 核 + 24 E 核，实际 `perflevel0` 的名称是 `Super`。`--output-dir` 支持绝对路径或相对
`test/benchmark` 的路径，报告、`results.json`、raw 输出和 SVG 都会写入该目录。

只运行某个库（可重复 `--only`）：

```bash
python3 scripts/bench_report.py --only baohulu --only vtprotobuf --benchtime 1s --count 3
```

不重新跑 benchmark，只根据 `<output-dir>/results.json` 重新渲染报告和 SVG：

```bash
python3 scripts/bench_report.py --report-only
python3 scripts/bench_report.py --report-only --output-dir "reports_macos_m5_ultra_20261223_1449"
```

跳过 native C++ simdjson（例如没有 clang++ 时）：

```bash
python3 scripts/bench_report.py --skip-native
```

跳过 Rust 库（例如没有 Rust 工具链时；与 `--only` 一起用时保留 `results.json` 中已有的 Rust 结果）：

```bash
python3 scripts/bench_report.py --skip-rust
```

跳过全部 C# 库（例如没有 .NET 10 SDK 时；与 `--only` 一起用时保留已有的 C# 结果）：

```bash
python3 scripts/bench_report.py --skip-csharp
```

C# 库的运行方式：先 `dotnet build -c Release`（一次），然后对每个库依次执行 `verify <库>` 校验正确性（同时用 `--sizes-out`
记录该库的实际输出字节数），再用 BenchmarkDotNet 运行该库的 `*Benchmarks` 类（`--launchCount` 取 `--count`，`warmupCount=5`、
`iterationCount=10`、`iterationTime=250ms`，与 C# 套件默认值相同）。9 个 C# 库的 id：`baohulu_csharp`、`system_text_json`、
`system_text_json_sourcegen`、`newtonsoft_json`、`spanjson`、`utf8json`、`google_protobuf_csharp`、`protobuf_net`、`lightproto`
（都可以用于 `--only`）。BenchmarkDotNet 的完整 JSON、日志、verify 输出和输出字节数保存在 `raw/<id>.*`。
.NET 不提供分配次数，报告中 C# 库的 allocs/op 为 N/A，B/op 是 `MemoryDiagnoser` 统计的托管堆分配。
各库的 API 选择（复用/池化 API 做主指标、分配版放附录）与输出格式差异见 [`csharp/README.md`](csharp/README.md#公平性与注意事项)。

只运行 C# 库并合并进已有报告目录：

```bash
python3 scripts/bench_report.py --only baohulu_csharp --only system_text_json --only spanjson \
  --only google_protobuf_csharp --output-dir <已有报告目录>
```

只运行 Rust 库（4 个 Rust 库由同一个进程运行）：

```bash
python3 scripts/bench_report.py --only sonic_rs --only simd_json --only prost --only quick_protobuf \
  --output-dir reports_macos_m5_20261226_1043
```

单独运行某个 Go benchmark 包：

```bash
go test ./baohulu -run '^$' -bench . -benchmem -benchtime=1s -count=3
go test ./go_faster_jx -run '^$' -bench . -benchmem -benchtime=1s -count=3
go test ./gojay -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

运行所有一致性/round-trip 测试：

```bash
go test ./...
```

### Linux 上绑定 CPU 运行（大小核机器）

`--cpus` 会在脚本启动时调用 `sched_setaffinity`，所有 `go test` 测试进程和 native simdjson 进程都继承该亲和性；
`--reports-dir`（`--output-dir` 的别名）指定报告输出目录（相对 `test/benchmark`）。Intel 混合架构上 `/sys/devices/cpu_atom/cpus` 给出 E-core 列表，
报告会记录绑定的 CPU、核心类型、GOMAXPROCS、cpufreq governor 和运行前后的 loadavg。Linux 报告的生成命令：

```bash
cat /sys/devices/cpu_atom/cpus          # E-core 列表，本机为 8-19
GOTOOLCHAIN=go1.27.5 python3 scripts/bench_report.py \
  --cpus 8-19 --reports-dir reports_linux_amd64_$(date +%Y%m%d_%H%M) --benchtime 1s --count 5
```

如果 `clang++` 报 `'cassert' file not found`，说明 clang 选中了未安装 libstdc++ 头文件的 GCC 版本
（例如 Ubuntu 24.04 上选中 GCC 14、但只装了 GCC 13 的头文件），可以通过 `CXXFLAGS` 指定 GCC 安装目录
（报告中会记录实际使用的 `CXXFLAGS`）：

```bash
export CXXFLAGS="-O3 -std=c++17 -march=native -DNDEBUG -DSIMDJSON_EXCEPTIONS=0 --gcc-install-dir=/usr/lib/gcc/x86_64-linux-gnu/13"
```

只重新渲染 Linux 报告：

```bash
python3 scripts/bench_report.py --report-only --reports-dir reports_linux_amd64_20261223_1429
```

### 重新生成 canonical 数据

`cmd/gendata` 会用 BaoHuLu 生成 JSON/Protobuf，并校验：

- BaoHuLu 与 google protobuf 的 wire 语义一致且字节长度相同；
- BaoHuLu 能重新解析自己生成的 JSON，且语义 round-trip 相等。

```bash
cd test/benchmark
go run ./cmd/gendata
```

> 注意：map 迭代顺序不确定，重新生成后 `AllTypes.json` 中 map 的排列可能变化；
> 仓库中提交的是生成好的固定数据，benchmark 报告都基于这份数据。生成后可再运行
> `go test ./...` 确认所有库的语义一致性。

### 重新生成生成代码

本套件使用的工具：

- BaoHuLu：仓库根目录的 `./build/hulu`（可用 `make build` 构建）
- protoc 插件：`protoc-gen-go`、`protoc-gen-go-vtproto`、`protoc-gen-fastpb`、`protoc-gen-gofast`
- easyjson CLI

示例（插件在 `PATH` 中）：

```bash
# BaoHuLu
./build/hulu -src=test/benchmark/proto/bench.proto \
  -template.dir=builtin:golang -out=test/benchmark/gen/baohulu

# google protobuf + vtprotobuf + fastpb（在 test/benchmark 下执行）
cd test/benchmark
protoc -I proto \
  --go_out=gen/protobuf --go_opt=paths=source_relative \
  --go-vtproto_out=gen/protobuf \
  --go-vtproto_opt=paths=source_relative,features=marshal+unmarshal+size \
  --fastpb_opt=paths=source_relative --fastpb_out=gen/protobuf \
  proto/bench.proto

# gogo/protobuf
protoc -I proto \
  --gofast_out=paths=source_relative:gen/gogo \
  proto/bench_gogo.proto

# easyjson
cd test/benchmark/gen/easyjson && easyjson -all model.go
```

> `gen/baohulu` 的 Go package 名为 `protobuf`（由 proto 的 `go_package` 决定），
> benchmark 中通过 import alias `bhl` 引用；google protobuf 生成的代码通过 alias `pb` 引用。

## Native C++ simdjson

`minio/simdjson-go` 只支持 amd64 AVX2+CLMUL；在 arm64 主机上会跳过。为了覆盖真实的
simdjson 性能，`simdjson/native/` 提供 C++ benchmark：

```bash
./simdjson/native/run.sh --samples 3 --duration-ms 1000
```

脚本首次运行会下载 simdjson v5.5.0 的 single-header 到 `simdjson/native/.cache/`，
用 `clang++ -O3 -std=c++17 -march=native -DNDEBUG -DSIMDJSON_EXCEPTIONS=0` 编译到
`simdjson/native/build/simdjson_bench`。`.cache/` 和 `build/` 已被 `.gitignore` 忽略。

输出三种模式：

- `dom-walk`：DOM parse + 遍历所有键/标量，作为全局榜单的主指标；
- `dom-parse`：只做 DOM parse（附录）；
- `ondemand-walk`：on-demand iterate + 遍历（附录）。

simdjson 是校验型 JSON 解析器，不提供 JSON 编码器，也不把字段物化成 Go struct；
因此它的 JSON decode 数字代表“解析并读取全部值”的成本，不是等价的 Go struct 解码。

## Rust 库

BaoHuLu (Rust) 的生成代码在 `gen/baohulu_rust/`，修改 Rust 模板或运行库后用下面的命令重新生成
（`bench.proto` 关闭了 project 文件，只生成 `mod.rs` 与类型/方法文件，由 `rust/src/main.rs` 通过 `#[path]` 引入）：

```bash
./build/hulu -src=test/benchmark/proto/bench.proto -template.dir=builtin:rust -out=test/benchmark/gen/baohulu_rust
```

BaoHuLu (Rust) 的口径与 Go 版 BaoHuLu 一致：编码追加到复用的 `Vec<u8>`；解码复用同一个 `ReadonlyX`，每次迭代先 `reset()`
（只读类型借用输入中的字符串，零拷贝）。附录给出每次新建对象（`*DecodeFresh`）、解码后 `to_message()` 拷贝为 owned
（`AllTypes_ProtobufDecodeOwned`，与其它 Rust 库“从输入复制字符串”的口径相同）和每次新建 buffer 的编码（`*EncodeAlloc`）。

Rust 生态报告（BaoHuLu (Rust) 为基线）：

```bash
python3 scripts/rust_report.py --run --samples 3 --duration-ms 1000 --output-dir reports_rust_<机器>_$(date +%Y%m%d_%H%M)
```

`rust/` 是独立的 Cargo crate（不属于任何 workspace），`rust/run.sh` 用
`cargo build --release --locked` 构建（`opt-level=3`、`lto="fat"`、`codegen-units=1`，
`RUSTFLAGS` 默认 `-C target-cpu=native`，与 C++ 的 `-march=native` 同理；sonic-rs 在 x86 上需要它才启用 AVX2）后运行：

```bash
./rust/run.sh --samples 3 --duration-ms 1000                         # 全部 5 个库
./rust/run.sh --libs sonic_rs,prost --filter AllTypes --samples 1    # 只跑部分
./rust/run.sh --verify-only                                         # 只做正确性校验
```

- **代码生成**：`build.rs` 用 prost-build 和 pb-rs 从共享的 `proto/bench.proto` 生成代码。
  quick-protobuf 生成三份：主指标用 owned（`String`/`Vec<u8>`，与其它库一样从输入复制字符串），
  附录对比 pb-rs 默认的零拷贝 `Cow` 版本和 `hashbrown`（foldhash）map 版本。
- **JSON 模型**：sonic-rs 与 simd-json 通过 serde 驱动同一份手写模型 `src/json_model.rs`（字段名与 Go 模型的
  JSON tag 一致，零值省略，bytes 为 base64，map 为 `std::collections::HashMap`）。
- **编码输入**：与 Go 套件一样，先在代码中构造结构体（`src/benchdata.rs` 逐字段对应 `internal/benchdata` 的
  `NewAllTypes()` / `NewValueTypes()`，map 预分配 101 容量），再通过结构体对象序列化；不是对 canonical 字节解码得到的对象。
  计时循环写出的字节经过 `std::hint::black_box`，防止编译器省略写入。
- **正确性**：每次运行前先校验：构造出的结构体与 canonical 数据解码结果完全相等；JSON 解码结果与 serde_json 解码的参考模型相等、
  编码输出与 canonical JSON 语义相等；protobuf 编码输出由 prost 重新解码后与参考消息相等，并交叉检查 protobuf 与 JSON canonical
  数据一致。每个编码 benchmark 计时结束后，还会校验计时循环本身留在 buffer 中的输出。
- **计时**：与 C++ simdjson 类似，先 ramp（N 翻倍，同时预热）估算 ns/op，再按 `--duration-ms` 计算固定迭代次数，
  跑 `--samples` 个样本，报告取中位数。
- **B/op、allocs/op**：包装默认 `System` 分配器的计数 `GlobalAlloc`，在计时之外单独运行最多 1,000 次统计；
  计时循环中计数关闭。`realloc` 记为一次分配（类似 Go `append` 扩容）。
- 输出为 JSONL（每个样本一行），`bench_report.py` 解析后与 Go 结果合并，原始输出保存在 `<output-dir>/raw/rust.jsonl`。

## 公平性与注意事项

- **共享输入**：所有库都读取同一份嵌入的 canonical JSON / Protobuf 数据，编码输入也是
  同一份 `AllTypes` / `ValueTypes` 模型。
- **复用 buffer**：JSON encode 优先使用各库的复用 buffer / append API；easyjson 使用复用
  `jwriter.Writer`，BaoHuLu 使用 `ToJSON(buf[:0])`。反射库的 `Marshal` 返回新切片，
  其分配版行为见各库附录（easyjson、BaoHuLu 提供显式的 `*EncodeAlloc` 对照）。
- **Protobuf encode 的 size 计算**：主指标调用各库的安全复用 buffer API，并把必需的 size
  计算计入计时：`BaoHuLu.ToProtobuf`、`google MarshalAppend`、`vtprotobuf.MarshalToVT`、
  `gogo.MarshalTo`、`fastpb.Size + FastWrite`。低层 `MarshalToSizedBuffer` 不作为主指标。
- **Decode 目标重置**：BaoHuLu 复用同一个 `Readonly*` 对象，并在每次解码后调用 `Reset()`；
  `Reset()` 清空 map/slice 但保留底层容量和 parser cache，同时释放字符串 arena（下次解码重新创建）。
  其它库每个迭代使用零值结构体。`go-faster/jx` 没有反射式解码，`internal/jxcodec` 的手写
  解码器同样写入普通的 `AllTypes`/`ValueTypes`：每次迭代先赋零值，map 按需创建，嵌套消息用
  `new` 分配，字符串/字节/map key 都从输入复制，不使用预分配 map、对象池或 arena，只复用
  `jx.Decoder` 本身。`francoispqt/gojay` 同样没有反射式映射，`internal/gojaycodec` 在目标类型及其
  map/slice 上实现 gojay 的 `UnmarshalerJSONObject` 接口，主指标走安全 API `gojay.UnmarshalJSONObject`
  （每次调用拷贝一次输入，解码出的字符串和 map key 引用这份拷贝），编码复用同一个 `gojay.Encoder`；
  不拷贝输入的 `gojay.Unsafe` 只在附录中用于 ValueTypes（gojay 会原地反转义字符串）。
  BaoHuLu 的复用是其 API 设计的一部分，不是遗漏 reset；
  AllTypes Protobuf decode 的 allocs/op 优势主要来自 map/slice 容量和 parser cache 的复用。
- **Map 顺序**：Go map 迭代顺序不确定，protobuf/JSON 输出字节顺序可能不同；各库测试用
  `proto.Equal` 或 JSON 语义比较校验，不比较原始字节顺序。
- **JSON 转义差异**：`go-faster/jx`、`bytedance/sonic`、`json-iterator/go`、`easyjson`
  会把 `\b` / `\f` 写成 `\u0008` / `\u000c`，导致 `AllTypes` 输出比 canonical 多 24 字节；
  语义一致性测试通过，报告中的 MB/s 统一按 canonical payload 大小计算。
- **simdjson 非等价解码**：C++ simdjson 不物化 Go struct，且主指标包含全量 DOM 遍历，
  以避免只测 parse-only 而高估；它与 Go 解码器的比较需要结合这一语义差异阅读。
- **Rust 库口径**：编码复用调用方 buffer（prost `encode(&mut Vec)` 内部先算 `encoded_len()`；quick-protobuf
  先 `get_size()` 再写入，size 计算都计入计时）；解码每次构造新对象并从输入复制字符串/bytes/map key，
  与 Go 第三方库一致。simd-json 原地解析，主指标每次把输入拷贝到复用 buffer（计入计时）并复用 `Buffers`。
  prost 省略 map entry 中等于默认值的 key（如 key 0），AllTypes 输出 80,717 字节（比 canonical 少 122 字节，
  语义一致），MB/s 仍按 canonical 大小计算。Rust 解码计时包含上一次结果的 drop，而 Go 的 GC 由后台 worker
  并发完成，两者内存回收成本的计入方式不同。
- **结果可复现性**：benchmark 结果与 CPU、Go 版本、编译器和系统负载有关。报告记录运行环境，
  并使用 `-count=3` 的中位数；在不同机器上复跑时数字会变化，但方法一致。
