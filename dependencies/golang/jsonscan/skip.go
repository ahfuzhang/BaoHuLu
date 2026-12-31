package jsonscan

// A member the message does not know is skipped with the full grammar: its strings, numbers,
// literals and the structure of its objects and arrays are checked exactly as if it were
// decoded, so an invalid document is rejected wherever the error is.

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
		end, _, err := scanString(b, i+1)
		if err != nil {
			d.failAt(end, err)
			return
		}
		d.pos = end + 1
	case 't':
		d.literal("true")
	case 'f':
		d.literal("false")
	case 'n':
		d.literal("null")
	default:
		if n := extLen(b, i); n > 0 {
			d.pos = i + n
			return
		}
		end, ok := scanNumber(b, i)
		if !ok {
			d.failNumber(end)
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
		end, _, err := scanString(b, d.pos+1)
		if err != nil {
			d.failAt(end, err)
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
	return hasPrefixAt(d.buf, d.pos, s)
}

func hasPrefixAt(b []byte, i int, s string) bool {
	return i+len(s) <= len(b) && b2s(b[i:i+len(s)]) == s
}

func isDigit(c byte) bool { return c-'0' <= 9 }

// scanNumber returns the end of the RFC 8259 number that starts at b[i]:
// -?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?. When the grammar needs a byte that is not
// there, ok is false and end is the offset of the bad byte (len(b) when the input ends).
// Bytes after a complete number are left to the caller, which requires a separator.
func scanNumber(b []byte, i int) (end int, ok bool) {
	if i < len(b) && b[i] == '-' {
		i++
	}
	if i >= len(b) {
		return i, false
	}
	switch c := b[i]; {
	case c == '0':
		i++
	case c >= '1' && c <= '9':
		i++
		for i < len(b) && isDigit(b[i]) {
			i++
		}
	default:
		return i, false
	}
	if i < len(b) && b[i] == '.' {
		i++
		if i >= len(b) || !isDigit(b[i]) {
			return i, false
		}
		for i < len(b) && isDigit(b[i]) {
			i++
		}
	}
	if i < len(b) && b[i]|0x20 == 'e' {
		i++
		if i < len(b) && (b[i] == '+' || b[i] == '-') {
			i++
		}
		if i >= len(b) || !isDigit(b[i]) {
			return i, false
		}
		for i < len(b) && isDigit(b[i]) {
			i++
		}
	}
	return i, true
}

// isNumber reports whether s is exactly one RFC 8259 number.
func isNumber(s string) bool {
	end, ok := scanNumber(s2b(s), 0)
	return ok && end == len(s)
}

// isInteger reports whether s is exactly -?(0|[1-9][0-9]*), without the sign when signed
// is false.
func isInteger(s string, signed bool) bool {
	if signed && len(s) > 0 && s[0] == '-' {
		s = s[1:]
	}
	if len(s) == 0 || s[0] == '0' && len(s) > 1 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return false
		}
	}
	return true
}

// extLen returns the length of the extension token at b[i] (NaN, +Inf or -Inf, the spellings
// strconv.AppendFloat writes), or 0.
func extLen(b []byte, i int) int {
	switch {
	case hasPrefixAt(b, i, "NaN"):
		return 3
	case hasPrefixAt(b, i, "+Inf"), hasPrefixAt(b, i, "-Inf"):
		return 4
	}
	return 0
}
