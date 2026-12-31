package jsonscan

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
)

type enum int32

// rec covers every field class of a value-type message. The names cover the key lengths
// the matcher treats differently: < 8, exactly 8 with the quote, 8..16, and > 16 bytes.
type rec struct {
	F64 float64
	F32 float32
	I32 int32
	I64 int64
	U32 uint32
	U64 uint64
	B   bool
	E   enum
}

var recNames = []string{"d", "Float32", "Int32Val", "Int64Value", "Uint32ValueXYZ1", "Uint64ValueXYZ12", "BoolValue", "EnumValueWithAVeryLongName"}

var recKeys = NewKeys(recNames...)

// fromJSON has the shape of the generated FromJSON.
func (r *rec) fromJSON(src []byte) error {
	var d Decoder
	var o Obj
	d.Reset(src)
	if !d.ObjStart(&o, recKeys) {
		return d.Err()
	}
	for {
		switch d.Next(&o) {
		case 0:
			Float(&d, &r.F64)
		case 1:
			Float(&d, &r.F32)
		case 2:
			Int(&d, &r.I32)
		case 3:
			Int(&d, &r.I64)
		case 4:
			Uint(&d, &r.U32)
		case 5:
			Uint(&d, &r.U64)
		case 6:
			Bool(&d, &r.B)
		case 7:
			Int(&d, &r.E)
		case -1:
			return d.Done()
		}
	}
}

// ---------------------------------------------------------------------------------------
// The reference decoder: a plain recursive-descent reading of RFC 8259 and of the field
// rules in the package comment, written for clarity, not speed, and sharing no code with
// the decoder. The number grammar is a regular expression; values come from strconv.
// refValid (the bare grammar) is checked against encoding/json in TestRefMatchesStdlib.
// ---------------------------------------------------------------------------------------

var (
	reNumberPrefix = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?`)
	reNumber       = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)
	reInt          = regexp.MustCompile(`^-?(0|[1-9][0-9]*)$`)
	reUint         = regexp.MustCompile(`^(0|[1-9][0-9]*)$`)
)

var errRef = errors.New("ref: invalid")

type refParser struct {
	b        []byte
	i        int
	ext      bool // NaN, +Inf and -Inf are numbers
	maxDepth int
	escaped  bool // the last string read by str had an escape
}

// refVal is one parsed value. kind: 'o' object, 'a' array, 's' string, 'n' number,
// 'x' NaN/+Inf/-Inf, 't' true, 'f' false, 'z' null.
type refVal struct {
	kind byte
	text string // string: the decoded value; number and 'x': the token
}

func (p *refParser) ws() {
	for p.i < len(p.b) && strings.IndexByte(" \t\n\r", p.b[p.i]) >= 0 {
		p.i++
	}
}

func (p *refParser) lit(s string) bool {
	if strings.HasPrefix(string(p.b[p.i:]), s) {
		p.i += len(s)
		return true
	}
	return false
}

func (p *refParser) value(depth int) (refVal, error) {
	if depth > p.maxDepth || p.i >= len(p.b) {
		return refVal{}, errRef
	}
	switch {
	case p.lit("{"):
		p.ws()
		if p.lit("}") {
			return refVal{kind: 'o'}, nil
		}
		for {
			p.ws()
			if _, err := p.str(); err != nil {
				return refVal{}, err
			}
			p.ws()
			if !p.lit(":") {
				return refVal{}, errRef
			}
			p.ws()
			if _, err := p.value(depth + 1); err != nil {
				return refVal{}, err
			}
			p.ws()
			if p.lit("}") {
				return refVal{kind: 'o'}, nil
			}
			if !p.lit(",") {
				return refVal{}, errRef
			}
		}
	case p.lit("["):
		p.ws()
		if p.lit("]") {
			return refVal{kind: 'a'}, nil
		}
		for {
			p.ws()
			if _, err := p.value(depth + 1); err != nil {
				return refVal{}, err
			}
			p.ws()
			if p.lit("]") {
				return refVal{kind: 'a'}, nil
			}
			if !p.lit(",") {
				return refVal{}, errRef
			}
		}
	case p.b[p.i] == '"':
		s, err := p.str()
		return refVal{kind: 's', text: s}, err
	case p.lit("true"):
		return refVal{kind: 't'}, nil
	case p.lit("false"):
		return refVal{kind: 'f'}, nil
	case p.lit("null"):
		return refVal{kind: 'z'}, nil
	}
	if p.ext {
		for _, t := range []string{"NaN", "+Inf", "-Inf"} {
			if p.lit(t) {
				return refVal{kind: 'x', text: t}, nil
			}
		}
	}
	m := reNumberPrefix.Find(p.b[p.i:])
	if m == nil {
		return refVal{}, errRef
	}
	p.i += len(m)
	return refVal{kind: 'n', text: string(m)}, nil
}

func (p *refParser) hex4() (rune, bool) {
	if p.i+4 > len(p.b) {
		return 0, false
	}
	v, err := strconv.ParseUint(string(p.b[p.i:p.i+4]), 16, 32)
	if err != nil || strings.ContainsAny(string(p.b[p.i:p.i+4]), "+-_xX") {
		return 0, false
	}
	p.i += 4
	return rune(v), true
}

// str parses a string and returns its decoded value.
func (p *refParser) str() (string, error) {
	p.escaped = false
	if !p.lit(`"`) {
		return "", errRef
	}
	var sb strings.Builder
	for {
		if p.i >= len(p.b) {
			return "", errRef
		}
		c := p.b[p.i]
		switch {
		case c == '"':
			p.i++
			return sb.String(), nil
		case c < 0x20:
			return "", errRef
		case c == '\\':
			p.escaped = true
			if p.i+1 >= len(p.b) {
				return "", errRef
			}
			e := p.b[p.i+1]
			p.i += 2
			switch e {
			case '"', '\\', '/':
				sb.WriteByte(e)
			case 'b':
				sb.WriteByte('\b')
			case 'f':
				sb.WriteByte('\f')
			case 'n':
				sb.WriteByte('\n')
			case 'r':
				sb.WriteByte('\r')
			case 't':
				sb.WriteByte('\t')
			case 'u':
				r, ok := p.hex4()
				if !ok {
					return "", errRef
				}
				if utf16.IsSurrogate(r) {
					r = p.lowHalf(r)
				}
				sb.WriteRune(r)
			default:
				return "", errRef
			}
		case c < 0x80:
			sb.WriteByte(c)
			p.i++
		default:
			r, size := utf8.DecodeRune(p.b[p.i:])
			if r == utf8.RuneError && size == 1 {
				return "", errRef
			}
			sb.WriteRune(r)
			p.i += size
		}
	}
}

