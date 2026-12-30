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
| AllTypes JSON encode | 128,234 | 456.61 | 3,561 | 280,840.00 | 151,159 | 269 | 0.40× |
| AllTypes JSON decode | 128,234 | 170.33 | 1,328 | 752,838.00 | 477,481 | 16,335 | 0.38× |
| ValueTypes JSON encode | 232 | 495.62 | 2,136,296 | 468.10 | 240 | 1 | 0.22× |
| ValueTypes JSON decode | 232 | 279.89 | 1,206,418 | 828.90 | 208 | 14 | 0.13× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 456.61 MB/s，BaoHuLu (golang) 1,151.34 MB/s，本库为 BaoHuLu (golang) 的 **0.40×**。
- **AllTypes JSON decode**：本库 170.33 MB/s，BaoHuLu (golang) 451.95 MB/s，本库为 BaoHuLu (golang) 的 **0.38×**。
- **ValueTypes JSON encode**：本库 495.62 MB/s，BaoHuLu (golang) 2,292.49 MB/s，本库为 BaoHuLu (golang) 的 **0.22×**。
- **ValueTypes JSON decode**：本库 279.89 MB/s，BaoHuLu (golang) 2,180.45 MB/s，本库为 BaoHuLu (golang) 的 **0.13×**。

对 AllTypes 的 map 和嵌套结构，默认配置仍产生大量分配（解码约 16,335 allocs/op）；这是其默认兼容路径与代码生成方案的主要差距。

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 go test ./json_iterator -run '^$' -bench . -benchmem -benchtime=1s -count=5
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
