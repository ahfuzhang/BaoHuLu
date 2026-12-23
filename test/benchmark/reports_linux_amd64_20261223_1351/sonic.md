# bytedance/sonic 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | bytedance/sonic |
| 版本 | v1.16.0 |
| 语言 | Go |
| 仓库 | https://github.com/bytedance/sonic |
| 测试目录 | `test/benchmark/sonic` |
| 调用 API | `sonic.Marshal` / `sonic.Unmarshal` |

## 实现说明

字节跳动开源的高性能 JSON 库，使用 JIT（amd64）或汇编/反射缓存（arm64）加速字段查找。本 benchmark 使用顶层 `Marshal`/`Unmarshal` 默认配置，不启用需要额外兼容性取舍的选项。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 1,034.65 | 8,068 | 123,939.00 | 141,463 | 46 | 0.91× |
| AllTypes JSON decode | 128,234 | 349.06 | 2,722 | 367,370.00 | 413,442 | 1,428 | 0.85× |
| ValueTypes JSON encode | 232 | 1,486.23 | 6,406,150 | 156.10 | 270 | 2 | 0.65× |
| ValueTypes JSON decode | 232 | 670.71 | 2,891,009 | 345.90 | 280 | 2 | 0.98× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

本库在所有已测维度上都没有超过 BaoHuLu。

### 低于 BaoHuLu 的维度

- **AllTypes JSON encode**：本库 1,034.65 MB/s，BaoHuLu 1,134.35 MB/s，本库为 BaoHuLu 的 **0.91×**。
- **AllTypes JSON decode**：本库 349.06 MB/s，BaoHuLu 409.13 MB/s，本库为 BaoHuLu 的 **0.85×**。
- **ValueTypes JSON encode**：本库 1,486.23 MB/s，BaoHuLu 2,299.31 MB/s，本库为 BaoHuLu 的 **0.65×**。
- **ValueTypes JSON decode**：本库 670.71 MB/s，BaoHuLu 686.80 MB/s，本库为 BaoHuLu 的 **0.98×**。

amd64 上 sonic 启用 JIT 编解码器，表现与 arm64 明显不同：AllTypes 编码提升到 BaoHuLu 的约 0.91×（arm64 约 0.39×），但 `sonic.Marshal` 每次返回新 buffer，仍有约 46 allocs/op、~141 KB/op；AllTypes 解码则落后于 BaoHuLu（约 0.85×），分配约 1,428 allocs/op、~413 KB/op（BaoHuLu 为 62 allocs/op）。ValueTypes 解码与 BaoHuLu 基本持平（约 0.98×），ValueTypes 编码约 0.65×。

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 go test ./sonic -run '^$' -bench . -benchmem -benchtime=1s -count=5
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
