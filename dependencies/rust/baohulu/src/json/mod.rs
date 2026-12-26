//! JSON format, compatible with the Go and C# runtimes.
//!
//! * Field names are the proto names (or `@jsonName`); zero values are omitted, except message
//!   fields stored inline, which are always written (like Go).
//! * Enums are numbers; 64-bit integers are numbers, quoted when beyond ±(2^53 − 1).
//! * Floats: integral values as integers, others as the shortest round-trip decimal, never in
//!   exponent form (Go `strconv.AppendFloat(v, 'f', -1, 64)`).
//! * `bytes` are standard base64; map keys are strings.
//! * Decoding accepts numbers given as strings, treats `null` as "field absent", skips unknown
//!   members, and compares member names without decoding escapes (like Go).
//!
//! Objects are written with a leading comma before every member; when the object is closed the
//! first comma is overwritten with `{`. This avoids a "first member" flag per field.
mod reader;

use std::collections::HashMap;
use std::hash::{BuildHasher, Hash};

pub use reader::{JsonInt, Reader};

use crate::base64;
use crate::codec::{Dec, Enc, KeyDec, KeyEnc};
use crate::error::{ErrorKind, Result};
use crate::writer::Writer;
use crate::{Reset, MAX_DEPTH};

/// Writer types implement this (generated `ToJSON`).
pub trait Write {
    /// Appends the message as a JSON object.
    fn write_json(&self, w: &mut Writer);
}

/// Read-only types implement this (generated `FromJSON`).
pub trait Read<'a> {
    /// Merges a JSON object (or `null`) into `self`.
    fn merge_json(&mut self, r: &mut Reader<'a>, depth: u32) -> Result<()>;
}

/// Appends the JSON encoding of `m` to `buf`.
#[inline]
pub fn encode<M: Write + ?Sized>(m: &M, buf: &mut Vec<u8>) {
    let mut w = Writer::new(buf);
    m.write_json(&mut w);
    w.finish();
}

/// Merges the JSON document in `input` into `m`.
#[inline]
pub fn decode<'a, M: Read<'a> + ?Sized>(m: &mut M, input: &'a [u8]) -> Result<()> {
    let mut r = Reader::new(input);
    m.merge_json(&mut r, 0).and_then(|_| r.finish()).map_err(|e| e.rebase(input.as_ptr()))
}

// ---------------------------------------------------------------------------
// Encoding
// ---------------------------------------------------------------------------

const LO: u64 = 0x0101_0101_0101_0101;
const HI: u64 = 0x8080_8080_8080_8080;

/// High bit set in bytes that need escaping: `"`, `\` and control characters (lowest one exact).
#[inline(always)]
const fn needs_escape(v: u64) -> u64 {
    let q = v ^ (LO * b'"' as u64);
    let b = v ^ (LO * b'\\' as u64);
    let quote = q.wrapping_sub(LO) & !q;
    let backslash = b.wrapping_sub(LO) & !b;
    let control = v.wrapping_sub(LO * 0x20) & !v;
    (quote | backslash | control) & HI
}

/// Escape sequence for bytes that need one (same set and forms as the Go runtime).
static ESCAPES: [[u8; 6]; 32] = {
    let hex = b"0123456789abcdef";
    let mut t = [[0u8; 6]; 32];
    let mut i = 0;
    while i < 32 {
        t[i] = [b'\\', b'u', b'0', b'0', hex[i >> 4], hex[i & 15]];
        i += 1;
    }
    t
};

#[inline(always)]
fn write_escape(w: &mut Writer, c: u8) {
    w.reserve(6);
    // SAFETY: 6 bytes reserved.
    unsafe {
        let short = match c {
            b'"' => b'"',
            b'\\' => b'\\',
            b'\n' => b'n',
            b'\t' => b't',
            b'\r' => b'r',
            0x08 => b'b',
            0x0c => b'f',
            _ => 0,
        };
        if short != 0 {
            w.put_u8_unchecked(b'\\');
            w.put_u8_unchecked(short);
        } else {
            w.put_slice_unchecked(&ESCAPES[c as usize]);
        }
    }
}

