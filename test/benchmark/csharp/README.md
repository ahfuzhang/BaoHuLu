# BaoHuLu C# 序列化/反序列化性能对比

本目录是 [Go 版 benchmark 套件](../README.md)的 C# 版本：用 BenchmarkDotNet 对比 BaoHuLu 的
C# 生成代码与 .NET 生态中常用的 JSON / protobuf 库。方法与 Go 版一致：

- 同一份 canonical 输入：直接把 `../internal/benchdata/data/*.json|*.pb` 作为嵌入资源（等价于 `go:embed`）；
- 同样的 8 个核心维度：`AllTypes` / `ValueTypes` × JSON / Protobuf × encode / decode；
- 同样的 MB/s 口径：`payload_bytes × 10^9 ÷ ns_per_op ÷ 10^6`，`payload_bytes` 取 canonical 文件大小；
- 同样的报告形式：全局报告 + 每库报告 + 8 张柱图 + `results.json`。

同一批 `*Benchmarks` 类也由 `../scripts/bench_report.py` 运行，与 Go / Rust / C++ 库一起放进多语言总报告
（以 BaoHuLu (golang) 为基线，库名带 `(csharp)` 后缀），见 [上级 README](../README.md)。

最终结果在 [`reports/`](reports/) 下：

- [`reports/global.md`](reports/global.md)：全局报告（环境、口径、排行榜、柱图、超过 BaoHuLu 的原因、Go 与 C# 的 BaoHuLu 对比、结论）
- `reports/<library>.md`：每个库的单独报告
- [`reports/results.json`](reports/results.json)：标准化结果（中位数、每次 launch 的中位数、内存、环境、各库实际输出大小）
- `reports/charts/*.svg`：8 个维度的柱状图
- `reports/raw/`：BenchmarkDotNet 原始 JSON / Markdown 报告、日志、`verify` 输出、同机运行的 Go BaoHuLu 原始输出

## 目录结构

```text
test/benchmark/csharp/
├── global.json                  # 固定 .NET SDK 10.0.x
├── BaoHuLu.CSharpBench.csproj   # 单个 BenchmarkDotNet 项目（net10.0）
├── Program.cs                   # verify 命令 + BenchmarkSwitcher
├── proto/
│   ├── bench_google.proto       # ../proto/bench.proto 的副本，仅 csharp_namespace 不同（Grpc.Tools 编译）
│   └── bench_pbnet.proto        # 同上，供 protobuf-net.BuildTools 在编译期生成代码
├── gen/
│   ├── baohulu/                 # hulu 生成的 BaoHuLu C# 代码（namespace benchmark）
│   └── lightproto/              # lightproto-gen 从 ../proto/bench.proto 生成的 [ProtoContract]
├── Models/                      # JSON 库共用的 POCO 模型 + 参考解码/校验
├── Common/                      # payload 加载、语义比较、BenchmarkDotNet 配置
├── Libraries/                   # 每个待测库一个目录，内含 *Benchmarks.cs
│   ├── BaoHuLu/
│   ├── SystemTextJson/
│   ├── SystemTextJsonSourceGen/
│   ├── NewtonsoftJson/
│   ├── SpanJson/
│   ├── Utf8Json/
│   ├── GoogleProtobuf/          # 二进制 + 官方 JsonFormatter/JsonParser
│   ├── ProtobufNet/
│   └── LightProto/
├── scripts/
│   ├── bench_report.py          # 构建、verify、运行、解析、生成 Markdown/SVG（复用 Go 版的图表代码）
│   └── libraries.py             # 每个库的元数据与分析文字
└── reports/
```

## 测试库

| 库 | 版本 | 覆盖维度 |
|---|---|---|
| BaoHuLu | 当前工作区（`hulu` 生成代码）+ QiWa.Common（本地源码） | JSON + Protobuf（8 个维度） |
| System.Text.Json（反射） | .NET 10 内置 | JSON |
| System.Text.Json（source generator） | .NET 10 内置 | JSON |
| Newtonsoft.Json | 13.0.4 | JSON |
| SpanJson | 4.2.1 | JSON |
| Utf8Json | 1.3.7 | JSON |
| Google.Protobuf | 3.37.1（Grpc.Tools 2.86.0 生成） | Protobuf + JSON（官方 `JsonFormatter` / `JsonParser`） |
| protobuf-net | 3.4.68（protobuf-net.BuildTools 3.3.8 生成） | Protobuf |
| LightProto | 1.4.1（lightproto-gen 0.3.0 生成） | Protobuf |

