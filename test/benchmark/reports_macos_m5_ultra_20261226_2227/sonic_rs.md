# sonic-rs (rust) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | sonic-rs (rust) |
| 版本 | 0.5.12 |
| 语言 | Rust |
| 仓库 | https://github.com/cloudwego/sonic-rs |
| 测试目录 | `test/benchmark/rust` |
| 调用 API | `sonic_rs::to_writer(&mut Vec<u8>, &T)`（复用 buffer）/ `sonic_rs::from_slice::<T>`；serde 模型见 `rust/src/json_model.rs` |

## 实现说明

CloudWeGo（字节跳动）的 Rust 版 sonic：serde 兼容、基于 SIMD（aarch64 NEON；x86 上需要 `-C target-cpu=native` 才启用 AVX2）的 JSON 库。解码时直接从 JSON 字节流驱动 serde visitor 写入结构体，不构建中间 tape/DOM；编码用 SIMD（16/32 字节一组）检查需要转义的字符，整数用 itoa、浮点用 zmij 格式化，并通过 `WriteExt::reserve_with` 预留容量后直接写入调用方的 `Vec<u8>`。本 benchmark 与 simd-json 共用 `rust/src/json_model.rs` 中同一份手写 serde 模型（字段名与 Go 模型的 JSON tag 一致，map 为 `std::collections::HashMap`，`next` 为 `Option<Box<AllTypes>>`，bytes 用 base64 newtype，零值省略）。编码复用调用方 buffer；解码每次构造新的结构体，字符串/bytes/map key 都从输入复制，与 Go 第三方库口径一致。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,909.25 | 14,889 | 67,164.67 | 0 | 0 | 1.28× |
| AllTypes JSON decode | 128,234 | 713.74 | 5,566 | 179,664.50 | 319,209 | 2,121 | 1.22× |
| ValueTypes JSON encode | 232 | 2,797.57 | 12,058,508 | 82.93 | 0 | 0 | 1.08× |
| ValueTypes JSON decode | 232 | 1,863.81 | 8,033,677 | 124.48 | 0 | 0 | 2.08× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

### 超过 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 1,909.25 MB/s，BaoHuLu (golang) 1,493.58 MB/s，本库快 **1.28×**。
  - 原因：Apple M5（darwin/arm64）上的 CPU profile：BaoHuLu `AllTypes.ToJSON` 约 21% 时间在 Go 运行时 map 迭代（`runtime.mapIterNext`，每个元素一次非内联调用），约 25% 在 `strconv.AppendInt/AppendUint`（10 个整数 key map 的 key 和值），约 17% 在逐字节查表转义的 `utils.EncodeJSONString`。sonic-rs 的 serde 派生代码按具体类型单态化，`HashMap` 迭代和 itoa 整数格式化都内联进序列化代码，profile 热点只剩 SIMD 字符串转义（`serialize_str`）和 memcpy；输出用 `reserve_with` 预留后裸指针写入复用 buffer，0 allocs/op。
- **AllTypes JSON decode**：本库 713.74 MB/s，BaoHuLu (golang) 585.94 MB/s，本库快 **1.22×**。
  - 原因：sonic-rs 不建 AST/tape，SIMD 扫描字符串和空白后直接由 serde visitor 写入目标结构体；BaoHuLu 需要先构建 `fastjson` AST 再第二遍访问字段。sonic-rs 每次解码都要重新分配 map/字符串（2,121 allocs/op），但单遍解析省下的时间更多。
- **ValueTypes JSON encode**：本库 2,797.57 MB/s，BaoHuLu (golang) 2,590.44 MB/s，本库快 **1.08×**。
  - 原因：serde 单态化的序列化代码直接写入复用 buffer，14 个标量字段用 itoa/zmij 格式化，0 allocs/op。
- **ValueTypes JSON decode**：本库 1,863.81 MB/s，BaoHuLu (golang) 896.45 MB/s，本库快 **2.08×**。
  - 原因：232 字节的纯标量消息：serde 生成的字段匹配 + SIMD 空白/字符串扫描直接写入结构体，0 allocs/op，固定开销远低于 BaoHuLu 的 `fastjson` AST 构建 + `Object.Visit`。

AllTypes 编码 67,164.7 ns/op（BaoHuLu 的 1.28×），0 allocs/op；ValueTypes 编码 82.9 ns/op，与 BaoHuLu（89.6 ns/op）基本持平（1.08×）。解码：AllTypes 为 BaoHuLu 的 1.22×（2,121 allocs/op、~319 KB/op，BaoHuLu 为 62 allocs/op；同口径下 simd-json 为 1.37×），ValueTypes 为 2.08×（0 allocs/op，simd-json 为 1.56×）。AllTypes 解码的分配来自 map key 字符串、`Tags`、`m13` 的 bytes 以及每个 map 自身，这是“每次解码新建对象”口径下的固有成本。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 1,973.89 | 15,393 | 64,965.08 | 340,556 | 11 |
| `ValueTypes_JSONEncodeAlloc` | 1,627.21 | 7,013,852 | 142.57 | 896 | 3 |

- `AllTypes_JSONEncodeAlloc`：`sonic_rs::to_vec` 分配版编码（每次返回新 `Vec<u8>`）。
- `ValueTypes_JSONEncodeAlloc`：`sonic_rs::to_vec` 分配版编码（ValueTypes）。

## Rust 构建与测量方式

- 编译器：rustc 1.100.1 (20ddd0171 2026-11-25)；`RUSTFLAGS=-C target-cpu=native`；release profile：`opt-level=3`、`lto="fat"`、`codegen-units=1`；依赖版本由 `rust/Cargo.lock` 固定。
- 计时：先做 N 翻倍的 ramp（同时作为预热）估算 ns/op，再按 benchtime 计算固定迭代次数，运行 3 个样本，取 ns/op 中位数（与 `go test -count` 的口径一致）。
- B/op、allocs/op：在计时之外单独运行最多 1,000 次，通过包装默认 `System` 分配器的计数 `GlobalAlloc` 统计每次操作的 `alloc`/`realloc` 次数和请求字节数（`realloc` 记为一次分配，类似 Go `append` 扩容）；计时循环中计数器关闭，不影响耗时。
- 解码计时包含上一次结果的 drop（释放内存）；Go 的 GC 则由后台 worker 并发完成，两者的内存回收成本计入方式不同。
- 编码输入：先在代码中构造结构体（`rust/src/benchdata.rs`，逐字段对应 Go 的 `benchdata.NewAllTypes()` / `NewValueTypes()`，map 预分配 101 容量），再通过结构体对象序列化；运行前校验构造出的结构体与 canonical 数据解码结果完全相等。计时循环写出的字节经过 `black_box`，防止编译器省略任何写入。
- 正确性：运行前先用 canonical 数据校验解码结果与编码输出（JSON 用 serde_json 做语义比较，protobuf 用 prost 重新解码比较）；每个编码 benchmark 计时结束后，再校验计时循环本身留在 buffer 中的输出。本库实际输出：AllTypes_JSONEncode 128,234 字节，ValueTypes_JSONEncode 232 字节。

## 复现方式

```bash
cd test/benchmark
taskpolicy -t 0 -l 0 ./rust/run.sh --libs sonic_rs --samples 3 --duration-ms 1000
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
