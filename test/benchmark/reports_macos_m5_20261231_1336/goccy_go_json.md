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
| AllTypes JSON encode | 128,234 | 386.99 | 3,018 | 331,361.00 | 132,249 | 2 | 0.25× |
| AllTypes JSON decode | 128,234 | 450.63 | 3,514 | 284,569.00 | 282,420 | 2,518 | 0.59× |
| ValueTypes JSON encode | 232 | 2,027.97 | 8,741,259 | 114.40 | 240 | 1 | 0.75× |
| ValueTypes JSON decode | 232 | 1,710.91 | 7,374,631 | 135.60 | 0 | 0 | 0.63× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 386.99 MB/s，BaoHuLu (golang) 1,561.24 MB/s，本库为 BaoHuLu (golang) 的 **0.25×**。
- **AllTypes JSON decode**：本库 450.63 MB/s，BaoHuLu (golang) 763.45 MB/s，本库为 BaoHuLu (golang) 的 **0.59×**。
- **ValueTypes JSON encode**：本库 2,027.97 MB/s，BaoHuLu (golang) 2,722.05 MB/s，本库为 BaoHuLu (golang) 的 **0.75×**。
- **ValueTypes JSON decode**：本库 1,710.91 MB/s，BaoHuLu (golang) 2,737.14 MB/s，本库为 BaoHuLu (golang) 的 **0.63×**。

ValueTypes 解码是 goccy 的强项：14 个标量字段直接扫描写入，0 allocs/op，为 BaoHuLu 的 0.63×。但 AllTypes 的 15 个 map、嵌套对象和大量 key 需要约 2,518 allocs/op。

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test ./goccy_go_json -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