// lowHalf completes the surrogate r with a following \uXXXX low half, or returns U+FFFD and
// leaves the input alone (the next escape is then read on its own).
func (p *refParser) lowHalf(r rune) rune {
	save := p.i
	if p.lit(`\u`) {
		if r2, ok := p.hex4(); ok {
			if d := utf16.DecodeRune(r, r2); d != utf8.RuneError {
				return d
			}
		}
	}
	p.i = save
	return utf8.RuneError
}

// refValid reports whether src is one JSON value (any type) with optional whitespace.
func refValid(src []byte, ext bool, maxDepth int) bool {
	p := &refParser{b: src, ext: ext, maxDepth: maxDepth}
	p.ws()
	if _, err := p.value(1); err != nil {
		return false
	}
	p.ws()
	return p.i == len(p.b)
}

func refFloat(v refVal, bitSize int) (float64, error) {
	s := v.text
	switch v.kind {
	case 'x':
		switch s {
		case "NaN":
			return math.NaN(), nil
		case "+Inf":
			return math.Inf(1), nil
		case "-Inf":
			return math.Inf(-1), nil
		}
	case 's':
		switch s {
		case "NaN":
			return math.NaN(), nil
		case "Infinity":
			return math.Inf(1), nil
		case "-Infinity":
			return math.Inf(-1), nil
		}
		if !reNumber.MatchString(s) {
			return 0, errRef
		}
	case 'n':
	default:
		return 0, errRef
	}
	return strconv.ParseFloat(s, bitSize)
}

func refInt(v refVal, bitSize int, quoted bool) (int64, error) {
	if !(v.kind == 'n' || v.kind == 's' && quoted) || !reInt.MatchString(v.text) {
		return 0, errRef
	}
	return strconv.ParseInt(v.text, 10, bitSize)
}

func refUint(v refVal, bitSize int, quoted bool) (uint64, error) {
	if !(v.kind == 'n' || v.kind == 's' && quoted) || !reUint.MatchString(v.text) {
		return 0, errRef
	}
	return strconv.ParseUint(v.text, 10, bitSize)
}

