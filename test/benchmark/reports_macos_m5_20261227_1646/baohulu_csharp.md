# BaoHuLu (csharp) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | BaoHuLu (csharp) |
| 版本 | local workspace（`templates/csharp` + QiWa.Common 本地源码） |
| 语言 | C# |
| 仓库 | https://github.com/ahfuzhang/BaoHuLu |
| 测试目录 | `test/benchmark/csharp` |
| 调用 API | 生成代码：`ToJSON(ref RentedBuffer)` / `ToProtobuf(ref RentedBuffer)`（复用 buffer）/ `ReadonlyX.FromJSON(ReadOnlySpan<byte>)` / `FromProtobuf`，配合 `Reset()` 复用 |

## 实现说明

`hulu -template.dir=builtin:csharp` 生成的代码（`csharp/gen/baohulu`），运行库为 QiWa.Common（本地源码，`ProjectReference`）。每个 message 生成可写的 `AllTypes`（编码）和只读的 `ReadonlyAllTypes`（解码）两个 `partial struct`。编码直接向 `RentedBuffer`（`ArrayPool` 租借的 byte[]）追加 UTF-8 字节，字段名是 `"..."u8` 常量，不经过反射或 `Utf8JsonWriter`；protobuf 编码先预留上界并用局部游标写入定长字段，嵌套 message / map entry 先算 `ProtobufSize()` 再顺序写入。JSON 解码使用 QiWa.Common 的流式读取器 `QiWa.Common.Json.JsonReader`（ref struct，不建 DOM、不抛异常）：成员名按长度 + 字比较，数字直接在 UTF-8 字节上解析（浮点数走 Clinger 快速路径），map/list 由 `JsonDecode.Map/List` 泛型 helper 读取（codec 结构体作为泛型参数，由 JIT 特化并内联）。protobuf 解码按字段号 `switch` 读取 varint/fixed。解码复用同一个 `Readonly*`，每次之后调用 `Reset()`：清空 map/list 但保留容量，嵌套 message 的 wrapper 置空、下次解码重新分配。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,306.90 | 10,191 | 98,121.06 | 0 | N/A | 0.88× |
| AllTypes JSON decode | 128,234 | 999.35 | 7,793 | 128,317.89 | 370,040 | N/A | 1.70× |
| ValueTypes JSON encode | 232 | 2,931.25 | 12,634,692 | 79.15 | 0 | N/A | 1.07× |
| ValueTypes JSON decode | 232 | 1,839.92 | 7,930,677 | 126.09 | 0 | N/A | 0.66× |
| AllTypes Protobuf encode | 80,839 | 2,097.42 | 25,946 | 38,542.07 | 0 | N/A | 1.68× |
| AllTypes Protobuf decode | 80,839 | 1,001.57 | 12,390 | 80,712.13 | 394,952 | N/A | 0.95× |
| ValueTypes Protobuf encode | 59 | 8,520.34 | 144,412,573 | 6.92 | 0 | N/A | 0.72× |
| ValueTypes Protobuf decode | 59 | 3,409.80 | 57,793,168 | 17.30 | 0 | N/A | 1.05× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

### 超过 BaoHuLu (golang) 的维度

- **AllTypes JSON decode**：本库 999.35 MB/s，BaoHuLu (golang) 588.28 MB/s，本库快 **1.70×**。
  - 原因：单遍流式读取、直接写字段，不建 AST（Go 版先用 fastjson 建 AST，再第二遍 `Object.Visit`）；成员名按长度 + 字比较；数字直接在 UTF-8 字节上解析；map/list 由泛型 helper 读取（JIT 特化后内联）；短 ASCII 字符串（map key 等）经每线程缓存复用同一个 string 实例。代价是分配更多：370 KB/op，Go 版 182 KB/op。
- **ValueTypes JSON encode**：本库 2,931.25 MB/s，BaoHuLu (golang) 2,732.95 MB/s，本库快 **1.07×**。
- **AllTypes Protobuf encode**：本库 2,097.42 MB/s，BaoHuLu (golang) 1,248.96 MB/s，本库快 **1.68×**。
  - 原因：与 Go 版算法相同（嵌套 message / map entry 先算 `ProtobufSize()` 再写入），差别在 map 遍历：Go 每个元素一次非内联的 `runtime.mapIterNext`（2026-12-26 Apple M5 实测 4.24 ns/entry，约占 Go 版 AllTypes protobuf 编码一半时间），而 .NET `Dictionary` 的 struct 枚举器是对内部 entries 数组的顺序扫描，可被 JIT 内联。
