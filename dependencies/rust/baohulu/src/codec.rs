//! Codec marker types.
//!
//! Each protobuf field type has a zero-sized marker (`Int32`, `SInt64`, `Str`, `Msg<M>`, ...).
//! Generated code names the marker of a field in a single helper call, e.g.
//! `pb::put_map::<codec::Int32, codec::Str, 8002>(w, &self.m1)`; the marker supplies the
//! wire format and the JSON form, and the compiler inlines it.
use std::borrow::Cow;
use std::fmt::Debug;
use std::hash::{BuildHasher, Hash};
use std::marker::PhantomData;

use crate::error::Result;
use crate::json;
use crate::num;
use crate::pb::{self, Reader, WIRE_I32, WIRE_I64, WIRE_LEN, WIRE_VARINT};
use crate::writer::Writer;

/// A protobuf enum. Generated enums are open newtypes over `i32` (unknown values are kept).
pub trait ProtoEnum: Copy + Default + PartialEq + Eq + Hash + Debug + 'static {
    fn from_i32(v: i32) -> Self;
    fn to_i32(self) -> i32;
}

/// Encoding side of a field type: how a value stored in a writer type is written.
pub trait Enc {
    /// Storage type in writer structs (`i32`, `String`, `Vec<u8>`, the message type, ...).
    type T;
    /// Protobuf wire type.
    const WIRE: u32;
    /// Maximum protobuf size of a value (with its length prefix), `usize::MAX` if unbounded.
    const MAX_LEN: usize;
    /// Writes the protobuf form of `v` (without tag).
    fn pb_put(w: &mut Writer, v: &Self::T);
    /// Like `pb_put` for bounded types, without reserving.
    ///
    /// # Safety
    /// `MAX_LEN` bytes must be reserved (only called when `MAX_LEN` is bounded).
    #[inline(always)]
    unsafe fn pb_put_unchecked(w: &mut Writer, v: &Self::T) {
        Self::pb_put(w, v)
    }
    /// Writes the JSON form of `v`.
    fn json_put(w: &mut Writer, v: &Self::T);
    /// Whether `v` is the zero value, which singular fields omit.
    fn is_default(v: &Self::T) -> bool;
}

