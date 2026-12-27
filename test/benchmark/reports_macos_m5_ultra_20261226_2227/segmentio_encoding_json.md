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
| AllTypes JSON encode | 128,234 | 214.53 | 1,673 | 597,757.00 | 308,573 | 8,354 | 0.14× |
| AllTypes JSON decode | 128,234 | 298.44 | 2,327 | 429,679.00 | 286,074 | 2,607 | 0.51× |
| ValueTypes JSON encode | 232 | 1,651.25 | 7,117,438 | 140.50 | 240 | 1 | 0.64× |
| ValueTypes JSON decode | 232 | 1,158.84 | 4,995,005 | 200.20 | 0 | 0 | 1.29× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

### 超过 BaoHuLu (golang) 的维度

- **ValueTypes JSON decode**：本库 1,158.84 MB/s，BaoHuLu (golang) 896.45 MB/s，本库快 **1.29×**。
  - 原因：segmentio/encoding/json 的手写扫描器配合反射字段缓存，可以直接把 232 字节 JSON 写入 14 个标量字段，避免 BaoHuLu 的 `fastjson` AST 构建和第二次遍历；小消息上固定开销更低。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 214.53 MB/s，BaoHuLu (golang) 1,493.58 MB/s，本库为 BaoHuLu (golang) 的 **0.14×**。
- **AllTypes JSON decode**：本库 298.44 MB/s，BaoHuLu (golang) 585.94 MB/s，本库为 BaoHuLu (golang) 的 **0.51×**。
- **ValueTypes JSON encode**：本库 1,651.25 MB/s，BaoHuLu (golang) 2,590.44 MB/s，本库为 BaoHuLu (golang) 的 **0.64×**。

ValueTypes 解码可以利用其手写扫描器获得很好的吞吐；但 AllTypes 的复杂 map/嵌套结构仍需要约 2,607 allocs/op，编码也因反射和 map 处理产生约 8,354 allocs/op。

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./segmentio_encoding_json -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
