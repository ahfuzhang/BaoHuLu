# BaoHuLu (rust) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | BaoHuLu (rust) |
| 版本 | local workspace（`templates/rust` + `dependencies/rust/baohulu`） |
| 语言 | Rust |
| 仓库 | https://github.com/ahfuzhang/BaoHuLu |
| 测试目录 | `test/benchmark/rust` |
| 调用 API | 生成代码：`to_json` / `to_protobuf`（追加到复用 `Vec<u8>`）/ `ReadonlyX::from_json` / `from_protobuf`，配合 `reset()` 复用 |

## 实现说明

本仓库 `templates/rust` 生成的代码（`gen/baohulu_rust`），运行库为 `dependencies/rust/baohulu`。每个 message 生成写类型 `X`（`to_protobuf` / `to_json` 追加到复用的 `Vec<u8>`）和只读类型 `ReadonlyX<'a>`（`from_protobuf` / `from_json`）。只读类型的 string/bytes 是借用输入的 `Cow<'a, ...>`（protobuf 零拷贝；JSON 中含转义的字符串和 base64 解码出的 bytes 才分配），借用检查保证输入比解码结果活得久；`reset()` 清空字段但保留 map/Vec 容量，并把嵌套 message（递归的 `next`、`children` 的值）放进内部对象池复用。每个字段只调用一次运行库的泛型 helper（codec 标记类型作为类型参数、tag 作为 const 泛型），由 rustc 单态化并内联；读写游标从不以引用形式传给非内联函数，整段编解码函数里游标都在寄存器中。map 为 `std::collections::HashMap` + foldhash（每进程随机种子）。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 3,945.75 | 30,770 | 32,499.27 | 0 | 0 | 2.33× |
| AllTypes JSON decode | 128,234 | 1,849.28 | 14,421 | 69,342.64 | 0 | 0 | 2.21× |
| ValueTypes JSON encode | 232 | 4,799.64 | 20,688,086 | 48.34 | 0 | 0 | 1.72× |
| ValueTypes JSON decode | 232 | 3,036.09 | 13,086,607 | 76.41 | 0 | 0 | 1.08× |
| AllTypes Protobuf encode | 80,839 | 9,259.42 | 114,542 | 8,730.46 | 0 | 0 | 4.62× |
| AllTypes Protobuf decode | 80,839 | 2,242.85 | 27,745 | 36,042.95 | 0 | 0 | 1.97× |
| ValueTypes Protobuf encode | 59 | 18,718.27 | 317,258,883 | 3.15 | 0 | 0 | 1.45× |
| ValueTypes Protobuf decode | 59 | 5,338.88 | 90,489,548 | 11.05 | 0 | 0 | 1.81× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

### 超过 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 3,945.75 MB/s，BaoHuLu (golang) 1,695.21 MB/s，本库快 **2.33×**。
  - 原因：与 Go 版同样逐字段追加到复用 buffer，但：map 迭代被内联为 hashbrown 按控制字节组的位掩码扫描（Go 每个元素一次非内联的 `runtime.mapIterNext`，约占 Go `ToJSON` 的 21%）；整数格式化内联为两位查表；对象成员一律先写逗号、闭合时把第一个逗号改成 `{`，省去每个字段的“是否第一个成员”判断；写游标在整个函数内保存在寄存器中。
- **AllTypes JSON decode**：本库 1,849.28 MB/s，BaoHuLu (golang) 838.23 MB/s，本库快 **2.21×**。
  - 原因：流式解析，不建 AST（Go 版同样单遍读取，用 `jsonscan`）；字段名按 8/4/2 字节字比较；字符串借用输入，只有含转义的字符串和 base64 bytes 才需要 owned 缓冲区，而 `reset()` 会把这些缓冲区还给每线程池供下次解码复用；`reset()` 同时保留 map 容量和嵌套 message 的容器，因此复用对象时为 0 allocs/op。
