# json-iterator/go (golang) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | json-iterator/go (golang) |
| 版本 | v1.1.12 |
| 语言 | Go |
| 仓库 | https://github.com/json-iterator/go |
| 测试目录 | `test/benchmark/json_iterator` |
| 调用 API | `jsoniter.Marshal` / `jsoniter.Unmarshal`（默认 ConfigDefault） |

## 实现说明

通过运行时生成/缓存的反射解码器加速字段访问的 JSON 库。本 benchmark 使用默认 `ConfigDefault` 保持与 `encoding/json` 的兼容语义，未使用可能改变行为的 `ConfigFastest`。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 436.82 | 3,406 | 293,564.00 | 151,286 | 269 | 0.26× |
| AllTypes JSON decode | 128,234 | 281.21 | 2,193 | 456,012.00 | 477,470 | 16,335 | 0.34× |
| ValueTypes JSON encode | 232 | 363.58 | 1,567,152 | 638.10 | 240 | 1 | 0.12× |
| ValueTypes JSON decode | 232 | 433.81 | 1,869,858 | 534.80 | 208 | 14 | 0.15× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 436.82 MB/s，BaoHuLu (golang) 1,692.61 MB/s，本库为 BaoHuLu (golang) 的 **0.26×**。
- **AllTypes JSON decode**：本库 281.21 MB/s，BaoHuLu (golang) 833.77 MB/s，本库为 BaoHuLu (golang) 的 **0.34×**。
- **ValueTypes JSON encode**：本库 363.58 MB/s，BaoHuLu (golang) 2,953.53 MB/s，本库为 BaoHuLu (golang) 的 **0.12×**。
- **ValueTypes JSON decode**：本库 433.81 MB/s，BaoHuLu (golang) 2,820.67 MB/s，本库为 BaoHuLu (golang) 的 **0.15×**。

对 AllTypes 的 map 和嵌套结构，默认配置仍产生大量分配（解码约 16,335 allocs/op）；这是其默认兼容路径与代码生成方案的主要差距。

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./json_iterator -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