- **ValueTypes Protobuf decode**：本库 3,409.80 MB/s，BaoHuLu (golang) 3,250.69 MB/s，本库快 **1.05×**。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 1,306.90 MB/s，BaoHuLu (golang) 1,488.31 MB/s，本库为 BaoHuLu (golang) 的 **0.88×**。
- **ValueTypes JSON decode**：本库 1,839.92 MB/s，BaoHuLu (golang) 2,803.96 MB/s，本库为 BaoHuLu (golang) 的 **0.66×**。
- **AllTypes Protobuf decode**：本库 1,001.57 MB/s，BaoHuLu (golang) 1,049.75 MB/s，本库为 BaoHuLu (golang) 的 **0.95×**。
- **ValueTypes Protobuf encode**：本库 8,520.34 MB/s，BaoHuLu (golang) 11,849.77 MB/s，本库为 BaoHuLu (golang) 的 **0.72×**。

C# 版与 Go 版是同一套设计（写类型/只读类型分离、编码追加到调用方 buffer、解码复用 `Readonly*` + `Reset()`），最大的差别在 JSON 解码：C# 版全部是单遍流式读取；Go 版只有值类型 message（如 ValueTypes）用单遍读取器 `jsonscan`，其它 message 先用 fastjson 建 AST 再遍历。AllTypes / ValueTypes JSON 解码分别为 BaoHuLu (golang) 的 1.70× / 0.66×。.NET 没有 Go 那样的 allocs/op 计数，表中 allocs/op 为 N/A；B/op 是 BenchmarkDotNet `MemoryDiagnoser` 统计的托管堆分配。AllTypes 解码每次分配 370 KB（JSON）/ 395 KB（protobuf），Go 版为 182 KB / 134 KB：Go 版把字符串集中分配在 arena 中，C# 版每个字符串单独分配，`Reset()` 还会丢弃嵌套 wrapper（复用 wrapper 会改变 `Reset()` 的语义，尚未采用）。C# 版 JSON 把 64 位整数写成带引号的字符串（AllTypes 多 3,060 字节、ValueTypes 多 10 字节），MB/s 仍按 canonical 大小计算。与 System.Text.Json、SpanJson、Google.Protobuf 等 C# 库的对比见 C# 报告（`csharp/scripts/bench_report.py`）。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONDecodeFresh` | 950.98 | 7,416 | 134,843.95 | 502,320 | N/A |
| `AllTypes_JSONEncodeToArray` | 1,182.13 | 9,219 | 108,477.19 | 131,348 | N/A |
| `AllTypes_ProtobufDecodeFresh` | 909.88 | 11,255 | 88,846.07 | 527,232 | N/A |
| `AllTypes_ProtobufEncodeToArray` | 1,855.88 | 22,958 | 43,558.24 | 80,864 | N/A |

- `AllTypes_JSONDecodeFresh`：每次 `new ReadonlyAllTypes()`（不复用、不 `Reset()`）。
- `AllTypes_JSONEncodeToArray`：每次新建 `RentedBuffer` 编码后 `ToArray()`（分配版）。
- `AllTypes_ProtobufDecodeFresh`：每次 `new ReadonlyAllTypes()`（不复用、不 `Reset()`）。
- `AllTypes_ProtobufEncodeToArray`：每次新建 `RentedBuffer` 编码后 `ToArray()`（分配版）。

## C# 构建与测量方式

- 运行时：.NET 10.0.15 (10.0.15, 10.0.1526.53008)（RyuJIT），SDK 10.0.404，BenchmarkDotNet 0.15.8；`dotnet build -c Release`，项目见 `csharp/BaoHuLu.CSharpBench.csproj`（QiWa.Common 通过 `ProjectReference` 使用本地源码）。
- 计时：BenchmarkDotNet 每次 launch 是一个独立进程，launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms；ns/op 取所有 launch 全部实际迭代的中位数（每次 launch 的中位数见 results.json 的 `launch_medians_ns`）。
- B/op：`[MemoryDiagnoser]` 统计的托管堆分配字节数；.NET 不提供分配次数，allocs/op 记为 N/A。
- 正确性：运行前执行 `verify`：编码输出与 canonical 数据做语义比较（protobuf 用 Google.Protobuf 重新解码比较），解码按 benchmark 的复用方式（解码 → `Reset()`，3 轮）运行后 `Clone()` 再编码比较。

## 复现方式

```bash
cd test/benchmark
cd csharp && dotnet build -c Release
dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll verify BaoHuLu
taskpolicy -t 0 -l 0 dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.BaoHuLuBenchmarks.*' --launchCount 3 --warmupCount 5 --iterationCount 10 --iterationTime 250
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
