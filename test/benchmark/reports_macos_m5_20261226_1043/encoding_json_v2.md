# encoding/json/v2 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | encoding/json/v2 |
| 版本 | Go stdlib (Go 1.27.5) |
| 语言 | Go |
| 仓库 | https://pkg.go.dev/encoding/json/v2 |
| 测试目录 | `test/benchmark/encoding_json_v2` |
| 调用 API | `jsonv2.Marshal` / `jsonv2.Unmarshal` |

## 实现说明

Go 标准库下一代 JSON API（`encoding/json/v2`）。在 Go 1.27.5 中默认启用；相比 v1 重新设计了编码/解码管线，但在本 benchmark 中仍使用通用反射路径，并对 map 做确定性排序。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 510.29 | 3,979 | 251,297.00 | 132,543 | 89 | 0.34× |
| AllTypes JSON decode | 128,234 | 236.05 | 1,841 | 543,239.00 | 283,119 | 1,966 | 0.40× |
| ValueTypes JSON encode | 232 | 593.35 | 2,557,545 | 391.00 | 352 | 2 | 0.22× |
| ValueTypes JSON decode | 232 | 400.55 | 1,726,519 | 579.20 | 0 | 0 | 0.44× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

本库在所有已测维度上都没有超过 BaoHuLu。

### 低于 BaoHuLu 的维度

- **AllTypes JSON encode**：本库 510.29 MB/s，BaoHuLu 1,515.64 MB/s，本库为 BaoHuLu 的 **0.34×**。
- **AllTypes JSON decode**：本库 236.05 MB/s，BaoHuLu 583.10 MB/s，本库为 BaoHuLu 的 **0.40×**。
- **ValueTypes JSON encode**：本库 593.35 MB/s，BaoHuLu 2,722.05 MB/s，本库为 BaoHuLu 的 **0.22×**。
- **ValueTypes JSON decode**：本库 400.55 MB/s，BaoHuLu 902.72 MB/s，本库为 BaoHuLu 的 **0.44×**。

AllTypes 编码比 encoding/json v1 快很多，但仍有约 89 allocs/op 和 ~135 KB/op；AllTypes 解码仍约 1,966 allocs/op。ValueTypes 只含标量，固定反射开销占比高，与 BaoHuLu 的直接生成代码仍有差距。

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test ./encoding_json_v2 -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
