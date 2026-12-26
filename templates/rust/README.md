[English](./README_en.md) | 中文

# Rust 模板包

`hulu -src=input.proto -template.dir=builtin:rust -out=generated/rust`。
生成代码依赖运行库 crate [`baohulu`](../../dependencies/rust/baohulu)（protobuf + 流式 JSON）。

## 输出

| 文件 | 内容 |
|---|---|
| `mod.rs` | 模块根（`module` 映射，每次生成都覆盖）：用 `#[path]` 把下面每个文件声明为子模块并 `pub use` 类型 |
| `{Enum}.rs` | 开放枚举：`pub struct Status(pub i32)` + 关联常量，未知值原样保留 |
| `{Message}.rs` | 写类型 `Message`（owned 数据）与只读类型 `ReadonlyMessage<'a>` |
| `{Message}.ToProtobuf.rs` / `ToJSON.rs` | `to_protobuf(&self, &mut Vec<u8>)` / `to_json(...)`：追加到调用方的 buffer |
| `{Message}.FromProtobuf.rs` / `FromJSON.rs` | `from_protobuf(&mut self, &'a [u8])` / `from_json(...)`：合并解码 |
| `{Message}.Reset.rs` | 两个类型的 `reset()`：清空字段，保留容量 |
| `{Message}.Clone.rs` | `ReadonlyMessage::to_message()`：深拷贝为写类型 |
| `{file}_test.rs` | `@gen_test_code=on`：每个 message 的 protobuf / JSON 往返测试 |
| `benches/{file}_bench.rs` | `@gen_benchmark_code=on`：每个 message 的编解码基准（map/repeated 各 101 项） |
| `Cargo.toml`、`.gitignore` | `@gen_project_file=on` 时只创建一次（`[lib] path = "mod.rs"`） |

`mod.rs` 既可以作为 crate 根（生成的 `Cargo.toml`），也可以放进已有 crate：

```rust
#[path = "generated/rust/mod.rs"]
mod bench;
```

## 类型映射

| proto | 写类型 | 只读类型 |
|---|---|---|
| 数值 / bool | `i32` `i64` `u32` `u64` `f32` `f64` `bool` | 同左 |
| `string` | `String` | `Cow<'a, str>`（借用输入；JSON 中含转义时为 Owned） |
| `bytes` | `Vec<u8>` | `Cow<'a, [u8]>`（protobuf 借用输入；JSON base64 解码为 Owned） |
| enum | `Status`（`i32` newtype） | 同左 |
| message | `Child`（内联） | `ReadonlyChild<'a>` |
| 递归 message（在依赖环上） | `Option<Box<T>>` | `Option<Box<ReadonlyT<'a>>>` |
| `repeated T` | `Vec<T>` | `Vec<...>` |
| `map<K, V>` | `baohulu::Map<K, V>` | `baohulu::Map<...>` |

`baohulu::Map` 是 `std::collections::HashMap` 配 foldhash（每进程随机种子），比 std 默认的 SipHash-1-3 快数倍，
随机种子保证来自不可信输入的 key 难以构造碰撞。

字段名转为 snake_case（`Int32Value` → `int32_value`，`@varName` 优先），与 Rust 关键字冲突时用 `r#name`。

## 生成代码的原则

与仓库的约定一致：**模板不生成按类型展开的逻辑**。每个字段在编解码函数里只有一次运行库泛型 helper 调用
（编码时外面再套一个“字段有值”的判断），类型差异体现为 codec 标记类型（`codec::Int32`、`codec::SInt64`、`codec::Str`、`codec::Msg<T>`、`codec::Enum<E>` ...），
tag 作为 const 泛型参数传入（编译期算出 varint 字节）：

```rust
impl pb::Write for AllTypes {
    #[inline(always)]
    fn write_fields(&self, w: &mut Writer) {
        // Scalar fields 1..=13: one capacity check for at most 100 bytes.
        let mut s = pb::scalars::<100>(w);
        if self.double_value != 0.0 {
            s.put::<codec::Double, 9>(self.double_value);
        }
        if self.float_value != 0.0 {
            s.put::<codec::Float, 21>(self.float_value);
        }
        // ...
        if !self.m1.is_empty() {
            pb::put_map::<codec::Int32, codec::Int32, _, 8002>(w, &self.m1);
        }
        if let Some(v) = self.next.as_deref() {
            pb::put_msg::<_, 8090>(w, v);
        }
    }
}

impl<'a> json::Read<'a> for ReadonlyAllTypes<'a> {
    fn merge_json(&mut self, r: &mut json::Reader<'a>, depth: u32) -> ::baohulu::Result<()> {
        json::object(r, |r, key| {
            if json::key_is(key, b"m1") {
                return json::read_map::<codec::Int32, codec::Int32, _>(r, depth, &mut self.m1);
            }
            r.skip_value(depth)
        })
    }
}
```

