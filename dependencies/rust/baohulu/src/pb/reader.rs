use std::marker::PhantomData;
use std::{fmt, slice, str};

use crate::error::{Error, ErrorKind, Result};

/// Wire types.
pub const WIRE_VARINT: u32 = 0;
pub const WIRE_I64: u32 = 1;
pub const WIRE_LEN: u32 = 2;
pub const WIRE_I32: u32 = 5;

/// Cursor over protobuf input. Borrowed strings and bytes keep the lifetime `'a` of the input.
///
/// No out-of-line function receives a reference to a reader: slow paths take it by value and
/// return the advanced copy, so the compiler keeps the cursor of a decoding loop in registers.
#[derive(Clone, Copy)]
pub struct Reader<'a> {
    pos: *const u8,
    end: *const u8,
    _input: PhantomData<&'a [u8]>,
}

impl fmt::Debug for Reader<'_> {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.debug_struct("Reader").field("offset", &self.offset()).field("remaining", &self.remaining()).finish()
    }
}

impl<'a> Reader<'a> {
    #[inline]
    pub fn new(input: &'a [u8]) -> Self {
        let range = input.as_ptr_range();
        Reader { pos: range.start, end: range.end, _input: PhantomData }
    }

    #[inline(always)]
    pub fn is_empty(&self) -> bool {
        self.pos == self.end
    }

    #[inline(always)]
    pub fn remaining(&self) -> usize {
        self.end as usize - self.pos as usize
    }