func (r *rec) refSet(k string, v refVal) (err error) {
	if v.kind == 'z' {
		return nil // null keeps the field unchanged
	}
	var x int64
	var u uint64
	var f float64
	switch k {
	case recNames[0]:
		f, err = refFloat(v, 64)
		r.F64 = f
	case recNames[1]:
		f, err = refFloat(v, 32)
		r.F32 = float32(f)
	case recNames[2]:
		x, err = refInt(v, 32, false)
		r.I32 = int32(x)
	case recNames[3]:
		r.I64, err = refInt(v, 64, true)
	case recNames[4]:
		u, err = refUint(v, 32, false)
		r.U32 = uint32(u)
	case recNames[5]:
		r.U64, err = refUint(v, 64, true)
	case recNames[6]:
		switch v.kind {
		case 't':
			r.B = true
		case 'f':
			r.B = false
		default:
			err = errRef
		}
	case recNames[7]:
		x, err = refInt(v, 32, false)
		r.E = enum(x)
	}
	return err
}

// refDecode decodes src as the generated FromJSON must.
func refDecode(src []byte) (rec, error) {
	var r rec
	p := &refParser{b: src, ext: true, maxDepth: MaxDepth}
	p.ws()
	if !p.lit("{") {
		return r, errRef
	}
	p.ws()
	if !p.lit("}") {
		for {
			p.ws()
			k, err := p.str()
			if err != nil {
				return r, err
			}
			if p.escaped {
				k = "\x00escaped" // written with escapes: never a field name (an unknown member)
			}
			p.ws()
			if !p.lit(":") {
				return r, errRef
			}
			p.ws()
			v, err := p.value(2)
			if err != nil {
				return r, err
			}
			if err := r.refSet(k, v); err != nil {
				return r, err
			}
			p.ws()
			if p.lit("}") {
				break
			}
			if !p.lit(",") {
				return r, errRef
			}
		}
	}
	p.ws()
	if p.i != len(p.b) {
		return r, errRef
	}
	return r, nil
}

func sameRec(a, b *rec) bool {
	return math.Float64bits(a.F64) == math.Float64bits(b.F64) && math.Float32bits(a.F32) == math.Float32bits(b.F32) &&
		a.I32 == b.I32 && a.I64 == b.I64 && a.U32 == b.U32 && a.U64 == b.U64 && a.B == b.B && a.E == b.E
}

// check decodes src with the decoder and the reference and reports any difference in
// acceptance or values. Every error of the decoder must be an *Error with an offset.
func check(t testing.TB, src []byte) {
	t.Helper()
	var got rec
	errGot := got.fromJSON(src)
	want, errWant := refDecode(src)
	if (errGot == nil) != (errWant == nil) {
		t.Fatalf("acceptance differs for %q:\n  jsonscan:  %v\n  reference: %v", src, errGot, errWant)
	}
	if errGot != nil {
		var e *Error
		if !errors.As(errGot, &e) || e.Offset < 0 || e.Offset > len(src) {
			t.Fatalf("%q: bad error %T: %v", src, errGot, errGot)
		}
		return
	}
	if !sameRec(&got, &want) {
		t.Fatalf("values differ for %q:\n  jsonscan:  %+v\n  reference: %+v", src, got, want)
	}
}