rustc 对泛型单态化并内联，生成的机器码与手写展开相同（Go 的泛型 helper 无法内联，Rust 没有这个代价）。

编码（ToProtobuf / ToJSON）与 Go / C# 模板一样，先在生成代码里判断字段是否有值，再调用 helper 写入；helper
（`pb::put*`、`Scalars::put`、`json::field`、`json::list`、`json::map`、`json::msg`）本身只负责写。零值、`false`、
空 string / bytes / repeated / map 和 `None` 都不输出。内联（非 `Option<Box<_>>`）的 message 字段与 Go 一致：
protobuf 中编码结果为空时省略（`pb::put_msg_nonempty`，写完 body 后才知道），JSON 中总是输出。上面是 ToProtobuf，ToJSON 如下：

```rust
if self.int32_value != 0 {
    json::field::<codec::Int32>(w, b",\"Int32Value\":", &self.int32_value);
}
if !self.m1.is_empty() {
    json::map::<codec::Int32, codec::Int32, _>(w, b",\"m1\":", &self.m1);
}
if let Some(v) = self.next.as_deref() {
    json::msg(w, b",\"next\":", v);
}
```

## 性能要点

- 读写游标始终在寄存器中：运行库里没有任何非内联函数接收读写器的引用（慢路径按值传入/返回，读取器只有两个指针，
  编码函数体在 `Writer::scope` 分离出的局部副本上执行）。
- protobuf 顶层编码与 Go 的 `ToProtobuf` 同形：`to_protobuf` 调用 `pb::encode`，它对每个 message 类型是一个非内联函数，
  消息体 `write_fields`（`#[inline(always)]`）内联其中、游标是局部变量，参数只有 `(&self, &mut Vec<u8>)` 两个寄存器；
  嵌套 message 走 `write_pb`（默认实现 = `Writer::scope` + `write_fields`）。`pb::encode` 先 `reserve` 再取 buffer 基址，
  避免基址与长度被合成一条成对加载、读到调用方 `buf.clear()` 刚写入的长度而 store-to-load forwarding 失败。
- protobuf 编码单遍完成：嵌套 message / map entry 的长度前缀先占 1 字节、写完回填；连续的 2～16 个标量字段合成一组，
  `pb::scalars::<N>` 只做一次容量检查（N 由模板按各字段 tag 字节数与值的最大字节数求和，与 Go 模板的做法相同），
  组内每个字段先判断有值、再 `s.put` 写入，不再检查容量。`Scalars` 记录剩余空间，它只取决于写了哪些字段、与值无关，
  编译器把这些检查全部折叠掉；N 偏小只会多做容量检查，不会越界。字段值在容量检查之后才读取；
  小于 128 的 varint、fixed32/float 与 tag 合并为一次 store。
- 只读类型借用输入；`reset()` 保留 map/Vec 容量、把嵌套 message 放进对象池，并把 owned 字符串/bytes（JSON 转义、base64）
  的缓冲区还给每线程池，复用对象时 benchmark 中的 AllTypes JSON / protobuf 解码都是 0 次分配。
- 数字结果见 [Rust 生态报告](../../test/benchmark/reports_rust_macos_m5_20261226_1249/global.md)。

## JSON 格式

与 Go / C# 运行库一致：字段名为 proto 名或 `@jsonName`；零值省略（内联的 message 字段总是输出）；
enum 为数字；64 位整数超过 ±(2^53−1) 时写成字符串；浮点数整数值写成整数，其余为最短往返小数且不用指数形式；
`bytes` 为标准 base64；map key 为字符串。解码接受字符串形式的数字、把 `null` 视为字段缺失、跳过未知成员。
支持 `@AsMap` / `@AsArray`。

## 不支持

- `@yaml`、`@UrlValues`（模板包没有 yaml / url_values 映射，不会生成）；
- `@decimal`（生成时报错）；
- import 的外部类型（生成时报错）；
- RPC / service。