/// Appends `s` as a JSON string (with quotes).
#[inline(always)]
pub fn write_str(w: &mut Writer, s: &str) {
    let b = s.as_bytes();
    w.reserve(b.len() + 2);
    // SAFETY: reserved.
    unsafe { w.put_u8_unchecked(b'"') };
    let mut start = 0;
    let mut i = 0;
    let n = b.len();
    loop {
        // Find the next byte that needs escaping, 8 bytes at a time.
        let mut found = n;
        while i + 8 <= n {
            // SAFETY: i + 8 <= n.
            let v = u64::from_le(unsafe { (b.as_ptr().add(i) as *const u64).read_unaligned() });
            let m = needs_escape(v);
            if m != 0 {
                found = i + m.trailing_zeros() as usize / 8;
                break;
            }
            i += 8;
        }
        if found == n {
            while i < n {
                let c = b[i];
                if c < 0x20 || c == b'"' || c == b'\\' {
                    found = i;
                    break;
                }
                i += 1;
            }
        }
        w.put_slice(&b[start..found]);
        if found == n {
            break;
        }
        write_escape(w, b[found]);
        start = found + 1;
        i = start;
    }
    w.put_u8(b'"');
}

/// Appends `"<base64>"`.
#[inline(always)]
pub fn write_base64(w: &mut Writer, b: &[u8]) {
    w.put_u8(b'"');
    base64::encode(w, b);
    w.put_u8(b'"');
}

/// Writes a nested message on a copy of the cursor (so that the caller's cursor never escapes to an
/// out-of-line function) and continues with its final state.
#[inline(always)]
pub fn write_nested<M: Write + ?Sized>(w: &mut Writer, m: &M) {
    w.scope(|sub| m.write_json(sub))
}

/// Starts an object; pass the result to [`end_object`].
#[inline(always)]
pub fn begin_object(w: &mut Writer) -> usize {
    w.pos()
}

/// Closes an object whose members were each written with a leading comma.
#[inline(always)]
pub fn end_object(w: &mut Writer, start: usize) {
    if w.pos() == start {
        w.put_slice(b"{}");
    } else {
        // SAFETY: the byte at `start` is the first member's comma.
        unsafe { w.set_byte_unchecked(start, b'{') };
        w.put_u8(b'}');
    }
}

/// Singular field, omitted when zero. `key` is `,"name":`.
#[inline(always)]
pub fn field<C: Enc>(w: &mut Writer, key: &'static [u8], v: &C::T) {
    if !C::is_default(v) {
        w.put_slice(key);
        C::json_put(w, v);
    }
}

/// Message field stored inline: always written, like the Go runtime.
#[inline(always)]
pub fn msg<M: Write>(w: &mut Writer, key: &'static [u8], m: &M) {
    w.put_slice(key);
    write_nested(w, m);
}

/// Optional (boxed) message field: written when present.
#[inline(always)]
pub fn msg_opt<M: Write>(w: &mut Writer, key: &'static [u8], m: &Option<Box<M>>) {
    if let Some(m) = m {
        w.put_slice(key);
        write_nested(w, &**m);
    }
}

/// Repeated field as an array; omitted when empty.
#[inline(always)]
pub fn list<C: Enc>(w: &mut Writer, key: &'static [u8], vs: &[C::T]) {
    if vs.is_empty() {
        return;
    }
    w.put_slice(key);
    let start = w.pos();
    for v in vs {
        w.put_u8(b',');
        C::json_put(w, v);
    }
    // SAFETY: the byte at `start` is the first element's comma.
    unsafe { w.set_byte_unchecked(start, b'[') };
    w.put_u8(b']');
}

/// Map field as an object; omitted when empty.
#[inline(always)]
pub fn map<K: KeyEnc, V: Enc, S>(w: &mut Writer, key: &'static [u8], m: &HashMap<K::T, V::T, S>) {
    if m.is_empty() {
        return;
    }
    w.put_slice(key);
    let start = w.pos();
    for (k, v) in m {
        w.put_u8(b',');
        K::json_key_put(w, k);
        w.put_u8(b':');
        V::json_put(w, v);
    }
    // SAFETY: the byte at `start` is the first entry's comma.
    unsafe { w.set_byte_unchecked(start, b'{') };
    w.put_u8(b'}');
}

/// The JSON form of a `@AsMap` message: its single map field as the whole object.
#[inline(always)]
pub fn map_body<K: KeyEnc, V: Enc, S>(w: &mut Writer, m: &HashMap<K::T, V::T, S>) {
    if m.is_empty() {
        w.put_slice(b"{}");
        return;
    }
    let start = w.pos();
    for (k, v) in m {
        w.put_u8(b',');
        K::json_key_put(w, k);
        w.put_u8(b':');
        V::json_put(w, v);
    }
    // SAFETY: the byte at `start` is the first entry's comma.
    unsafe { w.set_byte_unchecked(start, b'{') };
    w.put_u8(b'}');
}

