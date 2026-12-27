package jsonscan

import (
	"math"
	"unsafe"

	"github.com/ahfuzhang/BaoHuLu/dependencies/golang/fastfloat"
)

type Signed interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~int
}

type Unsigned interface {
	~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uint
}

type Float interface {
	~float32 | ~float64
}

// Int decodes a JSON integer (or a quoted integer, or null = keep) into *p.
// Fast path: digits are accumulated while scanning (single pass).
func Int[T Signed](d *Decoder, p *T) {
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
		n := i - start
		if n > 0 && n <= 18 && (i >= len(b) || !isFracOrExp(b[i])) && (b[start] != '0' || n == 1) {
			x := int64(v)
			if neg {
				x = -x
			}
			if int64(T(x)) == x {
				*p = T(x)
				d.pos = i
				return
			}
		}
	}
	if x, ok := d.intSlow(); ok {
		if int64(T(x)) != x {
			d.fail(ErrOverflow)
			return
		}
		*p = T(x)
	}
}

// Uint decodes a JSON unsigned integer into *p.
func Uint[T Unsigned](d *Decoder, p *T) {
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
	n := i - start
	if n > 0 && n <= 19 && (i >= len(b) || !isFracOrExp(b[i])) && (b[start] != '0' || n == 1) {
		if uint64(T(v)) == v {
			*p = T(v)
			d.pos = i
			return
		}
	}
	if x, ok := d.uintSlow(); ok {
		if uint64(T(x)) != x {
			d.fail(ErrOverflow)
			return
		}
		*p = T(x)
	}
}

var pow10 = [...]float64{1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11,
	1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18, 1e19, 1e20, 1e21, 1e22}

// FloatField decodes a JSON number (or quoted number / NaN / Infinity, or null = keep).
// Fast path (Clinger): at most 15 significant digits and no exponent -> mantissa/10^frac is exact.
func FloatField[T Float](d *Decoder, p *T) {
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
		intDigits := i - start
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
				intDigits = 0 // "1." is invalid -> slow path reports it
			}
		}
		if intDigits > 0 && intDigits+frac <= 15 && (i >= len(b) || (b[i]|0x20) != 'e') && (b[start] != '0' || intDigits == 1) {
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

// Bool decodes true/false (null = keep).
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
	d.fail(ErrType)
}

func isFracOrExp(c byte) bool { return c == '.' || c|0x20 == 'e' }

// numberToken returns the raw number text at the cursor: a bare number, or the body of a
// quoted string. ok=false with no error means null (keep the zero value).
func (d *Decoder) numberToken() (string, bool) {
	b := d.buf
	i := d.pos
	if i >= len(b) {
		d.fail(ErrEOF)
		return "", false
	}
	switch c := b[i]; {
	case c == 'n':
		d.literal("null")
		return "", false
	case c == '"':
		end, esc, ok := scanString(b, i+1)
		if !ok || esc {
			d.fail(ErrSyntax)
			return "", false
		}
		d.pos = end + 1
		return unsafe.String(unsafe.SliceData(b[i+1:]), end-i-1), true
	case c == '-' || (c >= '0' && c <= '9') || c == 'N' || c == 'I':
		j := i + 1
		for j < len(b) && (isNumChar(b[j]) || (b[j] >= 'a' && b[j] <= 'z') || (b[j] >= 'A' && b[j] <= 'Z')) {
			j++
		}
		d.pos = j
		return unsafe.String(unsafe.SliceData(b[i:]), j-i), true
	}
	d.fail(ErrType)
	return "", false
}

//go:noinline
func (d *Decoder) intSlow() (int64, bool) {
	s, ok := d.numberToken()
	if !ok {
		return 0, false
	}
	x, err := fastfloat.ParseInt64(s)
	if err != nil {
		d.fail(err)
		return 0, false
	}
	return x, true
}

//go:noinline
func (d *Decoder) uintSlow() (uint64, bool) {
	s, ok := d.numberToken()
	if !ok {
		return 0, false
	}
	x, err := fastfloat.ParseUint64(s)
	if err != nil {
		d.fail(err)
		return 0, false
	}
	return x, true
}

//go:noinline
func (d *Decoder) floatSlow() (float64, bool) {
	s, ok := d.numberToken()
	if !ok {
		return 0, false
	}
	switch s {
	case "NaN":
		return math.NaN(), true
	case "Infinity":
		return math.Inf(1), true
	case "-Infinity":
		return math.Inf(-1), true
	}
	f, err := fastfloat.Parse(s)
	if err != nil {
		d.fail(err)
		return 0, false
	}
	return f, true
}
