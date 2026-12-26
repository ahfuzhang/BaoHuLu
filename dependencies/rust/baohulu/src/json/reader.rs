use std::borrow::Cow;
use std::marker::PhantomData;
use std::{fmt, slice, str};

use crate::base64;
use crate::error::{Error, ErrorKind, Result};
use crate::MAX_DEPTH;

const LO: u64 = 0x0101_0101_0101_0101;
const HI: u64 = 0x8080_8080_8080_8080;

/// High bit set in each byte of `v` that is zero (exact for the lowest such byte).
#[inline(always)]
const fn zero_bytes(v: u64) -> u64 {
    v.wrapping_sub(LO) & !v & HI
}

/// High bit set in each byte that is `"`, `\` or a control character (exact for the lowest one).
#[inline(always)]
const fn string_special(v: u64) -> u64 {
    let quote = zero_bytes(v ^ (LO * b'"' as u64));
    let backslash = zero_bytes(v ^ (LO * b'\\' as u64));
    let control = v.wrapping_sub(LO * 0x20) & !v & HI;
    quote | backslash | control
}

/// Streaming JSON reader: a cursor over the input, no token buffer and no DOM.
///
/// No out-of-line function receives a reference to a reader: slow paths take it by value and
/// return the advanced copy, so the compiler keeps the cursor of a decoding loop in registers.
///
/// Strings without escapes are returned as slices of the input (`Cow::Borrowed`), so they keep the
/// lifetime `'a` of the input. UTF-8 is validated only for strings that contain non-ASCII bytes;
/// everything outside strings is checked by the grammar (ASCII only).
#[derive(Clone, Copy)]
pub struct Reader<'a> {
    pos: *const u8,
    end: *const u8,
    _input: PhantomData<&'a [u8]>,
}

impl fmt::Debug for Reader<'_> {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.debug_struct("Reader").field("offset", &self.offset()).finish()
    }
}

#[inline(always)]
fn is_ws(c: u8) -> bool {
    matches!(c, b' ' | b'\n' | b'\r' | b'\t')
}

/// Integer types a JSON map key or number can be parsed into.
pub trait JsonInt: Sized + Copy {
    fn from_parts(negative: bool, magnitude: u64) -> Option<Self>;
}

macro_rules! impl_json_int {
    (signed: $($t:ty),*) => {$(
        impl JsonInt for $t {
            #[inline(always)]
            fn from_parts(negative: bool, m: u64) -> Option<$t> {
                if negative {
                    if m > (<$t>::MAX as u64) + 1 { None } else { Some((m as $t).wrapping_neg()) }
                } else if m > <$t>::MAX as u64 {
                    None
                } else {
                    Some(m as $t)
                }
            }
        }
    )*};
    (unsigned: $($t:ty),*) => {$(
        impl JsonInt for $t {
            #[inline(always)]
            fn from_parts(negative: bool, m: u64) -> Option<$t> {
                if negative {
                    if m == 0 { Some(0) } else { None }
                } else if m > <$t>::MAX as u64 {
                    None
                } else {
                    Some(m as $t)
                }
            }
        }
    )*};
}
impl_json_int!(signed: i32, i64);
impl_json_int!(unsigned: u32, u64);

static POW10_F64: [f64; 23] = [
    1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18, 1e19,
    1e20, 1e21, 1e22,
];
static POW10_F32: [f32; 11] = [1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10];

/// A scanned JSON number: `negative`, up to 19 significant digits in `mantissa`, and the decimal
/// exponent. `exact` is false when digits were dropped (more than 19 significant digits).
struct Number {
    negative: bool,
    mantissa: u64,
    exponent: i64,
    exact: bool,
    integer: bool,
}

