//! Number formatting (integers, Go-compatible floats) for the JSON encoder.
use crate::writer::Writer;

static DIGIT_PAIRS: &[u8; 200] = b"\
0001020304050607080910111213141516171819\
2021222324252627282930313233343536373839\
4041424344454647484950515253545556575859\
6061626364656667686970717273747576777879\
8081828384858687888990919293949596979899";

static POW10_U64: [u64; 20] = [
    1,
    10,
    100,
    1_000,
    10_000,
    100_000,
    1_000_000,
    10_000_000,
    100_000_000,
    1_000_000_000,
    10_000_000_000,
    100_000_000_000,
    1_000_000_000_000,
    10_000_000_000_000,
    100_000_000_000_000,
    1_000_000_000_000_000,
    10_000_000_000_000_000,
    100_000_000_000_000_000,
    1_000_000_000_000_000_000,
    10_000_000_000_000_000_000,
];

/// Number of decimal digits of `v` (1 for 0).
#[inline(always)]
pub(crate) fn dec_len(v: u64) -> usize {
    // floor(log10(2) * bits) is either the digit count or one less.
    let bits = 64 - (v | 1).leading_zeros() as usize;
    let t = (bits * 1233) >> 12;
    t + ((v | 1) >= POW10_U64[t]) as usize
}

/// Writes the decimal digits of `v` ending at `end` (exclusive), going backwards.
///
/// # Safety
/// `end - dec_len(v)` must be writable.
#[inline(always)]
unsafe fn write_digits_backwards(mut v: u64, mut end: *mut u8) {
    unsafe {
        while v >= 10_000 {
            let rem = (v % 10_000) as usize;
            v /= 10_000;
            let hi = rem / 100;
            let lo = rem % 100;
            end = end.sub(4);
            std::ptr::copy_nonoverlapping(DIGIT_PAIRS.as_ptr().add(hi * 2), end, 2);
            std::ptr::copy_nonoverlapping(DIGIT_PAIRS.as_ptr().add(lo * 2), end.add(2), 2);
        }
        let mut v = v as usize;
        if v >= 100 {
            let lo = v % 100;
            v /= 100;
            end = end.sub(2);
            std::ptr::copy_nonoverlapping(DIGIT_PAIRS.as_ptr().add(lo * 2), end, 2);
        }
        if v >= 10 {
            end = end.sub(2);
            std::ptr::copy_nonoverlapping(DIGIT_PAIRS.as_ptr().add(v * 2), end, 2);
        } else {
            end = end.sub(1);
            *end = b'0' + v as u8;
        }
    }
}

/// Appends the decimal form of `v`. Reserves what it needs.
#[inline(always)]
pub(crate) fn write_u64(w: &mut Writer, v: u64) {
    w.reserve(20);
    // SAFETY: 20 bytes reserved; at most 20 digits written.
    unsafe { write_u64_unchecked(w, v) }
}

/// # Safety
/// 20 bytes must be reserved.
#[inline(always)]
pub(crate) unsafe fn write_u64_unchecked(w: &mut Writer, v: u64) {
    unsafe {
        if v < 10 {
            w.put_u8_unchecked(b'0' + v as u8);
            return;
        }
        if v < 100 {
            let p = w.cursor();
            std::ptr::copy_nonoverlapping(DIGIT_PAIRS.as_ptr().add(v as usize * 2), p, 2);
            w.advance(2);
            return;
        }
        let n = dec_len(v);
        let p = w.cursor();
        write_digits_backwards(v, p.add(n));
        w.advance(n);
    }
}

/// # Safety
/// 21 bytes must be reserved.
#[inline(always)]
pub(crate) unsafe fn write_i64_unchecked(w: &mut Writer, v: i64) {
    unsafe {
        if v < 0 {
            w.put_u8_unchecked(b'-');
        }
        write_u64_unchecked(w, v.unsigned_abs());
    }
}

#[inline(always)]
pub(crate) fn write_i64(w: &mut Writer, v: i64) {
    w.reserve(21);
    // SAFETY: 21 bytes reserved.
    unsafe { write_i64_unchecked(w, v) }
}

/// Appends a float the way the Go runtime does: integral values that fit in an int64 as integers,
/// anything else as the shortest decimal that round-trips, never in exponent form
/// (`strconv.AppendFloat(v, 'f', -1, 64)`). NaN and infinities, which JSON numbers cannot represent,
/// are written as the strings `"NaN"`, `"Infinity"` and `"-Infinity"` (proto3 JSON mapping).
#[inline(always)]
pub(crate) fn write_f64(w: &mut Writer, v: f64) {
    if !v.is_finite() {
        w.put_slice(non_finite(v.is_nan(), v.is_sign_negative()));
        return;
    }
    // |v| < 2^63, so the conversion is exact whenever v is integral.
    if v.trunc() == v && v > -9.223_372_036_854_775_808e18 && v < 9.223_372_036_854_775_808e18 {
        write_i64(w, v as i64);
        return;
    }
    let mut buf = ryu::Buffer::new();
    put_plain(w, buf.format_finite(v).as_bytes());
}