func TestValues(t *testing.T) {
	cases := []struct {
		src  string
		want rec
	}{
		{`{}`, rec{}},
		{` { } `, rec{}},
		{`{"d":1.5,"Float32":-2.25,"Int32Val":-7,"Int64Value":"9007199254740993","Uint32ValueXYZ1":7,"Uint64ValueXYZ12":"18446744073709551615","BoolValue":true,"EnumValueWithAVeryLongName":2}`,
			rec{1.5, -2.25, -7, 9007199254740993, 7, math.MaxUint64, true, 2}},
		{`{"Int64Value":-9223372036854775808,"Uint64ValueXYZ12":18446744073709551615}`, rec{I64: math.MinInt64, U64: math.MaxUint64}},
		{`{"Int32Val":-2147483648,"Uint32ValueXYZ1":4294967295,"EnumValueWithAVeryLongName":2147483647}`, rec{I32: math.MinInt32, U32: math.MaxUint32, E: math.MaxInt32}},
		{`{"d":0.1}`, rec{F64: 0.1}},
		{`{"d":0}`, rec{}},
		{`{"d":3.141592653589793}`, rec{F64: 3.141592653589793}},
		{`{"d":1e300}`, rec{F64: 1e300}},
		{`{"d":1E+2,"Float32":2.5e-1}`, rec{F64: 100, F32: 0.25}},
		{`{"d":8.41e21}`, rec{F64: 8.41e21}},
		{`{"d":1e-400}`, rec{}}, // underflow rounds to zero, as strconv does
		{`{"d":-0}`, rec{F64: math.Copysign(0, -1)}},
		{`{"Int32Val":-0}`, rec{}},
		{`{"Float32":3.4028235677973366e38}`, rec{F32: math.MaxFloat32}},
		{`{"Float32":1.0000000596046447753906251}`, rec{F32: 1.0000001}}, // above the halfway point: rounds up in float32
		{`{"d":null,"BoolValue":null,"Int32Val":null}`, rec{}},
		{` { "BoolValue" : false , "unknown" : {"a":[1,2,{"b":"x\"y\u00e9\ud83d\ude00"}],"c":-1.5e-3} , "Int32Val":3 } `, rec{I32: 3}},
		{`{"Int64Value":"\u0031\u0032"}`, rec{I64: 12}},
		{`{"Int32\u0056al":5}`, rec{}},               // a name written with escapes is not a field name
		{`{"Int32Val":1,"Int32Val":2}`, rec{I32: 2}}, // duplicate names: the last wins
		{`{"x":"\u00e9","y":"é😀"}`, rec{}},           // valid UTF-8 and escapes in skipped strings
		{"{\"d\"\t:\r\n1}", rec{F64: 1}},
	}
	for _, c := range cases {
		var got rec
		if err := got.fromJSON([]byte(c.src)); err != nil {
			t.Fatalf("%s: %v", c.src, err)
		}
		if !sameRec(&got, &c.want) {
			t.Fatalf("%s:\n  got  %+v\n  want %+v", c.src, got, c.want)
		}
		check(t, []byte(c.src))
	}
}

// TestNonFinite: the spellings ToJSON writes (bare NaN, +Inf, -Inf) and the protobuf JSON
// strings are accepted; no other spelling is.
func TestNonFinite(t *testing.T) {
	ok := map[string]float64{
		`NaN`: math.NaN(), `+Inf`: math.Inf(1), `-Inf`: math.Inf(-1),
		`"NaN"`: math.NaN(), `"Infinity"`: math.Inf(1), `"-Infinity"`: math.Inf(-1),
	}
	for v, want := range ok {
		for _, k := range []string{"d", "Float32"} {
			src := `{"` + k + `":` + v + `}`
			var got rec
			if err := got.fromJSON([]byte(src)); err != nil {
				t.Fatalf("%s: %v", src, err)
			}
			g := got.F64
			if k == "Float32" {
				g = float64(got.F32)
			}
			if !(math.IsNaN(want) && math.IsNaN(g) || g == want) {
				t.Fatalf("%s: got %v", src, g)
			}
			check(t, []byte(src))
		}
		check(t, []byte(`{"x":`+v+`}`))
	}
	for _, v := range []string{`nan`, `NAN`, `-NaN`, `+NaN`, `Inf`, `inf`, `+inf`, `-INF`, `Infinity`, `-Infinity`,
		`+Infinity`, `"nan"`, `"inf"`, `"+Inf"`, `"-Inf"`, `"Inf"`, `"+Infinity"`, `"infinity"`, `"-nan"`} {
		for _, k := range []string{"d", "Float32", "x"} {
			src := `{"` + k + `":` + v + `}`
			var got rec
			if k != "x" || v[0] != '"' { // a string is a valid unknown member
				if err := got.fromJSON([]byte(src)); err == nil {
					t.Fatalf("%s: no error", src)
				}
			}
			check(t, []byte(src))
		}
	}
	for _, src := range []string{`{"Int32Val":NaN}`, `{"Int64Value":"NaN"}`, `{"Uint32ValueXYZ1":+Inf}`, `{"BoolValue":NaN}`} {
		var got rec
		if err := got.fromJSON([]byte(src)); err == nil {
			t.Fatalf("%s: no error", src)
		}
		check(t, []byte(src))
	}
}