impl<'a> Reader<'a> {
    #[inline]
    pub fn new(input: &'a [u8]) -> Self {
        let range = input.as_ptr_range();
        Reader { pos: range.start, end: range.end, _input: PhantomData }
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

    #[inline(always)]
    fn remaining(&self) -> usize {
        self.end as usize - self.pos as usize
    }

    /// # Safety
    /// `pos < end`.
    #[inline(always)]
    unsafe fn cur(&self) -> u8 {
        unsafe { *self.pos }
    }

    #[inline(always)]
    fn bump(&mut self) {
        debug_assert!(self.pos < self.end);
        // SAFETY: callers only bump over a byte they have seen.
        self.pos = unsafe { self.pos.add(1) };
    }

    #[inline(always)]
    fn skip_ws(&mut self) {
        while self.pos < self.end {
            // SAFETY: pos < end.
            let c = unsafe { self.cur() };
            if c > b' ' || !is_ws(c) {
                return;
            }
            self.bump();
        }
    }

    /// Next non-whitespace byte (not consumed).
    #[inline(always)]
    fn peek(&mut self) -> Result<u8> {
        self.skip_ws();
        if self.pos == self.end {
            return Err(self.err(ErrorKind::UnexpectedEof));
        }
        // SAFETY: pos < end.
        Ok(unsafe { self.cur() })
    }

    #[inline(always)]
    fn expect_literal(&mut self, lit: &[u8]) -> Result<()> {
        if self.remaining() >= lit.len() {
            // SAFETY: lit.len() bytes available.
            let s = unsafe { slice::from_raw_parts(self.pos, lit.len()) };
            if s == lit {
                self.pos = unsafe { self.pos.add(lit.len()) };
                return Ok(());
            }
        }
        Err(self.err(ErrorKind::Syntax))
    }

    /// Consumes a `null` if one is next.
    #[inline(always)]
    pub fn try_null(&mut self) -> Result<bool> {
        if self.peek()? == b'n' {
            self.expect_literal(b"null")?;
            return Ok(true);
        }
        Ok(false)
    }

    /// Fails unless only whitespace remains.
    #[inline]
    pub fn finish(&mut self) -> Result<()> {
        self.skip_ws();
        if self.pos != self.end {
            return Err(self.err(ErrorKind::TrailingData));
        }
        Ok(())
    }

    // -----------------------------------------------------------------------
    // Objects and arrays
    // -----------------------------------------------------------------------

    /// Consumes `{` and returns true, or consumes `null` and returns false.
    #[inline(always)]
    pub fn obj_begin(&mut self) -> Result<bool> {
        match self.peek()? {
            b'{' => {
                self.bump();
                Ok(true)
            }
            b'n' => {
                self.expect_literal(b"null")?;
                Ok(false)
            }
            _ => Err(self.err(ErrorKind::InvalidType)),
        }
    }

    /// Consumes `[` and returns true, or consumes `null` and returns false.
    #[inline(always)]
    pub fn arr_begin(&mut self) -> Result<bool> {
        match self.peek()? {
            b'[' => {
                self.bump();
                Ok(true)
            }
            b'n' => {
                self.expect_literal(b"null")?;
                Ok(false)
            }
            _ => Err(self.err(ErrorKind::InvalidType)),
        }
    }

    /// Advances to the next object member: returns false after consuming `}`, true when the
    /// member name (a string) is next. `first` tracks whether a `,` is required.
    #[inline(always)]
    pub fn next_member(&mut self, first: &mut bool) -> Result<bool> {
        let mut c = self.peek()?;
        if c == b'}' {
            self.bump();
            return Ok(false);
        }
        if *first {
            *first = false;
        } else {
            if c != b',' {
                return Err(self.err(ErrorKind::Syntax));
            }
            self.bump();
            c = self.peek()?;
        }
        if c != b'"' {
            return Err(self.err(ErrorKind::Syntax));
        }
        Ok(true)
    }

    /// Consumes the `:` after a member name.
    #[inline(always)]
    pub fn expect_colon(&mut self) -> Result<()> {
        if self.peek()? != b':' {
            return Err(self.err(ErrorKind::Syntax));
        }
        self.bump();
        Ok(())
    }

    /// Next member name of an object of known fields, raw (escapes are not decoded, like the Go
    /// runtime: field names never need escaping), with the `:` consumed. `None` after `}`.
    #[inline(always)]
    pub fn next_key(&mut self, first: &mut bool) -> Result<Option<&'a [u8]>> {
        if !self.next_member(first)? {
            return Ok(None);
        }
        self.bump(); // opening quote
        let start = self.pos;
        loop {
            if self.remaining() >= 8 {
                // SAFETY: 8 bytes available.
                let v = u64::from_le(unsafe { (self.pos as *const u64).read_unaligned() });
                let m = zero_bytes(v ^ (LO * b'"' as u64)) | zero_bytes(v ^ (LO * b'\\' as u64));
                if m == 0 {
                    self.pos = unsafe { self.pos.add(8) };
                    continue;
                }
                self.pos = unsafe { self.pos.add(m.trailing_zeros() as usize / 8) };
            } else {
                if self.pos == self.end {
                    return Err(self.err(ErrorKind::UnexpectedEof));
                }
                // SAFETY: pos < end.
                let c = unsafe { self.cur() };
                if c != b'"' && c != b'\\' {
                    self.bump();
                    continue;
                }
            }
            // SAFETY: the scan stopped on a byte within the input.
            if unsafe { self.cur() } == b'"' {
                break;
            }
            // Backslash: skip it and the escaped byte.
            self.bump();
            if self.pos == self.end {
                return Err(self.err(ErrorKind::UnexpectedEof));
            }
            self.bump();
        }
        // SAFETY: start..pos is within the input.
        let key = unsafe { slice::from_raw_parts(start, self.pos as usize - start as usize) };
        self.bump(); // closing quote
        self.expect_colon()?;
        Ok(Some(key))
    }

