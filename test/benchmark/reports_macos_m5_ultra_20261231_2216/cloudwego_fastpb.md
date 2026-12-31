# cloudwego/fastpb (golang) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | cloudwego/fastpb (golang) |
| 版本 | v0.0.6 |
| 语言 | Go |
| 仓库 | https://github.com/cloudwego/fastpb |
| 测试目录 | `test/benchmark/cloudwego_fastpb` |
| 调用 API | `FastWrite(buf)`（调用方先 `Size()`）/ `fastpb.ReadMessage` |

## 实现说明

protoc-gen-fastpb 在 google protobuf struct 上生成 `FastWrite`/`Size` 和 `FastRead` 方法，通过手写顺序读写绕过官方运行时反射。`FastWrite` 要求调用方先分配足够的 buffer，本 benchmark 在计时循环内调用 `Size()` 并按需切片复用 buffer；分配版在附录。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes JSON decode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON encode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON decode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes Protobuf encode | 80,839 | 729.20 | 9,020 | 110,860.00 | 0 | 0 | 0.53× |
| AllTypes Protobuf decode | 80,839 | 406.23 | 5,025 | 199,000.00 | 290,498 | 2,524 | 0.35× |
| ValueTypes Protobuf encode | 59 | 1,599.35 | 27,107,617 | 36.89 | 0 | 0 | 0.13× |
| ValueTypes Protobuf decode | 59 | 959.19 | 16,257,519 | 61.51 | 0 | 0 | 0.28× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes Protobuf encode**：本库 729.20 MB/s，BaoHuLu (golang) 1,378.35 MB/s，本库为 BaoHuLu (golang) 的 **0.53×**。
- **AllTypes Protobuf decode**：本库 406.23 MB/s，BaoHuLu (golang) 1,151.82 MB/s，本库为 BaoHuLu (golang) 的 **0.35×**。
- **ValueTypes Protobuf encode**：本库 1,599.35 MB/s，BaoHuLu (golang) 12,742.98 MB/s，本库为 BaoHuLu (golang) 的 **0.13×**。
- **ValueTypes Protobuf decode**：本库 959.19 MB/s，BaoHuLu (golang) 3,434.23 MB/s，本库为 BaoHuLu (golang) 的 **0.28×**。

fastpb 在 ValueTypes 上比官方运行时快，但 AllTypes 编解码仍需处理大量 map/嵌套分配（解码约 2,524 allocs/op）；`Size()` + `FastWrite` 两次遍历和通用 map 处理使其在复杂消息上低于 BaoHuLu/vtprotobuf。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeAlloc` | 679.94 | 8,411 | 118,892.00 | 81,920 | 1 |
| `ValueTypes_ProtobufEncodeAlloc` | 1,297.56 | 21,992,523 | 45.47 | 64 | 1 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./cloudwego_fastpb -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