// invalidValues are not JSON values: each must be rejected as a field value and as the
// value of an unknown member.
var invalidValues = []string{
	// numbers
	`01`, `-01`, `00`, `-00`, `1.`, `-1.`, `.5`, `-.5`, `1.e5`, `1e`, `1e+`, `1E-`, `+1`, `--1`, `-`, `+`,
	`1-2`, `1+2`, `E5`, `e5`, `.`, `-.`, `1.2.3`, `0x10`, `1_000`, `1..2`, `1ee5`, `0.e1`, `- 1`, `1 2`,
	// literals
	`tru`, `nul`, `nulll`, `truee`, `fals`, `True`, `NULL`, `nil`, `undefined`,
	// strings
	`"abc`, `"a\qb"`, `"\u12"`, `"\u12G4"`, `"\x41"`, `"\'"`, `"\`, `"\"`, "\"a\tb\"", "\"a\nb\"",
	"\"a\x00b\"", "\"a\x1fb\"", "\"\xff\"", "\"\xc3\"", "\"\xc3\x28\"", "\"\xed\xa0\x80\"", "\"\xf8\x88\x80\x80\x80\"",
	"\"\xc0\xaf\"", `'a'`,
	// structure
	`{`, `[`, `{"a" 1}`, `{"a":1,}`, `[1,]`, `[1,,2]`, `{,}`, `[,1]`, `{"a":}`, `{a:1}`, `{1:1}`, `[}`, `{]`,
	`{"a":1 "b":2}`, `[1 2]`, `{"a"}`, `{"a":1}}`,
}

func TestInvalidRejected(t *testing.T) {
	for _, v := range invalidValues {
		for _, k := range append([]string{"x"}, recNames...) {
			src := `{"` + k + `":` + v + `}`
			var got rec
			if err := got.fromJSON([]byte(src)); err == nil {
				t.Fatalf("%q: no error (got %+v)", src, got)
			}
			check(t, []byte(src))
			check(t, []byte(`{"x":[`+v+`]}`))
		}
	}
	for _, src := range []string{
		``, ` `, `null`, `[]`, `1`, `"x"`, `{`, `{"d"`, `{"d":`, `{"d":1`, `{"d":1,}`, `{,}`, `{"d" 1}`,
		`{"d":1}x`, `{"d":1}{}`, `{"d":1} 1`, "{\"d\":1}\x00", "\xef\xbb\xbf{}", "\x0b{}", "{}\x0c",
		"{\"d\":1\x0b}", "{\x01}", `{"d"` + "\x00" + `:1}`, "{\"Int32Val\"\x1f:1}",
		`{"d":true}`, `{"Int32Val":"1"}`, `{"EnumValueWithAVeryLongName":"1"}`,
		`{"Uint32ValueXYZ1":-1}`, `{"Uint64ValueXYZ12":-1}`, `{"Uint64ValueXYZ12":-0}`, `{"Uint64ValueXYZ12":"-1"}`,
		`{"BoolValue":1}`, `{"BoolValue":"true"}`, `{"Int32Val":1.5}`, `{"Int32Val":1e2}`, `{"Int32Val":1.0}`,
		`{"Int64Value":"1.0"}`, `{"Int64Value":" 1"}`, `{"Int64Value":"1 "}`, `{"Int64Value":""}`, `{"Int64Value":"+1"}`,
		`{"Int64Value":"007"}`, `{"d":"1.5`, `{"d":{}}`, `{"d":[]}`, `{"d":"\n"}`, `{"d":".5"}`, `{"d":"1."}`, `{"d":" 1"}`,
		`{"x\q":1}`, `{"x` + "\t" + `":1}`, "{\"\xff\":1}",
	} {
		var got rec
		if err := got.fromJSON([]byte(src)); err == nil {
			t.Fatalf("%q: no error", src)
		}
		check(t, []byte(src))
	}
}

// TestLiteralNeighbors checks every literal and extension token with each byte replaced by
// every value, every byte inserted at every position, and each byte deleted, as the value of
// each field class and of an unknown member: the word compares that recognize the literals
// must accept exactly the literals and nothing next to them.
func TestLiteralNeighbors(t *testing.T) {
	keys := []string{"BoolValue", "d", "Float32", "Int32Val", "Int64Value", "Uint32ValueXYZ1", "x"}
	try := func(v string) {
		for _, k := range keys {
			check(t, []byte(`{"`+k+`":`+v+`}`))
			check(t, []byte(`{"`+k+`":`+v+`,"d":1}`))
		}
	}
	for _, lit := range []string{"true", "false", "null", "NaN", "+Inf", "-Inf"} {
		try(lit)
		for i := 0; i <= len(lit); i++ {
			if i < len(lit) {
				try(lit[:i] + lit[i+1:]) // delete
			}
			for c := 0; c < 256; c++ {
				try(lit[:i] + string([]byte{byte(c)}) + lit[i:]) // insert

				if i < len(lit) {
					b := []byte(lit)
					b[i] = byte(c)
					try(string(b)) // replace
				}
			}
		}
	}
}

