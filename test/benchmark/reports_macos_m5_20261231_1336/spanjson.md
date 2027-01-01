# SpanJson (csharp) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | SpanJson (csharp) |
| 版本 | 4.2.1 |
| 语言 | C# |
| 仓库 | https://github.com/Tornhoof/SpanJson |
| 测试目录 | `test/benchmark/csharp/Libraries/SpanJson` |
| 调用 API | `JsonSerializer.Generic.Utf8.SerializeToArrayPool<T, TResolver>`（池化 buffer，用后归还）/ `Deserialize<T, TResolver>(ReadOnlySpan<byte>)` |

## 实现说明

基于 `Span<T>` 的 UTF-8 / UTF-16 双模式序列化器。首次使用时用表达式树为每个类型编译专用 formatter，成员名内联为 UTF-8 常量；反序列化按成员名长度分组，再用整数分块比较做 switch 匹配（类似自动机），直接在 UTF-8 字节上解析数字和字符串，没有通用 tokenizer 这一层。自定义 resolver：原始大小写、忽略 null、枚举写整数、`byte[]` 写 base64。编码主指标为 `SerializeToArrayPool`（从 `ArrayPool` 租借 buffer，计时内归还），返回新数组的 `Serialize` 在附录。POCO 模型 `csharp/Models/JsonModels.cs` 由 4 个 C# JSON 库共用（字段名与 canonical JSON 的 key 一致，枚举写整数、bytes 写 base64、null 省略），编码输入是参考解码器（System.Text.Json）从 canonical JSON 解出的同一个对象图；解码每次新建对象图，字符串/bytes/map key 从输入复制。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 920.98 | 7,182 | 139,236.50 | 2,120 | N/A | 0.59× |
| AllTypes JSON decode | 128,234 | 708.31 | 5,524 | 181,041.97 | 527,424 | N/A | 0.93× |
| ValueTypes JSON encode | 232 | 1,582.87 | 6,822,733 | 146.57 | 0 | N/A | 0.58× |
| ValueTypes JSON decode | 232 | 1,390.78 | 5,994,760 | 166.81 | 96 | N/A | 0.51× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 920.98 MB/s，BaoHuLu (golang) 1,561.24 MB/s，本库为 BaoHuLu (golang) 的 **0.59×**。
- **AllTypes JSON decode**：本库 708.31 MB/s，BaoHuLu (golang) 763.45 MB/s，本库为 BaoHuLu (golang) 的 **0.93×**。
- **ValueTypes JSON encode**：本库 1,582.87 MB/s，BaoHuLu (golang) 2,722.05 MB/s，本库为 BaoHuLu (golang) 的 **0.58×**。
- **ValueTypes JSON decode**：本库 1,390.78 MB/s，BaoHuLu (golang) 2,737.14 MB/s，本库为 BaoHuLu (golang) 的 **0.51×**。

C# 第三方 JSON 库中解码最快的一个：AllTypes 解码为 BaoHuLu (golang) 的 0.93×（BaoHuLu (csharp) 为 1.31×），每次新建对象图、分配 527 KB/op；ValueTypes 解码 166.8 ns/op（BaoHuLu (golang) 84.8、BaoHuLu (csharp) 125.5 ns/op）。编码 AllTypes 为 0.59×、ValueTypes 146.6 ns/op；`SerializeToArrayPool` 要从池中租借并在结束时归还 buffer，AllTypes 每次仍分配 2,120 B。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeToArray` | 834.65 | 6,509 | 153,637.93 | 130,437 | N/A |

- `AllTypes_JSONEncodeToArray`：`JsonSerializer.Generic.Utf8.Serialize`（返回新数组）。

## C# 构建与测量方式

- 运行时：.NET 10.0.15 (10.0.15, 10.0.1526.53008)（RyuJIT），SDK 10.0.404，BenchmarkDotNet 0.15.8；`dotnet build -c Release`，项目见 `csharp/BaoHuLu.CSharpBench.csproj`。所有 C# 库在同一个项目中，benchmark 类为 `SpanJsonBenchmarks`。
- 计时：BenchmarkDotNet 每次 launch 是一个独立进程，launchCount=3、warmupCount=5、iterationCount=10、iterationTime=250ms；ns/op 取所有 launch 全部实际迭代的中位数（每次 launch 的中位数见 results.json 的 `launch_medians_ns`）。
- B/op：`[MemoryDiagnoser]` 统计的托管堆分配字节数；.NET 不提供分配次数，allocs/op 记为 N/A。
- 正确性：运行前执行 `verify`：编码输出与 canonical JSON 做语义比较（忽略 key 顺序，数字按值比较）；解码结果用参考序列化器（System.Text.Json）重新编码后与 canonical 比较；解码连续执行 3 次，检查状态泄漏。本库实际输出：AllTypes_JSONEncode 128,234 字节，ValueTypes_JSONEncode 232 字节（MB/s 按 canonical 大小计算）。

## 复现方式

```bash
cd test/benchmark
cd csharp && dotnet build -c Release
dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll verify SpanJson
taskpolicy -t 0 -l 0 dotnet bin/Release/net10.0/BaoHuLu.CSharpBench.dll --filter '*.SpanJsonBenchmarks.*' --launchCount 3 --warmupCount 5 --iterationCount 10 --iterationTime 250
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
