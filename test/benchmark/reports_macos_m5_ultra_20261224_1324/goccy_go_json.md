# goccy/go-json 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | goccy/go-json |
| 版本 | v0.12.0 |
| 语言 | Go |
| 仓库 | https://github.com/goccy/go-json |
| 测试目录 | `test/benchmark/goccy_go_json` |
| 调用 API | `goccyjson.Marshal` / `goccyjson.Unmarshal` |

## 实现说明

兼容 `encoding/json` 语义的反射式 JSON 库，通过反射缓存和针对常见类型的快速解码路径减少接口调用和分配。对简单标量结构体有很好的内联/零分配表现。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 405.90 | 3,165 | 315,923.00 | 133,602 | 2 | 0.27× |
| AllTypes JSON decode | 128,234 | 462.32 | 3,605 | 277,371.00 | 285,073 | 2,519 | 0.79× |
| ValueTypes JSON encode | 232 | 2,076.99 | 8,952,551 | 111.70 | 240 | 1 | 0.79× |
| ValueTypes JSON decode | 232 | 1,785.99 | 7,698,229 | 129.90 | 0 | 0 | 1.97× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

### 超过 BaoHuLu 的维度

- **ValueTypes JSON decode**：本库 1,785.99 MB/s，BaoHuLu 905.54 MB/s，本库快 **1.97×**。
  - 原因：goccy/go-json 对 14 个标量字段的简单结构体走直接字节扫描/反射缓存路径，不需要像 BaoHuLu 那样先把整个 JSON 解析成 `fastjson` 的 Value/Object 缓存再第二遍 `Object.Visit` 写字段；同时该用例 0 allocs/op，固定开销更低。

### 低于 BaoHuLu 的维度

- **AllTypes JSON encode**：本库 405.90 MB/s，BaoHuLu 1,523.02 MB/s，本库为 BaoHuLu 的 **0.27×**。
- **AllTypes JSON decode**：本库 462.32 MB/s，BaoHuLu 583.35 MB/s，本库为 BaoHuLu 的 **0.79×**。
- **ValueTypes JSON encode**：本库 2,076.99 MB/s，BaoHuLu 2,624.43 MB/s，本库为 BaoHuLu 的 **0.79×**。

ValueTypes 解码是 goccy 的强项：14 个标量字段可以直接扫描写入，0 allocs/op，快于 BaoHuLu 先构建 `fastjson` AST 再访问字段的路径。但 AllTypes 的 15 个 map、嵌套对象和大量 key 仍需要约 2,519 allocs/op，复杂结构优势不如 BaoHuLu。

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./goccy_go_json -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
