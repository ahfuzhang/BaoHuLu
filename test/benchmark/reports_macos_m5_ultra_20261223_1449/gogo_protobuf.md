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
| AllTypes Protobuf encode | 80,839 | 1,077.32 | 13,327 | 75,037.00 | 3,072 | 3 | 0.84× |
| AllTypes Protobuf decode | 80,839 | 583.57 | 7,219 | 138,524.00 | 283,849 | 2,506 | 0.52× |
| ValueTypes Protobuf encode | 59 | 4,880.07 | 82,712,986 | 12.09 | 0 | 0 | 1.17× |
| ValueTypes Protobuf decode | 59 | 3,247.11 | 55,035,773 | 18.17 | 0 | 0 | 1.12× |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

### 超过 BaoHuLu 的维度

- **ValueTypes Protobuf encode**：本库 4,880.07 MB/s，BaoHuLu 4,184.40 MB/s，本库快 **1.17×**。
  - 原因：gogo 生成的 backward-fill 编码器同样使用 `binary.LittleEndian` 写 fixed 字段，并生成直接、无反射的 varint 编码；BaoHuLu 当前也已改用 `binary.LittleEndian`，两者都包含 size 计算并复用 buffer，纯标量消息上的字段布局、varint 循环和兼容分支差异占主导。
- **ValueTypes Protobuf decode**：本库 3,247.11 MB/s，BaoHuLu 2,910.71 MB/s，本库快 **1.12×**。
  - 原因：gogo 的 `Unmarshal` 生成单个字段号 switch，按严格 wire type 直接读取 fixed/varint 字段；BaoHuLu 的 `FromProtobuf` 为兼容 varint/fixed 编码保留了额外分支和安全检查，因此 14 个标量字段的小消息上固定开销更高。

### 低于 BaoHuLu 的维度

- **AllTypes Protobuf encode**：本库 1,077.32 MB/s，BaoHuLu 1,276.84 MB/s，本库为 BaoHuLu 的 **0.84×**。
- **AllTypes Protobuf decode**：本库 583.57 MB/s，BaoHuLu 1,128.23 MB/s，本库为 BaoHuLu 的 **0.52×**。

gogo 的 ValueTypes 编解码生成代码与 vtprotobuf 类似，纯标量消息上超过 BaoHuLu；但 AllTypes 的 packed repeated `Numbers` 生成代码在每次递归编码时执行 `make([]byte, len(Numbers)*10)`，导致 3 allocs/op、约 3 KB/op，编码落后于 BaoHuLu。AllTypes 解码也缺少 BaoHuLu 的 `Readonly*` + `Reset()` 复用（约 2,506 allocs/op）。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_ProtobufEncodeAlloc` | 1,042.56 | 12,897 | 77,539.00 | 84,992 | 4 |
| `ValueTypes_ProtobufEncodeAlloc` | 3,052.25 | 51,733,057 | 19.33 | 64 | 1 |

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./gogo_protobuf -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
