# BaoHuLu (Rust) 与 Rust 生态库的序列化/反序列化性能对比

BaoHuLu 的 Rust 模板（`templates/rust`，运行库 `dependencies/rust/baohulu`）生成的代码，与 Rust 生态中 JSON 和 Protobuf 各两个最快的库（sonic-rs、simd-json、prost、quick-protobuf）在同一个进程、同一份 canonical 数据上对比 8 个维度。BaoHuLu (Rust) 为基线。代码见 [`test/benchmark/rust/`](../rust/)，口径说明见 [README](../README.md#rust-库)。

## 测试环境

| 项目 | 值 |
|---|---|
| 运行时间 | 2026-12-26T12:51:30+08:00 |
| 操作系统 | Darwin 27.0.0 |
| 架构 | arm64 |
| CPU | Apple M5（10 logical CPUs） |
| Rust | rustc 1.92.0 (ded5c06cf 2025-12-08) (Homebrew)；`RUSTFLAGS=-C target-cpu=native（run.sh 默认）`；release + `lto="fat"` + `codegen-units=1` |
| crates（Cargo.lock） | baohulu 0.1.0、foldhash 0.2.0、prost 0.14.6、quick-protobuf 0.8.1、ryu 1.0.23、simd-json 0.19.0、sonic-rs 0.5.12 |
| CPU 绑定 | macOS 上用 `taskpolicy -t 0 -l 0`（最高 QoS，调度器优先 P 核）；benchmark 为单线程 |
| 系统负载 | 运行结束时 `12:51  up 8 days, 22:59, 15 users, load averages: 6.19 3.64 2.88`（`run.sh` 开头的 release + LTO 编译会抬高 1 分钟负载；benchmark 本身单线程） |
| 计时 | ramp 预热估算 ns/op，再按 `--duration-ms` 跑固定迭代次数 × 样本数，取中位数；B/op、allocs/op 由计数分配器在计时之外统计 |

## 数据

| 消息 | JSON 字节 | Protobuf 字节 |
|---|---:|---:|
| AllTypes | 128,234 | 80,839 |
| ValueTypes | 232 | 59 |

口径：编码复用调用方 buffer（size 计算计入计时）；BaoHuLu (Rust) 解码复用同一个只读对象，每次迭代先 `reset()`（与 Go 版 BaoHuLu 相同；只读类型借用输入中的字符串，零拷贝），其它库每次新建对象并从输入复制字符串；同口径的“新建对象”和“拷贝为 owned”数字见附录。

## 校验

运行前每个库都与 canonical 数据做正确性校验（解码结果相等、编码结果语义相等），下表是各库实际输出的字节数。

| 库 | AllTypes JSON | ValueTypes JSON | AllTypes Protobuf | ValueTypes Protobuf |
|---|---:|---:|---:|---:|
| BaoHuLu (Rust) | 128,234 | 232 | 80,839 | 59 |
| sonic-rs | 128,234 | 232 | — | — |
| simd-json | 128,234 | 232 | — | — |
| prost | — | — | 80,717 | 59 |
| quick-protobuf | — | — | 80,839 | 59 |

prost 省略 map entry 中等于默认值的 key（如 key 0），AllTypes 输出少 122 字节（语义一致）；MB/s 统一按 canonical 大小计算。

## 8 个维度的排行榜

### AllTypes JSON encode

数据大小：128,234 bytes。

![AllTypes JSON encode MB/s](charts/alltypes_json_encode.svg)

![AllTypes JSON encode ops/s](charts/alltypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (Rust) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (Rust)（基线）** | 3,583.86 | 27,948 | 35,781.00 | 0 | 0 | 1.00× |
| 2 | sonic-rs | 1,913.17 | 14,919 | 67,027.00 | 0 | 0 | 0.53× |
| 3 | simd-json | 1,150.52 | 8,972 | 111,457.41 | 0 | 0 | 0.32× |

### AllTypes JSON decode

数据大小：128,234 bytes。

![AllTypes JSON decode MB/s](charts/alltypes_json_decode.svg)

![AllTypes JSON decode ops/s](charts/alltypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (Rust) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (Rust)（基线）** | 1,743.15 | 13,593 | 73,564.59 | 0 | 0 | 1.00× |
| 2 | simd-json | 765.59 | 5,970 | 167,496.62 | 1,028,337 | 1,878 | 0.44× |
| 3 | sonic-rs | 673.41 | 5,251 | 190,426.21 | 319,209 | 2,121 | 0.39× |

### ValueTypes JSON encode

数据大小：232 bytes。

![ValueTypes JSON encode MB/s](charts/valuetypes_json_encode.svg)

![ValueTypes JSON encode ops/s](charts/valuetypes_json_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (Rust) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (Rust)（基线）** | 4,637.68 | 19,990,005 | 50.02 | 0 | 0 | 1.00× |
| 2 | sonic-rs | 2,570.18 | 11,078,368 | 90.27 | 0 | 0 | 0.55× |
| 3 | simd-json | 1,357.55 | 5,851,512 | 170.90 | 0 | 0 | 0.29× |

### ValueTypes JSON decode

数据大小：232 bytes。

![ValueTypes JSON decode MB/s](charts/valuetypes_json_decode.svg)

![ValueTypes JSON decode ops/s](charts/valuetypes_json_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (Rust) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (Rust)（基线）** | 2,914.39 | 12,562,025 | 79.61 | 0 | 0 | 1.00× |
| 2 | sonic-rs | 1,752.68 | 7,554,639 | 132.37 | 0 | 0 | 0.60× |
| 3 | simd-json | 1,415.13 | 6,099,681 | 163.94 | 1,368 | 1 | 0.49× |

### AllTypes Protobuf encode

数据大小：80,839 bytes。

![AllTypes Protobuf encode MB/s](charts/alltypes_protobuf_encode.svg)

![AllTypes Protobuf encode ops/s](charts/alltypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (Rust) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (Rust)（基线）** | 8,125.57 | 100,515 | 9,948.72 | 0 | 0 | 1.00× |
| 2 | quick-protobuf | 2,182.55 | 26,999 | 37,038.81 | 0 | 0 | 0.27× |
| 3 | prost | 1,394.58 | 17,251 | 57,966.41 | 0 | 0 | 0.17× |

### AllTypes Protobuf decode

数据大小：80,839 bytes。

![AllTypes Protobuf decode MB/s](charts/alltypes_protobuf_decode.svg)

![AllTypes Protobuf decode ops/s](charts/alltypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (Rust) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (Rust)（基线）** | 2,106.73 | 26,061 | 38,371.82 | 0 | 0 | 1.00× |
| 2 | quick-protobuf | 543.60 | 6,724 | 148,711.58 | 318,020 | 2,117 | 0.26× |
| 3 | prost | 462.83 | 5,725 | 174,663.58 | 328,221 | 2,423 | 0.22× |

### ValueTypes Protobuf encode

数据大小：59 bytes。

![ValueTypes Protobuf encode MB/s](charts/valuetypes_protobuf_encode.svg)

![ValueTypes Protobuf encode ops/s](charts/valuetypes_protobuf_encode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (Rust) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (Rust)（基线）** | 8,071.14 | 136,798,906 | 7.31 | 0 | 0 | 1.00× |
| 2 | prost | 3,428.64 | 58,112,506 | 17.21 | 0 | 0 | 0.42× |
| 3 | quick-protobuf | 2,070.54 | 35,093,876 | 28.50 | 0 | 0 | 0.26× |

### ValueTypes Protobuf decode

数据大小：59 bytes。

![ValueTypes Protobuf decode MB/s](charts/valuetypes_protobuf_decode.svg)

![ValueTypes Protobuf decode ops/s](charts/valuetypes_protobuf_decode_ops.svg)

| 排名 | 库 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (Rust) |
|---:|---|---:|---:|---:|---:|---:|---:|
| 1 | **BaoHuLu (Rust)（基线）** | 5,292.43 | 89,702,189 | 11.15 | 0 | 0 | 1.00× |
| 2 | quick-protobuf | 2,794.22 | 47,359,697 | 21.11 | 0 | 0 | 0.53× |
| 3 | prost | 2,147.95 | 36,406,000 | 27.47 | 0 | 0 | 0.41× |

## BaoHuLu (Rust) 排名汇总

| 维度 | 名次 | BaoHuLu (Rust) MB/s | 最快的其它库 | 其 MB/s | BaoHuLu (Rust) / 该库 |
|---|---:|---:|---|---:|---:|
| AllTypes JSON encode | 1/3 | 3,583.86 | sonic-rs | 1,913.17 | 1.87× |
| AllTypes JSON decode | 1/3 | 1,743.15 | simd-json | 765.59 | 2.28× |
| ValueTypes JSON encode | 1/3 | 4,637.68 | sonic-rs | 2,570.18 | 1.80× |
| ValueTypes JSON decode | 1/3 | 2,914.39 | sonic-rs | 1,752.68 | 1.66× |
| AllTypes Protobuf encode | 1/3 | 8,125.57 | quick-protobuf | 2,182.55 | 3.72× |
| AllTypes Protobuf decode | 1/3 | 2,106.73 | quick-protobuf | 543.60 | 3.88× |
| ValueTypes Protobuf encode | 1/3 | 8,071.14 | prost | 3,428.64 | 2.35× |
| ValueTypes Protobuf decode | 1/3 | 5,292.43 | quick-protobuf | 2,794.22 | 1.89× |

## 为什么快

1. **单态化的泛型 helper，代码不按类型展开**：每个字段只生成一次运行库 helper 调用（codec 标记类型作为类型参数、tag 作为 const 泛型），rustc 单态化后内联，得到与手写展开相同的机器码；tag 的 varint 字节在编译期算出。
2. **读写游标始终在寄存器里**：没有任何非内联函数接收读写器的引用（慢路径按值传入并返回游标，读取器只有两个指针，编码器用 `Writer::scope` 分离出局部副本）。最初的实现把游标留在内存中，每个字段一次 store→load 依赖，ValueTypes protobuf 解码 38 ns、编码 27 ns；改成寄存器后分别约 11 ns 和 10 ns。
3. **Protobuf 单遍编码**：嵌套 message 与 map entry 的长度前缀先占 1 字节、写完回填（≥128 字节时后移一次），标量 map entry 不超过 127 字节，永远不需要计算 size；连续标量字段合成一组，按编译期求出的最大长度只检查一次容量。quick-protobuf 要先 `get_size()` 再写入、写嵌套消息时还要再算一次 size（AllTypes 编码 37,038.81 ns/op，BaoHuLu (Rust) 9,948.72 ns/op）。
4. **零拷贝 + 对象复用**：只读类型的字符串/bytes 借用输入；`reset()` 保留 map/Vec 容量，嵌套 message 进入对象池，owned 字符串/bytes 的缓冲区回到每线程池；复用对象时 AllTypes 的 JSON 与 protobuf 解码都是 0 次分配。即使按其它库的口径每次新建对象（`AllTypes_ProtobufDecodeFresh` 48,366.21 ns/op）或把结果拷贝成 owned（`AllTypes_ProtobufDecodeOwned` 84,338.15 ns/op），也快于 quick-protobuf（148,711.58 ns/op）和 prost（174,663.58 ns/op）。
5. **专用的流式 JSON 读取器**：不建 tape/DOM，也不经过 serde 的通用 visitor；字段名按长度 + 8/4/2 字节字比较（rustc 编成按长度的跳转），整数逐位累加、浮点数走 Clinger 快速路径（尾数 < 2^53 且 |指数| ≤ 22 时一次乘/除即为正确舍入），字符串 8 字节一组扫描引号/反斜杠/控制字符，只有含非 ASCII 字节时才做 UTF-8 校验。sonic-rs / simd-json 都要经过 serde 的反序列化框架，且每次解码重新分配 map 和字符串。
6. **map 使用 foldhash**：`std::collections::HashMap` + foldhash（每进程随机种子），比 prost / quick-protobuf 默认的 SipHash-1-3 快；quick-protobuf 换成 hashbrown（foldhash）的附录数字说明 hasher 只解释了一部分差距。

## 附录：变体 API

| 库 | benchmark | 说明 | MB/s | ns/op | B/op | allocs/op |
|---|---|---|---:|---:|---:|---:|
| BaoHuLu (Rust) | `AllTypes_JSONDecodeFresh` | 每次新建只读对象，不复用 | 1,175.13 | 109,123.17 | 331,891 | 911 |
| BaoHuLu (Rust) | `AllTypes_JSONEncodeAlloc` | 每次新建 `Vec<u8>` | 3,400.42 | 37,711.18 | 491,505 | 15 |
| BaoHuLu (Rust) | `AllTypes_ProtobufDecodeFresh` | 每次新建只读对象，不复用 | 1,671.39 | 48,366.21 | 158,416 | 65 |
| BaoHuLu (Rust) | `AllTypes_ProtobufDecodeOwned` | 解码后 `to_message()` 拷贝为 owned（与其它库复制字符串的口径相同） | 958.51 | 84,338.15 | 172,896 | 1,877 |
| BaoHuLu (Rust) | `AllTypes_ProtobufEncodeAlloc` | 每次新建 `Vec<u8>` | 7,279.87 | 11,104.46 | 256,881 | 11 |
| sonic-rs | `AllTypes_JSONEncodeAlloc` |  | 1,862.21 | 68,861.16 | 340,556 | 11 |
| sonic-rs | `ValueTypes_JSONEncodeAlloc` |  | 1,580.73 | 146.77 | 896 | 3 |
| simd-json | `AllTypes_JSONDecodeNoReuse` | 不复用输入拷贝和 `Buffers` | 757.15 | 169,364.60 | 1,938,023 | 1,887 |
| simd-json | `AllTypes_JSONEncodeAlloc` |  | 1,275.44 | 100,540.68 | 261,632 | 9 |
| simd-json | `ValueTypes_JSONDecodeNoReuse` | 不复用输入拷贝和 `Buffers` | 704.58 | 329.27 | 4,440 | 10 |
| simd-json | `ValueTypes_JSONEncodeAlloc` |  | 1,255.55 | 184.78 | 512 | 1 |
| prost | `AllTypes_ProtobufDecodeReuse` | 复用消息：`clear()` + `merge()` | 525.76 | 153,757.17 | 228,177 | 2,324 |
| prost | `AllTypes_ProtobufEncodeAlloc` |  | 1,393.76 | 58,000.84 | 80,717 | 1 |
| prost | `ValueTypes_ProtobufDecodeReuse` | 复用消息：`clear()` + `merge()` | 2,149.44 | 27.45 | 0 | 0 |
| prost | `ValueTypes_ProtobufEncodeAlloc` |  | 2,188.91 | 26.95 | 59 | 1 |
| quick-protobuf | `AllTypes_ProtobufDecodeBorrowed` | pb-rs 默认 `Cow` 代码，零拷贝 | 644.31 | 125,466.17 | 292,508 | 290 |
| quick-protobuf | `AllTypes_ProtobufDecodeHashbrown` | map 换成 hashbrown（foldhash） | 684.81 | 118,045.57 | 317,420 | 2,117 |
| quick-protobuf | `AllTypes_ProtobufEncodeHashbrown` | map 换成 hashbrown（foldhash） | 2,153.11 | 37,545.26 | 0 | 0 |

原始输出见 [`raw/rust.jsonl`](raw/rust.jsonl)，标准化结果见 [`results.json`](results.json)。
