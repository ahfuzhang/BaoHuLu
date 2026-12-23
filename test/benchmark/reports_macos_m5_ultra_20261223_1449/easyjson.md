# mailru/easyjson 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | mailru/easyjson |
| 版本 | v0.9.2 |
| 语言 | Go |
| 仓库 | https://github.com/mailru/easyjson |
| 测试目录 | `test/benchmark/easyjson` |
| 调用 API | easyjson 生成的 `MarshalEasyJSON` / `UnmarshalJSON`；编码主指标复用 `jwriter.Writer` 与 buffer |

## 实现说明

easyjson 通过代码生成消除反射，生成的 `MarshalEasyJSON` 直接写入 `jwriter.Writer`，`UnmarshalJSON` 使用 `jlexer.Lexer` 扫描字段。本 benchmark 的模型在 `gen/easyjson`，由 easyjson 0.9.2 生成；编码主指标复用 `jwriter.Writer` 和调用方 buffer，分配版 `MarshalJSON` 放在附录。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,170.06 | 9,124 | 109,596.00 | 1,203 | 13 | 0.76× |
| AllTypes JSON decode | 128,234 | 365.33 | 2,849 | 351,009.00 | 271,250 | 2,506 | 0.62× |
| ValueTypes JSON encode | 232 | 1,157.68 | 4,990,020 | 200.40 | 576 | 3 | 0.44× |
| ValueTypes JSON decode | 232 | 707.10 | 3,047,851 | 328.10 | 0 | 0 | 0.78× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

本库在所有已测维度上都没有超过 BaoHuLu。

### 低于 BaoHuLu 的维度

- **AllTypes JSON encode**：本库 1,170.06 MB/s，BaoHuLu 1,541.85 MB/s，本库为 BaoHuLu 的 **0.76×**。
- **AllTypes JSON decode**：本库 365.33 MB/s，BaoHuLu 593.67 MB/s，本库为 BaoHuLu 的 **0.62×**。
- **ValueTypes JSON encode**：本库 1,157.68 MB/s，BaoHuLu 2,630.09 MB/s，本库为 BaoHuLu 的 **0.44×**。
- **ValueTypes JSON decode**：本库 707.10 MB/s，BaoHuLu 902.72 MB/s，本库为 BaoHuLu 的 **0.78×**。

代码生成使 easyjson 的编码明显快于反射库，但 AllTypes 编码仍因 `jwriter` 分块/池化产生约 13 allocs/op；解码需要为 map 和嵌套指针分配，约 2,506 allocs/op，因此复杂结构明显慢于 BaoHuLu 的 `Readonly*` + `Reset()` 复用方案。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 1,073.10 | 8,368 | 119,499.00 | 134,761 | 14 |
| `ValueTypes_JSONEncodeAlloc` | 941.18 | 4,056,795 | 246.50 | 816 | 4 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./easyjson -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
