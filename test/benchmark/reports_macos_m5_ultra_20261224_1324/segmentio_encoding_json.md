# segmentio/encoding/json 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | segmentio/encoding/json |
| 版本 | v0.5.4 |
| 语言 | Go |
| 仓库 | https://github.com/segmentio/encoding |
| 测试目录 | `test/benchmark/segmentio_encoding_json` |
| 调用 API | `segmentiojson.Marshal` / `segmentiojson.Unmarshal` |

## 实现说明

segmentio/encoding 的 JSON 子包，使用手写扫描器和反射解码缓存，目标是兼容 `encoding/json` 同时减少解析开销。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 219.23 | 1,710 | 584,929.00 | 308,319 | 8,354 | 0.14× |
| AllTypes JSON decode | 128,234 | 302.97 | 2,363 | 423,258.00 | 286,074 | 2,607 | 0.52× |
| ValueTypes JSON encode | 232 | 1,629.21 | 7,022,472 | 142.40 | 240 | 1 | 0.62× |
| ValueTypes JSON decode | 232 | 1,183.07 | 5,099,439 | 196.10 | 0 | 0 | 1.31× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

### 超过 BaoHuLu 的维度

- **ValueTypes JSON decode**：本库 1,183.07 MB/s，BaoHuLu 905.54 MB/s，本库快 **1.31×**。
  - 原因：segmentio/encoding/json 的手写扫描器配合反射字段缓存，可以直接把 232 字节 JSON 写入 14 个标量字段，避免 BaoHuLu 的 `fastjson` AST 构建和第二次遍历；小消息上固定开销更低。

### 低于 BaoHuLu 的维度

- **AllTypes JSON encode**：本库 219.23 MB/s，BaoHuLu 1,523.02 MB/s，本库为 BaoHuLu 的 **0.14×**。
- **AllTypes JSON decode**：本库 302.97 MB/s，BaoHuLu 583.35 MB/s，本库为 BaoHuLu 的 **0.52×**。
- **ValueTypes JSON encode**：本库 1,629.21 MB/s，BaoHuLu 2,624.43 MB/s，本库为 BaoHuLu 的 **0.62×**。

ValueTypes 解码可以利用其手写扫描器获得很好的吞吐；但 AllTypes 的复杂 map/嵌套结构仍需要约 2,607 allocs/op，编码也因反射和 map 处理产生约 8,354 allocs/op。

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./segmentio_encoding_json -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