- **ValueTypes JSON encode**：本库 4,799.64 MB/s，BaoHuLu (golang) 2,787.79 MB/s，本库快 **1.72×**。
  - 原因：14 个标量字段：整数两位查表格式化、浮点数用 ryu 最短表示（与 Go 输出逐字节一致），成员先写逗号最后回填 `{`，写游标在寄存器中，没有任何函数调用开销。
- **ValueTypes JSON decode**：本库 3,036.09 MB/s，BaoHuLu (golang) 2,819.98 MB/s，本库快 **1.08×**。
  - 原因：单遍流式扫描直接写字段：读取器只有两个指针、整个循环在寄存器中；字段名字比较；整数逐位累加、浮点数走 Clinger 快速路径（尾数 < 2^53 且 |指数| ≤ 22 时一次乘/除即为正确舍入结果）。Go 版（`jsonscan`）同样单遍读取，并按 ToJSON 顺序预测字段名；差别在调用方式：Go 版每个成员调用一次非内联的 `Next` 和一个泛型 helper，游标经 `*Decoder` 在内存中读写。
- **AllTypes Protobuf encode**：本库 9,259.42 MB/s，BaoHuLu (golang) 2,006.03 MB/s，本库快 **4.62×**。
  - 原因：单遍正向写入：map entry 与嵌套 message 的长度前缀先占 1 字节、写完回填（≥128 字节时整体后移一次），不需要先 `ProtobufSize()` 再写入的两遍遍历（Go 版 2026-12-31 起只对 ValueTypes 这类定长标量 message 单遍写入、回填长度，`next`/`children` 仍是两遍）；tag 在编译期算出、一次写入；标量 map entry 的长度前缀永远是 1 字节，整条 entry 只做一次容量检查；hashbrown 迭代内联。
- **AllTypes Protobuf decode**：本库 2,242.85 MB/s，BaoHuLu (golang) 1,135.76 MB/s，本库快 **1.97×**。
  - 原因：字符串和 bytes 零拷贝借用输入（Go 版要复制进 arena）；`reset()` 复用 map 容量和嵌套 message（`next`、`children` 值）的对象池；map 首次填充前数出紧邻的同字段 entry 个数一次性 reserve；tag 和 varint 的 1~2 字节快速路径内联，读取器在寄存器中。
- **ValueTypes Protobuf encode**：本库 18,718.27 MB/s，BaoHuLu (golang) 12,893.36 MB/s，本库快 **1.45×**。
  - 原因：与 Go 版同形：`to_protobuf` 是每个 message 一个非内联函数（`pb::encode` 内联生成的 `write_fields`），游标是局部变量；14 个标量字段合成一组，最大编码长度在编译期由各 codec 求和，只做一次容量检查，随后无检查写入。比 Go 版快在 store 次数：小于 128 的 varint、fixed32/float 与 tag 合成一次 store，14 个字段约 28 次 store 减到 17 次；Go 版每个字段 tag 与值分开写。（2026-12-26 之前 rust 版为 7.4 ns、慢于 Go 版：`pb::encode` 以 `&mut Writer` 调用非内联的 `write_pb`，4 个字的游标每次经内存传递；`Writer::new` 把 buffer 基址与长度合成一条 `ldp`，读到 `buf.clear()` 刚写入的长度，store-to-load forwarding 失败。现在先 `reserve` 再单独读取基址。）
- **ValueTypes Protobuf decode**：本库 5,338.88 MB/s，BaoHuLu (golang) 2,955.91 MB/s，本库快 **1.81×**。
  - 原因：按完整 tag 值（字段号 + wire type）一次 match 分派为跳转表，varint 单字节快速路径内联，读取器两个指针始终在寄存器中；Go 版每字段还要额外检查 wire type。