// TestRange: integers out of the field range and finite floats too large for the field
// type are errors, never truncated or turned into Inf.
func TestRange(t *testing.T) {
	for _, src := range []string{
		`{"Int32Val":2147483648}`, `{"Int32Val":-2147483649}`, `{"Int32Val":4294967297}`,
		`{"EnumValueWithAVeryLongName":2147483648}`, `{"EnumValueWithAVeryLongName":4294967297}`,
		`{"Uint32ValueXYZ1":4294967296}`, `{"Int64Value":9223372036854775808}`, `{"Int64Value":-9223372036854775809}`,
		`{"Int64Value":"9223372036854775808"}`, `{"Uint64ValueXYZ12":18446744073709551616}`,
		`{"Uint64ValueXYZ12":"18446744073709551616"}`, `{"Int32Val":123456789012345678901234567890}`,
		`{"d":1e400}`, `{"d":-1e400}`, `{"d":"1e400"}`, `{"Float32":1e40}`, `{"Float32":3.4028236e38}`, `{"Float32":-1e39}`,
	} {
		var got rec
		err := got.fromJSON([]byte(src))
		if !errors.Is(err, ErrRange) {
			t.Fatalf("%s: want ErrRange, got %v (%+v)", src, err, got)
		}
		check(t, []byte(src))
	}
}

// randomDecimal is a valid JSON number with 1..20 significant digits, sometimes a fraction,
// sometimes an exponent: it reaches every fast path limit (15 digits, m < 2^24, k <= 10) and
// the slow path on both sides of it.
func randomDecimal(rng *rand.Rand) string {
	var sb strings.Builder
	if rng.Intn(2) == 0 {
		sb.WriteByte('-')
	}
	n := 1 + rng.Intn(20)
	digits := make([]byte, n)
	for i := range digits {
		digits[i] = byte('0' + rng.Intn(10))
	}
	point := rng.Intn(n + 1) // digits before the point
	if point == 0 {
		sb.WriteByte('0')
	} else {
		if digits[0] == '0' {
			digits[0] = '1'
		}
		sb.Write(digits[:point])
	}
	if point < n {
		sb.WriteByte('.')
		sb.Write(digits[point:])
	}
	if rng.Intn(4) == 0 {
		fmt.Fprintf(&sb, "e%d", rng.Intn(80)-40)
	}
	return sb.String()
}

// TestFloatRounding compares float and double fields with strconv.ParseFloat (through the
// reference) bit for bit, on random decimals and on numbers next to float32 halfway points.
func TestFloatRounding(t *testing.T) {
	rng := rand.New(rand.NewSource(5))
	for i := 0; i < 300000; i++ {
		s := randomDecimal(rng)
		check(t, []byte(`{"d":`+s+`,"Float32":`+s+`}`))
		check(t, []byte(`{"d":"`+s+`","Float32":"`+s+`"}`))
	}
	// Halfway between two float32 values, and one unit of the last printed digit away:
	// a double rounding (decimal -> float64 -> float32) gets some of these wrong.
	for i := 0; i < 100000; i++ {
		f := math.Float32frombits(rng.Uint32()&^(0xff<<23) | uint32(100+rng.Intn(60))<<23)
		mid := (float64(f) + float64(math.Nextafter32(f, float32(math.Inf(1))))) / 2
		for _, prec := range []int{7, 9, 12, 15, 17} {
			s := strconv.FormatFloat(mid, 'f', prec, 64)
			check(t, []byte(`{"Float32":`+s+`}`))
		}
	}
}

func TestDepth(t *testing.T) {
	for _, n := range []int{MaxDepth - 2, MaxDepth - 1, MaxDepth, MaxDepth + 1} {
		src := `{"x":` + strings.Repeat("[", n) + strings.Repeat("]", n) + `}`
		check(t, []byte(src))
		src = `{"x":` + strings.Repeat(`{"a":`, n) + "1" + strings.Repeat("}", n) + `}`
		check(t, []byte(src))
		src = `{"x":` + strings.Repeat("[", n) + "1" + strings.Repeat("]", n) + `}`
		check(t, []byte(src))
	}
}

