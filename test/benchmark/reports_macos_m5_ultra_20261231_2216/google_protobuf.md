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
| AllTypes Protobuf encode | 80,839 | 248.02 | 3,068 | 325,942.00 | 130,899 | 16,364 | 0.18× |
| AllTypes Protobuf decode | 80,839 | 181.26 | 2,242 | 445,981.00 | 378,114 | 11,900 | 0.16× |
| ValueTypes Protobuf encode | 59 | 780.11 | 13,222,266 | 75.63 | 0 | 0 | 0.06× |
| ValueTypes Protobuf decode | 59 | 813.34 | 13,785,498 | 72.54 | 0 | 0 | 0.24× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes Protobuf encode**：本库 248.02 MB/s，BaoHuLu (golang) 1,378.35 MB/s，本库为 BaoHuLu (golang) 的 **0.18×**。
- **AllTypes Protobuf decode**：本库 181.26 MB/s，BaoHuLu (golang) 1,151.82 MB/s，本库为 BaoHuLu (golang) 的 **0.16×**。
- **ValueTypes Protobuf encode**：本库 780.11 MB/s，BaoHuLu (golang) 12,742.98 MB/s，本库为 BaoHuLu (golang) 的 **0.06×**。
- **ValueTypes Protobuf decode**：本库 813.34 MB/s，BaoHuLu (golang) 3,434.23 MB/s，本库为 BaoHuLu (golang) 的 **0.24×**。

官方运行时在 AllTypes 上产生大量分配（编码约 16,364 allocs/op，解码约 11,900 allocs/op），主要来自 map 条目处理和嵌套消息；ValueTypes 的标量路径则比较精简，但仍低于专用生成器。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeAlloc` | 245.11 | 3,032 | 329,808.00 | 212,818 | 16,365 |
| `ValueTypes_ProtobufEncodeAlloc` | 719.42 | 12,193,635 | 82.01 | 64 | 1 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./google_protobuf -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
