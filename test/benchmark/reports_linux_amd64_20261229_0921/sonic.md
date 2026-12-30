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
| AllTypes JSON encode | 128,234 | 1,037.63 | 8,092 | 123,583.00 | 140,744 | 46 | 0.90× |
| AllTypes JSON decode | 128,234 | 351.60 | 2,742 | 364,716.00 | 412,657 | 1,428 | 0.78× |
| ValueTypes JSON encode | 232 | 1,487.18 | 6,410,256 | 156.00 | 271 | 2 | 0.65× |
| ValueTypes JSON decode | 232 | 669.36 | 2,885,170 | 346.60 | 281 | 2 | 0.31× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 1,037.63 MB/s，BaoHuLu (golang) 1,151.34 MB/s，本库为 BaoHuLu (golang) 的 **0.90×**。
- **AllTypes JSON decode**：本库 351.60 MB/s，BaoHuLu (golang) 451.95 MB/s，本库为 BaoHuLu (golang) 的 **0.78×**。
- **ValueTypes JSON encode**：本库 1,487.18 MB/s，BaoHuLu (golang) 2,292.49 MB/s，本库为 BaoHuLu (golang) 的 **0.65×**。
- **ValueTypes JSON decode**：本库 669.36 MB/s，BaoHuLu (golang) 2,180.45 MB/s，本库为 BaoHuLu (golang) 的 **0.31×**。

amd64 上 sonic 启用 JIT 编解码器，表现与 arm64 明显不同：AllTypes 编码为 BaoHuLu 的 0.90×（M5/arm64 上约 0.41×），但 `sonic.Marshal` 每次返回新 buffer，仍有 46 allocs/op、~141 KB/op；AllTypes 解码为 BaoHuLu 的 0.78×（M5/arm64 上约 1.04×），分配 1,428 allocs/op、~413 KB/op（BaoHuLu 为 62 allocs/op）。ValueTypes 解码为 0.31×，ValueTypes 编码为 0.65×。

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 go test ./sonic -run '^$' -bench . -benchmem -benchtime=1s -count=5
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
