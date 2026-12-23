# encoding/json 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | encoding/json |
| 版本 | Go stdlib (Go 1.27.5) |
| 语言 | Go |
| 仓库 | https://pkg.go.dev/encoding/json |
| 测试目录 | `test/benchmark/encoding_json` |
| 调用 API | `json.Marshal` / `json.Unmarshal` |

## 实现说明

Go 标准库反射式 JSON 编解码器。通过 `reflect` 遍历结构体字段，map 编码按 key 排序，解码时动态创建 map/slice/指针，并保留标准库兼容语义（例如 HTML 转义和 `omitempty`）。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 217.37 | 1,695 | 589,937.00 | 440,219 | 3,879 | 0.14× |
| AllTypes JSON decode | 128,234 | 196.42 | 1,532 | 652,864.00 | 283,605 | 1,966 | 0.34× |
| ValueTypes JSON encode | 232 | 582.62 | 2,511,301 | 398.20 | 352 | 2 | 0.22× |
| ValueTypes JSON decode | 232 | 336.82 | 1,451,800 | 688.80 | 0 | 0 | 0.37× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

本库在所有已测维度上都没有超过 BaoHuLu。

### 低于 BaoHuLu 的维度

- **AllTypes JSON encode**：本库 217.37 MB/s，BaoHuLu 1,538.96 MB/s，本库为 BaoHuLu 的 **0.14×**。
- **AllTypes JSON decode**：本库 196.42 MB/s，BaoHuLu 575.42 MB/s，本库为 BaoHuLu 的 **0.34×**。
- **ValueTypes JSON encode**：本库 582.62 MB/s，BaoHuLu 2,604.40 MB/s，本库为 BaoHuLu 的 **0.22×**。
- **ValueTypes JSON decode**：本库 336.82 MB/s，BaoHuLu 898.53 MB/s，本库为 BaoHuLu 的 **0.37×**。

通用反射路径在 AllTypes 的 15 个 map、101 项 map/slice 和嵌套消息上产生大量分配（编码约 3,879 allocs/op，解码约 1,966 allocs/op），因此吞吐显著低于代码生成/专用扫描器方案。

## 复现方式

```bash
cd test/benchmark
go test ./encoding_json -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
