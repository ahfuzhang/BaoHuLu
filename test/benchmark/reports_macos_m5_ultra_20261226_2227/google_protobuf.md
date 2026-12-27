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
| AllTypes Protobuf encode | 80,839 | 244.37 | 3,023 | 330,802.00 | 130,897 | 16,364 | 0.18× |
| AllTypes Protobuf decode | 80,839 | 164.78 | 2,038 | 490,580.00 | 378,114 | 11,900 | 0.15× |
| ValueTypes Protobuf encode | 59 | 755.44 | 12,804,097 | 78.10 | 0 | 0 | 0.06× |
| ValueTypes Protobuf decode | 59 | 811.00 | 13,745,704 | 72.75 | 0 | 0 | 0.30× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes Protobuf encode**：本库 244.37 MB/s，BaoHuLu (golang) 1,355.74 MB/s，本库为 BaoHuLu (golang) 的 **0.18×**。
- **AllTypes Protobuf decode**：本库 164.78 MB/s，BaoHuLu (golang) 1,127.07 MB/s，本库为 BaoHuLu (golang) 的 **0.15×**。
- **ValueTypes Protobuf encode**：本库 755.44 MB/s，BaoHuLu (golang) 12,356.02 MB/s，本库为 BaoHuLu (golang) 的 **0.06×**。
- **ValueTypes Protobuf decode**：本库 811.00 MB/s，BaoHuLu (golang) 2,722.66 MB/s，本库为 BaoHuLu (golang) 的 **0.30×**。

官方运行时在 AllTypes 上产生大量分配（编码约 16,364 allocs/op，解码约 11,900 allocs/op），主要来自 map 条目处理和嵌套消息；ValueTypes 的标量路径则比较精简，但仍低于专用生成器。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeAlloc` | 241.30 | 2,985 | 335,010.00 | 212,818 | 16,365 |
| `ValueTypes_ProtobufEncodeAlloc` | 695.67 | 11,791,062 | 84.81 | 64 | 1 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./google_protobuf -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