调研过但未纳入：

- **Jil 2.17.0**：能在 .NET 10 上运行，但无法产出 canonical 格式——`byte[]` 被写成数字数组而不是 base64，
  `Dictionary<string, enum>` 的值只能写成枚举名（`JilDirective` 只能作用于成员，不能作用于 map 的值），
  语义校验无法通过；项目自 2019 年起不再维护。
- **ServiceStack.Text / NetJSON**：前者是商业许可（免费版有类型数配额），后者使用面较小，未纳入；
  **MessagePack-CSharp / MemoryPack** 等不是 JSON/protobuf 格式，不在本次对比范围内。
- **simdjson 的 .NET 绑定（SimdJsonSharp）**：已多年未维护；C++ simdjson 的数字见 Go 版报告。

> **QiWa.Common 版本**：csproj 默认引用 NuGet 包 QiWa.Common 0.3.0（包含生成代码用到的 `QiWa.Common.Json`、
> `RentedBuffer.AppendNoCheck`、`ProtobufUtils.WriteVarintNoCheck` 等 API）。如需改用本地 QiWa.Common 源码，
> 构建时传 `-p:QiWaCommonProject=<QiWa.Common.csproj 路径>`，此时改为 `ProjectReference`。

## 指标与数据口径

| 消息 | JSON 字节 | Protobuf 字节 |
|---|---:|---:|
| AllTypes | 128,234 | 80,839 |
| ValueTypes | 232 | 59 |

- `MB/s`：核心指标（十进制 MB），按 canonical payload 大小计算；
- `ops/sec`、`ns/op`：BenchmarkDotNet 所有实际迭代（3 次 launch × 10 次迭代）的中位数；
- `B/op`：`[MemoryDiagnoser]` 统计的每次操作托管堆分配字节数；
- `Gen0/1k op`、`Gen1/1k op`：每 1000 次操作触发的 GC 次数。
  .NET 没有 Go 那样的 `allocs/op` 计数，因此用 GC 次数代替；
- `相对 BaoHuLu`：本库 MB/s ÷ BaoHuLu MB/s。

## 运行方式

环境要求：.NET 10（`global.json` 固定 SDK 10.0.x，项目目标 `net10.0`，`Program` 启动时检查运行时主版本必须为 10）、Python 3（报告脚本只用标准库）；
`--go-baseline` 额外需要 Go 1.27。

在 `test/benchmark/csharp` 下执行：

```bash
# 构建 → verify → 运行全部库 → 生成报告（约 20 分钟）
python3 scripts/bench_report.py

# 同时在本机运行 Go 版 BaoHuLu，生成 “Go 与 C# 对比” 一节
python3 scripts/bench_report.py --go-baseline

# 只运行某些库（结果与已有 results.json 合并）
python3 scripts/bench_report.py --only baohulu --only google_protobuf

# 不重新跑，只重新渲染报告
python3 scripts/bench_report.py --report-only

# 把报告写到其它目录（默认 reports/），例如按机器和时间归档到 test/benchmark/ 下
python3 scripts/bench_report.py --go-baseline --reports-dir ../reports_csharp_macos_m5_20261223_2050

# 调整 BenchmarkDotNet job（默认 launch 3 / warmup 5 / iteration 10 / 250ms）
python3 scripts/bench_report.py --launch-count 1 --iteration-count 5
```

直接使用 BenchmarkDotNet：

```bash
dotnet build -c Release
dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll verify               # 所有库的一致性校验
dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*BaoHuLuBenchmarks*'
dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*AllTypes_ProtobufDecode'
```

### verify 校验了什么

`verify` 在 benchmark 之前运行（报告脚本中失败即中止），对每个库：

- **JSON 库**：编码输出与 canonical JSON 语义相等（忽略 key 顺序；数字按值比较，允许 64 位整数加引号）；
  解码结果用参考序列化器重新编码后与 canonical 语义相等；解码连续执行 3 次，防止状态泄漏。
