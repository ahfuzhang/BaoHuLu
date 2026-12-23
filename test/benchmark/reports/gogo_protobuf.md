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
| AllTypes Protobuf encode | 80,839 | 1,054.61 | 13,046 | 76,653.00 | 3,072 | 3 | 0.85× |
| AllTypes Protobuf decode | 80,839 | 530.91 | 6,567 | 152,265.00 | 283,850 | 2,506 | 0.57× |
| ValueTypes Protobuf encode | 59 | 4,844.01 | 82,101,806 | 12.18 | 0 | 0 | 1.44× |
| ValueTypes Protobuf decode | 59 | 3,268.70 | 55,401,662 | 18.05 | 0 | 0 | 1.79× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

### 超过 BaoHuLu 的维度

- **ValueTypes Protobuf encode**：本库 4,844.01 MB/s，BaoHuLu 3,375.29 MB/s，本库快 **1.44×**。
  - 原因：gogo 生成的 backward-fill 编码器同样使用 `binary.LittleEndian` 写 fixed 字段，并生成直接、无反射的 varint 编码；它和 vtprotobuf 一样比 BaoHuLu 的逐字节 fixed 字段写入更紧凑。两者都包含 size 计算并复用 buffer，纯标量消息的指令差异占主导。
- **ValueTypes Protobuf decode**：本库 3,268.70 MB/s，BaoHuLu 1,824.37 MB/s，本库快 **1.79×**。
  - 原因：gogo 的 `Unmarshal` 生成单个字段号 switch，直接读取 fixed/varint 字段，避免 BaoHuLu `FromProtobuf` 中辅助函数调用和 wire type 兼容分支带来的固定开销。

### 低于 BaoHuLu 的维度

- **AllTypes Protobuf encode**：本库 1,054.61 MB/s，BaoHuLu 1,233.83 MB/s，本库为 BaoHuLu 的 **0.85×**。
- **AllTypes Protobuf decode**：本库 530.91 MB/s，BaoHuLu 924.55 MB/s，本库为 BaoHuLu 的 **0.57×**。

gogo 的 ValueTypes 编解码生成代码与 vtprotobuf 类似，纯标量消息上超过 BaoHuLu；但 AllTypes 的 packed repeated `Numbers` 生成代码在每次递归编码时执行 `make([]byte, len(Numbers)*10)`，导致 3 allocs/op、约 3 KB/op，编码落后于 BaoHuLu。AllTypes 解码也缺少 BaoHuLu 的 `Readonly*` + `Reset()` 复用（约 2,506 allocs/op）。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeAlloc` | 1,007.96 | 12,469 | 80,201.00 | 84,993 | 4 |
| `ValueTypes_ProtobufEncodeAlloc` | 2,790.92 | 47,303,690 | 21.14 | 64 | 1 |

## 复现方式

```bash
cd test/benchmark
go test ./gogo_protobuf -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
