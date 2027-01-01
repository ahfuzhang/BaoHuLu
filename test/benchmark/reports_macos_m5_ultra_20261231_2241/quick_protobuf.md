# quick-protobuf (rust) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | quick-protobuf (rust) |
| 版本 | 0.8.1（pb-rs 0.10.0 生成代码） |
| 语言 | Rust |
| 仓库 | https://github.com/tafia/quick-protobuf |
| 测试目录 | `test/benchmark/rust` |
| 调用 API | `get_size()` + `write_message(&mut Writer<BytesWriter>)`（复用 buffer）/ `MessageRead::from_reader(&mut BytesReader, &[u8])` |

## 实现说明

纯 Rust 的 protobuf 实现，`pb-rs` 在构建时生成 struct 与 `MessageRead`/`MessageWrite` 实现（按完整 tag 值 `match` 分派、直接读写，无反射）。pb-rs 默认生成借用输入的 `Cow<'a, str>`/`Cow<'a, [u8]>`（零拷贝）；为了与其它库“字符串/bytes 从输入复制”的口径一致，主指标使用 `dont_use_cow` 生成的 owned 版本（`String`/`Vec<u8>`，map 为 `std::collections::HashMap`），零拷贝版本和 `hashbrown`（foldhash）map 版本放在附录。编码先调用 `get_size()`，再通过 `Writer<BytesWriter>` 写入复用的字节切片（size 计算计入计时，与 Go 套件的 `fastpb.Size + FastWrite` 口径一致）；输出与 canonical 等长（80,839 字节）。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes JSON decode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON encode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON decode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes Protobuf encode | 80,839 | 2,270.58 | 28,088 | 35,602.73 | 0 | 0 | 1.13× |
| AllTypes Protobuf decode | 80,839 | 631.49 | 7,812 | 128,014.11 | 318,020 | 2,117 | 0.55× |
| ValueTypes Protobuf encode | 59 | 2,411.61 | 40,874,719 | 24.46 | 0 | 0 | 0.19× |
| ValueTypes Protobuf decode | 59 | 2,819.46 | 47,787,441 | 20.93 | 0 | 0 | 0.71× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

### 超过 BaoHuLu (golang) 的维度

- **AllTypes Protobuf encode**：本库 2,270.58 MB/s，BaoHuLu (golang) 2,004.14 MB/s，本库快 **1.13×**。
  - 原因：两者做的是同一类工作（每个 map entry 都写 tag、长度、key、value），而且 quick-protobuf 做得更多：`get_size()` 先算整棵树，写 `next`/`children` 时 `Writer::write_message` 又各算一次，每次编码共遍历 map entry 12,726 次，BaoHuLu 只需 7,070 次（顶层 1 次，`next`、`children[0]` 各 2 次）。2026-12-26 在 Apple M5 上的拆解实验：只遍历一遍全部 4,243 个 map entry、不编码，Go 需要 18.0 µs（4.24 ns/entry，`for range` 每个元素一次非内联的 `runtime.mapIterNext` 调用），Rust 只要 2.18 µs（0.51 ns/entry，hashbrown 迭代器内联为按控制字节组的位掩码扫描）。按访问次数折算，map 迭代在 BaoHuLu 中约占 25~30 µs（2026-12-31 Apple M5 Ultra profile：约 61%），在 quick-protobuf 中约 6.5 µs。2026-12-31 起 BaoHuLu 写字节的部分（tag 在生成时展开为字节常量、`AppendVarint` 的 1 字节快路径内联、ValueTypes 这类定长标量 message 单遍写入后回填长度）降到约 15 µs，已少于 quick-protobuf 的约 30 µs；剩下的差距全部来自 Go 的 map 迭代开销，而不是 quick-protobuf 少做了工作。（整棵树的 size 计算：quick-protobuf `get_size()` 4.45 µs，BaoHuLu `ProtobufSize()` 20.0 µs，差别同样主要来自 map 迭代。）

### 低于 BaoHuLu (golang) 的维度

- **AllTypes Protobuf decode**：本库 631.49 MB/s，BaoHuLu (golang) 1,155.44 MB/s，本库为 BaoHuLu (golang) 的 **0.55×**。
- **ValueTypes Protobuf encode**：本库 2,411.61 MB/s，BaoHuLu (golang) 12,887.72 MB/s，本库为 BaoHuLu (golang) 的 **0.19×**。
- **ValueTypes Protobuf decode**：本库 2,819.46 MB/s，BaoHuLu (golang) 3,951.77 MB/s，本库为 BaoHuLu (golang) 的 **0.71×**。

