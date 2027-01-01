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
| AllTypes Protobuf encode | 80,839 | 983.84 | 12,170 | 82,167.00 | 0 | 0 | 0.75× |
| AllTypes Protobuf decode | 80,839 | 567.39 | 7,019 | 142,476.00 | 288,697 | 2,506 | 0.53× |
| ValueTypes Protobuf encode | 59 | 4,693.72 | 79,554,495 | 12.57 | 0 | 0 | 0.39× |
| ValueTypes Protobuf decode | 59 | 3,045.95 | 51,626,226 | 19.37 | 0 | 0 | 1.12× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

### 超过 BaoHuLu (golang) 的维度

- **ValueTypes Protobuf decode**：本库 3,045.95 MB/s，BaoHuLu (golang) 2,730.22 MB/s，本库快 **1.12×**。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes Protobuf encode**：本库 983.84 MB/s，BaoHuLu (golang) 1,309.77 MB/s，本库为 BaoHuLu (golang) 的 **0.75×**。
- **AllTypes Protobuf decode**：本库 567.39 MB/s，BaoHuLu (golang) 1,077.54 MB/s，本库为 BaoHuLu (golang) 的 **0.53×**。
- **ValueTypes Protobuf encode**：本库 4,693.72 MB/s，BaoHuLu (golang) 11,982.13 MB/s，本库为 BaoHuLu (golang) 的 **0.39×**。

vtprotobuf 的生成代码非常精简，但本次 BaoHuLu 的单遍 `ToProtobuf` 快路径在 ValueTypes 编码/解码上都领先（编码 12.6 vs 4.9 ns/op，解码 19.4 vs 21.6 ns/op）。AllTypes 解码仍为 2,506 allocs/op（没有 BaoHuLu 的 `Readonly*` + `Reset()` 复用），AllTypes 编码也需要两次遍历 map（SizeVT + backward-fill），因此复杂消息上落后于 BaoHuLu。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeAlloc` | 943.07 | 11,666 | 85,719.00 | 81,920 | 1 |
| `ValueTypes_ProtobufEncodeAlloc` | 3,034.98 | 51,440,329 | 19.44 | 64 | 1 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test ./vtprotobuf -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