// TestKeyOrder feeds the members in table order, reversed and shuffled, so every member is
// found by the prediction, by the hash lookup, or after an unknown member.
func TestKeyOrder(t *testing.T) {
	vals := []string{"1.5", "2.5", "-3", "4", "5", "6", "true", "1"}
	rng := rand.New(rand.NewSource(1))
	for round := 0; round < 200; round++ {
		order := rng.Perm(len(recNames))
		if round == 0 {
			for i := range order {
				order[i] = i
			}
		}
		var sb strings.Builder
		sb.WriteByte('{')
		for j, idx := range order {
			if j > 0 {
				sb.WriteByte(',')
			}
			if rng.Intn(3) == 0 {
				sb.WriteString(`"` + recNames[idx] + `x":0,`) // unknown, sharing the prefix
			}
			fmt.Fprintf(&sb, `"%s":%s`, recNames[idx], vals[idx])
		}
		sb.WriteByte('}')
		var got rec
		if err := got.fromJSON([]byte(sb.String())); err != nil {
			t.Fatal(err)
		}
		want := rec{1.5, 2.5, -3, 4, 5, 6, true, 1}
		if !sameRec(&got, &want) {
			t.Fatalf("%s: got %+v", sb.String(), got)
		}
	}
}

func TestNewKeysRejectsNamesThatNeedEscaping(t *testing.T) {
	for _, names := range [][]string{{`a"b`}, {`a\b`}, {"a\nb"}, {"a\x00"}, {"\xff"}, {"a", "a"}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("NewKeys(%q) did not panic", names)
				}
			}()
			NewKeys(names...)
		}()
	}
}

// tokens is the value pool of the random tests: the forms ToJSON writes and the edge cases
// of the grammar, valid and invalid.
var tokens = append([]string{
	"0", "-0", "1", "-1", "1.5", "1e5", "1E+5", "1e-5", "1.5e3", "0.5", "-0.0", "0e0", "1e400", "-1e400", "1e-400",
	"123456789012345", "1234567890123456", "12345678901234567", "123456789012345678",
	"1234567890123456789", "12345678901234567890", "-9223372036854775808", "9223372036854775807",
	"9223372036854775808", "18446744073709551615", "18446744073709551616", "4294967295", "4294967296",
	"-2147483649", "-2147483648", "2147483647", "2147483648", "0.1", "3.141592653589793", "1.7976931348623157e308",
	"5e-324", "0.000001", "123.456", "99999999999999.9", "0.30000000000000004", "8.41e21", "16777217", "16777217.5",
	"3.4028235677973366e38", "3.4028236e38", "1.0000000596046447753906251", "0.10000000149011612",
	"NaN", "+Inf", "-Inf", "nan", "Inf", "inf", "-INF", "Infinity", "-Infinity",
	`"1"`, `"-5"`, `"1.5"`, `"NaN"`, `"Infinity"`, `"-Infinity"`, `"+Inf"`, `""`, `" 1"`, `"\u0031\u0032"`,
	`"\u00312"`, `"1\n"`, `"abc"`, `"1\/"`, `"\u0661"`, `"18446744073709551615"`, `"-9223372036854775808"`, `"007"`,
	`"é"`, `"\ud83d\ude00"`, `"\ud83d"`, `"\ude00\ud83d"`, `"\ud83d\u0041"`, `"\b\f\n\r\t\"\\\/"`,
	"true", "false", "null",
	"{}", "[]", `{"a":1}`, `[1,2,[3,{"b":"x\"y"}]]`, ` [ 1 , { } ] `, `{"a":{"b":[null,true,"\u0000"]}}`,
}, invalidValues...)

var keyPool = append(append([]string{}, recNames...), "", "D", "Int32", "Int32Val2", "int32val",
	`Int32\u0056al`, `\u0064`, `Bool\u0056alue`, `BoolValu`, "BoolValueX", "Uint64ValueXYZ1", "EnumValueWithAVeryLongNam",
	"zzzzzzzzzzzzzzzzzzzz", `a\qb`, "a\tb", "\xff", "é", `\ud800`)

var wsPool = []string{"", "", "", " ", "\n", "\t ", "\r\n "}

// mutBytes are the bytes a random mutation writes: structure, escapes, number bytes, control
// bytes and bytes that break UTF-8.
const mutBytes = ",:{}[]\"\\ 0123456789a-.eE+Nu\x00\x01\x1f\x7f\x80\xbf\xc3\xe2\xed\xf0\xff"

