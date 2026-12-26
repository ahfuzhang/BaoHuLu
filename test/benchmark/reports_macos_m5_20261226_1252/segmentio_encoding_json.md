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
| AllTypes JSON encode | 128,234 | 205.98 | 1,606 | 622,555.00 | 307,937 | 8,354 | 0.13× |
| AllTypes JSON decode | 128,234 | 292.07 | 2,278 | 439,052.00 | 286,073 | 2,607 | 0.52× |
| ValueTypes JSON encode | 232 | 1,568.63 | 6,761,325 | 147.90 | 240 | 1 | 0.59× |
| ValueTypes JSON decode | 232 | 1,102.66 | 4,752,852 | 210.40 | 0 | 0 | 1.25× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

### 超过 BaoHuLu 的维度

- **ValueTypes JSON decode**：本库 1,102.66 MB/s，BaoHuLu 879.79 MB/s，本库快 **1.25×**。
  - 原因：segmentio/encoding/json 的手写扫描器配合反射字段缓存，可以直接把 232 字节 JSON 写入 14 个标量字段，避免 BaoHuLu 的 `fastjson` AST 构建和第二次遍历；小消息上固定开销更低。

### 低于 BaoHuLu 的维度

- **AllTypes JSON encode**：本库 205.98 MB/s，BaoHuLu 1,533.02 MB/s，本库为 BaoHuLu 的 **0.13×**。
- **AllTypes JSON decode**：本库 292.07 MB/s，BaoHuLu 566.54 MB/s，本库为 BaoHuLu 的 **0.52×**。
- **ValueTypes JSON encode**：本库 1,568.63 MB/s，BaoHuLu 2,655.98 MB/s，本库为 BaoHuLu 的 **0.59×**。

ValueTypes 解码可以利用其手写扫描器获得很好的吞吐；但 AllTypes 的复杂 map/嵌套结构仍需要约 2,607 allocs/op，编码也因反射和 map 处理产生约 8,354 allocs/op。

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test ./segmentio_encoding_json -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
