English | [中文](./README.md)

# Rust Template Package

`hulu -src=input.proto -template.dir=builtin:rust -out=generated/rust`.
The generated code depends on the runtime crate [`baohulu`](../../dependencies/rust/baohulu) (protobuf + streaming JSON).

## Output

| File | Content |
|---|---|
| `mod.rs` | Module root (the `module` mapping, overwritten on every generation): declares each file below as a submodule via `#[path]` and `pub use`s the types |
| `{Enum}.rs` | Open enum: `pub struct Status(pub i32)` + associated constants; unknown values are preserved as-is |
| `{Message}.rs` | Write type `Message` (owned data) and read-only type `ReadonlyMessage<'a>` |
| `{Message}.ToProtobuf.rs` / `ToJSON.rs` | `to_protobuf(&self, &mut Vec<u8>)` / `to_json(...)`: appends to the caller's buffer |
| `{Message}.FromProtobuf.rs` / `FromJSON.rs` | `from_protobuf(&mut self, &'a [u8])` / `from_json(...)`: merge decoding |
| `{Message}.Reset.rs` | `reset()` for both types: clears fields, preserving capacity |
| `{Message}.Clone.rs` | `ReadonlyMessage::to_message()`: deep-copies into the write type |
| `{file}_test.rs` | `@gen_test_code=on`: protobuf / JSON round-trip tests for each message |
| `benches/{file}_bench.rs` | `@gen_benchmark_code=on`: encode/decode benchmarks for each message (map/repeated with 101 entries each) |
| `Cargo.toml`, `.gitignore` | Created only once when `@gen_project_file=on` (`[lib] path = "mod.rs"`) |

`mod.rs` can serve either as the crate root (with the generated `Cargo.toml`) or be included into an existing crate:

```rust
#[path = "generated/rust/mod.rs"]
mod bench;
```

## Type Mapping

| proto | Write type | Read-only type |
|---|---|---|
| Numeric / bool | `i32` `i64` `u32` `u64` `f32` `f64` `bool` | Same as left |
| `string` | `String` | `Cow<'a, str>` (borrows the input; becomes Owned when the JSON contains escapes) |
| `bytes` | `Vec<u8>` | `Cow<'a, [u8]>` (borrows the input for protobuf; JSON base64 decoding yields Owned) |
| enum | `Status` (an `i32` newtype) | Same as left |
| message | `Child` (inlined) | `ReadonlyChild<'a>` |
| Recursive message (on a dependency cycle) | `Option<Box<T>>` | `Option<Box<ReadonlyT<'a>>>` |
| `repeated T` | `Vec<T>` | `Vec<...>` |
| `map<K, V>` | `baohulu::Map<K, V>` | `baohulu::Map<...>` |

`baohulu::Map` is a `std::collections::HashMap` configured with foldhash (a random per-process seed), several times faster than std's default SipHash-1-3;
the random seed ensures it is hard to construct collisions for keys from untrusted input.

Field names are converted to snake_case (`Int32Value` → `int32_value`, `@varName` takes precedence); names conflicting with Rust keywords use `r#name`.

## Principles of the Generated Code

Consistent with the repository's conventions: **templates do not generate per-type expanded logic**. Each field makes only one runtime generic helper call inside the encoding/decoding function
(when encoding, wrapped in a check that the field is set). Type differences are expressed as codec marker types (`codec::Int32`, `codec::SInt64`, `codec::Str`, `codec::Msg<T>`, `codec::Enum<E>`, ...),
and the tag is passed in as a const generic parameter (varint bytes computed at compile time):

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

rustc monomorphizes and inlines generics, so the emitted machine code is identical to hand-written expansion (Go's generic helpers cannot be inlined; Rust pays no such cost).

Like the Go / C# templates, the encoders (ToProtobuf / ToJSON) check in the generated code whether a field is set before
calling the helper that writes it; the helpers (`pb::put*`, `Scalars::put`, `json::field`, `json::list`, `json::map`,
`json::msg`) only write. Zero numbers, `false`, empty strings / bytes / repeated / maps and `None` are not written. Message
fields stored inline (not `Option<Box<_>>`) behave like Go: in protobuf they are omitted when they encode to nothing
(`pb::put_msg_nonempty`, known only after the body is written), in JSON they are always written. The ToProtobuf example is
above; ToJSON looks like this:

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

## Performance notes

- Cursors always live in registers: no out-of-line runtime function receives a reference to a reader or writer (slow paths take
  and return the cursor by value, readers are two pointers, encoder bodies run on a local copy detached by `Writer::scope`).
- Top-level protobuf encoding has the shape of Go's `ToProtobuf`: `to_protobuf` calls `pb::encode`, one out-of-line function per
  message type with the message body `write_fields` (`#[inline(always)]`) inlined into it and the cursor in a local; its only
  arguments are `(&self, &mut Vec<u8>)` in two registers. Nested messages go through `write_pb` (default: `Writer::scope` +
  `write_fields`). `pb::encode` reserves before taking the buffer's base pointer, so the pointer and the length are not loaded
  as one pair that would read the length just written by the caller's `buf.clear()` and miss store-to-load forwarding.
- Single-pass protobuf encoding: length prefixes of nested messages and map entries take one byte and are back-patched;
  2 to 16 consecutive scalar fields form one run, and `pb::scalars::<N>` checks the capacity once for all of them (the template
  sums N from each field's tag bytes and maximum value bytes, as the Go template does). Inside the run every field is checked
  and then written with `s.put` without further capacity checks: `Scalars` tracks the remaining room, which depends only on
  which fields were written, never on their values, so the compiler folds those checks away; a too small N only adds capacity
  checks, it can never write out of bounds. Field values are read after the capacity check, and varints below 128 and
  fixed32/float values are written together with their tag in one store.
- Read-only types borrow from the input; `reset()` keeps map/Vec capacity, pools nested messages and returns the buffers of
  owned strings/bytes (JSON escapes, base64) to a per-thread pool, so with a reused object the benchmark's AllTypes JSON and
  protobuf decoding make zero allocations.
- Numbers: see the [Rust ecosystem report](../../test/benchmark/reports_rust_macos_m5_20261226_1249/global.md).

## JSON Format

Consistent with the Go / C# runtimes: field names are the proto names or `@jsonName`; zero values are omitted (inlined message fields are always emitted);
enums are numbers; 64-bit integers outside ±(2^53−1) are written as strings; floating-point integral values are written as integers, and the rest as shortest round-trip decimals without exponent notation;
`bytes` uses standard base64; map keys are strings. Decoding accepts numbers in string form, treats `null` as a missing field, and skips unknown members.
Supports `@AsMap` / `@AsArray`.

## Not Supported

- `@yaml`, `@UrlValues` (the template package has no yaml / url_values mappings, so nothing is generated for them);
- `@decimal` (errors at generation time);
- externally imported types (errors at generation time);
- RPC / service.