    /// Advances to the next array element: returns false after consuming `]`.
    #[inline(always)]
    pub fn next_elem(&mut self, first: &mut bool) -> Result<bool> {
        let c = self.peek()?;
        if c == b']' {
            self.bump();
            return Ok(false);
        }
        if *first {
            *first = false;
        } else {
            if c != b',' {
                return Err(self.err(ErrorKind::Syntax));
            }
            self.bump();
        }
        Ok(true)
    }

    /// Skips any JSON value (unknown fields). Nesting is limited to [`MAX_DEPTH`] levels.
    #[inline(always)]
    pub fn skip_value(&mut self, _depth: u32) -> Result<()> {
        *self = self.skip_value_owned()?;
        Ok(())
    }

    #[inline(never)]
    fn skip_value_owned(mut self) -> Result<Self> {
        self.skip_any()?;
        Ok(self)
    }

    fn skip_any(&mut self) -> Result<()> {
        match self.peek()? {
            b'"' => {
                self.bump();
                self.skip_string_body()
            }
            b'{' | b'[' => self.skip_container(),
            b't' => self.expect_literal(b"true"),
            b'f' => self.expect_literal(b"false"),
            b'n' => self.expect_literal(b"null"),
            b'-' | b'0'..=b'9' => self.scan_number().map(|_| ()),
            _ => Err(self.err(ErrorKind::Syntax)),
        }
    }

    fn skip_string_body(&mut self) -> Result<()> {
        loop {
            if self.pos == self.end {
                return Err(self.err(ErrorKind::UnexpectedEof));
            }
            // SAFETY: pos < end.
            let c = unsafe { self.cur() };
            self.bump();
            match c {
                b'"' => return Ok(()),
                b'\\' => {
                    if self.pos == self.end {
                        return Err(self.err(ErrorKind::UnexpectedEof));
                    }
                    self.bump();
                }
                0..=0x1f => return Err(self.err(ErrorKind::Syntax)),
                _ => {}
            }
        }
    }

    fn skip_container(&mut self) -> Result<()> {
        // Bit stack of open containers: 1 = object, 0 = array.
        let mut stack: u128 = 0;
        let mut level = 0u32;
        loop {
            let c = self.peek()?;
            match c {
                b'"' => {
                    self.bump();
                    self.skip_string_body()?;
                }
                b'{' | b'[' => {
                    level += 1;
                    if level > MAX_DEPTH {
                        return Err(self.err(ErrorKind::DepthLimit));
                    }
                    stack = stack << 1 | (c == b'{') as u128;
                    self.bump();
                }
                b'}' | b']' => {
                    if level == 0 || (stack & 1 == 1) != (c == b'}') {
                        return Err(self.err(ErrorKind::Syntax));
                    }
                    stack >>= 1;
                    level -= 1;
                    self.bump();
                    if level == 0 {
                        return Ok(());
                    }
                }
                b',' | b':' => self.bump(),
                b't' => self.expect_literal(b"true")?,
                b'f' => self.expect_literal(b"false")?,
                b'n' => self.expect_literal(b"null")?,
                b'-' | b'0'..=b'9' => {
                    self.scan_number()?;
                }
                _ => return Err(self.err(ErrorKind::Syntax)),
            }
        }
    }

    // -----------------------------------------------------------------------
    // Strings
    // -----------------------------------------------------------------------

