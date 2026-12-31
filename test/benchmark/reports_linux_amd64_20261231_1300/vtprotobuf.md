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
| AllTypes Protobuf encode | 80,839 | 637.57 | 7,887 | 126,792.00 | 0 | 0 | 0.72× |
| AllTypes Protobuf decode | 80,839 | 338.99 | 4,193 | 238,471.00 | 288,699 | 2,506 | 0.48× |
| ValueTypes Protobuf encode | 59 | 2,493.66 | 42,265,427 | 23.66 | 0 | 0 | 0.25× |
| ValueTypes Protobuf decode | 59 | 1,949.77 | 33,046,927 | 30.26 | 0 | 0 | 0.77× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes Protobuf encode**：本库 637.57 MB/s，BaoHuLu (golang) 883.64 MB/s，本库为 BaoHuLu (golang) 的 **0.72×**。
- **AllTypes Protobuf decode**：本库 338.99 MB/s，BaoHuLu (golang) 708.52 MB/s，本库为 BaoHuLu (golang) 的 **0.48×**。
- **ValueTypes Protobuf encode**：本库 2,493.66 MB/s，BaoHuLu (golang) 9,828.42 MB/s，本库为 BaoHuLu (golang) 的 **0.25×**。
- **ValueTypes Protobuf decode**：本库 1,949.77 MB/s，BaoHuLu (golang) 2,526.77 MB/s，本库为 BaoHuLu (golang) 的 **0.77×**。

vtprotobuf 生成代码无反射、结构精简，ValueTypes 编码为 BaoHuLu 的 0.25×、解码为 0.77×。BaoHuLu 的编码同样用 `binary.LittleEndian` 写 fixed 字段；解码方面，`UnmarshalVT` 对每个 tag 和每个 varint 都走通用移位循环（没有单字节快速路径），并在循环中直接读写 `dAtA[iNdEx]`/结构体字段，而 BaoHuLu 的 `FromProtobuf` 为 1/2 字节 tag 与单字节 varint 提供内联快速路径，因此在 14 个小字段的 ValueTypes 上反超。AllTypes 解码为 2,506 allocs/op（没有 BaoHuLu 的 `Readonly*` + `Reset()` 复用），AllTypes 编码需要两次遍历 map（SizeVT + backward-fill），复杂消息上为 BaoHuLu 的 0.72×（编码）/ 0.48×（解码）。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeAlloc` | 586.99 | 7,261 | 137,718.00 | 81,920 | 1 |
| `ValueTypes_ProtobufEncodeAlloc` | 1,504.72 | 25,503,698 | 39.21 | 64 | 1 |

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 go test ./vtprotobuf -run '^$' -bench . -benchmem -benchtime=1s -count=5
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
