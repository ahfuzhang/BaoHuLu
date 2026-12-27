# simdjson (c++) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | simdjson (c++) |
| 版本 | minio/simdjson-go v0.4.5；C++ simdjson v5.5.0 |
| 语言 | Go / C++17 |
| 仓库 | https://github.com/simdjson/simdjson |
| 测试目录 | `test/benchmark/simdjson` |
| 调用 API | Go: `simdjson.Parse` + 遍历；C++: `dom::parser::parse` + 遍历 / `ondemand::parser::iterate` |

## 实现说明

simdjson 是 SIMD 加速的 JSON 解析器，不提供 JSON 编码器，也不把字段物化为 Go 结构体。仓库中的 Go 包使用 `minio/simdjson-go`，只支持 amd64 AVX2+CLMUL（arm64 上跳过）；`simdjson/native/main.cpp` 编译 C++ simdjson v5.5.0，作为所有平台统一的主指标实现。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | — | — | — | — | — | —（simdjson 只解析 JSON，不提供编码器） |
| AllTypes JSON decode | 128,234 | 1,825.68 | 14,237 | 70,238.86 | N/A | N/A | 3.12× |
| ValueTypes JSON encode | 232 | — | — | — | — | — | —（simdjson 只解析 JSON，不提供编码器） |
| ValueTypes JSON decode | 232 | 2,100.00 | 9,051,740 | 110.48 | N/A | N/A | 2.34× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（simdjson 只处理 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（simdjson 只处理 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（simdjson 只处理 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（simdjson 只处理 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

### 超过 BaoHuLu (golang) 的维度

- **AllTypes JSON decode**：本库 1,825.68 MB/s，BaoHuLu (golang) 585.94 MB/s，本库快 **3.12×**。
  - 原因：C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近（ValueTypes 上 on-demand 更快）。
- **ValueTypes JSON decode**：本库 2,100.00 MB/s，BaoHuLu (golang) 896.45 MB/s，本库快 **2.34×**。
  - 原因：ValueTypes 只有 232 字节；simdjson 的 SIMD 结构索引固定开销极低，DOM parse + 遍历只读取 14 个标量，不物化 Go 结构体。相比 BaoHuLu 的 `fastjson` AST 构建，simdjson 更接近“解析并读取全部值”的下限。

主指标使用 DOM parse + 完整遍历，最接近 `simdjson-go` 的 Parse+walk 语义，也避免只测 parse 而高估解码能力。C++ simdjson 的 SIMD 结构索引、内部 buffer 复用和“不物化 Go 结构体”使它在 JSON decode 上超过 BaoHuLu；附录中的 parse-only 更快，on-demand 在 ValueTypes 上更快、在 AllTypes 上与 DOM 接近，但都不等同于把数据解码成 Go struct。

## simdjson 详细结果

- **minio/simdjson-go v0.4.5**：已跳过。minio/simdjson-go 仅支持 amd64 AVX2+CLMUL；本机为 arm64，已改用 native C++ simdjson 覆盖 simdjson 实现。
- **C++ simdjson v5.5.0**：由 `simdjson/native/main.cpp` 编译运行；没有 Go struct 物化，也没有 JSON 编码器。

| 输入 | 模式 | 数据字节 | ns/op | MB/s | ops/sec | 说明 |
|---|---|---:|---:|---:|---:|---|
| AllTypes | `dom-walk` | 128,234 | 70,238.86 | 1,825.68 | 14,237 | DOM parse + 遍历所有键/标量（主指标） |
| AllTypes | `dom-parse` | 128,234 | 53,118.16 | 2,414.13 | 18,826 | DOM parse only（附录） |
| AllTypes | `ondemand-walk` | 128,234 | 71,976.83 | 1,781.60 | 13,893 | on-demand iterate + 遍历所有键/标量（附录） |
| ValueTypes | `dom-walk` | 232 | 110.48 | 2,100.00 | 9,051,740 | DOM parse + 遍历所有键/标量（主指标） |
| ValueTypes | `dom-parse` | 232 | 82.11 | 2,825.37 | 12,178,340 | DOM parse only（附录） |
| ValueTypes | `ondemand-walk` | 232 | 102.81 | 2,256.59 | 9,726,680 | on-demand iterate + 遍历所有键/标量（附录） |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./simdjson -run '^$' -bench . -benchmem -benchtime=1s -count=3
taskpolicy -t 0 -l 0 ./simdjson/native/run.sh --samples 3 --duration-ms 1000
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
