# goccy/go-json (golang) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | goccy/go-json (golang) |
| 版本 | v0.12.0 |
| 语言 | Go |
| 仓库 | https://github.com/goccy/go-json |
| 测试目录 | `test/benchmark/goccy_go_json` |
| 调用 API | `goccyjson.Marshal` / `goccyjson.Unmarshal` |

## 实现说明

兼容 `encoding/json` 语义的反射式 JSON 库，通过反射缓存和针对常见类型的快速解码路径减少接口调用和分配。对简单标量结构体有很好的内联/零分配表现。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 409.52 | 3,194 | 313,134.00 | 132,270 | 2 | 0.24× |
| AllTypes JSON decode | 128,234 | 469.21 | 3,659 | 273,296.00 | 285,066 | 2,519 | 0.56× |
| ValueTypes JSON encode | 232 | 2,084.46 | 8,984,726 | 111.30 | 240 | 1 | 0.75× |
| ValueTypes JSON decode | 232 | 1,864.95 | 8,038,585 | 124.40 | 0 | 0 | 0.66× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 409.52 MB/s，BaoHuLu (golang) 1,695.21 MB/s，本库为 BaoHuLu (golang) 的 **0.24×**。
- **AllTypes JSON decode**：本库 469.21 MB/s，BaoHuLu (golang) 838.23 MB/s，本库为 BaoHuLu (golang) 的 **0.56×**。
- **ValueTypes JSON encode**：本库 2,084.46 MB/s，BaoHuLu (golang) 2,787.79 MB/s，本库为 BaoHuLu (golang) 的 **0.75×**。
- **ValueTypes JSON decode**：本库 1,864.95 MB/s，BaoHuLu (golang) 2,819.98 MB/s，本库为 BaoHuLu (golang) 的 **0.66×**。

ValueTypes 解码是 goccy 的强项：14 个标量字段直接扫描写入，0 allocs/op，为 BaoHuLu 的 0.66×。但 AllTypes 的 15 个 map、嵌套对象和大量 key 需要约 2,519 allocs/op。

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./goccy_go_json -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
