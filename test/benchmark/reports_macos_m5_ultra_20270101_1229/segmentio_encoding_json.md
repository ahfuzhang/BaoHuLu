# segmentio/encoding/json (golang) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | segmentio/encoding/json (golang) |
| 版本 | v0.5.4 |
| 语言 | Go |
| 仓库 | https://github.com/segmentio/encoding |
| 测试目录 | `test/benchmark/segmentio_encoding_json` |
| 调用 API | `segmentiojson.Marshal` / `segmentiojson.Unmarshal` |

## 实现说明

segmentio/encoding 的 JSON 子包，使用手写扫描器和反射解码缓存，目标是兼容 `encoding/json` 同时减少解析开销。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 217.40 | 1,695 | 589,848.00 | 308,569 | 8,354 | 0.13× |
| AllTypes JSON decode | 128,234 | 307.91 | 2,401 | 416,468.00 | 286,074 | 2,607 | 0.37× |
| ValueTypes JSON encode | 232 | 1,644.22 | 7,087,172 | 141.10 | 240 | 1 | 0.59× |
| ValueTypes JSON decode | 232 | 1,192.19 | 5,138,746 | 194.60 | 0 | 0 | 0.42× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 217.40 MB/s，BaoHuLu (golang) 1,695.21 MB/s，本库为 BaoHuLu (golang) 的 **0.13×**。
- **AllTypes JSON decode**：本库 307.91 MB/s，BaoHuLu (golang) 838.23 MB/s，本库为 BaoHuLu (golang) 的 **0.37×**。
- **ValueTypes JSON encode**：本库 1,644.22 MB/s，BaoHuLu (golang) 2,787.79 MB/s，本库为 BaoHuLu (golang) 的 **0.59×**。
- **ValueTypes JSON decode**：本库 1,192.19 MB/s，BaoHuLu (golang) 2,819.98 MB/s，本库为 BaoHuLu (golang) 的 **0.42×**。

ValueTypes 解码可以利用其手写扫描器获得很好的吞吐；但 AllTypes 的复杂 map/嵌套结构仍需要约 2,607 allocs/op，编码也因反射和 map 处理产生约 8,354 allocs/op。

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./segmentio_encoding_json -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
