# simd-json (rust) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | simd-json (rust) |
| 版本 | 0.19.0 |
| 语言 | Rust |
| 仓库 | https://github.com/simd-lite/simd-json |
| 测试目录 | `test/benchmark/rust` |
| 调用 API | `simd_json::serde::to_writer`（复用 buffer）/ `simd_json::serde::from_slice_with_buffers`（复用 `Buffers`，每次拷贝输入） |

## 实现说明

simdjson 的 Rust 移植（simd-lite）：stage 1 用 SIMD 一次性定位结构字符并校验 UTF-8，stage 2 生成 tape，serde 反序列化再遍历 tape 写入结构体。它在原地反转义字符串，因此 API 需要可变输入 `&mut [u8]`：主指标每次迭代把 canonical 输入拷贝到复用的 `Vec<u8>`（这次拷贝计入计时），并复用 `simd_json::Buffers`（结构索引与字符串缓冲）；不复用的 `clone()` + `from_slice` 放在附录。编码走 serde 序列化器，字符串转义使用 `value-trait` 的 SIMD 扫描（aarch64 NEON / x86 AVX2·SSE2），整数/浮点用 itoa/ryu；主指标用 `to_writer` 写入复用的 `Vec<u8>`（经由通用 `io::Write`），分配版 `to_vec` 放在附录。与 sonic-rs 共用同一份 serde 模型（`rust/src/json_model.rs`）。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 992.26 | 7,738 | 129,234.44 | 0 | 0 | 0.84× |
| AllTypes JSON decode | 128,234 | 458.99 | 3,579 | 279,385.48 | 1,028,681 | 1,878 | 0.88× |
| ValueTypes JSON encode | 232 | 967.36 | 4,169,672 | 239.83 | 0 | 0 | 0.41× |
| ValueTypes JSON decode | 232 | 731.85 | 3,154,514 | 317.01 | 1,368 | 1 | 0.36× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 992.26 MB/s，BaoHuLu (golang) 1,174.72 MB/s，本库为 BaoHuLu (golang) 的 **0.84×**。
- **AllTypes JSON decode**：本库 458.99 MB/s，BaoHuLu (golang) 523.20 MB/s，本库为 BaoHuLu (golang) 的 **0.88×**。
- **ValueTypes JSON encode**：本库 967.36 MB/s，BaoHuLu (golang) 2,355.09 MB/s，本库为 BaoHuLu (golang) 的 **0.41×**。
- **ValueTypes JSON decode**：本库 731.85 MB/s，BaoHuLu (golang) 2,008.66 MB/s，本库为 BaoHuLu (golang) 的 **0.36×**。

AllTypes 解码为 BaoHuLu 的 0.88×（Rust 库中最快），B/op 约 1029 KB（每次解码新建的 tape + 结构体内容），1,878 allocs/op；ValueTypes 解码为 0.36×，每次仍分配 1 次 tape。不复用输入拷贝和 `Buffers` 的附录版本在 AllTypes 上几乎没有差别（282,639.9 ns/op），在 ValueTypes 上则慢约一倍（496.3 vs 317.0 ns/op），小消息上缓冲复用很重要。编码 AllTypes 为 BaoHuLu 的 0.84×、ValueTypes 为 0.41×，明显慢于同为 serde + SIMD 转义的 sonic-rs（AllTypes 129,234.4 vs 92,361.6 ns/op）；主指标的 `to_writer` 经由通用 `io::Write` 写入，附录中分配版 `to_vec`（内部直接写 `Vec`）反而更快（AllTypes 129,995.2 ns/op）。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONDecodeNoReuse` | 453.70 | 3,538 | 282,639.88 | 1,938,367 | 1,887 |
| `AllTypes_JSONEncodeAlloc` | 986.45 | 7,693 | 129,995.18 | 261,632 | 9 |
| `ValueTypes_JSONDecodeNoReuse` | 467.48 | 2,015,012 | 496.27 | 4,440 | 10 |
| `ValueTypes_JSONEncodeAlloc` | 982.26 | 4,233,897 | 236.19 | 512 | 1 |

- `AllTypes_JSONDecodeNoReuse`：最简用法：`data.clone()` + `simd_json::serde::from_slice`，不复用输入拷贝和 `Buffers`。
- `AllTypes_JSONEncodeAlloc`：`simd_json::serde::to_vec` 分配版编码。
- `ValueTypes_JSONDecodeNoReuse`：最简用法 `data.clone()` + `simd_json::serde::from_slice`（ValueTypes），不复用输入拷贝和 `Buffers`。
- `ValueTypes_JSONEncodeAlloc`：`simd_json::serde::to_vec` 分配版编码（ValueTypes）。

## Rust 构建与测量方式

- 编译器：rustc 1.99.0 (b940084d7 2026-09-28)；`RUSTFLAGS=-C target-cpu=native`；release profile：`opt-level=3`、`lto="fat"`、`codegen-units=1`；依赖版本由 `rust/Cargo.lock` 固定。
- 计时：先做 N 翻倍的 ramp（同时作为预热）估算 ns/op，再按 benchtime 计算固定迭代次数，运行 5 个样本，取 ns/op 中位数（与 `go test -count` 的口径一致）。
- B/op、allocs/op：在计时之外单独运行最多 1,000 次，通过包装默认 `System` 分配器的计数 `GlobalAlloc` 统计每次操作的 `alloc`/`realloc` 次数和请求字节数（`realloc` 记为一次分配，类似 Go `append` 扩容）；计时循环中计数器关闭，不影响耗时。
- 解码计时包含上一次结果的 drop（释放内存）；Go 的 GC 则由后台 worker 并发完成，两者的内存回收成本计入方式不同。
- 编码输入：先在代码中构造结构体（`rust/src/benchdata.rs`，逐字段对应 Go 的 `benchdata.NewAllTypes()` / `NewValueTypes()`，map 预分配 101 容量），再通过结构体对象序列化；运行前校验构造出的结构体与 canonical 数据解码结果完全相等。计时循环写出的字节经过 `black_box`，防止编译器省略任何写入。
- 正确性：运行前先用 canonical 数据校验解码结果与编码输出（JSON 用 serde_json 做语义比较，protobuf 用 prost 重新解码比较）；每个编码 benchmark 计时结束后，再校验计时循环本身留在 buffer 中的输出。本库实际输出：AllTypes_JSONEncode 128,234 字节，ValueTypes_JSONEncode 232 字节。

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 ./rust/run.sh --libs simd_json --samples 5 --duration-ms 1000
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
