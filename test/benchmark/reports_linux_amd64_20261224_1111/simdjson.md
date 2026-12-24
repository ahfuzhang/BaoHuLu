# simdjson (minio/simdjson-go + C++ simdjson) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | simdjson (minio/simdjson-go + C++ simdjson) |
| 版本 | minio/simdjson-go v0.4.5；C++ simdjson v5.5.0 |
| 语言 | Go / C++17 |
| 仓库 | https://github.com/simdjson/simdjson |
| 测试目录 | `test/benchmark/simdjson` |
| 调用 API | Go: `simdjson.Parse` + 遍历；C++: `dom::parser::parse` + 遍历 / `ondemand::parser::iterate` |

## 实现说明

simdjson 是 SIMD 加速的 JSON 解析器，不提供 JSON 编码器，也不把字段物化为 Go 结构体。本机为 amd64 且支持 AVX2+CLMUL，因此仓库中的 Go 包 `minio/simdjson-go` 也会运行（见下方详细结果）；为与 arm64 报告保持同一口径，核心结果/排行榜使用 `simdjson/native/main.cpp` 编译的 C++ simdjson v5.5.0。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | — | — | — | — | — | —（simdjson 只解析 JSON，不提供编码器） |
| AllTypes JSON decode | 128,234 | 1,236.13 | 9,640 | 103,738.01 | N/A | N/A | 3.00× |
| ValueTypes JSON encode | 232 | — | — | — | — | — | —（simdjson 只解析 JSON，不提供编码器） |
| ValueTypes JSON decode | 232 | 1,419.12 | 6,116,881 | 163.48 | N/A | N/A | 2.09× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（simdjson 只处理 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（simdjson 只处理 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（simdjson 只处理 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（simdjson 只处理 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

### 超过 BaoHuLu 的维度

- **AllTypes JSON decode**：本库 1,236.13 MB/s，BaoHuLu 411.71 MB/s，本库快 **3.00×**。
  - 原因：C++ simdjson 使用 SIMD 指令一次性完成 JSON 结构索引和验证，DOM 解析器复用内部 tape/string buffer；遍历阶段只读取字符串视图和标量，不需要像 Go 解码器那样构造 map/slice/嵌套对象，也不产生 Go 堆分配。注意这不是等价的 Go struct 解码；附录中 parse-only 更快，on-demand 与 DOM 接近。
- **ValueTypes JSON decode**：本库 1,419.12 MB/s，BaoHuLu 678.56 MB/s，本库快 **2.09×**。
  - 原因：ValueTypes 只有 232 字节；simdjson 的 SIMD 结构索引固定开销极低，DOM parse + 遍历只读取 14 个标量，不物化 Go 结构体。相比 BaoHuLu 的 `fastjson` AST 构建，simdjson 更接近“解析并读取全部值”的下限。

主指标使用 DOM parse + 完整遍历，最接近 `simdjson-go` 的 Parse+walk 语义，也避免只测 parse 而高估解码能力。C++ simdjson 的 SIMD 结构索引、内部 buffer 复用和“不物化 Go 结构体”使它在 JSON decode 上超过 BaoHuLu；附录中的 parse-only 更快，on-demand 在本机两种输入上都与 DOM 接近（差异在 ±3% 以内，快慢方向随运行波动）。Go 版 `minio/simdjson-go` 则明显慢于 C++ 版，也慢于 BaoHuLu：本次 AllTypes 为 0.76×（356 allocs/op），ValueTypes 为 0.41×（3 allocs/op），小消息上的固定开销尤其明显。

## simdjson 详细结果

- **minio/simdjson-go v0.4.5**：本机支持 AVX2+CLMUL，已运行（`Parse` 复用 `ParsedJson` + 全量遍历），结果见下表；为了与 arm64 报告口径一致，核心结果/排行榜仍使用 C++ simdjson DOM parse + 遍历。
- **C++ simdjson v5.5.0**：由 `simdjson/native/main.cpp` 编译运行；没有 Go struct 物化，也没有 JSON 编码器。

| 输入 | 实现 | 数据字节 | ns/op | MB/s | ops/sec | B/op | allocs/op | 相对 BaoHuLu |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes | minio/simdjson-go（Parse + walk） | 128,234 | 408,518.00 | 313.90 | 2,448 | 28,321 | 356 | 0.76× |
| ValueTypes | minio/simdjson-go（Parse + walk） | 232 | 842.60 | 275.34 | 1,186,803 | 192 | 3 | 0.41× |

| 输入 | 模式 | 数据字节 | ns/op | MB/s | ops/sec | 说明 |
|---|---|---:|---:|---:|---:|---|
| AllTypes | `dom-walk` | 128,234 | 103,738.01 | 1,236.13 | 9,640 | DOM parse + 遍历所有键/标量（主指标） |
| AllTypes | `dom-parse` | 128,234 | 76,451.30 | 1,677.33 | 13,080 | DOM parse only（附录） |
| AllTypes | `ondemand-walk` | 128,234 | 106,658.46 | 1,202.29 | 9,376 | on-demand iterate + 遍历所有键/标量（附录） |
| ValueTypes | `dom-walk` | 232 | 163.48 | 1,419.12 | 6,116,881 | DOM parse + 遍历所有键/标量（主指标） |
| ValueTypes | `dom-parse` | 232 | 118.40 | 1,959.43 | 8,445,803 | DOM parse only（附录） |
| ValueTypes | `ondemand-walk` | 232 | 166.76 | 1,391.19 | 5,996,498 | on-demand iterate + 遍历所有键/标量（附录） |

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 go test ./simdjson -run '^$' -bench . -benchmem -benchtime=1s -count=5
taskset -c 8-19 ./simdjson/native/run.sh --samples 5 --duration-ms 1000
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