    /// Reads a string value. Borrowed from the input unless it contains escapes.
    #[inline(always)]
    pub fn read_str(&mut self) -> Result<Cow<'a, str>> {
        if self.peek()? != b'"' {
            return Err(self.err(ErrorKind::InvalidType));
        }
        self.bump();
        let start = self.pos;
        let mut non_ascii = 0u64;
        loop {
            if self.remaining() >= 8 {
                // SAFETY: 8 bytes available.
                let v = u64::from_le(unsafe { (self.pos as *const u64).read_unaligned() });
                let m = string_special(v);
                if m == 0 {
                    non_ascii |= v & HI;
                    self.pos = unsafe { self.pos.add(8) };
                    continue;
                }
                let k = m.trailing_zeros() as usize / 8;
                // Only the bytes before the stop byte belong to the string.
                non_ascii |= v & HI & ((1u64 << (k * 8)) - 1);
                self.pos = unsafe { self.pos.add(k) };
            } else {
                if self.pos == self.end {
                    return Err(self.err(ErrorKind::UnexpectedEof));
                }
                // SAFETY: pos < end.
                let c = unsafe { self.cur() };
                if c >= 0x20 && c != b'"' && c != b'\\' {
                    non_ascii |= (c & 0x80) as u64;
                    self.bump();
                    continue;
                }
            }
            break;
        }
        // SAFETY: the loop stopped on a byte within the input.
        let c = unsafe { self.cur() };
        // SAFETY: start..pos is within the input.
        let raw = unsafe { slice::from_raw_parts(start, self.pos as usize - start as usize) };
        match c {
            b'"' => {
                self.bump();
                if non_ascii == 0 {
                    // SAFETY: all bytes are ASCII.
                    Ok(Cow::Borrowed(unsafe { str::from_utf8_unchecked(raw) }))
                } else {
                    match str::from_utf8(raw) {
                        Ok(s) => Ok(Cow::Borrowed(s)),
                        Err(_) => Err(Error::new(ErrorKind::InvalidUtf8, start as usize)),
                    }
                }
            }
            b'\\' => {
                let (s, rest) = self.read_escaped(raw, non_ascii != 0)?;
                *self = rest;
                Ok(Cow::Owned(s))
            }
            _ => Err(self.err(ErrorKind::Syntax)),
        }
    }

    /// Continues a string at a backslash; `prefix` is the part already scanned.
    /// Continues a string at a backslash; `prefix` is the part already scanned and `non_ascii`
    /// whether it contains bytes >= 0x80.
    #[inline(never)]
    fn read_escaped(mut self, prefix: &[u8], mut non_ascii: bool) -> Result<(String, Self)> {
        // Strings with escapes are usually short; twice the prefix plus some slack avoids a
        // reallocation in the common case without scanning ahead.
        let mut out: Vec<u8> = crate::pool::take_buffer((prefix.len() * 2 + 64).min(prefix.len() + self.remaining()));
        out.extend_from_slice(prefix);
        loop {
            if self.pos == self.end {
                return Err(self.err(ErrorKind::UnexpectedEof));
            }
            // SAFETY: pos < end.
            let c = unsafe { self.cur() };
            match c {
                b'"' => {
                    self.bump();
                    break;
                }
                b'\\' => {
                    self.bump();
                    if self.pos == self.end {
                        return Err(self.err(ErrorKind::UnexpectedEof));
                    }
                    let e = unsafe { self.cur() };
                    self.bump();
                    let b = match e {
                        b'"' => b'"',
                        b'\\' => b'\\',
                        b'/' => b'/',
                        b'b' => 0x08,
                        b'f' => 0x0c,
                        b'n' => b'\n',
                        b'r' => b'\r',
                        b't' => b'\t',
                        b'u' => {
                            // encode_utf8 always produces valid UTF-8.
                            let ch = self.read_unicode_escape()?;
                            let mut buf = [0u8; 4];
                            out.extend_from_slice(ch.encode_utf8(&mut buf).as_bytes());
                            continue;
                        }
                        _ => return Err(self.err(ErrorKind::InvalidEscape)),
                    };
                    out.push(b);
                }
                0..=0x1f => return Err(self.err(ErrorKind::Syntax)),
                _ => {
                    // Copy the run up to the next special byte, 8 bytes at a time.
                    let start = self.pos;
                    let mut hi = 0u64;
                    loop {
                        if self.remaining() >= 8 {
                            let v = u64::from_le(unsafe { (self.pos as *const u64).read_unaligned() });
                            let m = string_special(v);
                            if m == 0 {
                                hi |= v & HI;
                                self.pos = unsafe { self.pos.add(8) };
                                continue;
                            }
                            let k = m.trailing_zeros() as usize / 8;
                            hi |= v & HI & ((1u64 << (k * 8)) - 1);
                            self.pos = unsafe { self.pos.add(k) };
                            break;
                        }
                        if self.pos == self.end {
                            break;
                        }
                        let c = unsafe { self.cur() };
                        if c < 0x20 || c == b'"' || c == b'\\' {
                            break;
                        }
                        hi |= (c & 0x80) as u64;
                        self.bump();
                    }
                    non_ascii |= hi != 0;
                    let run = unsafe { slice::from_raw_parts(start, self.pos as usize - start as usize) };
                    out.extend_from_slice(run);
                }
            }
        }
        if !non_ascii {
            // SAFETY: every byte copied from the input is ASCII, and escapes add ASCII bytes or
            // UTF-8 encoded chars.
            return Ok((unsafe { String::from_utf8_unchecked(out) }, self));
        }
        match String::from_utf8(out) {
            Ok(s) => Ok((s, self)),
            Err(_) => Err(self.err(ErrorKind::InvalidUtf8)),
        }
    }

    fn read_hex4(&mut self) -> Result<u32> {
        if self.remaining() < 4 {
            return Err(self.err(ErrorKind::UnexpectedEof));
        }
        let mut v = 0u32;
        for _ in 0..4 {
            let c = unsafe { self.cur() };
            let d = match c {
                b'0'..=b'9' => c - b'0',
                b'a'..=b'f' => c - b'a' + 10,
                b'A'..=b'F' => c - b'A' + 10,
                _ => return Err(self.err(ErrorKind::InvalidEscape)),
            };
            v = v << 4 | d as u32;
            self.bump();
        }
        Ok(v)
    }

    fn read_unicode_escape(&mut self) -> Result<char> {
        let hi = self.read_hex4()?;
        if (0xD800..0xDC00).contains(&hi) {
            // High surrogate: a low surrogate escape must follow.
            if self.remaining() >= 2 && unsafe { *self.pos == b'\\' && *self.pos.add(1) == b'u' } {
                self.bump();
                self.bump();
                let lo = self.read_hex4()?;
                if (0xDC00..0xE000).contains(&lo) {
                    let c = 0x10000 + ((hi - 0xD800) << 10) + (lo - 0xDC00);
                    return char::from_u32(c).ok_or_else(|| self.err(ErrorKind::InvalidEscape));
                }
            }
            return Err(self.err(ErrorKind::InvalidEscape));
        }
        char::from_u32(hi).ok_or_else(|| self.err(ErrorKind::InvalidEscape))
    }

    /// Reads a base64 string (`bytes` field).
    #[inline(always)]
    pub fn read_base64(&mut self) -> Result<Vec<u8>> {
        let at = self.offset();
        let s = self.read_str()?;
        let mut out = crate::pool::take_buffer(s.len() / 4 * 3 + 3);
        if !base64::decode_into(s.as_bytes(), &mut out) {
            return Err(Error::new(ErrorKind::InvalidBase64, at));
        }
        Ok(out)
    }

    // -----------------------------------------------------------------------
    // Numbers
    // -----------------------------------------------------------------------

    /// Scans a number token at the current position (no leading whitespace).
    #[inline(always)]
    fn scan_number(&mut self) -> Result<Number> {
        let mut n = Number { negative: false, mantissa: 0, exponent: 0, exact: true, integer: true };
        if self.pos < self.end && unsafe { self.cur() } == b'-' {
            n.negative = true;
            self.bump();
        }
        // Integer part.
        let first = self.pos;
        let mut digits = 0u32;
        while self.pos < self.end {
            let d = unsafe { self.cur() }.wrapping_sub(b'0');
            if d > 9 {
                break;
            }
            if digits < 19 {
                n.mantissa = n.mantissa * 10 + d as u64;
                if n.mantissa != 0 {
                    digits += 1;
                }
            } else {
                n.exponent += 1;
                if d != 0 {
                    n.exact = false;
                }
            }
            self.bump();
        }
        let int_len = self.pos as usize - first as usize;
        if int_len == 0 || (int_len > 1 && unsafe { *first } == b'0') {
            return Err(self.err(ErrorKind::InvalidNumber));
        }
        // Fraction.
        if self.pos < self.end && unsafe { self.cur() } == b'.' {
            n.integer = false;
            self.bump();
            let frac = self.pos;
            while self.pos < self.end {
                let d = unsafe { self.cur() }.wrapping_sub(b'0');
                if d > 9 {
                    break;
                }
                if digits < 19 {
                    n.mantissa = n.mantissa * 10 + d as u64;
                    n.exponent -= 1;
                    if n.mantissa != 0 {
                        digits += 1;
                    }
                } else if d != 0 {
                    n.exact = false;
                }
                self.bump();
            }
            if self.pos == frac {
                return Err(self.err(ErrorKind::InvalidNumber));
            }
        }
        // Exponent.
        if self.pos < self.end && (unsafe { self.cur() } | 0x20) == b'e' {
            n.integer = false;
            self.bump();
            let mut negative = false;
            if self.pos < self.end {
                match unsafe { self.cur() } {
                    b'-' => {
                        negative = true;
                        self.bump();
                    }
                    b'+' => self.bump(),
                    _ => {}
                }
            }
            let start = self.pos;
            let mut e = 0i64;
            while self.pos < self.end {
                let d = unsafe { self.cur() }.wrapping_sub(b'0');
                if d > 9 {
                    break;
                }
                if e < 100_000 {
                    e = e * 10 + d as i64;
                }
                self.bump();
            }
            if self.pos == start {
                return Err(self.err(ErrorKind::InvalidNumber));
            }
            n.exponent += if negative { -e } else { e };
        }
        Ok(n)
    }

    /// Parses an integer token at the current position.
    #[inline(always)]
    fn parse_int<T: JsonInt>(&mut self) -> Result<T> {
        let negative = unsafe { self.cur() } == b'-';
        if negative {
            self.bump();
        }
        let first = self.pos;
        let mut v = 0u64;
        let mut overflow = false;
        // Up to 19 digits cannot overflow a u64; only a 20th digit needs a check.
        let fast_end = if self.remaining() > 19 { unsafe { first.add(19) } } else { self.end };
        while self.pos < fast_end {
            let d = unsafe { self.cur() }.wrapping_sub(b'0');
            if d > 9 {
                break;
            }
            v = v * 10 + d as u64;
            self.bump();
        }
        while self.pos < self.end {
            let d = unsafe { self.cur() }.wrapping_sub(b'0');
            if d > 9 {
                break;
            }
            match v.checked_mul(10).and_then(|x| x.checked_add(d as u64)) {
                Some(x) => v = x,
                None => overflow = true,
            }
            self.bump();
        }
        let len = self.pos as usize - first as usize;
        if len == 0 || (len > 1 && unsafe { *first } == b'0') || overflow {
            return Err(self.err(ErrorKind::InvalidNumber));
        }
        if self.pos < self.end {
            let c = unsafe { self.cur() };
            if c == b'.' || (c | 0x20) == b'e' {
                // Fraction or exponent: accept only integral values (e.g. 1.0, 1e3).
                let mut start = *self;
                start.pos = if negative { unsafe { first.sub(1) } } else { first };
                let (v, rest) = start.parse_int_from_float()?;
                *self = rest;
                return Ok(v);
            }
        }
        T::from_parts(negative, v).ok_or_else(|| self.err(ErrorKind::InvalidNumber))
    }

    #[cold]
    #[inline(never)]
    fn parse_int_from_float<T: JsonInt>(mut self) -> Result<(T, Self)> {
        let n = self.scan_number()?;
        if !n.exact || n.exponent > 19 {
            return Err(self.err(ErrorKind::InvalidNumber));
        }
        let mut m = n.mantissa;
        if n.exponent >= 0 {
            for _ in 0..n.exponent {
                m = m.checked_mul(10).ok_or_else(|| self.err(ErrorKind::InvalidNumber))?;
            }
        } else {
            for _ in 0..(-n.exponent) {
                if m % 10 != 0 {
                    return Err(self.err(ErrorKind::InvalidNumber));
                }
                m /= 10;
            }
        }
        match T::from_parts(n.negative, m) {
            Some(v) => Ok((v, self)),
            None => Err(self.err(ErrorKind::InvalidNumber)),
        }
    }

    /// Reads an integer: a JSON number, or a string holding one (64-bit values are often quoted).
    #[inline(always)]
    pub fn read_int<T: JsonInt>(&mut self) -> Result<T> {
        let c = self.peek()?;
        if c == b'"' {
            let (v, rest) = self.read_quoted_int_value()?;
            *self = rest;
            return Ok(v);
        }
        if c != b'-' && !c.is_ascii_digit() {
            return Err(self.err(ErrorKind::InvalidType));
        }
        self.parse_int()
    }

    #[cold]
    #[inline(never)]
    fn read_quoted_int_value<T: JsonInt>(mut self) -> Result<(T, Self)> {
        let s = self.read_str()?;
        let mut sub = Reader::new(s.as_bytes());
        if sub.pos == sub.end {
            return Err(self.err(ErrorKind::InvalidNumber));
        }
        let v = sub.parse_int::<T>().map_err(|_| self.err(ErrorKind::InvalidNumber))?;
        if sub.pos != sub.end {
            return Err(self.err(ErrorKind::InvalidNumber));
        }
        Ok((v, self))
    }

    #[inline(always)]
    pub fn read_i32(&mut self) -> Result<i32> {
        self.read_int()
    }
    #[inline(always)]
    pub fn read_i64(&mut self) -> Result<i64> {
        self.read_int()
    }
    #[inline(always)]
    pub fn read_u32(&mut self) -> Result<u32> {
        self.read_int()
    }
    #[inline(always)]
    pub fn read_u64(&mut self) -> Result<u64> {
        self.read_int()
    }

    /// Reads a map key holding an integer: `"123"` (with the quotes).
    #[inline(always)]
    pub fn read_quoted_int<T: JsonInt>(&mut self) -> Result<T> {
        // The caller (next_member) has checked that a quote is next.
        if self.peek()? != b'"' {
            return Err(self.err(ErrorKind::Syntax));
        }
        self.bump();
        if self.pos == self.end {
            return Err(self.err(ErrorKind::UnexpectedEof));
        }
        let v = self.parse_int::<T>()?;
        if self.pos == self.end || unsafe { self.cur() } != b'"' {
            return Err(self.err(ErrorKind::InvalidNumber));
        }
        self.bump();
        Ok(v)
    }

    /// Reads a map key holding a bool: `"true"` or `"false"`.
    #[inline(always)]
    pub fn read_quoted_bool(&mut self) -> Result<bool> {
        let s = self.read_str()?;
        match &*s {
            "true" => Ok(true),
            "false" => Ok(false),
            _ => Err(self.err(ErrorKind::InvalidType)),
        }
    }

    #[inline(always)]
    pub fn read_bool(&mut self) -> Result<bool> {
        match self.peek()? {
            b't' => self.expect_literal(b"true").map(|_| true),
            b'f' => self.expect_literal(b"false").map(|_| false),
            _ => Err(self.err(ErrorKind::InvalidType)),
        }
    }

    /// Reads a float: a JSON number, or a string holding a number, `NaN`, `Infinity` or `-Infinity`.
    #[inline(always)]
    pub fn read_f64(&mut self) -> Result<f64> {
        let c = self.peek()?;
        if c == b'"' {
            let (v, rest) = self.read_quoted_float()?;
            *self = rest;
            return Ok(v.0);
        }
        if c != b'-' && !c.is_ascii_digit() {
            return Err(self.err(ErrorKind::InvalidType));
        }
        let start = self.pos;
        let n = self.scan_number()?;
        if n.exact && n.mantissa < (1u64 << 53) && n.exponent.unsigned_abs() <= 22 {
            let m = n.mantissa as f64;
            let v = if n.exponent >= 0 {
                m * POW10_F64[n.exponent as usize]
            } else {
                m / POW10_F64[(-n.exponent) as usize]
            };
            return Ok(if n.negative { -v } else { v });
        }
        self.parse_float_slow::<f64>(start)
    }

    #[inline(always)]
    pub fn read_f32(&mut self) -> Result<f32> {
        let c = self.peek()?;
        if c == b'"' {
            let (v, rest) = self.read_quoted_float()?;
            *self = rest;
            return Ok(v.1);
        }
        if c != b'-' && !c.is_ascii_digit() {
            return Err(self.err(ErrorKind::InvalidType));
        }
        let start = self.pos;
        let n = self.scan_number()?;
        if n.exact && n.mantissa < (1u64 << 24) && n.exponent.unsigned_abs() <= 10 {
            let m = n.mantissa as f32;
            let v = if n.exponent >= 0 {
                m * POW10_F32[n.exponent as usize]
            } else {
                m / POW10_F32[(-n.exponent) as usize]
            };
            return Ok(if n.negative { -v } else { v });
        }
        self.parse_float_slow::<f32>(start)
    }

    #[cold]
    #[inline(never)]
    fn parse_float_slow<F: str::FromStr>(self, start: *const u8) -> Result<F> {
        // SAFETY: start..pos is a scanned (ASCII) number token within the input.
        let token = unsafe { str::from_utf8_unchecked(slice::from_raw_parts(start, self.pos as usize - start as usize)) };
        token.parse::<F>().map_err(|_| self.err(ErrorKind::InvalidNumber))
    }

    #[cold]
    #[inline(never)]
    fn read_quoted_float(mut self) -> Result<((f64, f32), Self)> {
        let s = self.read_str()?;
        match &*s {
            "NaN" => return Ok(((f64::NAN, f32::NAN), self)),
            "Infinity" => return Ok(((f64::INFINITY, f32::INFINITY), self)),
            "-Infinity" => return Ok(((f64::NEG_INFINITY, f32::NEG_INFINITY), self)),
            _ => {}
        }
        // Validate with the JSON number grammar, then let std do the conversion.
        let mut sub = Reader::new(s.as_bytes());
        if sub.pos == sub.end || sub.scan_number().is_err() || sub.pos != sub.end {
            return Err(self.err(ErrorKind::InvalidNumber));
        }
        let d = s.parse::<f64>().map_err(|_| self.err(ErrorKind::InvalidNumber))?;
        let f = s.parse::<f32>().map_err(|_| self.err(ErrorKind::InvalidNumber))?;
        Ok(((d, f), self))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn strings() {
        let input = [&br#" "abc" "a\"b\\c\n\u00e9\ud83d\ude00" "#[..], "\"café\"".as_bytes(), br#" "0123456789abcdefg" "#].concat();
        let mut r = Reader::new(&input);
        assert!(matches!(r.read_str().unwrap(), Cow::Borrowed("abc")));
        let s = r.read_str().unwrap();
        assert!(matches!(s, Cow::Owned(_)));
        assert_eq!(s, "a\"b\\c\né😀");
        assert_eq!(r.read_str().unwrap(), "café");
        assert_eq!(r.read_str().unwrap(), "0123456789abcdefg");
        r.finish().unwrap();
        assert_eq!(Reader::new(b"\"a\x01\"").read_str().unwrap_err().kind(), ErrorKind::Syntax);
        assert_eq!(Reader::new(b"\"\xff\xfe\"").read_str().unwrap_err().kind(), ErrorKind::InvalidUtf8);
        assert_eq!(Reader::new(b"\"\\x\"").read_str().unwrap_err().kind(), ErrorKind::InvalidEscape);
        assert_eq!(Reader::new(b"\"\\ud800\"").read_str().unwrap_err().kind(), ErrorKind::InvalidEscape);
        // Non-ASCII after the closing quote in the same 8-byte chunk must not affect the string.
        let mut r = Reader::new("\"ab\" \"é\"".as_bytes());
        assert!(matches!(r.read_str().unwrap(), Cow::Borrowed("ab")));
    }

    #[test]
    fn integers() {
        let mut r = Reader::new(b"0 -1 2147483647 -2147483648 \"42\" 1.0 1e2 18446744073709551615");
        assert_eq!(r.read_i32().unwrap(), 0);
        assert_eq!(r.read_i32().unwrap(), -1);
        assert_eq!(r.read_i32().unwrap(), i32::MAX);
        assert_eq!(r.read_i32().unwrap(), i32::MIN);
        assert_eq!(r.read_i64().unwrap(), 42);
        assert_eq!(r.read_i64().unwrap(), 1);
        assert_eq!(r.read_u32().unwrap(), 100);
        assert_eq!(r.read_u64().unwrap(), u64::MAX);
        assert!(Reader::new(b"2147483648").read_i32().is_err());
        assert!(Reader::new(b"-1").read_u32().is_err());
        assert!(Reader::new(b"01").read_i32().is_err());
        assert!(Reader::new(b"1.5").read_i32().is_err());
        assert!(Reader::new(b"18446744073709551616").read_u64().is_err());
        assert_eq!(Reader::new(b"\"-7\"").read_quoted_int::<i64>().unwrap(), -7);
    }

    #[test]
    fn floats() {
        for (s, want) in [
            ("1.5", 1.5f64),
            ("-0.25", -0.25),
            ("1e21", 1e21),
            ("1.7976931348623157e308", f64::MAX),
            ("0.1", 0.1),
            ("123456789012345678901234567890", 123456789012345678901234567890.0),
            ("4.9e-324", 5e-324),
            ("\"NaN\"", f64::NAN),
            ("\"-Infinity\"", f64::NEG_INFINITY),
            ("\"2.5\"", 2.5),
        ] {
            let got = Reader::new(s.as_bytes()).read_f64().unwrap();
            assert!(got == want || (got.is_nan() && want.is_nan()), "{s}: {got}");
            if !s.starts_with('"') {
                assert_eq!(s.parse::<f64>().unwrap().to_bits(), got.to_bits(), "{s}");
            }
        }
        assert_eq!(Reader::new(b"1.5").read_f32().unwrap(), 1.5f32);
        assert_eq!(Reader::new(b"0.1").read_f32().unwrap(), 0.1f32);
        assert_eq!(Reader::new(b"16777217").read_f32().unwrap(), 16777216f32);
        assert!(Reader::new(b"1.").read_f64().is_err());
        assert!(Reader::new(b"-").read_f64().is_err());
    }

    #[test]
    fn objects_and_skip() {
        let json = br#"{ "a" : 1 , "b\"c": {"x":[1,{"y":null},"]"],"z":true}, "d":[] }"#;
        let mut r = Reader::new(json);
        assert!(r.obj_begin().unwrap());
        let mut first = true;
        assert_eq!(r.next_key(&mut first).unwrap(), Some(&b"a"[..]));
        assert_eq!(r.read_i32().unwrap(), 1);
        assert_eq!(r.next_key(&mut first).unwrap(), Some(&br#"b\"c"#[..]));
        r.skip_value(0).unwrap();
        assert_eq!(r.next_key(&mut first).unwrap(), Some(&b"d"[..]));
        r.skip_value(0).unwrap();
        assert_eq!(r.next_key(&mut first).unwrap(), None);
        r.finish().unwrap();
        assert!(Reader::new(b"[1}").skip_value(0).is_err());
        let deep = "[".repeat(200) + &"]".repeat(200);
        assert_eq!(Reader::new(deep.as_bytes()).skip_value(0).unwrap_err().kind(), ErrorKind::DepthLimit);
    }
}
