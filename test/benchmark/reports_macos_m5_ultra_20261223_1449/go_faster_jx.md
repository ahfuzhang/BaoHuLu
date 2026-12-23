# go-faster/jx 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | go-faster/jx |
| 版本 | v1.2.0 |
| 语言 | Go |
| 仓库 | https://github.com/go-faster/jx |
| 测试目录 | `test/benchmark/go_faster_jx` |
| 调用 API | `jx.Encoder` / `jx.Decoder` + `internal/jxcodec` 手写 schema 专用编解码 |

## 实现说明

jx 本身是一个低层流式 JSON 编解码库，不提供反射式结构体映射。为了公平测试，本 benchmark 在 `internal/jxcodec` 中为 `AllTypes`/`ValueTypes` 手写了 schema 专用编解码器：编码复用 `jx.Encoder`，解码复用 `AllTypes` 状态（`Reset` 清空 map 但保留容量，字符串/字节复用 arena），直接按 key 扫描字段，不构建 AST。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 736.64 | 5,744 | 174,080.00 | 0 | 0 | 0.48× |
| AllTypes JSON decode | 128,234 | 695.40 | 5,423 | 184,403.00 | 0 | 0 | 1.17× |
| ValueTypes JSON encode | 232 | 938.89 | 4,046,945 | 247.10 | 0 | 0 | 0.36× |
| ValueTypes JSON decode | 232 | 1,027.46 | 4,428,698 | 225.80 | 0 | 0 | 1.14× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu = 本库 MB/s ÷ BaoHuLu MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu 的对比

### 超过 BaoHuLu 的维度

- **AllTypes JSON decode**：本库 695.40 MB/s，BaoHuLu 593.67 MB/s，本库快 **1.17×**。
  - 原因：jx 是流式低层解码器；本 benchmark 的 `internal/jxcodec` 直接按字段扫描并写入复用状态，map 清空但保留容量、字符串/字节使用可复用 arena，达到 0 allocs/op。BaoHuLu 的 `ReadonlyAllTypes.FromJSON` 仍要构建 `fastjson` AST，且每次 `Reset` 后都会释放并重建字符串 arena，加上 parser/map 相关分配约 62 allocs/op，因此在 AllTypes 解码上被 jx 超过。
- **ValueTypes JSON decode**：本库 1,027.46 MB/s，BaoHuLu 902.72 MB/s，本库快 **1.14×**。
  - 原因：ValueTypes 只有 14 个标量字段；jx 的专用扫描器不需要 AST，直接读取字段并写入复用结构体，固定开销低于 BaoHuLu 的 `fastjson` AST 构建 + `Object.Visit` 路径。

### 低于 BaoHuLu 的维度

- **AllTypes JSON encode**：本库 736.64 MB/s，BaoHuLu 1,541.85 MB/s，本库为 BaoHuLu 的 **0.48×**。
- **ValueTypes JSON encode**：本库 938.89 MB/s，BaoHuLu 2,630.09 MB/s，本库为 BaoHuLu 的 **0.36×**。

jx 在 AllTypes/ValueTypes JSON decode 上均超过 BaoHuLu（因为手写 schema 解码器避免了 AST 和分配）；其编码输出把 `\b`/`\f` 转义为 `\u0008`/`\u000c`，AllTypes 输出比 canonical JSON 多 24 字节。本报告 MB/s 仍按 canonical 数据大小计算，且语义一致性测试通过。

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./go_faster_jx -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
