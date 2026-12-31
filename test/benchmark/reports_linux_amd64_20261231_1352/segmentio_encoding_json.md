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
| AllTypes JSON encode | 128,234 | 137.64 | 1,073 | 931,693.00 | 308,075 | 8,354 | 0.12× |
| AllTypes JSON decode | 128,234 | 209.28 | 1,632 | 612,733.00 | 286,074 | 2,607 | 0.39× |
| ValueTypes JSON encode | 232 | 1,081.59 | 4,662,005 | 214.50 | 240 | 1 | 0.46× |
| ValueTypes JSON decode | 232 | 872.51 | 3,760,812 | 265.90 | 0 | 0 | 0.43× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 137.64 MB/s，BaoHuLu (golang) 1,182.98 MB/s，本库为 BaoHuLu (golang) 的 **0.12×**。
- **AllTypes JSON decode**：本库 209.28 MB/s，BaoHuLu (golang) 542.20 MB/s，本库为 BaoHuLu (golang) 的 **0.39×**。
- **ValueTypes JSON encode**：本库 1,081.59 MB/s，BaoHuLu (golang) 2,354.13 MB/s，本库为 BaoHuLu (golang) 的 **0.46×**。
- **ValueTypes JSON decode**：本库 872.51 MB/s，BaoHuLu (golang) 2,010.40 MB/s，本库为 BaoHuLu (golang) 的 **0.43×**。

ValueTypes 解码可以利用其手写扫描器获得很好的吞吐；但 AllTypes 的复杂 map/嵌套结构仍需要约 2,607 allocs/op，编码也因反射和 map 处理产生约 8,354 allocs/op。

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 go test ./segmentio_encoding_json -run '^$' -bench . -benchmem -benchtime=1s -count=5
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
