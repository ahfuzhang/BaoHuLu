# gogo/protobuf 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | gogo/protobuf |
| 版本 | v1.3.2 (protoc-gen-gofast v1.3.2) |
| 语言 | Go |
| 仓库 | https://github.com/gogo/protobuf |
| 测试目录 | `test/benchmark/gogo_protobuf` |
| 调用 API | `MarshalTo(buf)`（内部计算 `Size` + backward-fill）/ `Unmarshal` |

## 实现说明

已归档的 gogo/protobuf 生成器，使用 `protoc-gen-gofast` 生成 `Size`、`Marshal`、`MarshalTo`、`MarshalToSizedBuffer` 和 `Unmarshal`。本 benchmark 的编码主指标调用 `MarshalTo(buf)`，包含 `Size` 计算；分配版 `Marshal` 在附录。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes JSON decode | 128,234 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON encode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| ValueTypes JSON decode | 232 | — | — | — | — | — | —（仅支持 protobuf） |
| AllTypes Protobuf encode | 80,839 | 636.54 | 7,874 | 126,997.00 | 3,072 | 3 | 0.76× |
| AllTypes Protobuf decode | 80,839 | 345.32 | 4,272 | 234,096.00 | 283,850 | 2,506 | 0.57× |
| ValueTypes Protobuf encode | 59 | 2,423.00 | 41,067,762 | 24.35 | 0 | 0 | 0.94× |
| ValueTypes Protobuf decode | 59 | 1,976.55 | 33,500,838 | 29.85 | 0 | 0 | 1.70× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

### 超过 BaoHuLu 的维度

- **ValueTypes Protobuf decode**：本库 1,976.55 MB/s，BaoHuLu 1,162.56 MB/s，本库快 **1.70×**。
  - 原因：gogo 的 `Unmarshal` 生成单个字段号 switch，直接读取 fixed/varint 字段，避免 BaoHuLu `FromProtobuf` 中辅助函数调用和 wire type 兼容分支带来的固定开销。

### 低于 BaoHuLu 的维度

- **AllTypes Protobuf encode**：本库 636.54 MB/s，BaoHuLu 838.60 MB/s，本库为 BaoHuLu 的 **0.76×**。
- **AllTypes Protobuf decode**：本库 345.32 MB/s，BaoHuLu 601.24 MB/s，本库为 BaoHuLu 的 **0.57×**。
- **ValueTypes Protobuf encode**：本库 2,423.00 MB/s，BaoHuLu 2,583.19 MB/s，本库为 BaoHuLu 的 **0.94×**。

gogo 的 ValueTypes 解码生成代码与 vtprotobuf 类似，仍超过 BaoHuLu（1.70×）；ValueTypes 编码为 BaoHuLu 的 0.94×（BaoHuLu 的 fixed 字段已改用 `binary.LittleEndian` 写入）。AllTypes 的 packed repeated `Numbers` 生成代码在每次递归编码时执行 `make([]byte, len(Numbers)*10)`，导致 3 allocs/op，编码为 BaoHuLu 的 0.76×；AllTypes 解码也缺少 BaoHuLu 的 `Readonly*` + `Reset()` 复用（2,506 allocs/op）。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeAlloc` | 582.46 | 7,205 | 138,790.00 | 84,992 | 4 |
| `ValueTypes_ProtobufEncodeAlloc` | 1,469.12 | 24,900,398 | 40.16 | 64 | 1 |

## 复现方式

```bash
cd test/benchmark
taskset -c 8-19 go test ./gogo_protobuf -run '^$' -bench . -benchmem -benchtime=1s -count=5
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
