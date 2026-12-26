# json-iterator/go 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | json-iterator/go |
| 版本 | v1.1.12 |
| 语言 | Go |
| 仓库 | https://github.com/json-iterator/go |
| 测试目录 | `test/benchmark/json_iterator` |
| 调用 API | `jsoniter.Marshal` / `jsoniter.Unmarshal`（默认 ConfigDefault） |

## 实现说明

通过运行时生成/缓存的反射解码器加速字段访问的 JSON 库。本 benchmark 使用默认 `ConfigDefault` 保持与 `encoding/json` 的兼容语义，未使用可能改变行为的 `ConfigFastest`。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 414.49 | 3,232 | 309,376.00 | 151,101 | 269 | 0.27× |
| AllTypes JSON decode | 128,234 | 263.77 | 2,057 | 486,164.00 | 477,256 | 16,335 | 0.47× |
| ValueTypes JSON encode | 232 | 333.24 | 1,436,369 | 696.20 | 240 | 1 | 0.12× |
| ValueTypes JSON decode | 232 | 421.74 | 1,817,851 | 550.10 | 208 | 14 | 0.49× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

本库在所有已测维度上都没有超过 BaoHuLu。

### 低于 BaoHuLu 的维度

- **AllTypes JSON encode**：本库 414.49 MB/s，BaoHuLu 1,514.12 MB/s，本库为 BaoHuLu 的 **0.27×**。
- **AllTypes JSON decode**：本库 263.77 MB/s，BaoHuLu 561.55 MB/s，本库为 BaoHuLu 的 **0.47×**。
- **ValueTypes JSON encode**：本库 333.24 MB/s，BaoHuLu 2,829.27 MB/s，本库为 BaoHuLu 的 **0.12×**。
- **ValueTypes JSON decode**：本库 421.74 MB/s，BaoHuLu 867.61 MB/s，本库为 BaoHuLu 的 **0.49×**。

对 AllTypes 的 map 和嵌套结构，默认配置仍产生大量分配（解码约 16,335 allocs/op）；这是其默认兼容路径与代码生成方案的主要差距。

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test ./json_iterator -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
