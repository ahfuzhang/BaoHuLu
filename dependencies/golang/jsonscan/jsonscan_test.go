package jsonscan

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"strings"
	"testing"

	"github.com/ahfuzhang/BaoHuLu/dependencies/golang/fastfloat"
	"github.com/ahfuzhang/BaoHuLu/dependencies/golang/fastjson"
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

// fromFastjson repeats what the fastjson based template generates for each field class
// (the decoder these helpers replace): the reference for the differential tests.
// Like the generated code for a message without string fields, it parses with a nil arena.
func (r *rec) fromFastjson(src []byte) error {
	var parser fastjson.Parser
	v, err := parser.Parse(string(src), nil)
	if err != nil {
		return err
	}
	obj, err := v.Object()
	if err != nil {
		return err
	}
	var visitErr error
	str := func(v *fastjson.Value) (string, bool) {
		if v.Type(&parser) != fastjson.TypeString {
			return "", false
		}
		b, _ := v.StringBytes()
		return string(b), true
	}
	obj.Visit(func(k []byte, v *fastjson.Value) bool {
		if v.Type(&parser) == fastjson.TypeNull {
			return true
		}
		var e error
		switch string(k) {
		case recNames[0], recNames[1]: // float class
			var f float64
			if s, ok := str(v); ok {
				f, e = fastfloat.Parse(s)
			} else {
				f, e = v.Float64()
			}
			if string(k) == recNames[0] {
				r.F64 = f
			} else {
				r.F32 = float32(f)
			}
		case recNames[2]: // signed
			var x int64
			x, e = v.Int64()
			r.I32 = int32(x)
		case recNames[3]: // signed64
			var x int64
			if s, ok := str(v); ok {
				x, e = fastfloat.ParseInt64(s)
			} else {
				x, e = v.Int64()
			}
			r.I64 = x
		case recNames[4]: // unsigned
			var x uint64
			x, e = v.Uint64()
			r.U32 = uint32(x)
		case recNames[5]: // unsigned64
			var x uint64
			if s, ok := str(v); ok {
				x, e = fastfloat.ParseUint64(s)
			} else {
				x, e = v.Uint64()
			}
			r.U64 = x
		case recNames[6]:
			r.B, e = v.Bool()
		case recNames[7]: // enum
			var x int64
			x, e = v.Int64()
			r.E = enum(x)
		}
		if e != nil {
			visitErr = e
			return false
		}
		return true
	}, &parser, true)
	return visitErr
}

func sameRec(a, b *rec) bool {
	return math.Float64bits(a.F64) == math.Float64bits(b.F64) && math.Float32bits(a.F32) == math.Float32bits(b.F32) &&
		a.I32 == b.I32 && a.I64 == b.I64 && a.U32 == b.U32 && a.U64 == b.U64 && a.B == b.B && a.E == b.E
}

// check decodes src with both decoders and reports any difference in acceptance or values.
func check(t testing.TB, src []byte) {
	t.Helper()
	var got, want rec
	errGot := got.fromJSON(src)
	errWant := want.fromFastjson(src)
	if (errGot == nil) != (errWant == nil) {
		t.Fatalf("acceptance differs for %q:\n  jsonscan: %v\n  fastjson: %v", src, errGot, errWant)
	}
	if errGot == nil && !sameRec(&got, &want) {
		t.Fatalf("values differ for %q:\n  jsonscan: %+v\n  fastjson: %+v", src, got, want)
	}
}

