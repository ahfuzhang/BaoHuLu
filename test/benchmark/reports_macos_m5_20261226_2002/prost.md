# prost (rust) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | prost (rust) |
| 版本 | 0.14.6（prost-build 0.14.6 生成代码） |
| 语言 | Rust |
| 仓库 | https://github.com/tokio-rs/prost |
| 测试目录 | `test/benchmark/rust` |
| 调用 API | `Message::encode(&mut Vec<u8>)`（内部 `encoded_len()` + 写入，复用 buffer）/ `Message::decode(&[u8])` |

## 实现说明

Rust 生态事实标准的 protobuf 实现（tonic 默认使用）。`prost-build` 从 `proto/bench.proto` 生成普通 Rust struct（`String`/`Vec<u8>`/`std::collections::HashMap`，递归字段为 `Option<Box<AllTypes>>`）和 `#[derive(Message)]` 展开的编解码代码，无反射。`encode` 先计算 `encoded_len()` 检查容量，再写入复用的 `Vec<u8>`；嵌套消息和 map entry 的长度前缀在写入时再计算一次。prost 会省略 map entry 中等于默认值的 key/value（例如 key 为 0），所以 AllTypes 输出为 80,717 字节，比 canonical 少 122 字节，语义一致（MB/s 仍按 canonical 80,839 字节计算）。附录包含分配版 `encode_to_vec` 和复用消息的 `clear()` + `merge()` 解码。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes JSON decode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON encode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON decode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes Protobuf encode | 80,839 | 1,398.67 | 17,302 | 57,797.17 | 0 | 0 | 1.07× |
| AllTypes Protobuf decode | 80,839 | 457.74 | 5,662 | 176,603.36 | 328,221 | 2,423 | 0.41× |
| ValueTypes Protobuf encode | 59 | 3,438.63 | 58,281,851 | 17.16 | 0 | 0 | 0.28× |
| ValueTypes Protobuf decode | 59 | 2,107.29 | 35,716,837 | 28.00 | 0 | 0 | 0.60× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

### 超过 BaoHuLu (golang) 的维度

- **AllTypes Protobuf encode**：本库 1,398.67 MB/s，BaoHuLu (golang) 1,304.40 MB/s，本库快 **1.07×**。
  - 原因：prost 同样享有 Rust `HashMap` 内联迭代的低成本（见 quick-protobuf 报告中的拆解：Go 4.24 ns/entry，Rust 0.51 ns/entry），但 Apple M5 上的 profile 显示它约 44% 时间在非内联的 `encode_varint`（逐字节 `BufMut::put_u8`），写字节部分明显慢于 quick-protobuf，把 map 迭代上的优势基本抵消，因此只比 BaoHuLu 略快；另外 prost 省略 map entry 中的默认 key，少写 122 字节。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes Protobuf decode**：本库 457.74 MB/s，BaoHuLu (golang) 1,129.10 MB/s，本库为 BaoHuLu (golang) 的 **0.41×**。
- **ValueTypes Protobuf encode**：本库 3,438.63 MB/s，BaoHuLu (golang) 12,105.05 MB/s，本库为 BaoHuLu (golang) 的 **0.28×**。
- **ValueTypes Protobuf decode**：本库 2,107.29 MB/s，BaoHuLu (golang) 3,503.56 MB/s，本库为 BaoHuLu (golang) 的 **0.60×**。

AllTypes 编码为 BaoHuLu 的 1.07×（基本持平）；Apple M5 上的 profile 中约 44% 时间在非内联的 `prost::encoding::varint::encode_varint`（逐字节 `BufMut::put_u8`）。ValueTypes 编码 17.2 ns/op（BaoHuLu 4.9 ns/op：BaoHuLu 对纯值类型消息按生成期已知的最大长度一次预留、单遍写入，省掉了 `encoded_len()` 这一遍）。AllTypes 解码为 BaoHuLu 的 0.41×（2,423 allocs/op，BaoHuLu 为 62）；复用消息的 `clear()+merge()` 附录为 155,513.9 ns/op，只保留了顶层容量，嵌套消息、map 条目和字符串每次仍重新分配（2,324 allocs/op）。ValueTypes 解码为 BaoHuLu 的 0.60×。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufDecodeReuse` | 519.82 | 6,430 | 155,513.86 | 228,177 | 2,324 |
| `AllTypes_ProtobufEncodeAlloc` | 1,393.46 | 17,237 | 58,013.28 | 80,717 | 1 |
| `ValueTypes_ProtobufDecodeReuse` | 2,126.74 | 36,046,428 | 27.74 | 0 | 0 |
| `ValueTypes_ProtobufEncodeAlloc` | 2,160.62 | 36,620,647 | 27.31 | 59 | 1 |

- `AllTypes_ProtobufDecodeReuse`：复用同一个消息：`clear()` + `merge()`，保留顶层 map/Vec/String 容量（最接近 BaoHuLu `Readonly*` + `Reset()` 的用法）。
- `AllTypes_ProtobufEncodeAlloc`：`encode_to_vec()` 分配版编码。
- `ValueTypes_ProtobufDecodeReuse`：复用同一个 ValueTypes 消息：`clear()` + `merge()`。
- `ValueTypes_ProtobufEncodeAlloc`：`encode_to_vec()` 分配版编码（ValueTypes）。

## Rust 构建与测量方式

- 编译器：rustc 1.92.0 (ded5c06cf 2025-12-08) (Homebrew)；`RUSTFLAGS=-C target-cpu=native`；release profile：`opt-level=3`、`lto="fat"`、`codegen-units=1`；依赖版本由 `rust/Cargo.lock` 固定。
- 计时：先做 N 翻倍的 ramp（同时作为预热）估算 ns/op，再按 benchtime 计算固定迭代次数，运行 3 个样本，取 ns/op 中位数（与 `go test -count` 的口径一致）。
- B/op、allocs/op：在计时之外单独运行最多 1,000 次，通过包装默认 `System` 分配器的计数 `GlobalAlloc` 统计每次操作的 `alloc`/`realloc` 次数和请求字节数（`realloc` 记为一次分配，类似 Go `append` 扩容）；计时循环中计数器关闭，不影响耗时。
- 解码计时包含上一次结果的 drop（释放内存）；Go 的 GC 则由后台 worker 并发完成，两者的内存回收成本计入方式不同。
- 编码输入：先在代码中构造结构体（`rust/src/benchdata.rs`，逐字段对应 Go 的 `benchdata.NewAllTypes()` / `NewValueTypes()`，map 预分配 101 容量），再通过结构体对象序列化；运行前校验构造出的结构体与 canonical 数据解码结果完全相等。计时循环写出的字节经过 `black_box`，防止编译器省略任何写入。
- 正确性：运行前先用 canonical 数据校验解码结果与编码输出（JSON 用 serde_json 做语义比较，protobuf 用 prost 重新解码比较）；每个编码 benchmark 计时结束后，再校验计时循环本身留在 buffer 中的输出。本库实际输出：AllTypes_ProtobufEncode 80,717 字节，ValueTypes_ProtobufEncode 59 字节。

## 复现方式

```bash
cd test/benchmark
taskpolicy -t 0 -l 0 ./rust/run.sh --libs prost --samples 3 --duration-ms 1000
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