/// Decoding side of a field type: how a value is read into a read-only struct.
pub trait Dec<'a> {
    /// Storage type in read-only structs (`i32`, `Cow<'a, str>`, `ReadonlyX<'a>`, ...).
    type T: Default;
    const WIRE: u32;
    /// Reads a protobuf value (after its tag) into `out` (messages merge).
    fn pb_merge(r: &mut Reader<'a>, depth: u32, out: &mut Self::T) -> Result<()>;
    /// Reads a non-null JSON value into `out` (messages merge).
    fn json_merge(r: &mut json::Reader<'a>, depth: u32, out: &mut Self::T) -> Result<()>;
}

/// Types allowed as map keys: integers, bool and string. Map keys are JSON strings.
pub trait KeyEnc: Enc {
    /// Writes `"key"` (with quotes).
    fn json_key_put(w: &mut Writer, v: &Self::T);
}

pub trait KeyDec<'a>: Dec<'a> {
    /// Reads a JSON object member name (`"key"`, with quotes) as a key.
    fn json_key_read(r: &mut json::Reader<'a>) -> Result<Self::T>;
}

/// Scalar (fixed-size or varint) field types: numbers, bool and enums.
pub trait Scalar: 'static {
    type V: Copy + Default + PartialEq;
    const WIRE: u32;
    const MAX_LEN: usize;
    /// Encoded size in bytes.
    fn len(v: Self::V) -> usize;
    /// # Safety
    /// `MAX_LEN` bytes must be reserved.
    unsafe fn put(w: &mut Writer, v: Self::V);
    /// Writes a tag (`tag`: its `tag_len` varint bytes, packed little-endian) and the value.
    /// Varint and 4-byte types write a short value together with its tag in one store.
    ///
    /// # Safety
    /// `8 + MAX_LEN` bytes must be reserved.
    unsafe fn put_tagged(w: &mut Writer, tag: u64, tag_len: usize, v: Self::V);
    fn get(r: &mut Reader<'_>) -> Result<Self::V>;
    fn json_put(w: &mut Writer, v: Self::V);
    fn json_get(r: &mut json::Reader<'_>) -> Result<Self::V>;
}

/// Size of a varint.
#[inline(always)]
pub const fn varint_len(v: u64) -> usize {
    // (bits * 9 + 64) / 64 == ceil(bits / 7) for bits in 1..=64
    let bits = 64 - (v | 1).leading_zeros() as usize;
    (bits * 9 + 64) / 64
}

#[inline(always)]
fn zigzag32(v: i32) -> u64 {
    ((v << 1) ^ (v >> 31)) as u32 as u64
}
#[inline(always)]
fn zigzag64(v: i64) -> u64 {
    ((v << 1) ^ (v >> 63)) as u64
}
#[inline(always)]
fn unzigzag32(v: u64) -> i32 {
    let v = v as u32;
    ((v >> 1) as i32) ^ -((v & 1) as i32)
}
#[inline(always)]
fn unzigzag64(v: u64) -> i64 {
    ((v >> 1) as i64) ^ -((v & 1) as i64)
}

macro_rules! scalar_marker {
    ($(#[$m:meta])* $name:ident) => {
        $(#[$m])*
        #[derive(Debug, Clone, Copy, Default)]
        pub struct $name;
    };
}

scalar_marker!(/// `int32`: varint, negative values sign-extended to 10 bytes.
    Int32);
scalar_marker!(/// `int64`: varint.
    Int64);
scalar_marker!(/// `uint32`: varint.
    UInt32);
scalar_marker!(/// `uint64`: varint.
    UInt64);
scalar_marker!(/// `sint32`: zigzag varint.
    SInt32);
scalar_marker!(/// `sint64`: zigzag varint.
    SInt64);
scalar_marker!(/// `fixed32`: 4 bytes little endian.
    Fixed32);
scalar_marker!(/// `fixed64`: 8 bytes little endian.
    Fixed64);
scalar_marker!(/// `sfixed32`: 4 bytes little endian.
    SFixed32);
scalar_marker!(/// `sfixed64`: 8 bytes little endian.
    SFixed64);
scalar_marker!(/// `float`: 4 bytes little endian.
    Float);
scalar_marker!(/// `double`: 8 bytes little endian.
    Double);
scalar_marker!(/// `bool`: varint 0/1.
    Bool);

/// Protobuf enum field (varint, JSON number).
#[derive(Debug, Clone, Copy, Default)]
pub struct Enum<E>(PhantomData<E>);

/// `string` field: `String` in writer types, `Cow<'a, str>` (borrowed from the input) in read-only types.
#[derive(Debug, Clone, Copy, Default)]
pub struct Str;

/// `bytes` field: `Vec<u8>` in writer types, `Cow<'a, [u8]>` in read-only types; base64 in JSON.
#[derive(Debug, Clone, Copy, Default)]
pub struct Bytes;

/// Message field. `M` is the writer type for encoding and the read-only type for decoding.
#[derive(Debug, Clone, Copy, Default)]
pub struct Msg<M>(PhantomData<M>);

// 64-bit integers beyond 2^53 lose precision in JavaScript; like the Go runtime they are written
// as JSON strings.
const JSON_SAFE_INT: u64 = (1 << 53) - 1;

#[inline(always)]
fn json_put_i64(w: &mut Writer, v: i64) {
    w.reserve(23);
    // SAFETY: 23 bytes reserved: two quotes, sign and 20 digits.
    unsafe {
        if v.unsigned_abs() > JSON_SAFE_INT {
            w.put_u8_unchecked(b'"');
            num::write_i64_unchecked(w, v);
            w.put_u8_unchecked(b'"');
        } else {
            num::write_i64_unchecked(w, v);
        }
    }
}

#[inline(always)]
fn json_put_u64(w: &mut Writer, v: u64) {
    w.reserve(22);
    // SAFETY: 22 bytes reserved: two quotes and 20 digits.
    unsafe {
        if v > JSON_SAFE_INT {
            w.put_u8_unchecked(b'"');
            num::write_u64_unchecked(w, v);
            w.put_u8_unchecked(b'"');
        } else {
            num::write_u64_unchecked(w, v);
        }
    }
}

macro_rules! impl_scalar {
    ($m:ty, $v:ty, $wire:expr, $max:expr,
     len: |$lv:ident| $len:expr,
     put: |$pw:ident, $pv:ident| $put:expr,
     tagged: |$tw:ident, $tt:ident, $tl:ident, $tv:ident| $tagged:expr,
     get: |$gr:ident| $get:expr,
     json_put: |$jw:ident, $jv:ident| $jput:expr,
     json_get: |$jr:ident| $jget:expr) => {
        impl Scalar for $m {
            type V = $v;
            const WIRE: u32 = $wire;
            const MAX_LEN: usize = $max;
            #[inline(always)]
            fn len($lv: $v) -> usize {
                $len
            }
            #[inline(always)]
            unsafe fn put($pw: &mut Writer, $pv: $v) {
                #[allow(unused_unsafe)]
                unsafe {
                    $put
                }
            }
            #[inline(always)]
            unsafe fn put_tagged($tw: &mut Writer, $tt: u64, $tl: usize, $tv: $v) {
                #[allow(unused_unsafe)]
                unsafe {
                    $tagged
                }
            }
            #[inline(always)]
            fn get($gr: &mut Reader<'_>) -> Result<$v> {
                $get
            }
            #[inline(always)]
            fn json_put($jw: &mut Writer, $jv: $v) {
                $jput
            }
            #[inline(always)]
            fn json_get($jr: &mut json::Reader<'_>) -> Result<$v> {
                $jget
            }
        }
        impl Enc for $m {
            type T = $v;
            const WIRE: u32 = $wire;
            const MAX_LEN: usize = $max;
            #[inline(always)]
            fn pb_put(w: &mut Writer, v: &$v) {
                w.reserve($max);
                // SAFETY: MAX_LEN reserved.
                unsafe { <$m as Scalar>::put(w, *v) }
            }
            #[inline(always)]
            unsafe fn pb_put_unchecked(w: &mut Writer, v: &$v) {
                // SAFETY: caller reserved MAX_LEN.
                unsafe { <$m as Scalar>::put(w, *v) }
            }
            #[inline(always)]
            fn json_put(w: &mut Writer, v: &$v) {
                <$m as Scalar>::json_put(w, *v)
            }
            #[inline(always)]
            fn is_default(v: &$v) -> bool {
                *v == <$v>::default()
            }
        }
        impl<'a> Dec<'a> for $m {
            type T = $v;
            const WIRE: u32 = $wire;
            #[inline(always)]
            fn pb_merge(r: &mut Reader<'a>, _depth: u32, out: &mut $v) -> Result<()> {
                *out = <$m as Scalar>::get(r)?;
                Ok(())
            }
            #[inline(always)]
            fn json_merge(r: &mut json::Reader<'a>, _depth: u32, out: &mut $v) -> Result<()> {
                *out = <$m as Scalar>::json_get(r)?;
                Ok(())
            }
        }
    };
}

impl_scalar!(Int32, i32, WIRE_VARINT, 10,
    len: |v| varint_len(v as i64 as u64),
    put: |w, v| pb::put_varint_unchecked(w, v as i64 as u64),
    tagged: |w, t, n, v| pb::put_tag_varint_unchecked(w, t, n, v as i64 as u64),
    get: |r| Ok(r.read_varint()? as i32),
    json_put: |w, v| num::write_i64(w, v as i64),
    json_get: |r| r.read_i32());
impl_scalar!(Int64, i64, WIRE_VARINT, 10,
    len: |v| varint_len(v as u64),
    put: |w, v| pb::put_varint_unchecked(w, v as u64),
    tagged: |w, t, n, v| pb::put_tag_varint_unchecked(w, t, n, v as u64),
    get: |r| Ok(r.read_varint()? as i64),
    json_put: |w, v| json_put_i64(w, v),
    json_get: |r| r.read_i64());
impl_scalar!(UInt32, u32, WIRE_VARINT, 5,
    len: |v| varint_len(v as u64),
    put: |w, v| pb::put_varint_unchecked(w, v as u64),
    tagged: |w, t, n, v| pb::put_tag_varint_unchecked(w, t, n, v as u64),
    get: |r| Ok(r.read_varint()? as u32),
    json_put: |w, v| num::write_u64(w, v as u64),
    json_get: |r| r.read_u32());
impl_scalar!(UInt64, u64, WIRE_VARINT, 10,
    len: |v| varint_len(v),
    put: |w, v| pb::put_varint_unchecked(w, v),
    tagged: |w, t, n, v| pb::put_tag_varint_unchecked(w, t, n, v),
    get: |r| r.read_varint(),
    json_put: |w, v| json_put_u64(w, v),
    json_get: |r| r.read_u64());
impl_scalar!(SInt32, i32, WIRE_VARINT, 5,
    len: |v| varint_len(zigzag32(v)),
    put: |w, v| pb::put_varint_unchecked(w, zigzag32(v)),
    tagged: |w, t, n, v| pb::put_tag_varint_unchecked(w, t, n, zigzag32(v)),
    get: |r| Ok(unzigzag32(r.read_varint()?)),
    json_put: |w, v| num::write_i64(w, v as i64),
    json_get: |r| r.read_i32());
impl_scalar!(SInt64, i64, WIRE_VARINT, 10,
    len: |v| varint_len(zigzag64(v)),
    put: |w, v| pb::put_varint_unchecked(w, zigzag64(v)),
    tagged: |w, t, n, v| pb::put_tag_varint_unchecked(w, t, n, zigzag64(v)),
    get: |r| Ok(unzigzag64(r.read_varint()?)),
    json_put: |w, v| json_put_i64(w, v),
    json_get: |r| r.read_i64());
impl_scalar!(Fixed32, u32, WIRE_I32, 4,
    len: |_v| 4,
    put: |w, v| w.put_u32_le_unchecked(v),
    tagged: |w, t, n, v| pb::put_tag_fixed32_unchecked(w, t, n, v),
    get: |r| r.read_fixed32(),
    json_put: |w, v| num::write_u64(w, v as u64),
    json_get: |r| r.read_u32());
impl_scalar!(Fixed64, u64, WIRE_I64, 8,
    len: |_v| 8,
    put: |w, v| w.put_u64_le_unchecked(v, 8),
    tagged: |w, t, n, v| { pb::put_tag_bytes_unchecked(w, t, n); w.put_u64_le_unchecked(v, 8) },
    get: |r| r.read_fixed64(),
    json_put: |w, v| json_put_u64(w, v),
    json_get: |r| r.read_u64());
impl_scalar!(SFixed32, i32, WIRE_I32, 4,
    len: |_v| 4,
    put: |w, v| w.put_u32_le_unchecked(v as u32),
    tagged: |w, t, n, v| pb::put_tag_fixed32_unchecked(w, t, n, v as u32),
    get: |r| Ok(r.read_fixed32()? as i32),
    json_put: |w, v| num::write_i64(w, v as i64),
    json_get: |r| r.read_i32());
impl_scalar!(SFixed64, i64, WIRE_I64, 8,
    len: |_v| 8,
    put: |w, v| w.put_u64_le_unchecked(v as u64, 8),
    tagged: |w, t, n, v| { pb::put_tag_bytes_unchecked(w, t, n); w.put_u64_le_unchecked(v as u64, 8) },
    get: |r| Ok(r.read_fixed64()? as i64),
    json_put: |w, v| json_put_i64(w, v),
    json_get: |r| r.read_i64());
impl_scalar!(Float, f32, WIRE_I32, 4,
    len: |_v| 4,
    put: |w, v| w.put_u32_le_unchecked(v.to_bits()),
    tagged: |w, t, n, v| pb::put_tag_fixed32_unchecked(w, t, n, v.to_bits()),
    get: |r| Ok(f32::from_bits(r.read_fixed32()?)),
    json_put: |w, v| num::write_f32(w, v),
    json_get: |r| r.read_f32());
impl_scalar!(Double, f64, WIRE_I64, 8,
    len: |_v| 8,
    put: |w, v| w.put_u64_le_unchecked(v.to_bits(), 8),
    tagged: |w, t, n, v| { pb::put_tag_bytes_unchecked(w, t, n); w.put_u64_le_unchecked(v.to_bits(), 8) },
    get: |r| Ok(f64::from_bits(r.read_fixed64()?)),
    json_put: |w, v| num::write_f64(w, v),
    json_get: |r| r.read_f64());
impl_scalar!(Bool, bool, WIRE_VARINT, 1,
    len: |_v| 1,
    put: |w, v| w.put_u8_unchecked(v as u8),
    tagged: |w, t, n, v| pb::put_tag_varint_unchecked(w, t, n, v as u64),
    get: |r| Ok(r.read_varint()? != 0),
    json_put: |w, v| w.put_slice(if v { b"true" } else { b"false" }),
    json_get: |r| r.read_bool());

impl<E: ProtoEnum> Scalar for Enum<E> {
    type V = E;
    const WIRE: u32 = WIRE_VARINT;
    const MAX_LEN: usize = 10;
    #[inline(always)]
    fn len(v: E) -> usize {
        varint_len(v.to_i32() as i64 as u64)
    }
    #[inline(always)]
    unsafe fn put(w: &mut Writer, v: E) {
        // SAFETY: caller reserved MAX_LEN.
        unsafe { pb::put_varint_unchecked(w, v.to_i32() as i64 as u64) }
    }
    #[inline(always)]
    unsafe fn put_tagged(w: &mut Writer, tag: u64, tag_len: usize, v: E) {
        // SAFETY: caller reserved 8 + MAX_LEN.
        unsafe { pb::put_tag_varint_unchecked(w, tag, tag_len, v.to_i32() as i64 as u64) }
    }
    #[inline(always)]
    fn get(r: &mut Reader<'_>) -> Result<E> {
        Ok(E::from_i32(r.read_varint()? as i32))
    }
    #[inline(always)]
    fn json_put(w: &mut Writer, v: E) {
        num::write_i64(w, v.to_i32() as i64)
    }
    #[inline(always)]
    fn json_get(r: &mut json::Reader<'_>) -> Result<E> {
        Ok(E::from_i32(r.read_i32()?))
    }
}

impl<E: ProtoEnum> Enc for Enum<E> {
    type T = E;
    const WIRE: u32 = WIRE_VARINT;
    const MAX_LEN: usize = 10;
    #[inline(always)]
    fn pb_put(w: &mut Writer, v: &E) {
        w.reserve(10);
        // SAFETY: 10 bytes reserved.
        unsafe { <Self as Scalar>::put(w, *v) }
    }
    #[inline(always)]
    unsafe fn pb_put_unchecked(w: &mut Writer, v: &E) {
        // SAFETY: caller reserved MAX_LEN.
        unsafe { <Self as Scalar>::put(w, *v) }
    }
    #[inline(always)]
    fn json_put(w: &mut Writer, v: &E) {
        <Self as Scalar>::json_put(w, *v)
    }
    #[inline(always)]
    fn is_default(v: &E) -> bool {
        v.to_i32() == 0
    }
}

impl<'a, E: ProtoEnum> Dec<'a> for Enum<E> {
    type T = E;
    const WIRE: u32 = WIRE_VARINT;
    #[inline(always)]
    fn pb_merge(r: &mut Reader<'a>, _depth: u32, out: &mut E) -> Result<()> {
        *out = <Self as Scalar>::get(r)?;
        Ok(())
    }
    #[inline(always)]
    fn json_merge(r: &mut json::Reader<'a>, _depth: u32, out: &mut E) -> Result<()> {
        *out = <Self as Scalar>::json_get(r)?;
        Ok(())
    }
}

impl Enc for Str {
    type T = String;
    const WIRE: u32 = WIRE_LEN;
    const MAX_LEN: usize = usize::MAX;
    #[inline(always)]
    fn pb_put(w: &mut Writer, v: &String) {
        pb::put_len_prefixed(w, v.as_bytes())
    }
    #[inline(always)]
    fn json_put(w: &mut Writer, v: &String) {
        json::write_str(w, v)
    }
    #[inline(always)]
    fn is_default(v: &String) -> bool {
        v.is_empty()
    }
}

impl<'a> Dec<'a> for Str {
    type T = Cow<'a, str>;
    const WIRE: u32 = WIRE_LEN;
    #[inline(always)]
    fn pb_merge(r: &mut Reader<'a>, _depth: u32, out: &mut Cow<'a, str>) -> Result<()> {
        *out = Cow::Borrowed(r.read_str()?);
        Ok(())
    }
    #[inline(always)]
    fn json_merge(r: &mut json::Reader<'a>, _depth: u32, out: &mut Cow<'a, str>) -> Result<()> {
        *out = r.read_str()?;
        Ok(())
    }
}

impl Enc for Bytes {
    type T = Vec<u8>;
    const WIRE: u32 = WIRE_LEN;
    const MAX_LEN: usize = usize::MAX;
    #[inline(always)]
    fn pb_put(w: &mut Writer, v: &Vec<u8>) {
        pb::put_len_prefixed(w, v)
    }
    #[inline(always)]
    fn json_put(w: &mut Writer, v: &Vec<u8>) {
        json::write_base64(w, v)
    }
    #[inline(always)]
    fn is_default(v: &Vec<u8>) -> bool {
        v.is_empty()
    }
}

impl<'a> Dec<'a> for Bytes {
    type T = Cow<'a, [u8]>;
    const WIRE: u32 = WIRE_LEN;
    #[inline(always)]
    fn pb_merge(r: &mut Reader<'a>, _depth: u32, out: &mut Cow<'a, [u8]>) -> Result<()> {
        *out = Cow::Borrowed(r.read_bytes()?);
        Ok(())
    }
    #[inline(always)]
    fn json_merge(r: &mut json::Reader<'a>, _depth: u32, out: &mut Cow<'a, [u8]>) -> Result<()> {
        *out = Cow::Owned(r.read_base64()?);
        Ok(())
    }
}

impl<M: pb::Write + json::Write> Enc for Msg<M> {
    type T = M;
    const WIRE: u32 = WIRE_LEN;
    const MAX_LEN: usize = usize::MAX;
    #[inline(always)]
    fn pb_put(w: &mut Writer, v: &M) {
        pb::put_nested(w, v)
    }
    #[inline(always)]
    fn json_put(w: &mut Writer, v: &M) {
        json::write_nested(w, v)
    }
    #[inline(always)]
    fn is_default(_v: &M) -> bool {
        false
    }
}

impl<'a, M: pb::Read<'a> + json::Read<'a> + Default> Dec<'a> for Msg<M> {
    type T = M;
    const WIRE: u32 = WIRE_LEN;
    #[inline(always)]
    fn pb_merge(r: &mut Reader<'a>, depth: u32, out: &mut M) -> Result<()> {
        pb::merge_nested(r, depth, out)
    }
    #[inline(always)]
    fn json_merge(r: &mut json::Reader<'a>, depth: u32, out: &mut M) -> Result<()> {
        json::merge_nested(r, depth, out)
    }
}

macro_rules! impl_int_key {
    ($($m:ty),*) => {$(
        impl KeyEnc for $m {
            #[inline(always)]
            fn json_key_put(w: &mut Writer, v: &<$m as Enc>::T) {
                w.reserve(24);
                // SAFETY: 24 bytes reserved: quote, sign, 20 digits, quote.
                unsafe {
                    w.put_u8_unchecked(b'"');
                    #[allow(unused_comparisons)]
                    if *v < 0 {
                        num::write_i64_unchecked(w, *v as i64);
                    } else {
                        num::write_u64_unchecked(w, *v as u64);
                    }
                    w.put_u8_unchecked(b'"');
                }
            }
        }
        impl<'a> KeyDec<'a> for $m {
            #[inline(always)]
            fn json_key_read(r: &mut json::Reader<'a>) -> Result<<$m as Dec<'a>>::T> {
                r.read_quoted_int::<<$m as Dec<'a>>::T>()
            }
        }
    )*};
}
impl_int_key!(Int32, Int64, UInt32, UInt64, SInt32, SInt64, Fixed32, Fixed64, SFixed32, SFixed64);

impl KeyEnc for Bool {
    #[inline(always)]
    fn json_key_put(w: &mut Writer, v: &bool) {
        w.put_slice(if *v { b"\"true\"" } else { b"\"false\"" })
    }
}

impl<'a> KeyDec<'a> for Bool {
    #[inline(always)]
    fn json_key_read(r: &mut json::Reader<'a>) -> Result<bool> {
        r.read_quoted_bool()
    }
}

impl KeyEnc for Str {
    #[inline(always)]
    fn json_key_put(w: &mut Writer, v: &String) {
        json::write_str(w, v)
    }
}

impl<'a> KeyDec<'a> for Str {
    #[inline(always)]
    fn json_key_read(r: &mut json::Reader<'a>) -> Result<Cow<'a, str>> {
        r.read_str()
    }
}

/// Converts a read-only value (borrowing the input) to the owned value of a writer type.
pub trait IntoOwned {
    type Owned;
    fn into_owned_value(&self) -> Self::Owned;
}

macro_rules! impl_into_owned_copy {
    ($($t:ty),*) => {$(
        impl IntoOwned for $t {
            type Owned = $t;
            #[inline(always)]
            fn into_owned_value(&self) -> $t {
                *self
            }
        }
    )*};
}
impl_into_owned_copy!(i32, i64, u32, u64, f32, f64, bool);

impl IntoOwned for Cow<'_, str> {
    type Owned = String;
    #[inline]
    fn into_owned_value(&self) -> String {
        String::from(&**self)
    }
}

impl IntoOwned for Cow<'_, [u8]> {
    type Owned = Vec<u8>;
    #[inline]
    fn into_owned_value(&self) -> Vec<u8> {
        self.to_vec()
    }
}

impl<T: IntoOwned> IntoOwned for Vec<T> {
    type Owned = Vec<T::Owned>;
    #[inline]
    fn into_owned_value(&self) -> Vec<T::Owned> {
        self.iter().map(IntoOwned::into_owned_value).collect()
    }
}

impl<T: IntoOwned> IntoOwned for Option<Box<T>> {
    type Owned = Option<Box<T::Owned>>;
    #[inline]
    fn into_owned_value(&self) -> Self::Owned {
        self.as_ref().map(|v| Box::new(v.into_owned_value()))
    }
}

impl<K, V, S> IntoOwned for std::collections::HashMap<K, V, S>
where
    K: IntoOwned,
    K::Owned: Hash + Eq,
    V: IntoOwned,
    S: BuildHasher + Default,
{
    type Owned = std::collections::HashMap<K::Owned, V::Owned, S>;
    #[inline]
    fn into_owned_value(&self) -> Self::Owned {
        let mut m = std::collections::HashMap::with_capacity_and_hasher(self.len(), S::default());
        for (k, v) in self {
            m.insert(k.into_owned_value(), v.into_owned_value());
        }
        m
    }
}

/// Implements [`ProtoEnum`] and [`IntoOwned`] for a generated enum newtype `pub struct E(pub i32)`.
#[macro_export]
macro_rules! proto_enum {
    ($name:ident) => {
        impl $crate::ProtoEnum for $name {
            #[inline(always)]
            fn from_i32(v: i32) -> Self {
                $name(v)
            }
            #[inline(always)]
            fn to_i32(self) -> i32 {
                self.0
            }
        }
        impl $crate::IntoOwned for $name {
            type Owned = $name;
            #[inline(always)]
            fn into_owned_value(&self) -> $name {
                *self
            }
        }
        impl ::core::convert::From<i32> for $name {
            #[inline(always)]
            fn from(v: i32) -> Self {
                $name(v)
            }
        }
        impl ::core::convert::From<$name> for i32 {
            #[inline(always)]
            fn from(v: $name) -> i32 {
                v.0
            }
        }
    };
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn varint_len_matches_encoding() {
        for v in [0u64, 1, 127, 128, 16383, 16384, 1 << 35, u64::MAX] {
            let mut n = 1;
            let mut x = v;
            while x >= 0x80 {
                x >>= 7;
                n += 1;
            }
            assert_eq!(varint_len(v), n, "{v}");
        }
    }

    #[test]
    fn zigzag() {
        for v in [0i32, -1, 1, i32::MIN, i32::MAX] {
            assert_eq!(unzigzag32(zigzag32(v)), v);
        }
        for v in [0i64, -1, 1, i64::MIN, i64::MAX] {
            assert_eq!(unzigzag64(zigzag64(v)), v);
        }
        assert_eq!(zigzag32(-1), 1);
        assert_eq!(zigzag64(1), 2);
    }
}
