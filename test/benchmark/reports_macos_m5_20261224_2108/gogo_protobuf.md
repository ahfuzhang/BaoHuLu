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
| AllTypes Protobuf encode | 80,839 | 973.58 | 12,043 | 83,033.00 | 3,072 | 3 | 0.75× |
| AllTypes Protobuf decode | 80,839 | 563.18 | 6,967 | 143,540.00 | 283,849 | 2,506 | 0.52× |
| ValueTypes Protobuf encode | 59 | 4,645.67 | 78,740,157 | 12.70 | 0 | 0 | 0.39× |
| ValueTypes Protobuf decode | 59 | 3,030.30 | 51,361,068 | 19.47 | 0 | 0 | 1.05× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

### 超过 BaoHuLu 的维度

- **ValueTypes Protobuf decode**：本库 3,030.30 MB/s，BaoHuLu 2,885.09 MB/s，本库快 **1.05×**。
  - 原因：gogo 的 `Unmarshal` 生成单个字段号 switch，按严格 wire type 直接读取 fixed/varint 字段；BaoHuLu 的 `FromProtobuf` 为兼容 varint/fixed 编码保留了额外分支和安全检查，因此 14 个标量字段的小消息上固定开销更高。

### 低于 BaoHuLu 的维度

- **AllTypes Protobuf encode**：本库 973.58 MB/s，BaoHuLu 1,298.31 MB/s，本库为 BaoHuLu 的 **0.75×**。
- **AllTypes Protobuf decode**：本库 563.18 MB/s，BaoHuLu 1,075.33 MB/s，本库为 BaoHuLu 的 **0.52×**。
- **ValueTypes Protobuf encode**：本库 4,645.67 MB/s，BaoHuLu 12,021.19 MB/s，本库为 BaoHuLu 的 **0.39×**。

gogo 的 ValueTypes 编解码生成代码与 vtprotobuf 类似，纯标量消息上超过 BaoHuLu；但 AllTypes 的 packed repeated `Numbers` 生成代码在每次递归编码时执行 `make([]byte, len(Numbers)*10)`，导致 3 allocs/op、约 3 KB/op，编码落后于 BaoHuLu。AllTypes 解码也缺少 BaoHuLu 的 `Readonly*` + `Reset()` 复用（约 2,506 allocs/op）。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeAlloc` | 938.21 | 11,606 | 86,163.00 | 84,992 | 4 |
| `ValueTypes_ProtobufEncodeAlloc` | 2,960.36 | 50,175,615 | 19.93 | 64 | 1 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test ./gogo_protobuf -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
