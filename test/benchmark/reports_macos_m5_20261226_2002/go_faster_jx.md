# go-faster/jx (golang) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | go-faster/jx (golang) |
| 版本 | v1.2.0 |
| 语言 | Go |
| 仓库 | https://github.com/go-faster/jx |
| 测试目录 | `test/benchmark/go_faster_jx` |
| 调用 API | `jx.Encoder` / `jx.Decoder` + `internal/jxcodec` 手写 schema 专用编解码 |

## 实现说明

jx 本身是一个低层流式 JSON 编解码库，不提供反射式结构体映射。为了公平测试，本 benchmark 在 `internal/jxcodec` 中为 `AllTypes`/`ValueTypes` 手写了 schema 专用编解码器：编码复用 `jx.Encoder`；解码与其它第三方库一致，每次迭代把目标 `AllTypes`/`ValueTypes` 赋为零值，map 按需创建，嵌套消息用 `new` 分配，字符串/字节/map key 从输入复制（不使用预分配 map、对象池或 arena），只复用 `jx.Decoder`；直接按 key 扫描字段，不构建 AST。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 685.85 | 5,348 | 186,971.00 | 0 | 0 | 0.44× |
| AllTypes JSON decode | 128,234 | 454.10 | 3,541 | 282,393.00 | 354,002 | 3,448 | 0.77× |
| ValueTypes JSON encode | 232 | 861.49 | 3,713,331 | 269.30 | 0 | 0 | 0.32× |
| ValueTypes JSON decode | 232 | 1,013.99 | 4,370,629 | 228.80 | 0 | 0 | 1.14× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

### 超过 BaoHuLu (golang) 的维度

- **ValueTypes JSON decode**：本库 1,013.99 MB/s，BaoHuLu (golang) 886.85 MB/s，本库快 **1.14×**。
  - 原因：ValueTypes 只有 14 个标量字段；jx 的专用扫描器不需要 AST，直接读取字段并写入零值结构体，固定开销低于 BaoHuLu 的 `fastjson` AST 构建 + `Object.Visit` 路径。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 685.85 MB/s，BaoHuLu (golang) 1,541.37 MB/s，本库为 BaoHuLu (golang) 的 **0.44×**。
- **AllTypes JSON decode**：本库 454.10 MB/s，BaoHuLu (golang) 586.13 MB/s，本库为 BaoHuLu (golang) 的 **0.77×**。
- **ValueTypes JSON encode**：本库 861.49 MB/s，BaoHuLu (golang) 2,729.73 MB/s，本库为 BaoHuLu (golang) 的 **0.32×**。

jx 解码不构建 AST，ValueTypes（纯标量、0 allocs/op）JSON decode 的固定开销低于 BaoHuLu；AllTypes 解码需要为每个 map、嵌套消息、字符串和字节切片分配内存，分配成本与 easyjson 等生成式解码器同一量级。其编码输出把 `\b`/`\f` 转义为 `\u0008`/`\u000c`，AllTypes 输出比 canonical JSON 多 24 字节。本报告 MB/s 仍按 canonical 数据大小计算，且语义一致性测试通过。

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test ./go_faster_jx -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