func TestValues(t *testing.T) {
	cases := []struct {
		src  string
		want rec
	}{
		{`{}`, rec{}},
		{`{"d":1.5,"Float32":-2.25,"Int32Val":-7,"Int64Value":"9007199254740993","Uint32ValueXYZ1":7,"Uint64ValueXYZ12":"18446744073709551615","BoolValue":true,"EnumValueWithAVeryLongName":2}`,
			rec{1.5, -2.25, -7, 9007199254740993, 7, math.MaxUint64, true, 2}},
		{`{"Int64Value":-9223372036854775808,"Uint64ValueXYZ12":18446744073709551615}`, rec{I64: math.MinInt64, U64: math.MaxUint64}},
		{`{"d":0.1}`, rec{F64: 0.1}},
		{`{"d":3.141592653589793}`, rec{F64: 3.141592653589793}},
		{`{"d":1e300}`, rec{F64: 1e300}},
		{`{"d":-0}`, rec{F64: math.Copysign(0, -1)}},
		{`{"Int32Val":4294967297}`, rec{I32: 1}}, // the low 32 bits, as on the fastjson path
		{`{"d":null,"BoolValue":null,"Int32Val":null}`, rec{}},
		{` { "BoolValue" : false , "unknown" : {"a":[1,2,{"b":"x\"y"}]} , "Int32Val":3 } `, rec{I32: 3}},
		{`{"Int64Value":"\u0031\u0032"}`, rec{I64: 12}},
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
	for _, src := range []string{`{"d":NaN}`, `{"d":"NaN"}`, `{"d":nan}`} {
		var got rec
		if err := got.fromJSON([]byte(src)); err != nil || !math.IsNaN(got.F64) {
			t.Fatalf("%s: err=%v got=%v", src, err, got.F64)
		}
	}
	for _, src := range []string{`{"d":+Inf}`, `{"d":Inf}`, `{"d":"Infinity"}`, `{"d":"+Inf"}`} {
		var got rec
		if err := got.fromJSON([]byte(src)); err != nil || !math.IsInf(got.F64, 1) {
			t.Fatalf("%s: err=%v got=%v", src, err, got.F64)
		}
	}
}

func TestErrors(t *testing.T) {
	for _, src := range []string{
		``, ` `, `null`, `[]`, `1`, `"x"`, `{`, `{"d"`, `{"d":`, `{"d":1`, `{"d":1,}`, `{,}`, `{"d" 1}`,
		`{"d":1}x`, `{"d":1}{}`, `{"d":true}`, `{"Int32Val":"1"}`, `{"EnumValueWithAVeryLongName":"1"}`,
		`{"Uint32ValueXYZ1":-1}`, `{"Uint64ValueXYZ12":-1}`, `{"BoolValue":1}`, `{"BoolValue":"true"}`,
		`{"Int32Val":1.5}`, `{"Int32Val":1e2}`, `{"d":"1.5`, `{"x":[1,,2]}`, `{"x":{"a" 1}}`, `{"x":[}`,
		`{"x":tru}`, `{"x":"abc}`, `{"Int64Value":"1x"}`, `{"d":{}}`, `{"d":[]}`, `{"d":"\n"}`,
	} {
		var got rec
		err := got.fromJSON([]byte(src))
		if err == nil {
			t.Fatalf("%q: no error", src)
		}
		var e *Error
		if !errors.As(err, &e) && !strings.Contains(err.Error(), "parse") {
			t.Fatalf("%q: unexpected error type %T: %v", src, err, err)
		}
		check(t, []byte(src))
	}
}

func TestDepth(t *testing.T) {
	for _, n := range []int{MaxDepth - 2, MaxDepth - 1, MaxDepth, MaxDepth + 1} {
		src := `{"x":` + strings.Repeat("[", n) + strings.Repeat("]", n) + `}`
		check(t, []byte(src))
		src = `{"x":` + strings.Repeat(`{"a":`, n) + "1" + strings.Repeat("}", n) + `}`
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

// tokens is the value pool of the random differential test: the forms ToJSON writes and the
// edge cases of the fastjson grammar.
var tokens = []string{
	"0", "-0", "1", "-1", "01", "-01", "00", "1.", "1.5", ".5", "-.5", "1e5", "1E+5", "1e-5", "1.5e3",
	"123456789012345", "1234567890123456", "12345678901234567", "123456789012345678",
	"1234567890123456789", "12345678901234567890", "-9223372036854775808", "9223372036854775807",
	"9223372036854775808", "18446744073709551615", "18446744073709551616", "4294967295", "4294967296",
	"-2147483649", "2147483648", "0.1", "3.141592653589793", "1.7976931348623157e308", "1e400",
	"5e-324", "0.000001", "123.456", "99999999999999.9", "0.30000000000000004",
	"NaN", "nan", "nAn", "-nan", "Inf", "+Inf", "-Inf", "inf", "-INF", "Infinity", "-Infinity",
	"+1", "--1", "1-2", "1+", "1e", "e5", "-", "+", "0x10", "1_000", ".", "-.", "1.2.3",
	`"1"`, `"-5"`, `"1.5"`, `"NaN"`, `"Infinity"`, `"-Infinity"`, `""`, `" 1"`, `"\u0031\u0032"`,
	`"\u00312"`, `"1\n"`, `"abc"`, `"1\/"`, `"\u0661"`, `"18446744073709551615"`, `"-9223372036854775808"`,
	"true", "false", "null", "tru", "nul", "nulll", "truee", "fals", "True", "NULL",
	"{}", "[]", `{"a":1}`, `[1,2,[3,{"b":"x\"y"}]]`, `[1,,2]`, `{"a" 1}`, `{"a":1,}`, `[1,]`,
	"{", "[", `{"a":[}`, `"unterminated`, `"x"`, `"a\"b"`, `"\\"`, ` [ 1 , { } ] `,
}

var keyPool = append(append([]string{}, recNames...), "", "D", "Int32", "Int32Val2", "int32val",
	`Int32\u0056al`, "BoolValu", "BoolValueX", "Uint64ValueXYZ1", "EnumValueWithAVeryLongNam", "zzzzzzzzzzzzzzzzzzzz")

var wsPool = []string{"", "", "", " ", "\n", "\t ", "\r\n "}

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
	switch rng.Intn(8) {
	case 0: // truncate
		b = b[:rng.Intn(len(b)+1)]
	case 1: // overwrite one byte
		const mut = ",:{}[]\"\\ 0a-.e"
		b[rng.Intn(len(b))] = mut[rng.Intn(len(mut))]
	}
	return b
}

func TestDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2026))
	n := 300000
	if testing.Short() {
		n = 20000
	}
	for i := 0; i < n; i++ {
		check(t, randomDoc(rng))
	}
}

func FuzzDifferential(f *testing.F) {
	rng := rand.New(rand.NewSource(7))
	for i := 0; i < 200; i++ {
		f.Add(randomDoc(rng))
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		check(t, src)
	})
}

// The helpers never read past the input, so a document cut at any byte must not panic and
// must match the reference; the input is placed at the very end of a page-sized buffer.
func TestTruncatedAtBufferEnd(t *testing.T) {
	src := `{"d":1.5,"Float32":-2.25,"Int32Val":-7,"Int64Value":"9007199254740993","Uint32ValueXYZ1":7,"Uint64ValueXYZ12":18446744073709551615,"BoolValue":true,"EnumValueWithAVeryLongName":2}`
	for i := 0; i <= len(src); i++ {
		b := make([]byte, i)
		copy(b, src)
		check(t, b)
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