- **Protobuf 库**：编码输出用 Google.Protobuf 解析后与 canonical 消息 `Equals`；解码结果重新编码后同样比较；
- **BaoHuLu**：按 benchmark 的复用方式（同一个 `Readonly*`，每次解码后 `Reset()`）解码 3 轮，
  `Clone` → `ToJSON` 后与 canonical JSON 比较；protobuf 编码输出长度与 canonical 完全一致；复用 buffer 不再增长。
- 同时记录每个库的实际输出字节数（`reports/raw/encoded_sizes.json`）。

### 重新生成代码

```bash
# BaoHuLu（仓库根目录；proto 头部 @gen_project_file=off，不生成 csproj）
make build
./build/hulu -src=test/benchmark/proto/bench.proto -template.dir=builtin:csharp \
  -out=test/benchmark/csharp/gen/baohulu

# LightProto（在 test/benchmark/csharp 下）
dotnet tool install LightProto.ProtoGen --tool-path /tmp/lpgen
/tmp/lpgen/lightproto-gen --proto ../proto/bench.proto --output gen/lightproto \
  --namespace BenchCs.LightProto --nullability StrictOptional
```

Google.Protobuf（Grpc.Tools 的 `<Protobuf>` 项）和 protobuf-net（BuildTools 源生成器的
`<AdditionalFiles>`）在每次 `dotnet build` 时自动从 `proto/*.proto` 生成，不需要手动步骤。

## 公平性与注意事项

- **共享输入**：所有库解码同一份嵌入的 canonical 数据。编码输入：BaoHuLu 用 `BaoHuLuData`
  逐字段复刻 Go 的 `benchdata.NewAllTypes()`；protobuf 库用各自的解码器解析 canonical protobuf 得到；
  POCO JSON 库共用一个对象图（参考解码器解析 canonical JSON 得到），保证编码的是同一份数据。
- **复用 buffer**：编码主指标使用各库的复用/池化 API：BaoHuLu `RentedBuffer`（`Length = 0`）、
  System.Text.Json 复用 `Utf8JsonWriter` + `ArrayBufferWriter`、SpanJson `SerializeToArrayPool`、
  Utf8Json `SerializeUnsafe`、Google.Protobuf `CalculateSize` + `WriteTo(Span)`、protobuf-net
  `Serialize(Stream)`（复用 `MemoryStream`）、LightProto `Serialize(IBufferWriter)`。同一个库有多个复用 API 时取较快者
  （protobuf-net 的 `IBufferWriter` 版本在 AllTypes 上约慢 2 倍；LightProto 两种 API 几乎相同），另一个放在附录。
  分配新数组/字符串的 API（`ToByteArray`、`SerializeToUtf8Bytes`、`JsonConvert.SerializeObject` 等）也放在附录。
- **UTF-16 库**：Newtonsoft.Json 和 Google.Protobuf 的 JSON API 基于 `TextWriter`/`TextReader`，
  benchmark 经由 UTF-8 `StreamWriter`/`StreamReader` 读写同一份 UTF-8 字节（转码成本计入），
  与其它库处理的数据完全一致。
- **Decode 目标**：BaoHuLu 复用同一个 `Readonly*`，每次解码后 `Reset()`（与 Go 版相同；
  `Reset()` 清空 map/list 但保留容量，嵌套消息的 wrapper 置空）；附录给出每次 `new` 的
  `*DecodeFresh` 对照。其它库每次解码都创建新对象（Google.Protobuf 等没有 Clear/Reset API）。
- **输出格式差异**（语义均通过校验，MB/s 统一按 canonical 大小计算）：
  - BaoHuLu C# 把 64 位整数写成带引号的字符串（proto3 JSON 映射风格），而 Go 版写成数字，
    因此 C# 输出多 3,060 字节（AllTypes）/ 10 字节（ValueTypes）；
  - Google.Protobuf `JsonFormatter` 实现的是 proto3 JSON 映射：64 位整数加引号、`:`/`,` 后带空格、
    `Child.child_id` 使用 proto 字段名（canonical 中为自定义的 `childid`），解码时解析的是它自己的输出；
  - Google.Protobuf 和 protobuf-net 的二进制编码会省略 map entry 中值为 0 的 key（proto3 合法，
    所有解析器都接受），AllTypes 输出比 canonical 少 122 字节。
- **结果可复现性**：数字与 CPU、.NET 版本、系统负载有关；报告记录运行环境和 load average。
