# bytedance/sonic (golang) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | bytedance/sonic (golang) |
| 版本 | v1.16.0 |
| 语言 | Go |
| 仓库 | https://github.com/bytedance/sonic |
| 测试目录 | `test/benchmark/sonic` |
| 调用 API | `sonic.Marshal` / `sonic.Unmarshal` |

## 实现说明

字节跳动开源的高性能 JSON 库，使用 JIT（amd64）或汇编/反射缓存（arm64）加速字段查找。本 benchmark 使用顶层 `Marshal`/`Unmarshal` 默认配置，不启用需要额外兼容性取舍的选项。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 605.91 | 4,725 | 211,637.00 | 135,827 | 46 | 0.39× |
| AllTypes JSON decode | 128,234 | 575.96 | 4,491 | 222,643.00 | 306,991 | 1,105 | 1.02× |
| ValueTypes JSON encode | 232 | 826.80 | 3,563,792 | 280.60 | 260 | 2 | 0.30× |
| ValueTypes JSON decode | 232 | 609.24 | 2,626,050 | 380.80 | 401 | 3 | 0.69× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

### 超过 BaoHuLu (golang) 的维度

- **AllTypes JSON decode**：本库 575.96 MB/s，BaoHuLu (golang) 562.71 MB/s，本库快 **1.02×**。
  - 原因：bytedance/sonic v1.16.0 在 arm64 上启用了原生汇编/优化 decoder（Go 1.20+），对字符串扫描、字段匹配和常见标量/集合类型直接写入目标结构体，不需要像 BaoHuLu 的 `fastjson` 路径那样先构建完整 AST 再第二次访问字段。虽然 sonic 仍为 map/slice 分配较多内存（约 1,105 allocs/op，而 BaoHuLu 约 62 allocs/op），但解析阶段本身更快，因此 AllTypes JSON decode 为 BaoHuLu 的 1.02×；BaoHuLu 在 JSON encode 和内存复用上仍明显占优。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 605.91 MB/s，BaoHuLu (golang) 1,554.71 MB/s，本库为 BaoHuLu (golang) 的 **0.39×**。
- **ValueTypes JSON encode**：本库 826.80 MB/s，BaoHuLu (golang) 2,795.18 MB/s，本库为 BaoHuLu (golang) 的 **0.30×**。
- **ValueTypes JSON decode**：本库 609.24 MB/s，BaoHuLu (golang) 887.19 MB/s，本库为 BaoHuLu (golang) 的 **0.69×**。

AllTypes 解码快于 BaoHuLu（本次约 1.02×），说明其 arm64 原生汇编/优化解码路径对复杂结构有效；但 AllTypes 编码仍走通用反射路径并产生约 46 allocs/op，因此编码明显慢于 BaoHuLu 的生成代码。同时 sonic 的 AllTypes 解码分配明显高于 BaoHuLu（1,105 vs 62 allocs/op），复用场景下差距更大。

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test ./sonic -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
