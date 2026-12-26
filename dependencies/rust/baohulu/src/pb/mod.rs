//! Protobuf binary format.
//!
//! Encoding writes forward into the caller's buffer in a single pass. The length prefix of a
//! nested message or map entry is not computed in advance: one byte is reserved, the body is
//! written, and the prefix is back-patched (moving the body when it needs more than one byte,
//! i.e. only for bodies of 128 bytes or more). Map entries of scalar keys and values never exceed
//! 127 bytes, so their prefix is always a single byte and no size is ever computed for them.
//!
//! Field helpers take the complete tag (`field_number << 3 | wire_type`) as a const generic, so
//! its varint bytes are computed at compile time and written with one store.
mod reader;

use std::borrow::Cow;
use std::collections::HashMap;
use std::hash::{BuildHasher, Hash};

pub use reader::{Reader, WIRE_I32, WIRE_I64, WIRE_LEN, WIRE_VARINT};

use crate::codec::{varint_len, Dec, Enc, Scalar};
use crate::error::{ErrorKind, Result};
use crate::writer::Writer;
use crate::{Reset, MAX_DEPTH};

/// Writer types implement this (generated `ToProtobuf`).
pub trait Write {
    /// Appends the fields of the message (no tag or length prefix). Generated code marks it
    /// `#[inline(always)]`: it is the body that [`encode`] (top level) and [`Write::write_pb`]
    /// (nested messages) inline.
    fn write_fields(&self, w: &mut Writer);

    /// Appends the fields of a nested message. The body runs on a local copy of the cursor
    /// ([`Writer::scope`]), so the cursor stays in registers even though it arrives by reference.
    fn write_pb(&self, w: &mut Writer) {
        w.scope(|w| self.write_fields(w))
    }
}

/// Read-only types implement this (generated `FromProtobuf`).
pub trait Read<'a> {
    /// Merges the fields in `r` (the whole message body) into `self`.
    fn merge_pb(&mut self, r: Reader<'a>, depth: u32) -> Result<()>;
}

/// Room reserved before a top-level encode writes anything. It covers the maximum size of the
/// leading scalar run of most messages (e.g. 120 bytes for 14 scalar fields), so that run's own
/// capacity check is folded into this one.
const ENCODE_RESERVE: usize = 128;

/// Appends the protobuf encoding of `m` to `buf`.
///
/// This is one out-of-line function per message type with the message body inlined into it (like
/// Go's generated `ToProtobuf`): the cursor is a local and stays in registers for the whole message.
/// Calling an out-of-line `write_pb` with `&mut Writer` instead would pass the 4-word cursor
/// through memory on every call (about 2 ns for a 14-field scalar message on Apple M5).
#[inline(never)]
pub fn encode<M: Write + ?Sized>(m: &M, buf: &mut Vec<u8>) {
    let mut w = Writer::with_reserve(buf, ENCODE_RESERVE);
    m.write_fields(&mut w);
    w.finish();
}

/// Merges the protobuf message in `input` into `m`.
#[inline]
pub fn decode<'a, M: Read<'a> + ?Sized>(m: &mut M, input: &'a [u8]) -> Result<()> {
    m.merge_pb(Reader::new(input), 0).map_err(|e| e.rebase(input.as_ptr()))
}