AllTypes 编码 35,602.7 ns/op（BaoHuLu 的 1.13×），ValueTypes 编码 24.5 ns/op（BaoHuLu 的 0.19×；`get_size()` + 带边界检查的 `BytesWriter` 写入，对 59 字节消息固定开销偏高）。AllTypes 解码为 BaoHuLu 的 0.55×（2,117 allocs/op）；附录中零拷贝 `Cow` 版本降到 290 allocs/op、114,563.5 ns/op，只把 map 换成 hashbrown（foldhash）的版本为 100,612.7 ns/op（主指标 128,014.1 ns/op），说明逐条复制字符串/bytes 和 std SipHash-1-3 哈希插入 map 都是 AllTypes 解码的显著成本；但单独去掉其中任一项后仍慢于 BaoHuLu（69,964.0 ns/op），差距主要与 BaoHuLu `Readonly*` + `Reset()` 复用 map/slice 容量有关（62 allocs/op）。ValueTypes 解码为 BaoHuLu 的 0.71×。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufDecodeBorrowed` | 705.63 | 8,729 | 114,563.54 | 292,508 | 290 |
| `AllTypes_ProtobufDecodeHashbrown` | 803.47 | 9,939 | 100,612.70 | 317,420 | 2,117 |
| `AllTypes_ProtobufEncodeHashbrown` | 2,577.93 | 31,890 | 31,358.07 | 0 | 0 |

- `AllTypes_ProtobufDecodeBorrowed`：pb-rs 默认生成的 `Cow<'a, str>` / `Cow<'a, [u8]>` 版本：字符串和 bytes 直接借用输入（零拷贝），只剩 map/Vec 本身的分配。
- `AllTypes_ProtobufDecodeHashbrown`：与主指标相同的 owned 生成代码，只把 map 换成 `hashbrown::HashMap`（hasher 从 std SipHash-1-3 换成 foldhash），用于量化 hasher 的成本。
- `AllTypes_ProtobufEncodeHashbrown`：与主指标相同的 owned 生成代码，但 map 为 `hashbrown::HashMap`（foldhash）。

## Rust 构建与测量方式

- 编译器：rustc 1.100.1 (20ddd0171 2026-11-25)；`RUSTFLAGS=-C target-cpu=native`；release profile：`opt-level=3`、`lto="fat"`、`codegen-units=1`；依赖版本由 `rust/Cargo.lock` 固定。
- 计时：先做 N 翻倍的 ramp（同时作为预热）估算 ns/op，再按 benchtime 计算固定迭代次数，运行 3 个样本，取 ns/op 中位数（与 `go test -count` 的口径一致）。
- B/op、allocs/op：在计时之外单独运行最多 1,000 次，通过包装默认 `System` 分配器的计数 `GlobalAlloc` 统计每次操作的 `alloc`/`realloc` 次数和请求字节数（`realloc` 记为一次分配，类似 Go `append` 扩容）；计时循环中计数器关闭，不影响耗时。
- 解码计时包含上一次结果的 drop（释放内存）；Go 的 GC 则由后台 worker 并发完成，两者的内存回收成本计入方式不同。
- 编码输入：先在代码中构造结构体（`rust/src/benchdata.rs`，逐字段对应 Go 的 `benchdata.NewAllTypes()` / `NewValueTypes()`，map 预分配 101 容量），再通过结构体对象序列化；运行前校验构造出的结构体与 canonical 数据解码结果完全相等。计时循环写出的字节经过 `black_box`，防止编译器省略任何写入。
- 正确性：运行前先用 canonical 数据校验解码结果与编码输出（JSON 用 serde_json 做语义比较，protobuf 用 prost 重新解码比较）；每个编码 benchmark 计时结束后，再校验计时循环本身留在 buffer 中的输出。本库实际输出：AllTypes_ProtobufEncode 80,839 字节，ValueTypes_ProtobufEncode 59 字节。

## 复现方式

```bash
cd test/benchmark
taskpolicy -t 0 -l 0 ./rust/run.sh --libs quick_protobuf --samples 3 --duration-ms 1000
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
