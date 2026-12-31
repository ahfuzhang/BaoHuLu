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
| AllTypes JSON encode | 128,234 | 841.52 | 6,562 | 152,383.00 | 1,188 | 13 | 0.72× |
| AllTypes JSON decode | 128,234 | 253.97 | 1,981 | 504,914.00 | 271,250 | 2,506 | 0.49× |
| ValueTypes JSON encode | 232 | 820.37 | 3,536,068 | 282.80 | 576 | 3 | 0.35× |
| ValueTypes JSON decode | 232 | 512.82 | 2,210,433 | 452.40 | 0 | 0 | 0.26× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 841.52 MB/s，BaoHuLu (golang) 1,174.72 MB/s，本库为 BaoHuLu (golang) 的 **0.72×**。
- **AllTypes JSON decode**：本库 253.97 MB/s，BaoHuLu (golang) 523.20 MB/s，本库为 BaoHuLu (golang) 的 **0.49×**。
- **ValueTypes JSON encode**：本库 820.37 MB/s，BaoHuLu (golang) 2,355.09 MB/s，本库为 BaoHuLu (golang) 的 **0.35×**。
- **ValueTypes JSON decode**：本库 512.82 MB/s，BaoHuLu (golang) 2,008.66 MB/s，本库为 BaoHuLu (golang) 的 **0.26×**。

代码生成使 easyjson 的编码明显快于反射库，但 AllTypes 编码仍因 `jwriter` 分块/池化产生约 13 allocs/op；解码需要为 map 和嵌套指针分配，约 2,506 allocs/op，因此复杂结构明显慢于 BaoHuLu 的 `Readonly*` + `Reset()` 复用方案。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 749.27 | 5,843 | 171,145.00 | 134,872 | 14 |
| `ValueTypes_JSONEncodeAlloc` | 717.38 | 3,092,146 | 323.40 | 816 | 4 |

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 go test ./easyjson -run '^$' -bench . -benchmem -benchtime=1s -count=5
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
