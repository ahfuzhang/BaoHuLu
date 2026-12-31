# google.golang.org/protobuf (golang) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | google.golang.org/protobuf (golang) |
| 版本 | v1.36.11 |
| 语言 | Go |
| 仓库 | https://github.com/protocolbuffers/protobuf-go |
| 测试目录 | `test/benchmark/google_protobuf` |
| 调用 API | `proto.MarshalOptions{}.MarshalAppend` / `proto.Unmarshal` |

## 实现说明

Google 官方 Go protobuf 运行时。编码使用 `MarshalAppend` 复用调用方 buffer，解码使用 `proto.Unmarshal`；运行时需要处理反射元数据、map 确定性排序和未知字段，是兼容性最完整的通用实现。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes JSON decode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON encode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON decode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes Protobuf encode | 80,839 | 155.88 | 1,928 | 518,592.00 | 130,897 | 16,364 | 0.18× |
| AllTypes Protobuf decode | 80,839 | 117.35 | 1,452 | 688,844.00 | 378,115 | 11,900 | 0.17× |
| ValueTypes Protobuf encode | 59 | 459.50 | 7,788,162 | 128.40 | 0 | 0 | 0.05× |
| ValueTypes Protobuf decode | 59 | 540.79 | 9,165,903 | 109.10 | 0 | 0 | 0.21× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes Protobuf encode**：本库 155.88 MB/s，BaoHuLu (golang) 883.64 MB/s，本库为 BaoHuLu (golang) 的 **0.18×**。
- **AllTypes Protobuf decode**：本库 117.35 MB/s，BaoHuLu (golang) 708.52 MB/s，本库为 BaoHuLu (golang) 的 **0.17×**。
- **ValueTypes Protobuf encode**：本库 459.50 MB/s，BaoHuLu (golang) 9,828.42 MB/s，本库为 BaoHuLu (golang) 的 **0.05×**。
- **ValueTypes Protobuf decode**：本库 540.79 MB/s，BaoHuLu (golang) 2,526.77 MB/s，本库为 BaoHuLu (golang) 的 **0.21×**。

官方运行时在 AllTypes 上产生大量分配（编码约 16,364 allocs/op，解码约 11,900 allocs/op），主要来自 map 条目处理和嵌套消息；ValueTypes 的标量路径则比较精简，但仍低于专用生成器。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeAlloc` | 153.01 | 1,893 | 528,325.00 | 212,817 | 16,365 |
| `ValueTypes_ProtobufEncodeAlloc` | 409.15 | 6,934,813 | 144.20 | 64 | 1 |

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 go test ./google_protobuf -run '^$' -bench . -benchmem -benchtime=1s -count=5
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