    /// The unread bytes.
    #[inline(always)]
    pub fn rest(&self) -> &'a [u8] {
        // SAFETY: pos..end is within the input.
        unsafe { slice::from_raw_parts(self.pos, self.remaining()) }
    }

    /// Address of the read position. Errors record it; the top-level `decode` functions convert
    /// it to an offset from the start of the input. (The reader has no base pointer so that it is
    /// two words and stays in registers.)
    #[inline(always)]
    pub fn offset(&self) -> usize {
        self.pos as usize
    }

    #[inline(always)]
    pub(crate) fn err(&self, kind: ErrorKind) -> Error {
        Error::new(kind, self.offset())
    }

    /// Reads a field tag (`field_number << 3 | wire_type`). The reader must not be empty.
    #[inline(always)]
    pub fn read_tag(&mut self) -> Result<u32> {
        debug_assert!(!self.is_empty());
        // SAFETY: not empty, so pos < end.
        let b0 = unsafe { *self.pos } as u32;
        if b0 < 0x80 {
            // SAFETY: one byte available.
            self.pos = unsafe { self.pos.add(1) };
            return Ok(b0);
        }
        if self.remaining() >= 2 {
            // SAFETY: two bytes available.
            let b1 = unsafe { *self.pos.add(1) } as u32;
            if b1 < 0x80 {
                self.pos = unsafe { self.pos.add(2) };
                return Ok((b0 & 0x7f) | b1 << 7);
            }
        }
        let (tag, rest) = self.read_tag_slow()?;
        *self = rest;
        Ok(tag)
    }

    #[inline(never)]
    fn read_tag_slow(self) -> Result<(u32, Self)> {
        let (v, rest) = self.read_varint_slow()?;
        if v > u32::MAX as u64 || v >> 3 == 0 {
            return Err(self.err(ErrorKind::InvalidWireType));
        }
        Ok((v as u32, rest))
    }

    /// Reads a base-128 varint.
    #[inline(always)]
    pub fn read_varint(&mut self) -> Result<u64> {
        if self.is_empty() {
            return Err(self.err(ErrorKind::UnexpectedEof));
        }
        // SAFETY: not empty.
        let b0 = unsafe { *self.pos };
        if b0 < 0x80 {
            self.pos = unsafe { self.pos.add(1) };
            return Ok(b0 as u64);
        }
        if self.remaining() >= 10 {
            // SAFETY: 10 bytes available, the maximum length of a varint.
            return unsafe { self.read_varint_unchecked() };
        }
        let (v, rest) = self.read_varint_slow()?;
        *self = rest;
        Ok(v)
    }

    /// # Safety
    /// At least 10 bytes must remain.
    #[inline(always)]
    unsafe fn read_varint_unchecked(&mut self) -> Result<u64> {
        let p = self.pos;
        let v;
        unsafe {
            let mut b = *p as u64;
            let mut acc = b & 0x7f;
            let mut i = 1;
            loop {
                b = *p.add(i) as u64;
                acc |= (b & 0x7f) << (7 * i);
                i += 1;
                if b < 0x80 {
                    break;
                }
                if i == 10 {
                    return Err(self.err(ErrorKind::VarintOverflow));
                }
            }
            if i == 10 && b > 1 {
                return Err(self.err(ErrorKind::VarintOverflow));
            }
            self.pos = p.add(i);
            v = acc;
        }
        Ok(v)
    }

    #[inline(never)]
    fn read_varint_slow(mut self) -> Result<(u64, Self)> {
        let mut v = 0u64;
        let mut shift = 0u32;
        loop {
            if self.is_empty() {
                return Err(self.err(ErrorKind::UnexpectedEof));
            }
            // SAFETY: not empty.
            let b = unsafe { *self.pos } as u64;
            self.pos = unsafe { self.pos.add(1) };
            if shift == 63 && b > 1 {
                return Err(self.err(ErrorKind::VarintOverflow));
            }
            v |= (b & 0x7f) << shift;
            if b < 0x80 {
                return Ok((v, self));
            }
            shift += 7;
            if shift > 63 {
                return Err(self.err(ErrorKind::VarintOverflow));
            }
        }
    }

    #[inline(always)]
    pub fn read_fixed32(&mut self) -> Result<u32> {
        if self.remaining() < 4 {
            return Err(self.err(ErrorKind::UnexpectedEof));
        }
        // SAFETY: 4 bytes available.
        let v = unsafe { (self.pos as *const u32).read_unaligned() };
        self.pos = unsafe { self.pos.add(4) };
        Ok(u32::from_le(v))
    }

    #[inline(always)]
    pub fn read_fixed64(&mut self) -> Result<u64> {
        if self.remaining() < 8 {
            return Err(self.err(ErrorKind::UnexpectedEof));
        }
        // SAFETY: 8 bytes available.
        let v = unsafe { (self.pos as *const u64).read_unaligned() };
        self.pos = unsafe { self.pos.add(8) };
        Ok(u64::from_le(v))
    }

    /// Reads a length prefix and checks that that many bytes remain.
    #[inline(always)]
    pub fn read_len(&mut self) -> Result<usize> {
        let n = self.read_varint()?;
        if n > self.remaining() as u64 {
            return Err(self.err(ErrorKind::InvalidLength));
        }
        Ok(n as usize)
    }

    /// Reads a length-delimited value.
    #[inline(always)]
    pub fn read_bytes(&mut self) -> Result<&'a [u8]> {
        let n = self.read_len()?;
        // SAFETY: n <= remaining; the bytes live as long as the input ('a).
        let s = unsafe { slice::from_raw_parts(self.pos, n) };
        self.pos = unsafe { self.pos.add(n) };
        Ok(s)
    }

    /// Reads a length-delimited UTF-8 string.
    #[inline(always)]
    pub fn read_str(&mut self) -> Result<&'a str> {
        let at = self.offset();
        let s = self.read_bytes()?;
        str::from_utf8(s).map_err(|_| Error::new(ErrorKind::InvalidUtf8, at))
    }

    /// Reads a length prefix and returns a reader over that many bytes (advancing past them).
    #[inline(always)]
    pub fn read_sub(&mut self) -> Result<Reader<'a>> {
        let n = self.read_len()?;
        let sub = Reader { pos: self.pos, end: unsafe { self.pos.add(n) }, _input: PhantomData };
        // SAFETY: n <= remaining.
        self.pos = unsafe { self.pos.add(n) };
        Ok(sub)
    }

    /// Skips the value of a field whose tag has been read (unknown field, or known field with an
    /// unexpected wire type, which protobuf parsers treat as unknown).
    #[inline(always)]
    pub fn skip(&mut self, tag: u32) -> Result<()> {
        *self = self.skip_owned(tag)?;
        Ok(())
    }

    #[inline(never)]
    fn skip_owned(mut self, tag: u32) -> Result<Self> {
        if tag >> 3 == 0 {
            return Err(self.err(ErrorKind::InvalidWireType));
        }
        match tag & 7 {
            WIRE_VARINT => {
                self.read_varint()?;
            }
            WIRE_I64 => {
                self.read_fixed64()?;
            }
            WIRE_LEN => {
                self.read_bytes()?;
            }
            WIRE_I32 => {
                self.read_fixed32()?;
            }
            _ => return Err(self.err(ErrorKind::InvalidWireType)),
        }
        Ok(self)
    }

    /// Counts how many consecutive fields with the length-delimited tag `tag` (1 or 2 bytes) start
    /// at the current position, up to `limit`. Used to size map/vec allocations up front.
    #[inline(never)]
    pub fn count_run(self, tag: u32, limit: usize) -> usize {
        let (t0, t1, tag_len) = if tag < 0x80 {
            (tag as u8, 0u8, 1usize)
        } else if tag < 0x4000 {
            ((tag as u8) | 0x80, (tag >> 7) as u8, 2)
        } else {
            return 0;
        };
        let mut p = self;
        let mut n = 0;
        while n < limit && p.remaining() > tag_len {
            // SAFETY: more than tag_len bytes remain.
            let ok = unsafe { *p.pos == t0 && (tag_len == 1 || *p.pos.add(1) == t1) };
            if !ok {
                break;
            }
            p.pos = unsafe { p.pos.add(tag_len) };
            if p.read_bytes().is_err() {
                break;
            }
            n += 1;
        }
        n
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn varints() {
        let cases: &[(&[u8], u64)] = &[
            (&[0x00], 0),
            (&[0x7f], 127),
            (&[0x80, 0x01], 128),
            (&[0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01], u64::MAX),
        ];
        for &(bytes, want) in cases {
            assert_eq!(Reader::new(bytes).read_varint().unwrap(), want);
            let mut padded = bytes.to_vec();
            padded.extend_from_slice(&[0; 12]);
            let mut r = Reader::new(&padded);
            assert_eq!(r.read_varint().unwrap(), want);
            assert_eq!(r.offset() - padded.as_ptr() as usize, bytes.len());
        }
        let bad = [0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x02];
        assert_eq!(Reader::new(&bad).read_varint().unwrap_err().kind(), ErrorKind::VarintOverflow);
        let mut padded = bad.to_vec();
        padded.extend_from_slice(&[0; 12]);
        assert_eq!(Reader::new(&padded).read_varint().unwrap_err().kind(), ErrorKind::VarintOverflow);
        assert_eq!(Reader::new(&[0x80]).read_varint().unwrap_err().kind(), ErrorKind::UnexpectedEof);
    }

    #[test]
    fn tags_and_skip() {
        // field 1000 LEN, 2 bytes payload, then field 1 varint 5
        let data = [0xc2, 0x3e, 0x02, 0xaa, 0xbb, 0x08, 0x05];
        let mut r = Reader::new(&data);
        let tag = r.read_tag().unwrap();
        assert_eq!(tag, 1000 << 3 | 2);
        r.skip(tag).unwrap();
        assert_eq!(r.read_tag().unwrap(), 8);
        assert_eq!(r.read_varint().unwrap(), 5);
        assert!(r.is_empty());
        assert_eq!(Reader::new(&[0x0a, 0x05, 1]).read_bytes().map(|_| ()).unwrap_err().kind(), ErrorKind::InvalidLength);
    }

    #[test]
    fn count_run_counts_consecutive_entries() {
        let data = [0x0a, 0x01, 0x00, 0x0a, 0x00, 0x0a, 0x02, 1, 2, 0x12, 0x00];
        assert_eq!(Reader::new(&data).count_run(0x0a, 100), 3);
        assert_eq!(Reader::new(&data).count_run(0x0a, 2), 2);
    }
}
