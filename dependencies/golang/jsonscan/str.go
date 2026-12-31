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
	return unescapeTo(make([]byte, 0, len(s)), s)
}

// unescapeTo appends the decoded value of a string body that scanString accepted to out.
// A surrogate pair becomes one code point; a lone surrogate becomes U+FFFD, as in
// encoding/json. The value is never longer than the body.
func unescapeTo(out, s []byte) []byte {
	for i := 0; i < len(s); {
		c := s[i]
		if c != '\\' {
			out = append(out, c)
			i++
			continue
		}
		switch s[i+1] {
		case 'b':
			out = append(out, '\b')
		case 'f':
			out = append(out, '\f')
		case 'n':
			out = append(out, '\n')
		case 'r':
			out = append(out, '\r')
		case 't':
			out = append(out, '\t')
		case 'u':
			r := hex4(s[i+2:])
			i += 6
			if utf16.IsSurrogate(r) {
				r2 := utf8.RuneError
				if i+6 <= len(s) && s[i] == '\\' && s[i+1] == 'u' {
					r2 = utf16.DecodeRune(r, hex4(s[i+2:]))
				}
				if r2 != utf8.RuneError {
					i += 6 // the low half of the pair
				}
				r = r2
			}
			out = utf8.AppendRune(out, r)
			continue
		default: // '"', '\\', '/'
			out = append(out, s[i+1])
		}
		i += 2
	}
	return out
}
