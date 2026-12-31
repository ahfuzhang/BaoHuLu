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
| AllTypes JSON encode | 128,234 | 626.64 | 4,887 | 204,639.00 | 0 | 0 | 0.38× |
| AllTypes JSON decode | 128,234 | 239.77 | 1,870 | 534,813.00 | 410,315 | 5,669 | 0.29× |
| ValueTypes JSON encode | 232 | 671.10 | 2,892,682 | 345.70 | 0 | 0 | 0.23× |
| ValueTypes JSON decode | 232 | 1,019.33 | 4,393,673 | 227.60 | 240 | 1 | 0.36× |
| AllTypes Protobuf encode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| AllTypes Protobuf decode | 80,839 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf encode | 59 | — | — | — | — | — | —（仅支持 JSON） |
| ValueTypes Protobuf decode | 59 | — | — | — | — | — | —（仅支持 JSON） |

> MB/s = 数据字节 ÷ (ns/op) × 10^9 ÷ 10^6；相对 BaoHuLu (golang) = 本库 MB/s ÷ BaoHuLu (golang) MB/s，`>1.00×` 表示本库更快。

## 与 BaoHuLu (golang) 的对比

本库在所有已测维度上都没有超过 BaoHuLu (golang)。

### 低于 BaoHuLu (golang) 的维度

- **AllTypes JSON encode**：本库 626.64 MB/s，BaoHuLu (golang) 1,657.22 MB/s，本库为 BaoHuLu (golang) 的 **0.38×**。
- **AllTypes JSON decode**：本库 239.77 MB/s，BaoHuLu (golang) 840.14 MB/s，本库为 BaoHuLu (golang) 的 **0.29×**。
- **ValueTypes JSON encode**：本库 671.10 MB/s，BaoHuLu (golang) 2,930.77 MB/s，本库为 BaoHuLu (golang) 的 **0.23×**。
- **ValueTypes JSON decode**：本库 1,019.33 MB/s，BaoHuLu (golang) 2,853.28 MB/s，本库为 BaoHuLu (golang) 的 **0.36×**。

ValueTypes 解码为 BaoHuLu 的 0.36×（goccy/go-json 为 0.64×）。gojay 单遍扫描、直接写字段，但每次调用都要分配并拷贝一份输入（1 allocs/op），每个字段还要经过 `nextKey` 逐字节扫描 key、一次接口方法调用（`UnmarshalJSONObject`）和对 key 的字符串 `switch`；不拷贝输入的 `Unsafe` 版本（附录）为 198.7 ns/op。AllTypes 解码为 0.29×，需要 5,669 allocs/op、~410 KB/op（BaoHuLu 62 allocs/op）。编码复用 encoder 后为 0 allocs/op，但浮点数走 `strconv.AppendFloat`、整数 key 先格式化成字符串再写入，AllTypes 编码为 0.38×、ValueTypes 编码为 0.23×。

## 附录：额外 benchmark

| Benchmark | MB/s | ops/sec | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| `AllTypes_JSONEncodeAlloc` | 561.33 | 4,377 | 228,448.00 | 291,809 | 9 |
| `ValueTypes_JSONDecodeUnsafe` | 1,167.59 | 5,032,713 | 198.70 | 0 | 0 |
| `ValueTypes_JSONEncodeAlloc` | 553.70 | 2,386,635 | 419.00 | 512 | 1 |

- `AllTypes_JSONEncodeAlloc`：`gojay.MarshalJSONObject`：从池中借 encoder，返回新分配的结果切片。
- `ValueTypes_JSONDecodeUnsafe`：`gojay.Unsafe.UnmarshalJSONObject`：不拷贝输入，0 allocs/op。gojay 会原地反转义字符串，所以这个 API 只适用于不再复用的输入；ValueTypes 没有字符串字段，因此可以在循环中重复解码同一份输入。
- `ValueTypes_JSONEncodeAlloc`：`gojay.MarshalJSONObject`：从池中借 encoder，返回新分配的结果切片。

## 复现方式

```bash
cd test/benchmark
GOMAXPROCS=12 taskpolicy -t 0 -l 0 go test ./gojay -run '^$' -bench . -benchmem -benchtime=1s -count=3
```

完整测试数据见 [results.json](results.json)；原始输出见 [`raw/`](raw/)。
