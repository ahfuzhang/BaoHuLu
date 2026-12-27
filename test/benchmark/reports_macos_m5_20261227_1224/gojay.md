# francoispqt/gojay (golang) 性能报告

返回 [全局报告](global.md)。

| 项目 | 内容 |
|---|---|
| 库 | francoispqt/gojay (golang) |
| 版本 | v1.2.13 |
| 语言 | Go |
| 仓库 | https://github.com/francoispqt/gojay |
| 测试目录 | `test/benchmark/gojay` |
| 调用 API | `gojay.UnmarshalJSONObject` / 复用的 `gojay.Encoder.EncodeObject` + `internal/gojaycodec` 手写 `UnmarshalerJSONObject`/`MarshalerJSONObject` 实现 |

## 实现说明

gojay 不做反射式结构体映射，类型通过实现 `UnmarshalerJSONObject`（`UnmarshalJSONObject(dec, key)` + `NKeys()`）和 `MarshalerJSONObject`（`MarshalJSONObject(enc)` + `IsNil()`）来编解码，map 和 slice 同样通过在 map/slice 类型上实现这些接口完成；gojay 自带的代码生成器生成的也是这类方法。本 benchmark 在 `internal/gojaycodec` 中为 `AllTypes`/`ValueTypes`/`Child` 及各个 map、slice 手写了这些方法（`NKeys()` 按 gojay 惯例返回消息字段数，map 返回 0 表示解析全部 key）。解码主指标使用安全 API `gojay.UnmarshalJSONObject`：每次调用都把输入拷贝到新分配的缓冲区（gojay 会原地反转义字符串，解码出的 string 和 map key 直接引用这份拷贝），目标结构体每次迭代赋零值，map 按需创建，嵌套消息用 `new` 分配，decoder 来自 gojay 内部池。编码主指标复用一个 `gojay.Encoder`：`EncodeObject` 写完后把内部 buffer 交给 writer 并保留容量。gojay 没有 bytes/base64 类型，bytes 字段用 `base64` 编码到栈上 buffer 后经 `EmbeddedJSON` 写入，解码时先读字符串再 base64 解码。附录给出分配版 `gojay.MarshalJSONObject` 和不拷贝输入的 `gojay.Unsafe.UnmarshalJSONObject`（仅 ValueTypes：它没有字符串字段，不会被原地反转义改写）。

## 核心结果（8 个维度）

| 维度 | 数据字节 | MB/s | ops/sec | ns/op | B/op | allocs/op | 相对 BaoHuLu (golang) |
|---|---:|---:|---:|---:|---:|---:|---:|
| AllTypes JSON encode | 128,234 | 587.43 | 4,581 | 218,295.00 | 0 | 0 | 0.38× |
| AllTypes JSON decode | 128,234 | 226.32 | 1,765 | 566,607.00 | 410,134 | 5,669 | 0.40× |
| ValueTypes JSON encode | 232 | 650.59 | 2,804,262 | 356.60 | 0 | 0 | 0.23× |
| ValueTypes JSON decode | 232 | 946.94 | 4,081,633 | 245.00 | 240 | 1 | 1.07× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

### 超过 BaoHuLu (golang) 的维度

- **ValueTypes JSON decode**：本库 946.94 MB/s，BaoHuLu (golang) 887.19 MB/s，本库快 **1.07×**。
  - 原因：gojay 在一个游标上单遍扫描字段并直接写入目标结构体；BaoHuLu 先构建 `fastjson` AST（key/value 缓存），再用 `Object.Visit` 闭包第二遍访问，`Reset()` 时还要清理 AST 缓存。对 232 字节的小消息，gojay 每次拷贝输入（1 alloc/op）的代价小于这两遍处理的开销；不拷贝输入的 `Unsafe` 版本为 224.4 ns/op。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 587.43 MB/s，BaoHuLu (golang) 1,554.71 MB/s，本库为 BaoHuLu (golang) 的 **0.38×**。
- **AllTypes JSON decode**：本库 226.32 MB/s，BaoHuLu (golang) 562.71 MB/s，本库为 BaoHuLu (golang) 的 **0.40×**。
- **ValueTypes JSON encode**：本库 650.59 MB/s，BaoHuLu (golang) 2,795.18 MB/s，本库为 BaoHuLu (golang) 的 **0.23×**。

ValueTypes 解码为 BaoHuLu 的 1.07×（goccy/go-json 为 1.88×）。gojay 单遍扫描、直接写字段，但每次调用都要分配并拷贝一份输入（1 allocs/op），每个字段还要经过 `nextKey` 逐字节扫描 key、一次接口方法调用（`UnmarshalJSONObject`）和对 key 的字符串 `switch`；不拷贝输入的 `Unsafe` 版本（附录）为 224.4 ns/op。AllTypes 解码为 0.40×，需要 5,669 allocs/op、~410 KB/op（BaoHuLu 62 allocs/op）。编码复用 encoder 后为 0 allocs/op，但浮点数走 `strconv.AppendFloat`、整数 key 先格式化成字符串再写入，AllTypes 编码为 0.38×、ValueTypes 编码为 0.23×。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 539.73 | 4,209 | 237,589.00 | 291,610 | 9 |
| `ValueTypes_JSONDecodeUnsafe` | 1,033.87 | 4,456,328 | 224.40 | 0 | 0 |
| `ValueTypes_JSONEncodeAlloc` | 542.18 | 2,336,995 | 427.90 | 512 | 1 |

- `AllTypes_JSONEncodeAlloc`：`gojay.MarshalJSONObject`：从池中借 encoder，返回新分配的结果切片。
- `ValueTypes_JSONDecodeUnsafe`：`gojay.Unsafe.UnmarshalJSONObject`：不拷贝输入，0 allocs/op。gojay 会原地反转义字符串，所以这个 API 只适用于不再复用的输入；ValueTypes 没有字符串字段，因此可以在循环中重复解码同一份输入。
- `ValueTypes_JSONEncodeAlloc`：`gojay.MarshalJSONObject`：从池中借 encoder，返回新分配的结果切片。

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=4 taskpolicy -t 0 -l 0 go test ./gojay -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
