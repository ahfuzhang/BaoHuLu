# encoding/json (golang) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | encoding/json (golang) |
| 版本 | Go stdlib (Go 1.27.5) |
| 语言 | Go |
| 仓库 | https://pkg.go.dev/encoding/json |
| 测试目录 | `test/benchmark/encoding_json` |
| 调用 API | `json.Marshal` / `json.Unmarshal` |

## 实现说明

Go 标准库反射式 JSON 编解码器。通过 `reflect` 遍历结构体字段，map 编码按 key 排序，解码时动态创建 map/slice/指针，并保留标准库兼容语义（例如 HTML 转义和 `omitempty`）。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 149.82 | 1,168 | 855,944.00 | 427,892 | 3,878 | 0.13× |
| AllTypes JSON decode | 128,234 | 132.64 | 1,034 | 966,767.00 | 283,249 | 1,966 | 0.29× |
| ValueTypes JSON encode | 232 | 425.38 | 1,833,517 | 545.40 | 352 | 2 | 0.19× |
| ValueTypes JSON decode | 232 | 208.45 | 898,473 | 1,113.00 | 0 | 0 | 0.10× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 149.82 MB/s，BaoHuLu (golang) 1,151.34 MB/s，本库为 BaoHuLu (golang) 的 **0.13×**。
- **AllTypes JSON decode**：本库 132.64 MB/s，BaoHuLu (golang) 451.95 MB/s，本库为 BaoHuLu (golang) 的 **0.29×**。
- **ValueTypes JSON encode**：本库 425.38 MB/s，BaoHuLu (golang) 2,292.49 MB/s，本库为 BaoHuLu (golang) 的 **0.19×**。
- **ValueTypes JSON decode**：本库 208.45 MB/s，BaoHuLu (golang) 2,180.45 MB/s，本库为 BaoHuLu (golang) 的 **0.10×**。

通用反射路径在 AllTypes 的 15 个 map、101 项 map/slice 和嵌套消息上产生大量分配（编码约 3,878 allocs/op，解码约 1,966 allocs/op），因此吞吐显著低于代码生成/专用扫描器方案。

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 go test ./encoding_json -run '^$' -bench . -benchmem -benchtime=1s -count=5
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
