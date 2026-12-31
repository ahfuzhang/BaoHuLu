// Package jsonscan is the single-pass JSON reader behind the FromJSON method that BaoHuLu
// generates for value-type messages (messages whose fields are all numbers, bools or enums).
//
// There is no parse tree: the generated code walks the input once with a byte cursor and
// writes each value straight into its field through a generic helper (one call per field).
//
// Errors are sticky: the first failure is recorded and the cursor jumps to the end of the
// input, so the member loop ends by itself and the caller checks the error once.
//
// # Accepted input
//
// Validation is never traded for speed: a fast path only takes input that the full grammar
// accepts and leaves everything else to the checked path, and every byte of the document is
// checked, the members the message does not know included (they are skipped, not ignored).
//
//   - The document is one JSON object (RFC 8259), with optional whitespace (space, tab, LF,
//     CR) around it. Nesting is limited to MaxDepth.
//   - Strings: no raw byte below 0x20, only the escapes \" \\ \/ \b \f \n \r \t and \uXXXX,
//     and valid UTF-8. An escaped member name is unescaped before it is matched.
//   - Numbers: exactly -?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)? (no leading zero, no '+',
//     no "1." or ".5").
//   - One extension: the bare tokens NaN, +Inf and -Inf, which ToJSON writes for non-finite
//     floats (strconv.AppendFloat), are numbers. No other spelling is accepted.
//
// Field values:
//   - null keeps the field unchanged.
//   - Integer fields take an integer (no fraction or exponent) that fits the field type; a
//     value out of range is an error, never truncated. 64-bit integer fields also take the
//     integer as a JSON string (protobuf JSON mapping); 32-bit integers and enums do not.
//   - Float fields take a number, or a JSON string that holds a number, "NaN", "Infinity" or
//     "-Infinity" (protobuf JSON mapping), and the extension tokens. The value is rounded
//     correctly to the field type; a finite number too large for the type is an error.
//   - Bool fields take true or false.
//
// Duplicate member names are valid JSON (RFC 8259 only says they should be unique) and are
// accepted: the last one wins.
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
	ErrType   = errors.New("jsonscan: value does not match the field type")
	ErrRange  = errors.New("jsonscan: number out of range for the field type")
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

// failNumber reports a number that scanNumber rejected at end: the input ended inside the
// number, or the byte at end breaks the number grammar.
func (d *Decoder) failNumber(end int) {
	if end >= len(d.buf) {
		d.failAt(end, ErrEOF)
		return
	}
	d.failAt(end, ErrSyntax)
}

func isWS(c byte) bool { return c == ' ' || c == '\n' || c == '\r' || c == '\t' }

// skipWS skips JSON whitespace (space, LF, CR, tab) at the cursor.
//
// The test b > ' ' is only a filter: no byte above ' ' is whitespace, so compact JSON is
// decided with one compare. A byte <= ' ' goes to skipWSSlow, which skips the four whitespace
// bytes and nothing else, so any other control byte stays at the cursor and the caller
// rejects it.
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

func b2s(b []byte) string { return unsafe.String(unsafe.SliceData(b), len(b)) }

func s2b(s string) []byte { return unsafe.Slice(unsafe.StringData(s), len(s)) }
