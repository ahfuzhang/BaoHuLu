package jsonscan

import (
	"encoding/binary"
	"math"
	"strconv"
	"unsafe"
)

// The helpers below decode the value at the cursor into one field; the generated code calls
// one of them per member. The accepted values are listed in the package comment.
//
// Each helper starts with a fast path for the forms ToJSON writes. A fast path takes a value
// only when it is certainly valid and its result is exact (no leading zero, the number ends
// there, the value fits the field); anything else, valid or not, goes to the slow path, which
// checks the full grammar and parses with strconv (correct rounding, range errors).

type signed interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~int
}

type unsigned interface {
	~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uint
}

type float interface {
	~float32 | ~float64
}

// numChar marks the bytes that can continue a number token; a fast path that stops on one
// of them leaves the number to the slow path.
var numChar = [256]bool{'0': true, '1': true, '2': true, '3': true, '4': true, '5': true, '6': true, '7': true,
	'8': true, '9': true, '.': true, '-': true, '+': true, 'e': true, 'E': true}

// Int decodes a signed integer field (int32/int64/sint*/sfixed*, enums).
func Int[T signed](d *Decoder, p *T) {
	b := d.buf
	pos := d.pos
	if i := pos; i < len(b) {
		neg := b[i] == '-'
		if neg {
			i++
		}
		start := i
		var v uint64
		for i < len(b) {
			c := b[i] - '0'
			if c > 9 {
				break
			}
			v = v*10 + uint64(c)
			i++
		}
		// 1..18 digits cannot overflow int64; a leading zero is left to the slow path.
		if n := i - start; n > 0 && n <= 18 && (b[start] != '0' || n == 1) && (i >= len(b) || !numChar[b[i]]) {
			x := int64(v)
			if neg {
				x = -x
			}
			if int64(T(x)) != x {
				d.failAt(pos, ErrRange)
				return
			}
			*p = T(x)
			d.pos = i
			return
		}
	}
	if x, ok := d.intSlow(unsafe.Sizeof(*p) == 8); ok {
		if int64(T(x)) != x {
			d.failAt(pos, ErrRange)
			return
		}
		*p = T(x)
	}
}

// Uint decodes an unsigned integer field (uint32/uint64/fixed*).
func Uint[T unsigned](d *Decoder, p *T) {
	b := d.buf
	pos := d.pos
	i := pos
	var v uint64
	for i < len(b) {
		c := b[i] - '0'
		if c > 9 {
			break
		}
		v = v*10 + uint64(c)
		i++
	}
	// 1..19 digits cannot overflow uint64; a leading zero is left to the slow path.
	if n := i - pos; n > 0 && n <= 19 && (b[pos] != '0' || n == 1) && (i >= len(b) || !numChar[b[i]]) {
		if uint64(T(v)) != v {
			d.failAt(pos, ErrRange)
			return
		}
		*p = T(v)
		d.pos = i
		return
	}
	if x, ok := d.uintSlow(unsafe.Sizeof(*p) == 8); ok {
		if uint64(T(x)) != x {
			d.failAt(pos, ErrRange)
			return
		}
		*p = T(x)
	}
}

var pow10 = [...]float64{1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11,
	1e12, 1e13, 1e14, 1e15}

var pow10f32 = [...]float32{1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10}

// Float decodes a float/double field.
//
// Fast path: a plain decimal (no exponent, no leading zero) whose digits form a mantissa m
// and a fraction length k such that m and 10^k are both exact in the field type: m < 2^53
// and k <= 15 for float64 (at most 15 digits), m < 2^24 and k <= 10 for float32. Then m/10^k
// is a single correctly rounded IEEE division, the same value strconv.ParseFloat returns.
func Float[T float](d *Decoder, p *T) {
	b := d.buf
	i := d.pos
	if i < len(b) {
		neg := b[i] == '-'
		if neg {
			i++
		}
		start := i
		var m uint64
		for i < len(b) {
			c := b[i] - '0'
			if c > 9 {
				break
			}
			m = m*10 + uint64(c)
			i++
		}
		digits := i - start
		if digits > 1 && b[start] == '0' {
			digits = 0 // a leading zero: the slow path reports it
		}
		frac := 0
		if i < len(b) && b[i] == '.' {
			i++
			fs := i
			for i < len(b) {
				c := b[i] - '0'
				if c > 9 {
					break
				}
				m = m*10 + uint64(c)
				i++
			}
			frac = i - fs
			if frac == 0 {
				digits = 0 // "1.": the slow path reports it
			}
		}
		if digits > 0 && digits+frac <= 15 && (i >= len(b) || !numChar[b[i]]) {
			if unsafe.Sizeof(*p) == 4 {
				if m < 1<<24 && frac <= 10 {
					f := float32(m)
					if frac > 0 {
						f /= pow10f32[frac]
					}
					if neg {
						f = -f
					}
					*p = T(f)
					d.pos = i
					return
				}
			} else {
				f := float64(m)
				if frac > 0 {
					f /= pow10[frac]
				}
				if neg {
					f = -f
				}
				*p = T(f)
				d.pos = i
				return
			}
		}
	}
	bitSize := 64
	if unsafe.Sizeof(*p) == 4 {
		bitSize = 32
	}
	if f, ok := d.floatSlow(bitSize); ok {
		*p = T(f) // exact: f was rounded to bitSize bits
	}
}