/// The JSON form of a `@AsArray` message: its single repeated field as the whole value.
#[inline(always)]
pub fn list_body<C: Enc>(w: &mut Writer, vs: &[C::T]) {
    if vs.is_empty() {
        w.put_slice(b"[]");
        return;
    }
    let start = w.pos();
    for v in vs {
        w.put_u8(b',');
        C::json_put(w, v);
    }
    // SAFETY: the byte at `start` is the first element's comma.
    unsafe { w.set_byte_unchecked(start, b'[') };
    w.put_u8(b']');
}

// ---------------------------------------------------------------------------
// Decoding
// ---------------------------------------------------------------------------

/// Whether the member name `key` equals the field name `name` (a literal in generated code).
///
/// Compares whole words instead of bytes: names of 8+ bytes with two overlapping 8-byte loads,
/// 4..7 bytes with two 4-byte loads, and so on. `name` is a constant, so its words are folded into
/// immediates and each check is a length compare plus one or two load-and-compare pairs.
#[inline(always)]
pub fn key_is(key: &[u8], name: &'static [u8]) -> bool {
    let n = name.len();
    if key.len() != n {
        return false;
    }
    let (k, m) = (key.as_ptr(), name.as_ptr());
    // SAFETY: both slices have length n; every load below reads within the first n bytes.
    unsafe {
        if n >= 8 {
            let a = (k as *const u64).read_unaligned() ^ (m as *const u64).read_unaligned();
            let b = (k.add(n - 8) as *const u64).read_unaligned() ^ (m.add(n - 8) as *const u64).read_unaligned();
            if n <= 16 {
                return (a | b) == 0;
            }
            return a == 0 && b == 0 && key[8..n - 8] == name[8..n - 8];
        }
        if n >= 4 {
            let a = (k as *const u32).read_unaligned() ^ (m as *const u32).read_unaligned();
            let b = (k.add(n - 4) as *const u32).read_unaligned() ^ (m.add(n - 4) as *const u32).read_unaligned();
            return (a | b) == 0;
        }
        if n >= 2 {
            let a = (k as *const u16).read_unaligned() ^ (m as *const u16).read_unaligned();
            let b = (k.add(n - 2) as *const u16).read_unaligned() ^ (m.add(n - 2) as *const u16).read_unaligned();
            return (a | b) == 0;
        }
        n == 0 || *k == *m
    }
}

/// The member loop of a generated `merge_json`: consumes an object (or `null`) and calls
/// `member(reader, name)` for every member, with the reader positioned at the value. The reader is
/// a local copy, so it stays in registers.
#[inline(always)]
pub fn object<'a, F>(r: &mut Reader<'a>, mut member: F) -> Result<()>
where
    F: FnMut(&mut Reader<'a>, &'a [u8]) -> Result<()>,
{
    let mut l = *r;
    if l.obj_begin()? {
        let mut first = true;
        while let Some(name) = l.next_key(&mut first)? {
            member(&mut l, name)?;
        }
    }
    *r = l;
    Ok(())
}

/// Merges a nested message (object or `null`) using a copy of the cursor, so that the caller's
/// cursor never escapes to an out-of-line function.
#[inline(always)]
pub fn merge_nested<'a, M: Read<'a> + ?Sized>(r: &mut Reader<'a>, depth: u32, m: &mut M) -> Result<()> {
    if depth >= MAX_DEPTH {
        return Err(r.err(ErrorKind::DepthLimit));
    }
    let mut sub = *r;
    m.merge_json(&mut sub, depth + 1)?;
    *r = sub;
    Ok(())
}

/// Singular field of any codec; `null` leaves the field unchanged.
#[inline(always)]
pub fn read<'a, C: Dec<'a>>(r: &mut Reader<'a>, depth: u32, out: &mut C::T) -> Result<()> {
    if r.try_null()? {
        return Ok(());
    }
    C::json_merge(r, depth, out)
}

/// Optional (boxed) message field. A box kept by `reset()` is reused.
#[inline(always)]
pub fn read_boxed<'a, M: Read<'a> + Default>(
    r: &mut Reader<'a>,
    depth: u32,
    slot: &mut Option<Box<M>>,
    pool: &mut Option<Box<M>>,
) -> Result<()> {
    if r.try_null()? {
        return Ok(());
    }
    let m = crate::take_boxed(slot, pool);
    merge_nested(r, depth, m)
}

/// Repeated field (array, or `null`); elements are appended.
#[inline(always)]
pub fn read_list<'a, C: Dec<'a>>(r: &mut Reader<'a>, depth: u32, out: &mut Vec<C::T>) -> Result<()> {
    if !r.arr_begin()? {
        return Ok(());
    }
    let mut first = true;
    while r.next_elem(&mut first)? {
        let mut v = C::T::default();
        if !r.try_null()? {
            C::json_merge(r, depth, &mut v)?;
        }
        out.push(v);
    }
    Ok(())
}