/// The field loop of a generated `merge_pb`: calls `field(reader, tag)` for every field of the
/// message body. The reader is a local copy, so it stays in registers.
#[inline(always)]
pub fn message<'a, F>(mut r: Reader<'a>, mut field: F) -> Result<()>
where
    F: FnMut(&mut Reader<'a>, u32) -> Result<()>,
{
    while !r.is_empty() {
        let tag = r.read_tag()?;
        field(&mut r, tag)?;
    }
    Ok(())
}

/// Varint bytes of a tag packed little-endian into a u64, and their count.
const fn tag_bytes(tag: u32) -> (u64, usize) {
    let mut v = tag as u64;
    let mut out = 0u64;
    let mut n = 0;
    while v >= 0x80 {
        out |= ((v & 0x7f) | 0x80) << (8 * n);
        v >>= 7;
        n += 1;
    }
    out |= v << (8 * n);
    (out, n + 1)
}

/// Writes the constant tag `TAG` with a single store.
///
/// # Safety
/// 8 bytes must be reserved.
#[inline(always)]
pub unsafe fn put_tag_unchecked<const TAG: u32>(w: &mut Writer) {
    let (bytes, len) = const { tag_bytes(TAG) };
    // SAFETY: forwarded.
    unsafe { put_tag_bytes_unchecked(w, bytes, len) }
}

/// Writes a tag given as its varint bytes (`len` of them, packed little-endian) with one store.
///
/// # Safety
/// 8 bytes must be reserved.
#[inline(always)]
pub unsafe fn put_tag_bytes_unchecked(w: &mut Writer, bytes: u64, len: usize) {
    // SAFETY: caller reserved 8 bytes. `len` is a constant at every call site, so only one branch remains.
    unsafe {
        if len == 1 {
            w.put_u8_unchecked(bytes as u8);
        } else if len == 2 {
            w.put_u16_le_unchecked(bytes as u16);
        } else {
            w.put_u64_le_unchecked(bytes, len);
        }
    }
}

/// Writes a tag (`tag`: its `tag_len` varint bytes) followed by the varint `v`. A value below 128
/// is written together with the tag in one store.
///
/// # Safety
/// 8 bytes plus the size of the varint must be reserved.
#[inline(always)]
pub unsafe fn put_tag_varint_unchecked(w: &mut Writer, tag: u64, tag_len: usize, v: u64) {
    // SAFETY: caller reserved 8 + the varint's size; the combined store writes 8 bytes.
    unsafe {
        if tag_len < 8 && v < 0x80 {
            w.put_u64_le_unchecked(tag | (v << (8 * tag_len)), tag_len + 1);
        } else {
            put_tag_bytes_unchecked(w, tag, tag_len);
            put_varint_unchecked(w, v);
        }
    }
}

/// Writes a tag (`tag`: its `tag_len` varint bytes) followed by the 4 little-endian bytes of `v`,
/// in one store when the tag has at most 4 bytes.
///
/// # Safety
/// 8 + 4 bytes must be reserved.
#[inline(always)]
pub unsafe fn put_tag_fixed32_unchecked(w: &mut Writer, tag: u64, tag_len: usize, v: u32) {
    // SAFETY: caller reserved 8 + 4 bytes; the combined store writes 8 and keeps tag_len + 4 <= 8.
    unsafe {
        if tag_len <= 4 {
            w.put_u64_le_unchecked(tag | ((v as u64) << (8 * tag_len)), tag_len + 4);
        } else {
            put_tag_bytes_unchecked(w, tag, tag_len);
            w.put_u32_le_unchecked(v);
        }
    }
}

/// # Safety
/// 10 bytes must be reserved.
#[inline(always)]
pub unsafe fn put_varint_unchecked(w: &mut Writer, mut v: u64) {
    unsafe {
        if v < 0x80 {
            w.put_u8_unchecked(v as u8);
            return;
        }
        let p = w.cursor();
        let mut i = 0;
        while v >= 0x80 {
            *p.add(i) = (v as u8) | 0x80;
            v >>= 7;
            i += 1;
        }
        *p.add(i) = v as u8;
        w.advance(i + 1);
    }
}

#[inline(always)]
pub fn put_varint(w: &mut Writer, v: u64) {
    w.reserve(10);
    // SAFETY: 10 bytes reserved.
    unsafe { put_varint_unchecked(w, v) }
}

/// Writes a length prefix and the bytes.
#[inline(always)]
pub fn put_len_prefixed(w: &mut Writer, bytes: &[u8]) {
    w.reserve(10 + bytes.len());
    // SAFETY: reserved.
    unsafe {
        put_varint_unchecked(w, bytes.len() as u64);
        w.put_slice_unchecked(bytes);
    }
}

/// Back-patches the length prefix reserved (one byte) at `at`, now that the body is `len` bytes.
#[inline(always)]
fn patch_len(w: &mut Writer, at: usize, len: usize) {
    if len < 0x80 {
        // SAFETY: `at` was written before the body.
        unsafe { w.set_byte_unchecked(at, len as u8) };
    } else {
        let patched = patch_long_len(w.fork(), at, len);
        w.join(patched);
    }
}

/// Runs a nested message encoder on a detached copy of the cursor (so that the caller's cursor
/// never escapes to an out-of-line function) and continues with its final state.
#[inline(always)]
fn write_nested_body<M: Write + ?Sized>(w: &mut Writer, m: &M) {
    w.scope(|sub| m.write_pb(sub))
}

#[inline(never)]
fn patch_long_len(mut w: Writer<'_>, at: usize, len: usize) -> Writer<'_> {
    let n = varint_len(len as u64);
    w.shift_right(at + 1, n - 1);
    let mut v = len as u64;
    for i in 0..n {
        let b = if i + 1 < n { (v as u8) | 0x80 } else { v as u8 };
        w.set_byte(at + i, b);
        v >>= 7;
    }
    w
}

/// Writes a nested message as a length-delimited value (no tag).
#[inline(always)]
pub fn put_nested<M: Write + ?Sized>(w: &mut Writer, m: &M) {
    w.reserve(1);
    let at = w.pos();
    // SAFETY: one byte reserved.
    unsafe { w.put_u8_unchecked(0) };
    write_nested_body(w, m);
    let len = w.pos() - at - 1;
    patch_len(w, at, len);
}

// ---------------------------------------------------------------------------
// Singular fields
//
// The field writers write unconditionally: the generated `write_fields` checks every field first
// (`if self.x != 0 { ... }`, `if !self.s.is_empty() { ... }`, `if let Some(m) = ...`), so zero,
// false, empty and absent values are never passed in. The exception is a message stored inline,
// which [`put_msg`] omits when it encodes to nothing (like Go).
// ---------------------------------------------------------------------------

/// Scalar field (number, bool or enum): writes the tag and the value.
#[inline(always)]
pub fn put<S: Scalar, const TAG: u32>(w: &mut Writer, v: S::V) {
    w.reserve(const { 8 + S::MAX_LEN });
    let (tag, len) = const { tag_bytes(TAG) };
    // SAFETY: tag (8) + value (MAX_LEN) reserved.
    unsafe { S::put_tagged(w, tag, len, v) }
}

/// `string` field: writes the tag, the length and the bytes.
#[inline(always)]
pub fn put_str<const TAG: u32>(w: &mut Writer, v: &str) {
    put_bytes::<TAG>(w, v.as_bytes())
}

/// `bytes` field: writes the tag, the length and the bytes.
#[inline(always)]
pub fn put_bytes<const TAG: u32>(w: &mut Writer, v: &[u8]) {
    w.reserve(18 + v.len());
    // SAFETY: tag (8) + length (10) + bytes reserved.
    unsafe {
        put_tag_unchecked::<TAG>(w);
        put_varint_unchecked(w, v.len() as u64);
        w.put_slice_unchecked(v);
    }
}

/// Message field that is present (a `Some` of an optional field): written even if empty.
#[inline(always)]
pub fn put_msg<M: Write + ?Sized, const TAG: u32>(w: &mut Writer, m: &M) {
    w.reserve(8);
    // SAFETY: 8 bytes reserved.
    unsafe { put_tag_unchecked::<TAG>(w) };
    put_nested(w, m);
}

/// Message field stored inline (not optional): omitted when it encodes to nothing, like Go. There is
/// no cheap way to check this before writing, so the body is written and the field is dropped again
/// if it turned out empty.
#[inline(always)]
pub fn put_msg_nonempty<M: Write + ?Sized, const TAG: u32>(w: &mut Writer, m: &M) {
    w.reserve(9);
    let start = w.pos();
    // SAFETY: 9 bytes reserved.
    unsafe {
        put_tag_unchecked::<TAG>(w);
        let at = w.pos();
        w.put_u8_unchecked(0);
        write_nested_body(w, m);
        let len = w.pos() - at - 1;
        if len == 0 {
            w.truncate(start);
        } else {
            patch_len(w, at, len);
        }
    }
}

// ---------------------------------------------------------------------------
// Runs of scalar fields
// ---------------------------------------------------------------------------

/// Number of varint bytes of a tag.
const fn tag_len(tag: u32) -> usize {
    tag_bytes(tag).1
}

/// Consecutive scalar fields written after one capacity check (the same idea as the Go template:
/// reserve the upper bound once, then write without checks). [`scalars`] reserves the maximum size
/// of the run; the generated code then checks each field and calls [`Scalars::put`] for the ones
/// that are set:
///
/// ```ignore
/// let mut s = pb::scalars::<112>(w);
/// if self.double_value != 0.0 {
///     s.put::<codec::Double, 9>(self.double_value);
/// }
/// ```
///
/// The fields are read from the message after the capacity check, only where they are written, so
/// none of them is live across the (cold) call that grows the buffer.
#[derive(Debug)]
pub struct Scalars<'w, 'b> {
    w: &'w mut Writer<'b>,
    /// Bytes still covered by the reservation; 8 more are always reserved for the wide stores.
    room: usize,
}

/// Starts a run of scalar fields whose maximum total size (tags and values) is `MAX` bytes; the
/// template computes it from the same per-codec maximums as `Scalar::MAX_LEN`. `MAX` only affects
/// speed, never safety: a field that does not fit into the remaining room reserves its own.
#[inline(always)]
pub fn scalars<'w, 'b, const MAX: usize>(w: &'w mut Writer<'b>) -> Scalars<'w, 'b> {
    w.reserve(const { MAX + 8 });
    Scalars { w, room: MAX }
}

impl Scalars<'_, '_> {
    /// Writes one scalar field (tag and value).
    ///
    /// `room` depends only on which fields were written, never on their values, so in generated code
    /// it is a known constant on every path and the compiler removes the check below.
    #[inline(always)]
    pub fn put<S: Scalar, const TAG: u32>(&mut self, v: S::V) {
        let max = const { tag_len(TAG) + S::MAX_LEN };
        if self.room < max {
            self.w.reserve(max + 8);
            self.room = max;
        }
        self.room -= max;
        let (tag, len) = const { tag_bytes(TAG) };
        // SAFETY: `room + 8` bytes were reserved and this field writes at most `max` of them; its
        // 8-byte stores stay inside the 8 extra bytes.
        unsafe { S::put_tagged(self.w, tag, len, v) }
    }
}

// ---------------------------------------------------------------------------
// Repeated fields
// ---------------------------------------------------------------------------

/// Packed repeated scalar field: writes the tag, the length and the elements.
#[inline(always)]
pub fn put_packed<S: Scalar, const TAG: u32>(w: &mut Writer, vs: &[S::V]) {
    let body = if S::WIRE == WIRE_VARINT && S::MAX_LEN > 1 {
        vs.iter().map(|v| S::len(*v)).sum::<usize>()
    } else {
        vs.len() * S::MAX_LEN
    };
    w.reserve(18 + body + 8);
    // SAFETY: tag + length + body (+8 slack for wide stores) reserved.
    unsafe {
        put_tag_unchecked::<TAG>(w);
        put_varint_unchecked(w, body as u64);
        for v in vs {
            S::put(w, *v);
        }
    }
}

/// Repeated `string`/`bytes` field, one tag per element.
#[inline(always)]
pub fn put_repeated_bytes<T: AsRef<[u8]>, const TAG: u32>(w: &mut Writer, vs: &[T]) {
    for v in vs {
        let v = v.as_ref();
        w.reserve(18 + v.len());
        // SAFETY: reserved.
        unsafe {
            put_tag_unchecked::<TAG>(w);
            put_varint_unchecked(w, v.len() as u64);
            w.put_slice_unchecked(v);
        }
    }
}

/// Repeated message field; every element is written, even empty ones.
#[inline(always)]
pub fn put_repeated_msg<M: Write, const TAG: u32>(w: &mut Writer, vs: &[M]) {
    for m in vs {
        w.reserve(8);
        // SAFETY: 8 bytes reserved.
        unsafe { put_tag_unchecked::<TAG>(w) };
        put_nested(w, m);
    }
}

// ---------------------------------------------------------------------------
// Maps
// ---------------------------------------------------------------------------

/// Map field: each entry is a message with the key as field 1 and the value as field 2. Like the
/// Go runtime, the key and the value are always written, even when they are zero.
#[inline(always)]
pub fn put_map<K: Enc, V: Enc, S, const TAG: u32>(w: &mut Writer, map: &HashMap<K::T, V::T, S>) {
    let key_tag = (1 << 3 | K::WIRE) as u8;
    let value_tag = (2 << 3 | V::WIRE) as u8;
    if const { K::MAX_LEN < 60 && V::MAX_LEN < 60 } {
        // Bounded entry: at most 2 + 2 * 59 < 128 bytes, so the length prefix is one byte.
        let max = const { K::MAX_LEN.saturating_add(V::MAX_LEN).saturating_add(11) };
        for (k, v) in map {
            w.reserve(max);
            // SAFETY: tag + length + key + value reserved; `at` was written before the body.
            unsafe {
                put_tag_unchecked::<TAG>(w);
                let at = w.pos();
                w.put_u8_unchecked(0);
                w.put_u8_unchecked(key_tag);
                K::pb_put_unchecked(w, k);
                w.put_u8_unchecked(value_tag);
                V::pb_put_unchecked(w, v);
                w.set_byte_unchecked(at, (w.pos() - at - 1) as u8);
            }
        }
    } else {
        for (k, v) in map {
            w.reserve(10);
            let at;
            // SAFETY: 10 bytes reserved.
            unsafe {
                put_tag_unchecked::<TAG>(w);
                at = w.pos();
                w.put_u8_unchecked(0);
                w.put_u8_unchecked(key_tag);
            }
            K::pb_put(w, k);
            w.put_u8(value_tag);
            V::pb_put(w, v);
            let len = w.pos() - at - 1;
            patch_len(w, at, len);
        }
    }
}

// ---------------------------------------------------------------------------
// Decoding
// ---------------------------------------------------------------------------

/// Reads a length-delimited nested message and merges it into `m`.
#[inline(always)]
pub fn merge_nested<'a, M: Read<'a> + ?Sized>(r: &mut Reader<'a>, depth: u32, m: &mut M) -> Result<()> {
    if depth >= MAX_DEPTH {
        return Err(r.err(ErrorKind::DepthLimit));
    }
    let sub = r.read_sub()?;
    m.merge_pb(sub, depth + 1)
}

/// Singular field of any codec (scalars assign, messages merge).
#[inline(always)]
pub fn read<'a, C: Dec<'a>>(r: &mut Reader<'a>, depth: u32, out: &mut C::T) -> Result<()> {
    C::pb_merge(r, depth, out)
}

/// Optional (boxed) message field. A previously decoded box kept by `reset()` is reused.
#[inline(always)]
pub fn read_boxed<'a, M: Read<'a> + Default>(
    r: &mut Reader<'a>,
    depth: u32,
    slot: &mut Option<Box<M>>,
    pool: &mut Option<Box<M>>,
) -> Result<()> {
    let m = crate::take_boxed(slot, pool);
    merge_nested(r, depth, m)
}

/// Packed repeated scalar (wire type 2).
#[inline(always)]
pub fn read_packed<S: Scalar>(r: &mut Reader<'_>, out: &mut Vec<S::V>) -> Result<()> {
    let mut sub = r.read_sub()?;
    let n = if S::WIRE == WIRE_VARINT { count_varints(&sub) } else { sub.remaining() / S::MAX_LEN };
    out.reserve(n);
    while !sub.is_empty() {
        out.push(S::get(&mut sub)?);
    }
    Ok(())
}

/// Number of varint terminator bytes (bytes < 0x80) left in `r`: the number of varints.
#[inline]
fn count_varints(r: &Reader<'_>) -> usize {
    r.rest().iter().filter(|&&b| b < 0x80).count()
}

/// One element of an unpacked repeated scalar.
#[inline(always)]
pub fn read_unpacked<S: Scalar>(r: &mut Reader<'_>, out: &mut Vec<S::V>) -> Result<()> {
    out.push(S::get(r)?);
    Ok(())
}

/// One element of a repeated `string`, `bytes` or message field.
#[inline(always)]
pub fn read_push<'a, C: Dec<'a>>(r: &mut Reader<'a>, depth: u32, out: &mut Vec<C::T>) -> Result<()> {
    let mut v = C::T::default();
    C::pb_merge(r, depth, &mut v)?;
    out.push(v);
    Ok(())
}

/// One element of a repeated message field whose type has containers: reuses objects kept by `reset()`.
#[inline(always)]
pub fn read_push_pooled<'a, M: Read<'a> + Default>(
    r: &mut Reader<'a>,
    depth: u32,
    out: &mut Vec<M>,
    pool: &mut Vec<M>,
) -> Result<()> {
    let mut m = pool.pop().unwrap_or_default();
    merge_nested(r, depth, &mut m)?;
    out.push(m);
    Ok(())
}

/// Reserves room for the entries of a map field that is still empty: counts the entries of the same
/// field that follow (each one is at least two bytes of input, so this is bounded by the input size).
#[inline(always)]
fn reserve_map<K, V, S: BuildHasher, const TAG: u32>(r: &Reader<'_>, map: &mut HashMap<K, V, S>)
where
    K: Hash + Eq,
{
    if map.capacity() == 0 {
        map.reserve(1 + r.count_run(TAG, 1 << 16));
    }
}

/// Reads the body of a map entry: key (field 1) and value (field 2) in any order, either may be
/// missing (zero value); unknown fields are skipped.
#[inline(always)]
fn read_entry<'a, K: Dec<'a>, V: Dec<'a>>(
    e: &mut Reader<'a>,
    depth: u32,
    k: &mut K::T,
    v: &mut V::T,
) -> Result<()> {
    let key_tag = 1 << 3 | K::WIRE;
    let value_tag = 2 << 3 | V::WIRE;
    while !e.is_empty() {
        let tag = e.read_tag()?;
        if tag == key_tag {
            K::pb_merge(e, depth, k)?;
        } else if tag == value_tag {
            V::pb_merge(e, depth, v)?;
        } else {
            e.skip(tag)?;
        }
    }
    Ok(())
}

/// One entry of a map field.
#[inline(always)]
pub fn read_map<'a, K, V, S, const TAG: u32>(
    r: &mut Reader<'a>,
    depth: u32,
    map: &mut HashMap<K::T, V::T, S>,
) -> Result<()>
where
    K: Dec<'a>,
    V: Dec<'a>,
    K::T: Hash + Eq,
    S: BuildHasher,
{
    let mut e = r.read_sub()?;
    reserve_map::<_, _, _, TAG>(r, map);
    let mut k = K::T::default();
    let mut v = V::T::default();
    read_entry::<K, V>(&mut e, depth, &mut k, &mut v)?;
    map.insert(k, v);
    Ok(())
}

/// One entry of a map whose values are messages with containers: value objects kept by `reset()`
/// are reused.
#[inline(always)]
pub fn read_map_pooled<'a, K, M, S, const TAG: u32>(
    r: &mut Reader<'a>,
    depth: u32,
    map: &mut HashMap<K::T, M, S>,
    pool: &mut Vec<M>,
) -> Result<()>
where
    K: Dec<'a>,
    K::T: Hash + Eq,
    M: Read<'a> + Default + Reset,
    S: BuildHasher,
{
    let mut e = r.read_sub()?;
    reserve_map::<_, _, _, TAG>(r, map);
    let mut k = K::T::default();
    let mut v = pool.pop().unwrap_or_default();
    let key_tag = 1 << 3 | K::WIRE;
    let value_tag = 2 << 3 | WIRE_LEN;
    while !e.is_empty() {
        let tag = e.read_tag()?;
        if tag == key_tag {
            K::pb_merge(&mut e, depth, &mut k)?;
        } else if tag == value_tag {
            merge_nested(&mut e, depth, &mut v)?;
        } else {
            e.skip(tag)?;
        }
    }
    if let Some(mut old) = map.insert(k, v) {
        old.reset();
        pool.push(old);
    }
    Ok(())
}

