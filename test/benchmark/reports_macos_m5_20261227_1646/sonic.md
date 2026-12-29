# bytedance/sonic (golang) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | bytedance/sonic (golang) |
| 版本 | v1.16.0 |
| 语言 | Go |
| 仓库 | https://github.com/bytedance/sonic |
| 测试目录 | `test/benchmark/sonic` |
| 调用 API | `sonic.Marshal` / `sonic.Unmarshal` |

## 实现说明

字节跳动开源的高性能 JSON 库，使用 JIT（amd64）或汇编/反射缓存（arm64）加速字段查找。本 benchmark 使用顶层 `Marshal`/`Unmarshal` 默认配置，不启用需要额外兼容性取舍的选项。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 599.00 | 4,671 | 214,080.00 | 135,694 | 46 | 0.40× |
| AllTypes JSON decode | 128,234 | 563.54 | 4,395 | 227,552.00 | 309,221 | 1,105 | 0.96× |
| ValueTypes JSON encode | 232 | 826.21 | 3,561,254 | 280.80 | 260 | 2 | 0.30× |
| ValueTypes JSON decode | 232 | 623.82 | 2,688,895 | 371.90 | 394 | 3 | 0.22× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 599.00 MB/s，BaoHuLu (golang) 1,488.31 MB/s，本库为 BaoHuLu (golang) 的 **0.40×**。
- **AllTypes JSON decode**：本库 563.54 MB/s，BaoHuLu (golang) 588.28 MB/s，本库为 BaoHuLu (golang) 的 **0.96×**。
- **ValueTypes JSON encode**：本库 826.21 MB/s，BaoHuLu (golang) 2,732.95 MB/s，本库为 BaoHuLu (golang) 的 **0.30×**。
- **ValueTypes JSON decode**：本库 623.82 MB/s，BaoHuLu (golang) 2,803.96 MB/s，本库为 BaoHuLu (golang) 的 **0.22×**。

AllTypes 解码快于 BaoHuLu（本次约 0.96×），说明其 arm64 原生汇编/优化解码路径对复杂结构有效；但 AllTypes 编码仍走通用反射路径并产生约 46 allocs/op，因此编码明显慢于 BaoHuLu 的生成代码。同时 sonic 的 AllTypes 解码分配明显高于 BaoHuLu（1,105 vs 62 allocs/op），复用场景下差距更大。

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test ./sonic -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
