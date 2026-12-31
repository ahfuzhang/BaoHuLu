package jsonscan

import (
	"unicode/utf16"
	"unicode/utf8"
)

// scanString checks the string whose body starts at b[i] and returns the index of its
// closing quote, and whether the body has an escape. It accepts exactly the RFC 8259 string
// body: no byte below 0x20, only the escapes \" \\ \/ \b \f \n \r \t and \uXXXX (four hex
// digits), and valid UTF-8. On an error, end is the offset of the bad byte, or len(b) when
// the input ends first.
func scanString(b []byte, i int) (end int, escaped bool, err error) {
	for {
		// SWAR, 8 bytes per step: stop at the first byte that is '"', '\\', below 0x20 or
		// above 0x7F. A borrow may flag bytes above a flagged one, but the lowest flagged
		// byte is always exact, and only that one is used.
		for i+8 <= len(b) {
			v := load64(b, i)
			m := zeroBytes(v^(lo8*'"')) | zeroBytes(v^(lo8*'\\')) | (v-lo8*0x20)&^v&hi8 | v&hi8
			if m != 0 {
				i += tz8(m)
				break
			}
			i += 8
		}
		if i >= len(b) {
			return len(b), escaped, ErrEOF
		}
		switch c := b[i]; {
		case c == '"':
			return i, escaped, nil
		case c == '\\':
			escaped = true
			n, at, err := escapeLen(b, i)
			if err != nil {
				return at, escaped, err
			}
			i += n
		case c < 0x20:
			return i, escaped, ErrSyntax
		case c < 0x80:
			i++ // a plain byte of a tail shorter than 8 bytes
		default:
			if !utf8.FullRune(b[i:]) {
				return len(b), escaped, ErrEOF
			}
			r, size := utf8.DecodeRune(b[i:])
			if r == utf8.RuneError && size == 1 {
				return i, escaped, ErrSyntax
			}
			i += size
		}
	}
}

// escapeLen checks the escape at b[i] (a backslash) and returns its length. On an error, at
// is the offset of the bad byte.
func escapeLen(b []byte, i int) (n, at int, err error) {
	if i+1 >= len(b) {
		return 0, len(b), ErrEOF
	}
	switch b[i+1] {
	case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
		return 2, 0, nil
	case 'u':
		for j := i + 2; j < i+6; j++ {
			if j >= len(b) {
				return 0, len(b), ErrEOF
			}
			if hexVal(b[j]) < 0 {
				return 0, j, ErrSyntax
			}
		}
		return 6, 0, nil
	}
	return 0, i + 1, ErrSyntax
}

func hexVal(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}

// hex4 is the value of the four hex digits at s[0:4], which scanString has checked.
func hex4(s []byte) rune {
	return rune(hexVal(s[0])<<12 | hexVal(s[1])<<8 | hexVal(s[2])<<4 | hexVal(s[3]))
}

// unescape decodes a string body that scanString accepted, into a new buffer.
func unescape(s []byte) []byte {
	b := make([]byte, len(s))
	return b[:unescapeInto(b, s)]
}

// indexBackslash returns the index in b of the first '\\' at or after b[i], or -1. It reads
// 8 bytes per step, as scanString does.
func indexBackslash(b []byte, i int) int {
	for i+8 <= len(b) {
		if m := zeroBytes(load64(b, i) ^ (lo8 * '\\')); m != 0 {
			return i + tz8(m)
		}
		i += 8
	}
	for ; i < len(b); i++ {
		if b[i] == '\\' {
			return i
		}
	}
	return -1
}

// unescapeInto decodes a string body s that scanString accepted into b and returns the
// length of the value, b[:n]. b must have at least len(s) bytes and must not overlap s. A
// surrogate pair becomes one code point; a lone surrogate becomes U+FFFD, as in
// encoding/json.
//
// The body is first copied to b whole (one memmove), then decoded in place, as fastjson
// does: each escape writes its value at w, and the bytes up to the next escape are shifted
// forward inside b to follow it. The value is never longer than the body (an escape of 2 or
// 6 bytes decodes to at most 3 bytes, a pair of 12 to 4), and every escape is read before
// its value is written, so w never passes the read index r and nothing unread is
// overwritten.
//
// The backslashes and the escapes are looked up in s, not in b: an 8-byte load of bytes that
// the copy has just stored, at another offset than the stores, cannot be forwarded from the
// store buffer and waits for them to retire. On the escaped strings of the AllTypes
// benchmark, searching b took 10.9 µs per message against 7.6 µs searching s.
func unescapeInto(b, s []byte) int {
	b = b[:len(s)]
	copy(b, s)
	r := indexBackslash(s, 0)
	if r < 0 {
		return len(s)
	}
	w := r // b[:r] already holds the bytes before the first escape
	for {
		switch c := s[r+1]; c {
		case 'b':
			b[w] = '\b'
		case 'f':
			b[w] = '\f'
		case 'n':
			b[w] = '\n'
		case 'r':
			b[w] = '\r'
		case 't':
			b[w] = '\t'
		case 'u':
			x := hex4(s[r+2:])
			r += 6
			if utf16.IsSurrogate(x) {
				x2 := utf8.RuneError
				if r+6 <= len(s) && s[r] == '\\' && s[r+1] == 'u' {
					x2 = utf16.DecodeRune(x, hex4(s[r+2:]))
				}
				if x2 != utf8.RuneError {
					r += 6 // the low half of the pair
				}
				x = x2
			}
			w += utf8.EncodeRune(b[w:], x)
			goto next
		default: // '"', '\\', '/'
			b[w] = c
		}
		w++
		r += 2
	next:
		n := indexBackslash(s, r)
		if n < 0 {
			return w + copy(b[w:], b[r:]) // shift the rest forward, inside b
		}
		w += copy(b[w:], b[r:n])
		r = n
	}
}
