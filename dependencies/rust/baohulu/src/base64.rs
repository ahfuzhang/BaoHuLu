//! Standard base64 (RFC 4648, with padding) for JSON `bytes` fields.
use crate::writer::Writer;

const ALPHABET: &[u8; 64] = b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";

/// Decoding table: 0..63 for the standard and URL-safe alphabets, 0xFF for anything else.
static DECODE: [u8; 256] = {
    let mut t = [0xFFu8; 256];
    let mut i = 0;
    while i < 64 {
        t[ALPHABET[i] as usize] = i as u8;
        i += 1;
    }
    t[b'-' as usize] = 62;
    t[b'_' as usize] = 63;
    t
};

#[inline]
pub(crate) fn encoded_len(n: usize) -> usize {
    n.div_ceil(3) * 4
}

/// Appends the base64 encoding of `src` (no quotes).
#[inline(always)]
pub(crate) fn encode(w: &mut Writer, src: &[u8]) {
    let n = encoded_len(src.len());
    w.reserve(n);
    // SAFETY: n bytes reserved; exactly n bytes are written.
    unsafe {
        let mut p = w.cursor();
        let mut chunks = src.chunks_exact(3);
        for c in &mut chunks {
            let v = (c[0] as u32) << 16 | (c[1] as u32) << 8 | c[2] as u32;
            *p = ALPHABET[(v >> 18) as usize];
            *p.add(1) = ALPHABET[(v >> 12 & 63) as usize];
            *p.add(2) = ALPHABET[(v >> 6 & 63) as usize];
            *p.add(3) = ALPHABET[(v & 63) as usize];
            p = p.add(4);
        }
        match *chunks.remainder() {
            [a] => {
                let v = (a as u32) << 16;
                *p = ALPHABET[(v >> 18) as usize];
                *p.add(1) = ALPHABET[(v >> 12 & 63) as usize];
                *p.add(2) = b'=';
                *p.add(3) = b'=';
            }
            [a, b] => {
                let v = (a as u32) << 16 | (b as u32) << 8;
                *p = ALPHABET[(v >> 18) as usize];
                *p.add(1) = ALPHABET[(v >> 12 & 63) as usize];
                *p.add(2) = ALPHABET[(v >> 6 & 63) as usize];
                *p.add(3) = b'=';
            }
            _ => {}
        }
        w.advance(n);
    }
}

/// Decodes base64 (standard or URL-safe alphabet, padding optional, trailing bits ignored like Go's
/// non-strict decoder) and appends to `out`.
/// Returns false if the input is not valid base64.
pub(crate) fn decode_into(src: &[u8], out: &mut Vec<u8>) -> bool {
    let mut src = src;
    // Strip up to two padding characters.
    if src.last() == Some(&b'=') {
        src = &src[..src.len() - 1];
        if src.last() == Some(&b'=') {
            src = &src[..src.len() - 1];
        }
    }
    if src.len() % 4 == 1 {
        return false;
    }
    out.reserve(src.len() / 4 * 3 + 2);
    let mut chunks = src.chunks_exact(4);
    for c in &mut chunks {
        let (a, b, cc, d) = (DECODE[c[0] as usize], DECODE[c[1] as usize], DECODE[c[2] as usize], DECODE[c[3] as usize]);
        if (a | b | cc | d) == 0xFF {
            return false;
        }
        let v = (a as u32) << 18 | (b as u32) << 12 | (cc as u32) << 6 | d as u32;
        out.extend_from_slice(&[(v >> 16) as u8, (v >> 8) as u8, v as u8]);
    }
    match *chunks.remainder() {
        [] => {}
        [a, b] => {
            let (a, b) = (DECODE[a as usize], DECODE[b as usize]);
            if (a | b) == 0xFF {
                return false;
            }
            out.push(a << 2 | b >> 4);
        }
        [a, b, c] => {
            let (a, b, c) = (DECODE[a as usize], DECODE[b as usize], DECODE[c as usize]);
            if (a | b | c) == 0xFF {
                return false;
            }
            let v = (a as u32) << 18 | (b as u32) << 12 | (c as u32) << 6;
            out.extend_from_slice(&[(v >> 16) as u8, (v >> 8) as u8]);
        }
        _ => return false,
    }
    true
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn roundtrip() {
        for n in 0..64usize {
            let data: Vec<u8> = (0..n).map(|i| (i * 37 + 11) as u8).collect();
            let mut s = Vec::new();
            let mut w = Writer::new(&mut s);
            encode(&mut w, &data);
            w.finish();
            assert_eq!(s.len(), encoded_len(n));
            let mut back = Vec::new();
            assert!(decode_into(&s, &mut back), "{n}");
            assert_eq!(back, data);
        }
    }

    #[test]
    fn known() {
        let mut s = Vec::new();
        let mut w = Writer::new(&mut s);
        encode(&mut w, b"v");
        w.finish();
        assert_eq!(s, b"dg==");
        let mut out = Vec::new();
        assert!(decode_into(b"dg", &mut out));
        assert_eq!(out, b"v");
        out.clear();
        assert!(!decode_into(b"d!==", &mut out));
        // Like Go's non-strict StdEncoding, non-zero trailing bits are ignored.
        assert!(decode_into(b"dh==", &mut out));
    }
}