func randomDoc(rng *rand.Rand) []byte {
	var sb strings.Builder
	ws := func() { sb.WriteString(wsPool[rng.Intn(len(wsPool))]) }
	ws()
	sb.WriteByte('{')
	n := rng.Intn(6)
	for j := 0; j < n; j++ {
		ws()
		if j > 0 {
			sb.WriteByte(',')
			ws()
		}
		sb.WriteString(`"` + keyPool[rng.Intn(len(keyPool))] + `"`)
		ws()
		sb.WriteByte(':')
		ws()
		sb.WriteString(tokens[rng.Intn(len(tokens))])
		ws()
	}
	sb.WriteByte('}')
	ws()
	b := []byte(sb.String())
	switch rng.Intn(10) {
	case 0: // truncate
		b = b[:rng.Intn(len(b)+1)]
	case 1, 2: // overwrite one byte
		b[rng.Intn(len(b))] = mutBytes[rng.Intn(len(mutBytes))]
	case 3: // insert one byte
		at := rng.Intn(len(b) + 1)
		b = append(b[:at], append([]byte{mutBytes[rng.Intn(len(mutBytes))]}, b[at:]...)...)
	case 4: // delete one byte
		at := rng.Intn(len(b))
		b = append(b[:at], b[at+1:]...)
	}
	return b
}

func TestDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2026))
	n := 500000
	if testing.Short() {
		n = 20000
	}
	for i := 0; i < n; i++ {
		check(t, randomDoc(rng))
	}
}

// stdValid is RFC 8259 validity by the standard library: encoding/json checks the grammar
// but not UTF-8, so the UTF-8 check is added (outside strings a byte above 0x7F is a syntax
// error anyway). encoding/json limits nesting to 10000.
func stdValid(src []byte) bool { return json.Valid(src) && utf8.Valid(src) }

func checkRefMatchesStdlib(t testing.TB, src []byte) {
	t.Helper()
	if got, want := refValid(src, false, 10000), stdValid(src); got != want {
		t.Fatalf("reference grammar differs from encoding/json for %q: reference %v, stdlib %v", src, got, want)
	}
}

// TestRefMatchesStdlib checks the reference grammar itself against encoding/json, on the
// random documents and on every token alone.
func TestRefMatchesStdlib(t *testing.T) {
	for _, tok := range tokens {
		checkRefMatchesStdlib(t, []byte(tok))
	}
	rng := rand.New(rand.NewSource(99))
	for i := 0; i < 200000; i++ {
		checkRefMatchesStdlib(t, randomDoc(rng))
	}
}

func FuzzDifferential(f *testing.F) {
	rng := rand.New(rand.NewSource(7))
	for i := 0; i < 300; i++ {
		f.Add(randomDoc(rng))
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		check(t, src)
	})
}

func FuzzRefMatchesStdlib(f *testing.F) {
	rng := rand.New(rand.NewSource(8))
	for i := 0; i < 300; i++ {
		f.Add(randomDoc(rng))
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		checkRefMatchesStdlib(t, src)
	})
}

// The helpers never read past the input, so a document cut at any byte must not panic and
// must match the reference; each prefix is copied into a buffer of exactly its length.
func TestTruncatedAtBufferEnd(t *testing.T) {
	for _, src := range []string{
		`{"d":1.5,"Float32":-2.25,"Int32Val":-7,"Int64Value":"9007199254740993","Uint32ValueXYZ1":7,"Uint64ValueXYZ12":18446744073709551615,"BoolValue":true,"EnumValueWithAVeryLongName":2}`,
		`{"x":["a\u00e9\ud83d\ude00é😀",-1.5e-3,{"y":null}],"d":NaN,"Float32":-Inf,"Int32\u0056al":3}`,
	} {
		for i := 0; i <= len(src); i++ {
			b := make([]byte, i)
			copy(b, src)
			check(t, b)
		}
	}
}

func BenchmarkRec(b *testing.B) {
	src := []byte(`{"d":1.5,"Float32":-2.25,"Int32Val":-7,"Int64Value":"9007199254740993","Uint32ValueXYZ1":7,"Uint64ValueXYZ12":"18446744073709551615","BoolValue":true,"EnumValueWithAVeryLongName":2}`)
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	var r rec
	for i := 0; i < b.N; i++ {
		if err := r.fromJSON(src); err != nil {
			b.Fatal(err)
		}
	}
}
