# planetscale/vtprotobuf (golang) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | planetscale/vtprotobuf (golang) |
| 版本 | v0.6.0 |
| 语言 | Go |
| 仓库 | https://github.com/planetscale/vtprotobuf |
| 测试目录 | `test/benchmark/vtprotobuf` |
| 调用 API | `MarshalToVT`（内部计算 `SizeVT` + backward-fill）/ `UnmarshalVT` |

## 实现说明

protoc-gen-go-vtproto 生成无反射的 `SizeVT`、`MarshalVT`、`MarshalToVT`、`MarshalToSizedBufferVT` 和 `UnmarshalVT`。本 benchmark 的编码主指标调用 `MarshalToVT(buf)`，因此把 `SizeVT` 计算也计入计时，与 BaoHuLu `ToProtobuf` 的安全复用 buffer API 对齐；`MarshalVT` 分配版在附录。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes JSON decode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON encode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON decode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes Protobuf encode | 80,839 | 1,136.58 | 14,060 | 71,125.00 | 0 | 0 | 0.57× |
| AllTypes Protobuf decode | 80,839 | 580.92 | 7,186 | 139,157.00 | 288,697 | 2,506 | 0.51× |
| ValueTypes Protobuf encode | 59 | 5,017.01 | 85,034,014 | 11.76 | 0 | 0 | 0.39× |
| ValueTypes Protobuf decode | 59 | 3,266.89 | 55,370,986 | 18.06 | 0 | 0 | 1.11× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

### 超过 BaoHuLu (golang) 的维度

- **ValueTypes Protobuf decode**：本库 3,266.89 MB/s，BaoHuLu (golang) 2,955.91 MB/s，本库快 **1.11×**。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes Protobuf encode**：本库 1,136.58 MB/s，BaoHuLu (golang) 2,006.03 MB/s，本库为 BaoHuLu (golang) 的 **0.57×**。
- **AllTypes Protobuf decode**：本库 580.92 MB/s，BaoHuLu (golang) 1,135.76 MB/s，本库为 BaoHuLu (golang) 的 **0.51×**。
- **ValueTypes Protobuf encode**：本库 5,017.01 MB/s，BaoHuLu (golang) 12,893.36 MB/s，本库为 BaoHuLu (golang) 的 **0.39×**。

vtprotobuf 的生成代码非常精简，但本次 BaoHuLu 的单遍 `ToProtobuf` 快路径在 ValueTypes 编码/解码上都领先（编码 11.8 vs 4.6 ns/op，解码 18.1 vs 20.0 ns/op）。AllTypes 解码仍为 2,506 allocs/op（没有 BaoHuLu 的 `Readonly*` + `Reset()` 复用），AllTypes 编码也需要两次遍历 map（SizeVT + backward-fill），因此复杂消息上落后于 BaoHuLu。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeAlloc` | 1,062.22 | 13,140 | 76,104.00 | 81,920 | 1 |
| `ValueTypes_ProtobufEncodeAlloc` | 3,041.24 | 51,546,392 | 19.40 | 64 | 1 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./vtprotobuf -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
