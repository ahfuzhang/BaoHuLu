package jsonscan

import (
	"unsafe"

	"github.com/ahfuzhang/BaoHuLu/dependencies/golang/fastfloat"
)

// The helpers below decode the value at the cursor into one field; the generated code calls
// one of them per member. They follow the fastjson based decoder exactly:
//   - null keeps the field unchanged;
//   - a number is the fastjson number token parsed by fastfloat, then converted to the field
//     type (a 32-bit field keeps the low bits, as the fastjson path does);
//   - a quoted number is accepted for 64-bit integers and for floats, not for 32-bit integers
//     and enums;
//   - anything else is an error.
// The fast paths handle the forms ToJSON writes, giving bit-identical results; everything
// else goes through the same fastfloat functions as the fastjson path.

type signed interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~int
}

type unsigned interface {
	~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uint
}

type float interface {
	~float32 | ~float64
}

// Int decodes a signed integer field (int32/int64/sint*/sfixed*, enums).
func Int[T signed](d *Decoder, p *T) {
	b := d.buf
	i := d.pos
	if i < len(b) {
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
		if n := i - start; n > 0 && n <= 18 && (i >= len(b) || !numChar[b[i]]) {
			x := int64(v)
			if neg {
				x = -x
			}
			*p = T(x)
			d.pos = i
			return
		}
	}
	if x, ok := d.intSlow(unsafe.Sizeof(*p) == 8); ok {
		*p = T(x)
	}
}

// Uint decodes an unsigned integer field (uint32/uint64/fixed*).
func Uint[T unsigned](d *Decoder, p *T) {
	b := d.buf
	i := d.pos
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
	if n := i - start; n > 0 && n <= 19 && (i >= len(b) || !numChar[b[i]]) {
		*p = T(v)
		d.pos = i
		return
	}
	if x, ok := d.uintSlow(unsafe.Sizeof(*p) == 8); ok {
		*p = T(x)
	}
}

var pow10 = [...]float64{1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11,
	1e12, 1e13, 1e14, 1e15}

// Float decodes a float/double field. Fast path: at most 15 digits and no exponent, where
// mantissa/10^frac is exact and equal to what fastfloat.Parse computes.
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
				digits = 0 // "1." goes to the slow path
			}
		}
		if digits > 0 && digits+frac <= 15 && (i >= len(b) || !numChar[b[i]]) {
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
	if f, ok := d.floatSlow(); ok {
		*p = T(f)
	}
}

// Bool decodes a bool field.
func Bool[T ~bool](d *Decoder, p *T) {
	b := d.buf
	i := d.pos
	if i+4 <= len(b) {
		w := *(*uint32)(unsafe.Pointer(&b[i]))
		if w == 't'|'r'<<8|'u'<<16|'e'<<24 {
			*p = true
			d.pos = i + 4
			return
		}
		if w == 'f'|'a'<<8|'l'<<16|'s'<<24 && i+5 <= len(b) && b[i+4] == 'e' {
			*p = false
			d.pos = i + 5
			return
		}
		if w == 'n'|'u'<<8|'l'<<16|'l'<<24 {
			d.pos = i + 4
			return
		}
	}
	if i >= len(b) {
		d.fail(ErrEOF)
		return
	}
	d.fail(ErrType)
}

// numberText returns the number at the cursor and moves past it: the fastjson number token,
// or the (unescaped) body of a string when quoted is true. ok is false for null (no error)
// and on error.
func (d *Decoder) numberText(quoted bool) (string, bool) {
	b := d.buf
	i := d.pos
	if i >= len(b) {
		d.fail(ErrEOF)
		return "", false
	}
	switch b[i] {
	case 'n':
		if d.hasPrefix("null") {
			d.pos += 4
			return "", false
		}
		if d.hasPrefixFold("nan") {
			d.pos += 3
			return unsafe.String(&b[i], 3), true
		}
		d.fail(ErrSyntax)
		return "", false
	case '"':
		if !quoted {
			d.fail(ErrType)
			return "", false
		}
		end, escaped, ok := scanString(b, i+1)
		if !ok {
			d.failAt(end, ErrEOF)
			return "", false
		}
		d.pos = end + 1
		if escaped {
			return unescapeASCII(b[i+1 : end])
		}
		return unsafe.String(unsafe.SliceData(b[i+1:]), end-i-1), true
	case '{', '[', 't', 'f':
		d.fail(ErrType)
		return "", false
	}
	end, ok := numberEnd(b, i)
	if !ok {
		d.failAt(end, ErrSyntax)
		return "", false
	}
	d.pos = end
	return unsafe.String(&b[i], end-i), true
}

// unescapeASCII decodes the \uXXXX escapes of a quoted number (fastjson unescapes the string
// before parsing it). Any other escape, or one that is not ASCII, cannot leave a valid
// number on the fastjson path either: the text is then returned as is and the parse fails.
//
//go:noinline
func unescapeASCII(s []byte) (string, bool) {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != '\\' {
			out = append(out, c)
			continue
		}
		// The scanner never ends a string body on a backslash, so s[i+1] exists.
		if s[i+1] != 'u' || i+6 > len(s) {
			return string(s), true
		}
		v := 0
		for _, h := range s[i+2 : i+6] {
			switch {
			case h >= '0' && h <= '9':
				v = v<<4 | int(h-'0')
			case h|0x20 >= 'a' && h|0x20 <= 'f':
				v = v<<4 | int(h|0x20-'a'+10)
			default:
				return string(s), true
			}
		}
		if v >= 0x80 {
			return string(s), true
		}
		out = append(out, byte(v))
		i += 5
	}
	return string(out), true
}

//go:noinline
func (d *Decoder) intSlow(quoted bool) (int64, bool) {
	start := d.pos
	s, ok := d.numberText(quoted)
	if !ok {
		return 0, false
	}
	x, err := fastfloat.ParseInt64(s)
	if err != nil {
		d.failAt(start, err)
		return 0, false
	}
	return x, true
}

//go:noinline
func (d *Decoder) uintSlow(quoted bool) (uint64, bool) {
	start := d.pos
	s, ok := d.numberText(quoted)
	if !ok {
		return 0, false
	}
	x, err := fastfloat.ParseUint64(s)
	if err != nil {
		d.failAt(start, err)
		return 0, false
	}
	return x, true
}

//go:noinline
func (d *Decoder) floatSlow() (float64, bool) {
	start := d.pos
	s, ok := d.numberText(true)
	if !ok {
		return 0, false
	}
	f, err := fastfloat.Parse(s)
	if err != nil {
		d.failAt(start, err)
		return 0, false
	}
	return f, true
}
