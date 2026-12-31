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
| AllTypes JSON encode | 128,234 | 2,734.98 | 21,328 | 46,886.71 | 0 | 0 | 2.33× |
| AllTypes JSON decode | 128,234 | 1,288.38 | 10,047 | 99,531.17 | 0 | 0 | 2.46× |
| ValueTypes JSON encode | 232 | 2,820.15 | 12,155,838 | 82.27 | 0 | 0 | 1.20× |
| ValueTypes JSON decode | 232 | 2,224.57 | 9,588,647 | 104.29 | 0 | 0 | 1.11× |
| AllTypes Protobuf encode | 80,839 | 6,622.91 | 81,927 | 12,205.97 | 0 | 0 | 7.50× |
| AllTypes Protobuf decode | 80,839 | 1,250.89 | 15,474 | 64,625.19 | 0 | 0 | 1.77× |
| ValueTypes Protobuf encode | 59 | 7,794.95 | 132,117,849 | 7.57 | 0 | 0 | 0.79× |
| ValueTypes Protobuf decode | 59 | 2,686.83 | 45,539,414 | 21.96 | 0 | 0 | 1.06× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

### 超过 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 2,734.98 MB/s，BaoHuLu (golang) 1,174.72 MB/s，本库快 **2.33×**。
  - 原因：与 Go 版同样逐字段追加到复用 buffer，但：map 迭代被内联为 hashbrown 按控制字节组的位掩码扫描（Go 每个元素一次非内联的 `runtime.mapIterNext`，约占 Go `ToJSON` 的 21%）；整数格式化内联为两位查表；对象成员一律先写逗号、闭合时把第一个逗号改成 `{`，省去每个字段的“是否第一个成员”判断；写游标在整个函数内保存在寄存器中。
- **AllTypes JSON decode**：本库 1,288.38 MB/s，BaoHuLu (golang) 523.20 MB/s，本库快 **2.46×**。
  - 原因：流式解析，不建 AST（Go 版同样单遍读取，用 `jsonscan`）；字段名按 8/4/2 字节字比较；字符串借用输入，只有含转义的字符串和 base64 bytes 才需要 owned 缓冲区，而 `reset()` 会把这些缓冲区还给每线程池供下次解码复用；`reset()` 同时保留 map 容量和嵌套 message 的容器，因此复用对象时为 0 allocs/op。
- **ValueTypes JSON encode**：本库 2,820.15 MB/s，BaoHuLu (golang) 2,355.09 MB/s，本库快 **1.20×**。
  - 原因：14 个标量字段：整数两位查表格式化、浮点数用 ryu 最短表示（与 Go 输出逐字节一致），成员先写逗号最后回填 `{`，写游标在寄存器中，没有任何函数调用开销。
- **ValueTypes JSON decode**：本库 2,224.57 MB/s，BaoHuLu (golang) 2,008.66 MB/s，本库快 **1.11×**。
  - 原因：单遍流式扫描直接写字段：读取器只有两个指针、整个循环在寄存器中；字段名字比较；整数逐位累加、浮点数走 Clinger 快速路径（尾数 < 2^53 且 |指数| ≤ 22 时一次乘/除即为正确舍入结果）。Go 版（`jsonscan`）同样单遍读取，并按 ToJSON 顺序预测字段名；差别在调用方式：Go 版每个成员调用一次非内联的 `Next` 和一个泛型 helper，游标经 `*Decoder` 在内存中读写。
- **AllTypes Protobuf encode**：本库 6,622.91 MB/s，BaoHuLu (golang) 883.64 MB/s，本库快 **7.50×**。
  - 原因：单遍正向写入：map entry 与嵌套 message 的长度前缀先占 1 字节、写完回填（≥128 字节时整体后移一次），不需要 Go 版对嵌套 message 先 `ProtobufSize()` 再写入的两遍遍历；tag 在编译期算出、一次写入；标量 map entry 的长度前缀永远是 1 字节，整条 entry 只做一次容量检查；hashbrown 迭代内联。
- **AllTypes Protobuf decode**：本库 1,250.89 MB/s，BaoHuLu (golang) 708.52 MB/s，本库快 **1.77×**。
  - 原因：字符串和 bytes 零拷贝借用输入（Go 版要复制进 arena）；`reset()` 复用 map 容量和嵌套 message（`next`、`children` 值）的对象池；map 首次填充前数出紧邻的同字段 entry 个数一次性 reserve；tag 和 varint 的 1~2 字节快速路径内联，读取器在寄存器中。