/// Reads a `string` into a `Cow` (used for completeness by generated code paths that need it).
#[inline(always)]
pub fn read_str<'a>(r: &mut Reader<'a>, out: &mut Cow<'a, str>) -> Result<()> {
    *out = Cow::Borrowed(r.read_str()?);
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::codec::{Int32, SInt64, Str};

    /// Reference encoding: tag and value written byte by byte.
    fn ref_varint(out: &mut Vec<u8>, mut v: u64) {
        while v >= 0x80 {
            out.push(v as u8 | 0x80);
            v >>= 7;
        }
        out.push(v as u8);
    }

    #[test]
    fn tagged_stores_match_reference() {
        use crate::codec::{Bool, Enum, Fixed32, Float, SFixed32, UInt32, UInt64};
        #[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Hash)]
        struct E(i32);
        crate::proto_enum!(E);
        const T1: u32 = 1 << 3; // 1-byte tag
        const T2: u32 = 16 << 3; // 2-byte tag
        const T5: u32 = 536870911 << 3; // 5-byte tag
        const T5I32: u32 = 536870911 << 3 | 5;
        for v in [1u64, 0x7f, 0x80, 0x3fff, 0x4000, u32::MAX as u64, u64::MAX] {
            let mut got = Vec::new();
            let mut w = Writer::new(&mut got);
            let mut s = scalars::<{ 3 * (5 + 10) }>(&mut w);
            s.put::<UInt64, T1>(v);
            s.put::<UInt64, T2>(v);
            s.put::<UInt64, T5>(v);
            w.finish();
            let mut want = Vec::new();
            for tag in [T1, T2, T5] {
                ref_varint(&mut want, tag as u64);
                ref_varint(&mut want, v);
            }
            assert_eq!(got, want, "varint {v:#x}");
        }
        for v in [1u32, 0x7f, 0x80, 0xdead_beef, u32::MAX] {
            let mut got = Vec::new();
            let mut w = Writer::new(&mut got);
            let mut s = scalars::<{ 1 + 5 + 1 + 4 + 5 + 4 + 1 + 4 }>(&mut w);
            s.put::<UInt32, T1>(v);
            s.put::<Fixed32, { 2 << 3 | 5 }>(v);
            s.put::<Fixed32, T5I32>(v);
            s.put::<SFixed32, { 3 << 3 | 5 }>(v as i32);
            w.finish();
            let mut want = Vec::new();
            ref_varint(&mut want, T1 as u64);
            ref_varint(&mut want, v as u64);
            for tag in [2 << 3 | 5, T5I32, 3 << 3 | 5] {
                ref_varint(&mut want, tag as u64);
                want.extend_from_slice(&v.to_le_bytes());
            }
            assert_eq!(got, want, "fixed32 {v:#x}");
        }
        let mut got = Vec::new();
        let mut w = Writer::new(&mut got);
        let mut s = scalars::<{ 1 + 4 + 1 + 1 + 2 + 10 + 2 + 10 }>(&mut w);
        s.put::<Float, { 2 << 3 | 5 }>(1.5);
        s.put::<Bool, 104>(true);
        s.put::<Enum<E>, 128>(E(1));
        s.put::<Enum<E>, T2>(E(-1));
        w.finish();
        let mut want = vec![2 << 3 | 5];
        want.extend_from_slice(&1.5f32.to_le_bytes());
        want.extend_from_slice(&[104, 1, 0x80, 0x01, 1]);
        ref_varint(&mut want, T2 as u64);
        ref_varint(&mut want, -1i64 as u64);
        assert_eq!(got, want);
    }

    #[test]
    fn scalar_run_matches_single_fields() {
        // MAX exact, too small (the fields that do not fit reserve their own room) and zero.
        let run = |max: usize| {
            let mut a = Vec::new();
            let mut w = Writer::new(&mut a);
            let mut s = match max {
                22 => scalars::<22>(&mut w),
                5 => scalars::<5>(&mut w),
                _ => scalars::<0>(&mut w),
            };
            s.put::<Int32, { 3 << 3 }>(-1);
            s.put::<SInt64, { 8 << 3 }>(-2);
            s.put::<Int32, { 536870911 << 3 }>(7);
            w.finish();
            a
        };
        let mut b = Vec::new();
        let mut w = Writer::new(&mut b);
        put::<Int32, { 3 << 3 }>(&mut w, -1);
        put::<SInt64, { 8 << 3 }>(&mut w, -2);
        put::<Int32, { 536870911 << 3 }>(&mut w, 7);
        w.finish();
        for max in [22, 5, 0] {
            assert_eq!(run(max), b, "MAX = {max}");
        }
        // A writer whose buffer is full: every field must grow it.
        for max in [22, 5, 0] {
            let mut a = Vec::with_capacity(1);
            a.push(0xAA);
            let mut w = Writer::new(&mut a);
            let mut s = match max {
                22 => scalars::<22>(&mut w),
                5 => scalars::<5>(&mut w),
                _ => scalars::<0>(&mut w),
            };
            s.put::<Int32, { 3 << 3 }>(-1);
            s.put::<SInt64, { 8 << 3 }>(-2);
            s.put::<Int32, { 536870911 << 3 }>(7);
            w.finish();
            assert_eq!(a[0], 0xAA);
            assert_eq!(&a[1..], &b[..], "MAX = {max}");
        }
    }

    #[test]
    fn tag_bytes_const() {
        assert_eq!(tag_bytes(8), (8, 1));
        assert_eq!(tag_bytes(1000 << 3 | 2), (0x3ec2, 2));
        assert_eq!(tag_bytes(536870911 << 3).1, 5);
    }

    #[test]
    fn scalar_and_map_roundtrip() {
        let mut buf = Vec::new();
        let mut w = Writer::new(&mut buf);
        put::<Int32, { 3 << 3 }>(&mut w, -1);
        put::<SInt64, { 8 << 3 }>(&mut w, -2);
        let mut m: HashMap<String, i32, crate::RandomState> = HashMap::default();
        m.insert("k".to_string(), 0);
        put_map::<Str, Int32, _, { 20 << 3 | 2 }>(&mut w, &m);
        w.finish();
        // int32 -1: tag 0x18 + 10 bytes; sint64 -2: tag 0x40, 0x03; map entry: a2 01 05 0a 01 6b 10 00
        assert_eq!(buf.len(), 11 + 2 + 8);
        let mut r = Reader::new(&buf);
        assert_eq!(r.read_tag().unwrap(), 0x18);
        assert_eq!(<Int32 as Scalar>::get(&mut r).unwrap(), -1);
        assert_eq!(r.read_tag().unwrap(), 0x40);
        assert_eq!(<SInt64 as Scalar>::get(&mut r).unwrap(), -2);
        assert_eq!(r.read_tag().unwrap(), 20 << 3 | 2);
        let mut out: HashMap<Cow<str>, i32, crate::RandomState> = HashMap::default();
        read_map::<Str, Int32, _, { 20 << 3 | 2 }>(&mut r, 0, &mut out).unwrap();
        assert!(r.is_empty());
        assert_eq!(out.get("k"), Some(&0));
    }

    #[test]
    fn long_nested_length_is_backpatched() {
        struct Big(Vec<u8>);
        impl Write for Big {
            fn write_fields(&self, w: &mut Writer) {
                if !self.0.is_empty() {
                    put_bytes::<{ 1 << 3 | 2 }>(w, &self.0);
                }
            }
        }
        for n in [0usize, 1, 120, 125, 126, 127, 128, 300, 20000] {
            let big = Big(vec![7u8; n]);
            let mut buf = vec![0xAA];
            let mut w = Writer::new(&mut buf);
            put_msg_nonempty::<Big, { 5 << 3 | 2 }>(&mut w, &big);
            w.finish();
            if n == 0 {
                assert_eq!(buf, vec![0xAA]);
                continue;
            }
            let mut r = Reader::new(&buf[1..]);
            assert_eq!(r.read_tag().unwrap(), 5 << 3 | 2);
            let mut sub = r.read_sub().unwrap();
            assert!(r.is_empty());
            assert_eq!(sub.read_tag().unwrap(), 1 << 3 | 2);
            assert_eq!(sub.read_bytes().unwrap(), &big.0[..]);
        }
    }
}