/// Repeated message field whose type has containers: reuses objects kept by `reset()`.
#[inline(always)]
pub fn read_list_pooled<'a, M: Read<'a> + Default>(
    r: &mut Reader<'a>,
    depth: u32,
    out: &mut Vec<M>,
    pool: &mut Vec<M>,
) -> Result<()> {
    if !r.arr_begin()? {
        return Ok(());
    }
    let mut first = true;
    while r.next_elem(&mut first)? {
        let mut m = pool.pop().unwrap_or_default();
        merge_nested(r, depth, &mut m)?;
        out.push(m);
    }
    Ok(())
}

/// Map field (object, or `null`); entries are inserted.
#[inline(always)]
pub fn read_map<'a, K, V, S>(r: &mut Reader<'a>, depth: u32, map: &mut HashMap<K::T, V::T, S>) -> Result<()>
where
    K: KeyDec<'a>,
    K::T: Hash + Eq,
    V: Dec<'a>,
    S: BuildHasher,
{
    if !r.obj_begin()? {
        return Ok(());
    }
    let mut first = true;
    while r.next_member(&mut first)? {
        let k = K::json_key_read(r)?;
        r.expect_colon()?;
        let mut v = V::T::default();
        if !r.try_null()? {
            V::json_merge(r, depth, &mut v)?;
        }
        map.insert(k, v);
    }
    Ok(())
}

/// Map field whose values are messages with containers: value objects kept by `reset()` are reused.
#[inline(always)]
pub fn read_map_pooled<'a, K, M, S>(
    r: &mut Reader<'a>,
    depth: u32,
    map: &mut HashMap<K::T, M, S>,
    pool: &mut Vec<M>,
) -> Result<()>
where
    K: KeyDec<'a>,
    K::T: Hash + Eq,
    M: Read<'a> + Default + Reset,
    S: BuildHasher,
{
    if !r.obj_begin()? {
        return Ok(());
    }
    let mut first = true;
    while r.next_member(&mut first)? {
        let k = K::json_key_read(r)?;
        r.expect_colon()?;
        let mut m = pool.pop().unwrap_or_default();
        merge_nested(r, depth, &mut m)?;
        if let Some(mut old) = map.insert(k, m) {
            old.reset();
            pool.push(old);
        }
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    fn escaped(s: &str) -> String {
        let mut v = Vec::new();
        let mut w = Writer::new(&mut v);
        write_str(&mut w, s);
        w.finish();
        String::from_utf8(v).unwrap()
    }

    #[test]
    fn escapes_like_go() {
        assert_eq!(escaped(""), "\"\"");
        assert_eq!(escaped("plain ascii text, long enough"), "\"plain ascii text, long enough\"");
        assert_eq!(escaped("a\"b\\c\nd\te\rf\u{8}g\u{c}h\u{1}i"), r#""a\"b\\c\nd\te\rf\bg\fh\u0001i""#);
        assert_eq!(escaped("中文 <tag> & é"), "\"中文 <tag> & é\"");
        let long = "x".repeat(37) + "\"" + &"y".repeat(20) + "\u{1f}";
        assert_eq!(escaped(&long), format!("\"{}\\\"{}\\u001f\"", "x".repeat(37), "y".repeat(20)));
    }

    #[test]
    fn key_is_matches_exactly() {
        let names: [&'static [u8]; 9] = [b"", b"a", b"ab", b"abc", b"abcd", b"abcdefg", b"abcdefgh", b"DoubleValue", b"0123456789abcdefXYZ"];
        for name in names {
            assert!(key_is(name, name));
            for other in names {
                assert_eq!(key_is(other, name), other == name);
            }
            for i in 0..name.len() {
                let mut changed = name.to_vec();
                changed[i] ^= 1;
                assert!(!key_is(&changed, name));
            }
        }
    }

    #[test]
    fn empty_object_and_list() {
        let mut v = Vec::new();
        let mut w = Writer::new(&mut v);
        let s = begin_object(&mut w);
        end_object(&mut w, s);
        let s = begin_object(&mut w);
        field::<crate::codec::Int32>(&mut w, b",\"a\":", &1);
        field::<crate::codec::Int32>(&mut w, b",\"b\":", &0);
        list::<crate::codec::Int32>(&mut w, b",\"c\":", &[1, 2]);
        end_object(&mut w, s);
        w.finish();
        assert_eq!(v, br#"{}{"a":1,"c":[1,2]}"#);
    }
}
