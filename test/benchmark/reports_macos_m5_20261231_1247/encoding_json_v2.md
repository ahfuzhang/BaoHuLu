# encoding/json/v2 (golang) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | encoding/json/v2 (golang) |
| 版本 | Go stdlib (Go 1.27.5) |
| 语言 | Go |
| 仓库 | https://pkg.go.dev/encoding/json/v2 |
| 测试目录 | `test/benchmark/encoding_json_v2` |
| 调用 API | `jsonv2.Marshal` / `jsonv2.Unmarshal` |

## 实现说明

Go 标准库下一代 JSON API（`encoding/json/v2`）。在 Go 1.27.5 中默认启用；相比 v1 重新设计了编码/解码管线，但在本 benchmark 中仍使用通用反射路径，并对 map 做确定性排序。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 511.80 | 3,991 | 250,557.00 | 132,543 | 89 | 0.35× |
| AllTypes JSON decode | 128,234 | 238.39 | 1,859 | 537,915.00 | 283,116 | 1,966 | 0.32× |
| ValueTypes JSON encode | 232 | 604.32 | 2,604,845 | 383.90 | 352 | 2 | 0.22× |
| ValueTypes JSON decode | 232 | 421.74 | 1,817,851 | 550.10 | 0 | 0 | 0.16× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 511.80 MB/s，BaoHuLu (golang) 1,479.40 MB/s，本库为 BaoHuLu (golang) 的 **0.35×**。
- **AllTypes JSON decode**：本库 238.39 MB/s，BaoHuLu (golang) 738.20 MB/s，本库为 BaoHuLu (golang) 的 **0.32×**。
- **ValueTypes JSON encode**：本库 604.32 MB/s，BaoHuLu (golang) 2,725.88 MB/s，本库为 BaoHuLu (golang) 的 **0.22×**。
- **ValueTypes JSON decode**：本库 421.74 MB/s，BaoHuLu (golang) 2,682.39 MB/s，本库为 BaoHuLu (golang) 的 **0.16×**。

AllTypes 编码比 encoding/json v1 快很多，但仍有约 89 allocs/op 和 ~135 KB/op；AllTypes 解码仍约 1,966 allocs/op。ValueTypes 只含标量，固定反射开销占比高，与 BaoHuLu 的直接生成代码仍有差距。

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test ./encoding_json_v2 -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