/// Same as [`write_f64`] with the shortest representation of the `f32` value.
#[inline(always)]
pub(crate) fn write_f32(w: &mut Writer, v: f32) {
    if !v.is_finite() {
        w.put_slice(non_finite(v.is_nan(), v.is_sign_negative()));
        return;
    }
    let d = v as f64;
    if d.trunc() == d && d > -9.223_372_036_854_775_808e18 && d < 9.223_372_036_854_775_808e18 {
        write_i64(w, d as i64);
        return;
    }
    let mut buf = ryu::Buffer::new();
    put_plain(w, buf.format_finite(v).as_bytes());
}

#[cold]
fn non_finite(nan: bool, negative: bool) -> &'static [u8] {
    if nan {
        b"\"NaN\""
    } else if negative {
        b"\"-Infinity\""
    } else {
        b"\"Infinity\""
    }
}

/// Writes ryu output, rewriting exponent notation (`1.5e-7`) as a plain decimal (`0.00000015`).
#[inline(always)]
fn put_plain(w: &mut Writer, s: &[u8]) {
    if s.iter().any(|&c| c == b'e') {
        w.put_slice(&exponent_to_plain(s));
    } else {
        w.put_slice(s);
    }
}

#[cold]
fn exponent_to_plain(s: &[u8]) -> Vec<u8> {
    let (negative, s) = match s.first() {
        Some(b'-') => (true, &s[1..]),
        _ => (false, s),
    };
    let e = s.iter().position(|&c| c == b'e').unwrap();
    let exp: i32 = std::str::from_utf8(&s[e + 1..]).unwrap().parse().unwrap();
    let digits: Vec<u8> = s[..e].iter().copied().filter(|&c| c != b'.').collect();
    // Value = 0.d1d2d3... * 10^(exp+1): the decimal point goes after `point` digits.
    let point = exp + 1;
    let mut out = Vec::with_capacity(digits.len() + point.unsigned_abs() as usize + 3);
    if negative {
        out.push(b'-');
    }
    if point <= 0 {
        out.extend_from_slice(b"0.");
        out.extend(std::iter::repeat(b'0').take((-point) as usize));
        out.extend_from_slice(&digits);
    } else if point as usize >= digits.len() {
        out.extend_from_slice(&digits);
        out.extend(std::iter::repeat(b'0').take(point as usize - digits.len()));
    } else {
        out.extend_from_slice(&digits[..point as usize]);
        out.push(b'.');
        out.extend_from_slice(&digits[point as usize..]);
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;

    fn fmt(f: impl FnOnce(&mut Writer)) -> String {
        let mut v = Vec::new();
        let mut w = Writer::new(&mut v);
        f(&mut w);
        w.finish();
        String::from_utf8(v).unwrap()
    }

    #[test]
    fn dec_len_matches() {
        let mut v = 1u64;
        for digits in 1..=19 {
            assert_eq!(dec_len(v), digits, "{v}");
            assert_eq!(dec_len(v * 10 - 1), digits, "{}", v * 10 - 1);
            v *= 10;
        }
        assert_eq!(dec_len(0), 1);
        assert_eq!(dec_len(u64::MAX), 20);
    }

    #[test]
    fn integers() {
        for v in [0u64, 1, 9, 10, 99, 100, 101, 999, 1000, 12345, 99999, 100000, 1234567890123, u64::MAX] {
            assert_eq!(fmt(|w| write_u64(w, v)), v.to_string());
        }
        for v in [0i64, -1, -9, -10, -100, i64::MIN, i64::MAX, -1234567] {
            assert_eq!(fmt(|w| write_i64(w, v)), v.to_string());
        }
    }

    #[test]
    fn floats_like_go() {
        let cases: &[(f64, &str)] = &[
            (1.5, "1.5"),
            (-2.0, "-2"),
            (0.1, "0.1"),
            (1e21, "1000000000000000000000"),
            (1e-7, "0.0000001"),
            (1.5e-7, "0.00000015"),
            (-1.25e-10, "-0.000000000125"),
            (123456.789, "123456.789"),
            (9.223372036854775808e18, "9223372036854776000"),
            (1e300, "1000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000"),
            (f64::NAN, "\"NaN\""),
            (f64::INFINITY, "\"Infinity\""),
            (f64::NEG_INFINITY, "\"-Infinity\""),
        ];
        for &(v, want) in cases {
            assert_eq!(fmt(|w| write_f64(w, v)), want, "{v:e}");
        }
        assert_eq!(fmt(|w| write_f32(w, 1.5)), "1.5");
        assert_eq!(fmt(|w| write_f32(w, 0.1)), "0.1");
        assert_eq!(fmt(|w| write_f32(w, 3.0)), "3");
        assert_eq!(fmt(|w| write_f32(w, 1e-8)), "0.00000001");
    }
}