解码与 Go 版 BaoHuLu 同口径：复用同一个只读对象，每次迭代 `reset()` 后解码（AllTypes Protobuf 解码 0 allocs/op，JSON 解码 0 allocs/op：含转义的字符串和 base64 bytes 的缓冲区由 `reset()` 还给每线程池后复用）。附录给出每次新建对象（`*DecodeFresh`）和“解码后拷贝为 owned 写类型”（`AllTypes_ProtobufDecodeOwned`，与其它 Rust 库从输入复制字符串的口径相同）的数字。Protobuf 编码单遍写入：嵌套 message 和 map entry 的长度前缀先占 1 字节、写完回填，标量 map entry 不超过 127 字节，永远不需要计算 size；连续的标量字段合成一组，按编译期求出的最大长度只做一次容量检查。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONDecodeFresh` | 1,255.04 | 9,787 | 102,174.92 | 331,891 | 911 |
| `AllTypes_JSONEncodeAlloc` | 3,632.72 | 28,329 | 35,299.77 | 491,505 | 15 |
| `AllTypes_ProtobufDecodeFresh` | 1,737.06 | 21,488 | 46,537.96 | 158,416 | 65 |
| `AllTypes_ProtobufDecodeOwned` | 1,117.14 | 13,819 | 72,362.35 | 172,896 | 1,877 |
| `AllTypes_ProtobufEncodeAlloc` | 8,099.96 | 100,199 | 9,980.17 | 262,016 | 11 |

- `AllTypes_JSONDecodeFresh`：每次新建只读对象（不复用、不 `reset()`）。
- `AllTypes_JSONEncodeAlloc`：每次新建 `Vec<u8>` 的编码。
- `AllTypes_ProtobufDecodeFresh`：每次新建只读对象（不复用、不 `reset()`）。
- `AllTypes_ProtobufDecodeOwned`：复用只读对象解码后再 `to_message()` 拷贝成 owned 写类型（字符串、bytes、map key 全部复制），与其它 Rust 库“从输入复制字符串”的口径相同。
- `AllTypes_ProtobufEncodeAlloc`：每次新建 `Vec<u8>` 的编码。

## Rust 构建与测量方式

- 编译器：rustc 1.100.1 (20ddd0171 2026-11-25)；`RUSTFLAGS=-C target-cpu=native`；release profile：`opt-level=3`、`lto="fat"`、`codegen-units=1`；依赖版本由 `rust/Cargo.lock` 固定。
- 计时：先做 N 翻倍的 ramp（同时作为预热）估算 ns/op，再按 benchtime 计算固定迭代次数，运行 3 个样本，取 ns/op 中位数（与 `go test -count` 的口径一致）。
- B/op、allocs/op：在计时之外单独运行最多 1,000 次，通过包装默认 `System` 分配器的计数 `GlobalAlloc` 统计每次操作的 `alloc`/`realloc` 次数和请求字节数（`realloc` 记为一次分配，类似 Go `append` 扩容）；计时循环中计数器关闭，不影响耗时。
- 解码计时包含上一次结果的 drop（释放内存）；Go 的 GC 则由后台 worker 并发完成，两者的内存回收成本计入方式不同。
- 编码输入：先在代码中构造结构体（`rust/src/benchdata.rs`，逐字段对应 Go 的 `benchdata.NewAllTypes()` / `NewValueTypes()`，map 预分配 101 容量），再通过结构体对象序列化；运行前校验构造出的结构体与 canonical 数据解码结果完全相等。计时循环写出的字节经过 `black_box`，防止编译器省略任何写入。
- 正确性：运行前先用 canonical 数据校验解码结果与编码输出（JSON 用 serde_json 做语义比较，protobuf 用 prost 重新解码比较）；每个编码 benchmark 计时结束后，再校验计时循环本身留在 buffer 中的输出。本库实际输出：AllTypes_ProtobufEncode 80,839 字节，ValueTypes_ProtobufEncode 59 字节，AllTypes_JSONEncode 128,234 字节，ValueTypes_JSONEncode 232 字节。

## 复现方式

```bash
cd test/benchmark
taskpolicy -t 0 -l 0 ./rust/run.sh --libs baohulu_rust --samples 3 --duration-ms 1000
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
