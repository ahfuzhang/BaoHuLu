# mailru/easyjson (golang) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | mailru/easyjson (golang) |
| 版本 | v0.9.2 |
| 语言 | Go |
| 仓库 | https://github.com/mailru/easyjson |
| 测试目录 | `test/benchmark/easyjson` |
| 调用 API | easyjson 生成的 `MarshalEasyJSON` / `UnmarshalJSON`；编码主指标复用 `jwriter.Writer` 与 buffer |

## 实现说明

easyjson 通过代码生成消除反射，生成的 `MarshalEasyJSON` 直接写入 `jwriter.Writer`，`UnmarshalJSON` 使用 `jlexer.Lexer` 扫描字段。本 benchmark 的模型在 `gen/easyjson`，由 easyjson 0.9.2 生成；编码主指标复用 `jwriter.Writer` 和调用方 buffer，分配版 `MarshalJSON` 放在附录。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 841.15 | 6,559 | 152,451.00 | 1,199 | 13 | 0.73× |
| AllTypes JSON decode | 128,234 | 251.62 | 1,962 | 509,640.00 | 271,250 | 2,506 | 0.56× |
| ValueTypes JSON encode | 232 | 817.19 | 3,522,367 | 283.90 | 576 | 3 | 0.36× |
| ValueTypes JSON decode | 232 | 513.50 | 2,213,369 | 451.80 | 0 | 0 | 0.24× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 841.15 MB/s，BaoHuLu (golang) 1,151.34 MB/s，本库为 BaoHuLu (golang) 的 **0.73×**。
- **AllTypes JSON decode**：本库 251.62 MB/s，BaoHuLu (golang) 451.95 MB/s，本库为 BaoHuLu (golang) 的 **0.56×**。
- **ValueTypes JSON encode**：本库 817.19 MB/s，BaoHuLu (golang) 2,292.49 MB/s，本库为 BaoHuLu (golang) 的 **0.36×**。
- **ValueTypes JSON decode**：本库 513.50 MB/s，BaoHuLu (golang) 2,180.45 MB/s，本库为 BaoHuLu (golang) 的 **0.24×**。

代码生成使 easyjson 的编码明显快于反射库，但 AllTypes 编码仍因 `jwriter` 分块/池化产生约 13 allocs/op；解码需要为 map 和嵌套指针分配，约 2,506 allocs/op，因此复杂结构明显慢于 BaoHuLu 的 `Readonly*` + `Reset()` 复用方案。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 750.12 | 5,850 | 170,952.00 | 135,242 | 14 |
| `ValueTypes_JSONEncodeAlloc` | 714.51 | 3,079,766 | 324.70 | 816 | 4 |

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 go test ./easyjson -run '^$' -bench . -benchmem -benchtime=1s -count=5
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
