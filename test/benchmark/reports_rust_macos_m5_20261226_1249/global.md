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
| 系统负载 | `12:51  up 8 days, 22:59, 15 users, load averages: 6.19 3.64 2.88` |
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