- **ValueTypes Protobuf decode**：本库 2,686.83 MB/s，BaoHuLu (golang) 2,526.77 MB/s，本库快 **1.06×**。
  - 原因：按完整 tag 值（字段号 + wire type）一次 match 分派为跳转表，varint 单字节快速路径内联，读取器两个指针始终在寄存器中；Go 版每字段还要额外检查 wire type。

### 低于 BaoHuLu (golang) 的维度

- **ValueTypes Protobuf encode**：本库 7,794.95 MB/s，BaoHuLu (golang) 9,828.42 MB/s，本库为 BaoHuLu (golang) 的 **0.79×**。

解码与 Go 版 BaoHuLu 同口径：复用同一个只读对象，每次迭代 `reset()` 后解码（AllTypes Protobuf 解码 0 allocs/op，JSON 解码 0 allocs/op：含转义的字符串和 base64 bytes 的缓冲区由 `reset()` 还给每线程池后复用）。附录给出每次新建对象（`*DecodeFresh`）和“解码后拷贝为 owned 写类型”（`AllTypes_ProtobufDecodeOwned`，与其它 Rust 库从输入复制字符串的口径相同）的数字。Protobuf 编码单遍写入：嵌套 message 和 map entry 的长度前缀先占 1 字节、写完回填，标量 map entry 不超过 127 字节，永远不需要计算 size；连续的标量字段合成一组，按编译期求出的最大长度只做一次容量检查。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONDecodeFresh` | 835.88 | 6,518 | 153,411.86 | 333,915 | 911 |
| `AllTypes_JSONEncodeAlloc` | 2,491.45 | 19,429 | 51,469.59 | 491,505 | 15 |
| `AllTypes_ProtobufDecodeFresh` | 1,072.59 | 13,268 | 75,367.87 | 158,760 | 65 |
| `AllTypes_ProtobufDecodeOwned` | 618.32 | 7,649 | 130,739.52 | 173,240 | 1,877 |
| `AllTypes_ProtobufEncodeAlloc` | 5,674.26 | 70,192 | 14,246.62 | 262,016 | 11 |

- `AllTypes_JSONDecodeFresh`：每次新建只读对象（不复用、不 `reset()`）。
- `AllTypes_JSONEncodeAlloc`：每次新建 `Vec<u8>` 的编码。
- `AllTypes_ProtobufDecodeFresh`：每次新建只读对象（不复用、不 `reset()`）。
- `AllTypes_ProtobufDecodeOwned`：复用只读对象解码后再 `to_message()` 拷贝成 owned 写类型（字符串、bytes、map key 全部复制），与其它 Rust 库“从输入复制字符串”的口径相同。
- `AllTypes_ProtobufEncodeAlloc`：每次新建 `Vec<u8>` 的编码。

## Rust 构建与测量方式

- 编译器：rustc 1.99.0 (b940084d7 2026-09-28)；`RUSTFLAGS=-C target-cpu=native`；release profile：`opt-level=3`、`lto="fat"`、`codegen-units=1`；依赖版本由 `rust/Cargo.lock` 固定。
- 计时：先做 N 翻倍的 ramp（同时作为预热）估算 ns/op，再按 benchtime 计算固定迭代次数，运行 5 个样本，取 ns/op 中位数（与 `go test -count` 的口径一致）。
- B/op、allocs/op：在计时之外单独运行最多 1,000 次，通过包装默认 `System` 分配器的计数 `GlobalAlloc` 统计每次操作的 `alloc`/`realloc` 次数和请求字节数（`realloc` 记为一次分配，类似 Go `append` 扩容）；计时循环中计数器关闭，不影响耗时。
- 解码计时包含上一次结果的 drop（释放内存）；Go 的 GC 则由后台 worker 并发完成，两者的内存回收成本计入方式不同。
- 编码输入：先在代码中构造结构体（`rust/src/benchdata.rs`，逐字段对应 Go 的 `benchdata.NewAllTypes()` / `NewValueTypes()`，map 预分配 101 容量），再通过结构体对象序列化；运行前校验构造出的结构体与 canonical 数据解码结果完全相等。计时循环写出的字节经过 `black_box`，防止编译器省略任何写入。
- 正确性：运行前先用 canonical 数据校验解码结果与编码输出（JSON 用 serde_json 做语义比较，protobuf 用 prost 重新解码比较）；每个编码 benchmark 计时结束后，再校验计时循环本身留在 buffer 中的输出。本库实际输出：AllTypes_ProtobufEncode 80,839 字节，ValueTypes_ProtobufEncode 59 字节，AllTypes_JSONEncode 128,234 字节，ValueTypes_JSONEncode 232 字节。

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 ./rust/run.sh --libs baohulu_rust --samples 5 --duration-ms 1000
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
