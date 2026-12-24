# google.golang.org/protobuf 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | google.golang.org/protobuf |
| 版本 | v1.36.11 |
| 语言 | Go |
| 仓库 | https://github.com/protocolbuffers/protobuf-go |
| 测试目录 | `test/benchmark/google_protobuf` |
| 调用 API | `proto.MarshalOptions{}.MarshalAppend` / `proto.Unmarshal` |

## 实现说明

Google 官方 Go protobuf 运行时。编码使用 `MarshalAppend` 复用调用方 buffer，解码使用 `proto.Unmarshal`；运行时需要处理反射元数据、map 确定性排序和未知字段，是兼容性最完整的通用实现。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes JSON decode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON encode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON decode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes Protobuf encode | 80,839 | 259.04 | 3,204 | 312,072.00 | 130,897 | 16,364 | 0.19× |
| AllTypes Protobuf decode | 80,839 | 183.57 | 2,271 | 440,376.00 | 378,114 | 11,900 | 0.16× |
| ValueTypes Protobuf encode | 59 | 823.33 | 13,954,786 | 71.66 | 0 | 0 | 0.07× |
| ValueTypes Protobuf decode | 59 | 850.88 | 14,421,690 | 69.34 | 0 | 0 | 0.24× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

本库在所有已测维度上都没有超过 BaoHuLu。

### 低于 BaoHuLu 的维度

- **AllTypes Protobuf encode**：本库 259.04 MB/s，BaoHuLu 1,349.70 MB/s，本库为 BaoHuLu 的 **0.19×**。
- **AllTypes Protobuf decode**：本库 183.57 MB/s，BaoHuLu 1,138.69 MB/s，本库为 BaoHuLu 的 **0.16×**。
- **ValueTypes Protobuf encode**：本库 823.33 MB/s，BaoHuLu 12,322.47 MB/s，本库为 BaoHuLu 的 **0.07×**。
- **ValueTypes Protobuf decode**：本库 850.88 MB/s，BaoHuLu 3,571.43 MB/s，本库为 BaoHuLu 的 **0.24×**。

官方运行时在 AllTypes 上产生大量分配（编码约 16,364 allocs/op，解码约 11,900 allocs/op），主要来自 map 条目处理和嵌套消息；ValueTypes 的标量路径则比较精简，但仍低于专用生成器。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeAlloc` | 256.54 | 3,173 | 315,113.00 | 212,818 | 16,365 |
| `ValueTypes_ProtobufEncodeAlloc` | 730.38 | 12,379,302 | 80.78 | 64 | 1 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./google_protobuf -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
