// Package jsonscan is a PROTOTYPE single-pass JSON reader for BaoHuLu generated code.
//
// No AST: the generated decoder walks the input once with a byte cursor and writes each
// value straight into its field through a generic helper (one call per field).
// Errors are sticky: a failing helper records the error and moves the cursor to the end
// of the input, so the member loop terminates on its own and the caller checks d.Err() once.
package jsonscan

import (
	"errors"
	"math/bits"
	"unsafe"
)

var (
	ErrSyntax   = errors.New("jsonscan: syntax error")
	ErrEOF      = errors.New("jsonscan: unexpected end of JSON input")
	ErrType     = errors.New("jsonscan: unexpected value type")
	ErrOverflow = errors.New("jsonscan: number out of range")
	ErrDepth    = errors.New("jsonscan: nesting too deep")
)

type Decoder struct {
	buf []byte
	pos int
	err error
}

func (d *Decoder) Reset(b []byte) {
	d.buf = b
	d.pos = 0
	d.err = nil
}

func (d *Decoder) Err() error { return d.err }

// Done checks that only whitespace remains after the top-level value.
func (d *Decoder) Done() error {
	if d.err != nil {
		return d.err
	}
	d.skipWS()
	if d.pos != len(d.buf) {
		return ErrSyntax
	}
	return nil
}

//go:noinline
func (d *Decoder) fail(err error) {
	if d.err == nil {
		d.err = err
	}
	d.pos = len(d.buf)
}

func isWS(c byte) bool { return c == ' ' || c == '\n' || c == '\r' || c == '\t' }

// skipWS: fast path is a single compare (compact JSON has no whitespace).
func (d *Decoder) skipWS() {
	if d.pos < len(d.buf) && d.buf[d.pos] > ' ' {
		return
	}
	d.skipWSSlow()
}

func (d *Decoder) skipWSSlow() {
	i := d.pos
	for i < len(d.buf) && isWS(d.buf[i]) {
		i++
	}
	d.pos = i
}

func load64(b []byte, i int) uint64 {
	return *(*uint64)(unsafe.Pointer(uintptr(unsafe.Pointer(unsafe.SliceData(b))) + uintptr(i)))
}

const (
	lo8 = 0x0101010101010101
	hi8 = 0x8080808080808080
)

// zeroBytes has the high bit set in every byte of v that is zero (exact, no false positives
// below the first match, which is all we use).
func zeroBytes(v uint64) uint64 { return (v - lo8) &^ v & hi8 }

// scanString returns the index of the closing quote of a string whose body starts at i,
// and whether a backslash was seen. SWAR: 8 bytes per step.
func scanString(b []byte, i int) (end int, escaped bool, ok bool) {
	for {
		for i+8 <= len(b) {
			v := load64(b, i)
			m := zeroBytes(v^(lo8*'"')) | zeroBytes(v^(lo8*'\\'))
			if m == 0 {
				i += 8
				continue
			}
			i += tz8(m)
			break
		}
		for i < len(b) && b[i] != '"' && b[i] != '\\' {
			i++
		}
		if i >= len(b) {
			return i, escaped, false
		}
		if b[i] == '"' {
			return i, escaped, true
		}
		escaped = true
		i += 2 // skip the backslash and the escaped byte
	}
}

// tz8 is the index of the lowest byte flagged in m.
func tz8(m uint64) int { return bits.TrailingZeros64(m) >> 3 }
