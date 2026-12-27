package jsonscan

import "unsafe"

// Skipping follows the grammar of the fastjson parser, so a document is accepted by the
// generated FromJSON exactly when the fastjson based decoder would accept it: objects and
// arrays are checked for structure, strings are scanned up to the closing quote (escapes
// are not validated), numbers are a run of number characters or inf/nan.

// skipValue skips the value at the cursor (no leading whitespace); depth is its nesting
// depth (the top-level value has depth 1).
func (d *Decoder) skipValue(depth int) {
	if depth > MaxDepth {
		d.fail(ErrDepth)
		return
	}
	b := d.buf
	i := d.pos
	if i >= len(b) {
		d.fail(ErrEOF)
		return
	}
	switch b[i] {
	case '{':
		d.skipObject(depth)
	case '[':
		d.skipArray(depth)
	case '"':
		end, _, ok := scanString(b, i+1)
		if !ok {
			d.failAt(end, ErrEOF)
			return
		}
		d.pos = end + 1
	case 't':
		d.literal("true")
	case 'f':
		d.literal("false")
	case 'n':
		if !d.hasPrefix("null") && d.hasPrefixFold("nan") {
			d.pos += 3
			return
		}
		d.literal("null")
	default:
		end, ok := numberEnd(b, i)
		if !ok {
			d.fail(ErrSyntax)
			return
		}
		d.pos = end
	}
}

// skipObject skips the object at the cursor; depth is the depth of the object itself.
func (d *Decoder) skipObject(depth int) {
	b := d.buf
	d.pos++ // '{'
	d.skipWS()
	if d.pos < len(b) && b[d.pos] == '}' {
		d.pos++
		return
	}
	for {
		d.skipWS()
		if d.pos >= len(b) {
			d.fail(ErrEOF)
			return
		}
		if b[d.pos] != '"' {
			d.fail(ErrSyntax)
			return
		}
		end, _, ok := scanString(b, d.pos+1)
		if !ok {
			d.failAt(end, ErrEOF)
			return
		}
		d.pos = end + 1
		d.skipWS()
		if d.pos >= len(b) || b[d.pos] != ':' {
			d.fail(ErrSyntax)
			return
		}
		d.pos++
		d.skipWS()
		d.skipValue(depth + 1)
		d.skipWS()
		if d.pos >= len(b) {
			d.fail(ErrEOF) // also reached after an error: fail keeps the first one
			return
		}
		switch b[d.pos] {
		case ',':
			d.pos++
		case '}':
			d.pos++
			return
		default:
			d.fail(ErrSyntax)
			return
		}
	}
}

// skipArray skips the array at the cursor; depth is the depth of the array itself.
func (d *Decoder) skipArray(depth int) {
	b := d.buf
	d.pos++ // '['
	d.skipWS()
	if d.pos < len(b) && b[d.pos] == ']' {
		d.pos++
		return
	}
	for {
		d.skipWS()
		d.skipValue(depth + 1)
		d.skipWS()
		if d.pos >= len(b) {
			d.fail(ErrEOF)
			return
		}
		switch b[d.pos] {
		case ',':
			d.pos++
		case ']':
			d.pos++
			return
		default:
			d.fail(ErrSyntax)
			return
		}
	}
}

// literal consumes s (true/false/null) at the cursor.
func (d *Decoder) literal(s string) {
	if d.hasPrefix(s) {
		d.pos += len(s)
		return
	}
	d.fail(ErrSyntax)
}

func (d *Decoder) hasPrefix(s string) bool {
	return d.pos+len(s) <= len(d.buf) && unsafe.String(unsafe.SliceData(d.buf[d.pos:]), len(s)) == s
}

// hasPrefixFold is hasPrefix ignoring ASCII case; s is lower case letters.
func (d *Decoder) hasPrefixFold(s string) bool {
	if d.pos+len(s) > len(d.buf) {
		return false
	}
	for j := 0; j < len(s); j++ {
		if d.buf[d.pos+j]|0x20 != s[j] {
			return false
		}
	}
	return true
}

var numChar = [256]bool{'0': true, '1': true, '2': true, '3': true, '4': true, '5': true, '6': true, '7': true,
	'8': true, '9': true, '.': true, '-': true, '+': true, 'e': true, 'E': true}

// numberEnd returns the end of the number token at b[i], the token fastjson takes: a run of
// number characters, or "inf"/"nan" (any case) alone or after one sign.
func numberEnd(b []byte, i int) (int, bool) {
	j := i
	for j < len(b) && numChar[b[j]] {
		j++
	}
	if j < len(b) && (j == i || j == i+1 && (b[i] == '-' || b[i] == '+')) {
		if j+3 <= len(b) {
			c0, c1, c2 := b[j]|0x20, b[j+1]|0x20, b[j+2]|0x20
			if c0 == 'i' && c1 == 'n' && c2 == 'f' || c0 == 'n' && c1 == 'a' && c2 == 'n' {
				return j + 3, true
			}
		}
		return j, false
	}
	return j, true
}
