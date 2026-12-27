// Package jsonscan is the single-pass JSON reader behind the FromJSON method that BaoHuLu
// generates for value-type messages (messages whose fields are all numbers, bools or enums).
//
// There is no parse tree: the generated code walks the input once with a byte cursor and
// writes each value straight into its field through a generic helper (one call per field).
//
// Errors are sticky: the first failure is recorded and the cursor jumps to the end of the
// input, so the member loop ends by itself and the caller checks the error once.
//
// The accepted input is the same as the fastjson based decoder used by the other generated
// messages: the same number grammar (including bare NaN/Inf, which ToJSON emits), the same
// rules for quoted numbers, null keeps the field unchanged, unknown members are skipped but
// still checked, and nesting is limited to MaxDepth.
package jsonscan

import (
	"errors"
	"fmt"
	"math/bits"
	"unsafe"
)

var (
	ErrSyntax = errors.New("jsonscan: syntax error")
	ErrEOF    = errors.New("jsonscan: unexpected end of JSON input")
	ErrType   = errors.New("jsonscan: unexpected value type")
	ErrDepth  = errors.New("jsonscan: nesting too deep")
)

// MaxDepth is the maximum nesting depth of a JSON value (the top-level value has depth 1),
// the same limit as fastjson.MaxDepth.
const MaxDepth = 300

// Error is the error returned for invalid input: the cause and the byte offset where it was found.
type Error struct {
	Offset int
	Err    error
}

func (e *Error) Error() string { return fmt.Sprintf("%v at offset %d", e.Err, e.Offset) }

func (e *Error) Unwrap() error { return e.Err }

// Decoder is the cursor over one JSON document. It is meant to live on the stack of the
// generated FromJSON method.
type Decoder struct {
	buf   []byte
	pos   int
	depth int // nesting depth of the innermost open object
	err   error
}

// Reset prepares d to read b from the beginning.
func (d *Decoder) Reset(b []byte) {
	d.buf = b
	d.pos = 0
	d.depth = 0
	d.err = nil
}

// Err returns the first error found so far.
func (d *Decoder) Err() error { return d.err }

// Done returns the first error, or checks that only whitespace follows the top-level value.
func (d *Decoder) Done() error {
	if d.err != nil {
		return d.err
	}
	d.skipWS()
	if d.pos != len(d.buf) {
		d.fail(ErrSyntax)
	}
	return d.err
}

// fail records err (the first one wins) and moves the cursor to the end of the input.
//
//go:noinline
func (d *Decoder) fail(err error) {
	if d.err == nil {
		d.err = &Error{Offset: d.pos, Err: err}
	}
	d.pos = len(d.buf)
}

// failAt is fail with the error offset set to i (callers that keep the cursor in a local).
func (d *Decoder) failAt(i int, err error) {
	d.pos = i
	d.fail(err)
}

func isWS(c byte) bool { return c == ' ' || c == '\n' || c == '\r' || c == '\t' }

// skipWS: the fast path is a single compare (compact JSON has no whitespace).
func (d *Decoder) skipWS() {
	if d.pos < len(d.buf) && d.buf[d.pos] > ' ' {
		return
	}
	d.skipWSSlow()
}

//go:noinline
func (d *Decoder) skipWSSlow() {
	i := d.pos
	for i < len(d.buf) && isWS(d.buf[i]) {
		i++
	}
	d.pos = i
}

// load64 reads 8 bytes at b[i:]; the caller guarantees i+8 <= len(b).
func load64(b []byte, i int) uint64 {
	return *(*uint64)(unsafe.Add(unsafe.Pointer(unsafe.SliceData(b)), i))
}

const (
	lo8 = 0x0101010101010101
	hi8 = 0x8080808080808080
)

// zeroBytes sets the high bit of the bytes of v that are zero. Only the lowest flagged byte
// is exact (a borrow may flag bytes above it), and that is the only one used.
func zeroBytes(v uint64) uint64 { return (v - lo8) &^ v & hi8 }

// tz8 is the index of the lowest byte flagged in m.
func tz8(m uint64) int { return bits.TrailingZeros64(m) >> 3 }

// scanString returns the index of the closing quote of the string whose body starts at i,
// and whether the body contains a backslash. ok is false when the input ends first.
// SWAR: 8 bytes per step.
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
		i += 2 // the backslash and the escaped byte
	}
}