// The first four bytes of each literal, read as a little-endian uint32.
const (
	wordTrue = uint32('t') | uint32('r')<<8 | uint32('u')<<16 | uint32('e')<<24 // "true"
	wordFals = uint32('f') | uint32('a')<<8 | uint32('l')<<16 | uint32('s')<<24 // "fals", then 'e'
	wordNull = uint32('n') | uint32('u')<<8 | uint32('l')<<16 | uint32('l')<<24 // "null"
)

// Bool decodes a bool field.
//
// One 4-byte load is compared with the three literals (false needs one more byte). This is
// faster than three string compares (rest[:4] == "true" ...), which load the bytes again for
// each literal. binary.LittleEndian fixes the byte order, so the words mean the same bytes on
// every platform; on little-endian machines it is a single load.
func Bool[T ~bool](d *Decoder, p *T) {
	rest := d.buf[d.pos:]
	if len(rest) >= 4 {
		switch binary.LittleEndian.Uint32(rest) {
		case wordTrue:
			*p = true
			d.pos += 4
			return
		case wordFals:
			if len(rest) >= 5 && rest[4] == 'e' {
				*p = false
				d.pos += 5
				return
			}
		case wordNull:
			d.pos += 4 // null keeps the field unchanged
			return
		}
	}
	if len(rest) == 0 {
		d.fail(ErrEOF)
		return
	}
	d.fail(ErrType)
}

// textKind is what numberText found at the cursor.
type textKind uint8

const (
	textNone   textKind = iota // null (the field keeps its value), or an error already recorded
	textNumber                 // an RFC 8259 number
	textExt                    // NaN, +Inf or -Inf
	textString                 // the unescaped body of a JSON string, not yet checked as a number
)

// numberText returns the text of the number at the cursor and moves past it. A JSON string
// is taken only when quoted is true; its body is returned unescaped and unchecked.
func (d *Decoder) numberText(quoted bool) (string, textKind) {
	b := d.buf
	i := d.pos
	if i >= len(b) {
		d.fail(ErrEOF)
		return "", textNone
	}
	switch b[i] {
	case 'n':
		if d.hasPrefix("null") {
			d.pos += 4
			return "", textNone
		}
		d.fail(ErrSyntax)
		return "", textNone
	case '"':
		if !quoted {
			d.fail(ErrType)
			return "", textNone
		}
		end, escaped, err := scanString(b, i+1)
		if err != nil {
			d.failAt(end, err)
			return "", textNone
		}
		d.pos = end + 1
		body := b[i+1 : end]
		if escaped {
			body = unescape(body)
		}
		return b2s(body), textString
	case '{', '[', 't', 'f':
		d.fail(ErrType)
		return "", textNone
	}
	if n := extLen(b, i); n > 0 {
		d.pos = i + n
		return b2s(b[i : i+n]), textExt
	}
	end, ok := scanNumber(b, i)
	if !ok {
		d.failNumber(end)
		return "", textNone
	}
	d.pos = end
	return b2s(b[i:end]), textNumber
}

//go:noinline
func (d *Decoder) intSlow(quoted bool) (int64, bool) {
	start := d.pos
	s, kind := d.numberText(quoted)
	if kind == textNone {
		return 0, false
	}
	if kind == textExt || !isInteger(s, true) {
		d.failAt(start, ErrType)
		return 0, false
	}
	x, err := strconv.ParseInt(s, 10, 64) // the syntax is checked: an error is a range error
	if err != nil {
		d.failAt(start, ErrRange)
		return 0, false
	}
	return x, true
}

//go:noinline
func (d *Decoder) uintSlow(quoted bool) (uint64, bool) {
	start := d.pos
	s, kind := d.numberText(quoted)
	if kind == textNone {
		return 0, false
	}
	if kind == textExt || !isInteger(s, false) {
		if kind != textExt && isInteger(s, true) {
			d.failAt(start, ErrRange) // negative
		} else {
			d.failAt(start, ErrType)
		}
		return 0, false
	}
	x, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		d.failAt(start, ErrRange)
		return 0, false
	}
	return x, true
}

//go:noinline
func (d *Decoder) floatSlow(bitSize int) (float64, bool) {
	start := d.pos
	s, kind := d.numberText(true)
	switch kind {
	case textNone:
		return 0, false
	case textExt:
		switch s {
		case "NaN":
			return math.NaN(), true
		case "+Inf":
			return math.Inf(1), true
		}
		return math.Inf(-1), true
	case textString:
		switch s {
		case "NaN":
			return math.NaN(), true
		case "Infinity":
			return math.Inf(1), true
		case "-Infinity":
			return math.Inf(-1), true
		}
		if !isNumber(s) {
			d.failAt(start, ErrType)
			return 0, false
		}
	}
	// The syntax is checked: an error means the number overflows the type.
	f, err := strconv.ParseFloat(s, bitSize)
	if err != nil {
		d.failAt(start, ErrRange)
		return 0, false
	}
	return f, true
}
