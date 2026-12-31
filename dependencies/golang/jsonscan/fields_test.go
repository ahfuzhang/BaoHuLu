package jsonscan

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// Tests for the helpers of fields.go (strings, bytes, repeated fields, maps, nested and
// recursive messages, @AsArray/@AsMap messages, decimals) and for the arena.
//
// doc below has a field of every kind and is decoded the way the generated decodeJSON does
// it. refDoc decodes the same documents from a parse tree built by the reference parser of
// jsonscan_test.go (itself checked against encoding/json), with the field rules written
// again from the specification (encoding/base64, strconv, math/big), and the two must agree
// on acceptance and on every value. checkDoc also clears the input after decoding: nothing
// decoded may refer to it.

// ---------------------------------------------------------------------------------------
// The test message
// ---------------------------------------------------------------------------------------

type kid struct {
	N int32
	S string
}

var kidKeys = NewKeys("n", "s")

func (k *kid) decodeJSON(d *Decoder) {
	var o Obj
	if !d.ObjStart(&o, kidKeys) {
		return
	}
	for {
		switch d.Next(&o) {
		case 0:
			Int(d, &k.N)
		case 1:
			String(d, &k.S)
		case -1:
			return
		}
	}
}

// grid is an @AsArray message: a JSON array of kids.
type grid struct{ Items []kid }

func (g *grid) decodeJSON(d *Decoder) {
	if d.NotNull() {
		RepeatedMsg(d, &g.Items, (*kid).decodeJSON)
	}
}

// table is an @AsMap message: a JSON object from int32 keys to strings.
type table struct{ M map[int32]string }

func (t *table) decodeJSON(d *Decoder) {
	if d.NotNull() {
		MapOf(d, &t.M, KeyInt[int32], StringVal)
	}
}

type doc struct {
	S       string
	B       []byte
	U64     uint64
	F32     float32
	Ns      []int32
	Us      []uint64
	Fs      []float64
	Bs      []bool
	Ss      []string
	Bb      [][]byte
	Es      []enum
	Kid     kid
	Kids    []kid
	Next    *doc
	hasNext bool
	MS      map[string]int32
	MI      map[int64]string
	MU      map[uint32]bool
	MB      map[bool]float32
	MX      map[uint64][]byte
	MK      map[string]*kid
	mkPool  []kid
	Dec     int64
	hasDec  bool
	Grid    grid
	Tbl     table
	MV      map[int32]uint64
}

var docNames = []string{"s", "b", "u64", "f32", "ns", "us", "fs", "bs", "ss", "bb", "es", "kid", "kids", "next",
	"ms", "mi", "mu", "mb", "mx", "mk", "dec", "grid", "tbl", "mv"}

var docKeys = NewKeys(docNames...)

func (r *doc) decodeJSON(d *Decoder) {
	var o Obj
	if !d.ObjStart(&o, docKeys) {
		return
	}
	for {
		switch d.Next(&o) {
		case 0:
			String(d, &r.S)
		case 1:
			Bytes(d, &r.B)
		case 2:
			Uint(d, &r.U64)
		case 3:
			Float(d, &r.F32)
		case 4:
			RepeatedInt(d, &r.Ns)
		case 5:
			RepeatedUint(d, &r.Us)
		case 6:
			RepeatedFloat(d, &r.Fs)
		case 7:
			RepeatedBool(d, &r.Bs)
		case 8:
			RepeatedString(d, &r.Ss)
		case 9:
			RepeatedBytes(d, &r.Bb)
		case 10:
			RepeatedInt(d, &r.Es)
		case 11:
			Msg(d, &r.Kid, (*kid).decodeJSON)
		case 12:
			RepeatedMsg(d, &r.Kids, (*kid).decodeJSON)
		case 13:
			MsgPtr(d, &r.Next, &r.hasNext, (*doc).decodeJSON)
		case 14:
			MapOf(d, &r.MS, KeyString, IntVal[int32])
		case 15:
			MapOf(d, &r.MI, KeyInt[int64], StringVal)
		case 16:
			MapOf(d, &r.MU, KeyUint[uint32], BoolVal[bool])
		case 17:
			MapOf(d, &r.MB, KeyBool[bool], FloatVal[float32])
		case 18:
			MapOf(d, &r.MX, KeyUint[uint64], BytesVal)
		case 19:
			MapMsg(d, &r.MK, &r.mkPool, KeyString, (*kid).decodeJSON)
		case 20:
			if c, ok := Scaled(d, 2); ok {
				r.Dec, r.hasDec = c, true
			}
		case 21:
			Msg(d, &r.Grid, (*grid).decodeJSON)
		case 22:
			Msg(d, &r.Tbl, (*table).decodeJSON)
		case 23:
			MapOf(d, &r.MV, KeyInt[int32], UintVal[uint64])
		case -1:
			return
		}
	}
}

// decodeTop decodes src as a generated FromJSON does: one arena sized to the input.
func decodeTop[T any](src []byte, dec func(*T, *Decoder)) (*T, error) {
	r := new(T)
	var d Decoder
	d.Reset(src)
	d.SetArena(NewArena(len(src)))
	dec(r, &d)
	return r, d.Done()
}

// ---------------------------------------------------------------------------------------
// The reference: a parse tree from the reference parser, and the field rules over it
// ---------------------------------------------------------------------------------------

type refNode struct {
	kind    byte   // as refVal: 'o' 'a' 's' 'n' 'x' 't' 'f' 'z'
	text    string // string: the decoded value; number and 'x': the token
	members []refMember
	elems   []*refNode
}

type refMember struct {
	name    string // decoded
	escaped bool   // the name was written with an escape
	val     *refNode
}

// node parses one value into a tree, with the grammar of value.
func (p *refParser) node(depth int) (*refNode, error) {
	if depth > p.maxDepth || p.i >= len(p.b) {
		return nil, errRef
	}
	switch p.b[p.i] {
	case '{':
		p.i++
		n := &refNode{kind: 'o'}
		p.ws()
		if p.lit("}") {
			return n, nil
		}
		for {
			p.ws()
			name, err := p.str()
			if err != nil {
				return nil, err
			}
			escaped := p.escaped
			p.ws()
			if !p.lit(":") {
				return nil, errRef
			}
			p.ws()
			v, err := p.node(depth + 1)
			if err != nil {
				return nil, err
			}
			n.members = append(n.members, refMember{name, escaped, v})
			p.ws()
			if p.lit("}") {
				return n, nil
			}
			if !p.lit(",") {
				return nil, errRef
			}
		}
	case '[':
		p.i++
		n := &refNode{kind: 'a'}
		p.ws()
		if p.lit("]") {
			return n, nil
		}
		for {
			p.ws()
			v, err := p.node(depth + 1)
			if err != nil {
				return nil, err
			}
			n.elems = append(n.elems, v)
			p.ws()
			if p.lit("]") {
				return n, nil
			}
			if !p.lit(",") {
				return nil, errRef
			}
		}
	}
	v, err := p.value(depth)
	if err != nil {
		return nil, err
	}
	return &refNode{kind: v.kind, text: v.text}, nil
}

// refTree parses a whole document with the decoder's limits.
func refTree(src []byte) (*refNode, error) {
	p := &refParser{b: src, ext: true, maxDepth: MaxDepth}
	p.ws()
	n, err := p.node(1)
	if err != nil {
		return nil, err
	}
	p.ws()
	if p.i != len(p.b) {
		return nil, errRef
	}
	return n, nil
}

func rv(n *refNode) refVal { return refVal{kind: n.kind, text: n.text} }

// refBytes is the bytes rule of the protobuf JSON mapping, as protojson writes it: URL-safe
// when the text has '-' or '_', unpadded when its length is not a multiple of 4; strict, and
// without line breaks.
func refBytes(s string) ([]byte, error) {
	if strings.ContainsAny(s, "\r\n") {
		return nil, errRef
	}
	enc := base64.StdEncoding
	if strings.ContainsAny(s, "-_") {
		enc = base64.URLEncoding
	}
	if len(s)%4 != 0 {
		enc = enc.WithPadding(base64.NoPadding)
	}
	return enc.Strict().DecodeString(s)
}

// refScaled is the exact value of the number text times 10^scale, rounded half to even, with
// math/big; false beyond ±(2^63-1).
func refScaled(text string, scale int) (int64, bool) {
	// big.Rat does not take huge exponents. Beyond ±(len(text)+40) the value is either zero
	// after scaling (scale is small here) or far beyond the range, whatever the digits.
	if k := strings.IndexAny(text, "eE"); k >= 0 {
		exp, _ := new(big.Int).SetString(strings.TrimPrefix(text[k+1:], "+"), 10)
		limit := big.NewInt(int64(len(text) + 40))
		zero := strings.Trim(text[:k], "-0.") == ""
		switch {
		case exp.Cmp(limit) > 0:
			return 0, zero
		case exp.Cmp(new(big.Int).Neg(limit)) < 0:
			return 0, true
		}
	}
	r, ok := new(big.Rat).SetString(text)
	if !ok {
		panic("refScaled: " + text)
	}
	r.Mul(r, new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)))
	num, den := r.Num(), r.Denom()
	q, m := new(big.Int).QuoRem(num, den, new(big.Int))
	twice := new(big.Int).Lsh(new(big.Int).Abs(m), 1)
	if c := twice.Cmp(den); c > 0 || c == 0 && q.Bit(0) == 1 {
		if num.Sign() < 0 {
			q.Sub(q, big.NewInt(1))
		} else {
			q.Add(q, big.NewInt(1))
		}
	}
	if !q.IsInt64() || q.Int64() == math.MinInt64 {
		return 0, false
	}
	return q.Int64(), true
}

func refString(n *refNode, p *string) error {
	switch n.kind {
	case 'z':
	case 's':
		*p = n.text
	default:
		return errRef
	}
	return nil
}

func refBytesField(n *refNode, p *[]byte) error {
	switch n.kind {
	case 'z':
	case 's':
		b, err := refBytes(n.text)
		if err != nil {
			return err
		}
		*p = b
	default:
		return errRef
	}
	return nil
}

func (k *kid) refApply(n *refNode) error {
	if n.kind != 'o' {
		return errRef
	}
	for _, m := range n.members {
		if m.escaped {
			continue // never a field name
		}
		switch m.name {
		case "n":
			if m.val.kind != 'z' {
				x, err := refInt(rv(m.val), 32, false)
				if err != nil {
					return err
				}
				k.N = int32(x)
			}
		case "s":
			if err := refString(m.val, &k.S); err != nil {
				return err
			}
		}
	}
	return nil
}

// refElems applies elem to every element of an array field; null keeps the field, a null
// element is an error.
func refElems(n *refNode, set func(count int), elem func(i int, e *refNode) error) error {
	if n.kind == 'z' {
		return nil
	}
	if n.kind != 'a' {
		return errRef
	}
	set(len(n.elems))
	for i, e := range n.elems {
		if e.kind == 'z' {
			return errRef
		}
		if err := elem(i, e); err != nil {
			return err
		}
	}
	return nil
}

// refEntries applies entry to every member of a map field; null keeps the field (a nil map
// is made), a null value is an error.
func refEntries(n *refNode, make func(), entry func(key string, v *refNode) error) error {
	if n.kind == 'z' {
		return nil
	}
	if n.kind != 'o' {
		return errRef
	}
	make()
	for _, m := range n.members {
		if m.val.kind == 'z' {
			return errRef
		}
		if err := entry(m.name, m.val); err != nil {
			return err
		}
	}
	return nil
}

func refKeyInt(s string, bitSize int) (int64, error) {
	if !reInt.MatchString(s) {
		return 0, errRef
	}
	return strconv.ParseInt(s, 10, bitSize)
}

func refKeyUint(s string, bitSize int) (uint64, error) {
	if !reUint.MatchString(s) {
		return 0, errRef
	}
	return strconv.ParseUint(s, 10, bitSize)
}

func refBoolVal(n *refNode) (bool, error) {
	switch n.kind {
	case 't':
		return true, nil
	case 'f':
		return false, nil
	}
	return false, errRef
}

func (r *doc) refApply(n *refNode) error {
	if n.kind != 'o' {
		return errRef
	}
	for _, m := range n.members {
		if m.escaped {
			continue
		}
		v := m.val
		var err error
		switch m.name {
		case "s":
			err = refString(v, &r.S)
		case "b":
			err = refBytesField(v, &r.B)
		case "u64":
			if v.kind != 'z' {
				r.U64, err = refUint(rv(v), 64, true)
			}
		case "f32":
			if v.kind != 'z' {
				var f float64
				f, err = refFloat(rv(v), 32)
				r.F32 = float32(f)
			}
		case "ns":
			err = refElems(v, func(c int) { r.Ns = make([]int32, c) }, func(i int, e *refNode) error {
				x, err := refInt(rv(e), 32, false)
				r.Ns[i] = int32(x)
				return err
			})
		case "us":
			err = refElems(v, func(c int) { r.Us = make([]uint64, c) }, func(i int, e *refNode) (err error) {
				r.Us[i], err = refUint(rv(e), 64, true)
				return err
			})
		case "fs":
			err = refElems(v, func(c int) { r.Fs = make([]float64, c) }, func(i int, e *refNode) (err error) {
				r.Fs[i], err = refFloat(rv(e), 64)
				return err
			})
		case "bs":
			err = refElems(v, func(c int) { r.Bs = make([]bool, c) }, func(i int, e *refNode) (err error) {
				r.Bs[i], err = refBoolVal(e)
				return err
			})
		case "ss":
			err = refElems(v, func(c int) { r.Ss = make([]string, c) }, func(i int, e *refNode) error {
				if e.kind != 's' {
					return errRef
				}
				r.Ss[i] = e.text
				return nil
			})
		case "bb":
			err = refElems(v, func(c int) { r.Bb = make([][]byte, c) }, func(i int, e *refNode) error {
				return refBytesField(e, &r.Bb[i])
			})
		case "es":
			err = refElems(v, func(c int) { r.Es = make([]enum, c) }, func(i int, e *refNode) error {
				x, err := refInt(rv(e), 32, false)
				r.Es[i] = enum(x)
				return err
			})
		case "kid":
			if v.kind != 'z' {
				err = r.Kid.refApply(v)
			}
		case "kids":
			err = refElems(v, func(c int) { r.Kids = make([]kid, c) }, func(i int, e *refNode) error {
				return r.Kids[i].refApply(e)
			})
		case "next":
			if v.kind != 'z' {
				if r.Next == nil {
					r.Next = new(doc)
				}
				r.hasNext = true
				err = r.Next.refApply(v)
			}
		case "ms":
			err = refEntries(v, func() {
				if r.MS == nil {
					r.MS = map[string]int32{}
				}
			}, func(k string, e *refNode) error {
				x, err := refInt(rv(e), 32, false)
				r.MS[k] = int32(x)
				return err
			})
		case "mi":
			err = refEntries(v, func() {
				if r.MI == nil {
					r.MI = map[int64]string{}
				}
			}, func(k string, e *refNode) error {
				key, err := refKeyInt(k, 64)
				if err != nil || e.kind != 's' {
					return errRef
				}
				r.MI[key] = e.text
				return nil
			})
		case "mu":
			err = refEntries(v, func() {
				if r.MU == nil {
					r.MU = map[uint32]bool{}
				}
			}, func(k string, e *refNode) error {
				key, err := refKeyUint(k, 32)
				if err != nil {
					return err
				}
				r.MU[uint32(key)], err = refBoolVal(e)
				return err
			})
		case "mb":
			err = refEntries(v, func() {
				if r.MB == nil {
					r.MB = map[bool]float32{}
				}
			}, func(k string, e *refNode) error {
				if k != "true" && k != "false" {
					return errRef
				}
				f, err := refFloat(rv(e), 32)
				r.MB[k == "true"] = float32(f)
				return err
			})
		case "mx":
			err = refEntries(v, func() {
				if r.MX == nil {
					r.MX = map[uint64][]byte{}
				}
			}, func(k string, e *refNode) error {
				key, err := refKeyUint(k, 64)
				if err != nil || e.kind != 's' {
					return errRef
				}
				b, err := refBytes(e.text)
				r.MX[key] = b
				return err
			})
		case "mk":
			err = refEntries(v, func() {
				if r.MK == nil {
					r.MK = map[string]*kid{}
				}
			}, func(k string, e *refNode) error {
				var c kid
				r.MK[k] = &c
				return c.refApply(e)
			})
		case "dec":
			switch v.kind {
			case 'z':
			case 'n':
				var ok bool
				if r.Dec, ok = refScaled(v.text, 2); !ok {
					err = errRef
				}
				r.hasDec = true
			default:
				err = errRef
			}
		case "grid":
			if v.kind != 'z' {
				err = r.Grid.refApply(v)
			}
		case "tbl":
			if v.kind != 'z' {
				err = r.Tbl.refApply(v)
			}
		case "mv":
			err = refEntries(v, func() {
				if r.MV == nil {
					r.MV = map[int32]uint64{}
				}
			}, func(k string, e *refNode) error {
				key, err := refKeyInt(k, 32)
				if err != nil {
					return err
				}
				r.MV[int32(key)], err = refUint(rv(e), 64, true)
				return err
			})
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (g *grid) refApply(n *refNode) error {
	if n.kind != 'a' {
		return errRef
	}
	return refElems(n, func(c int) { g.Items = make([]kid, c) }, func(i int, e *refNode) error {
		return g.Items[i].refApply(e)
	})
}

func (t *table) refApply(n *refNode) error {
	if n.kind != 'o' {
		return errRef
	}
	return refEntries(n, func() {
		if t.M == nil {
			t.M = map[int32]string{}
		}
	}, func(k string, e *refNode) error {
		key, err := refKeyInt(k, 32)
		if err != nil || e.kind != 's' {
			return errRef
		}
		t.M[int32(key)] = e.text
		return nil
	})
}

// refTop decodes a whole document into a T with the reference.
func refTop[T any](src []byte, apply func(*T, *refNode) error) (*T, error) {
	n, err := refTree(src)
	if err != nil {
		return nil, err
	}
	r := new(T)
	return r, apply(r, n)
}

// ---------------------------------------------------------------------------------------
// Comparing decoded values
// ---------------------------------------------------------------------------------------

// view is a copy of a decoded value without pointers, pools or the distinction between nil
// and empty, and with floats as bits (NaN and -0 included), for reflect.DeepEqual.
func view(v any) any {
	return viewOf(reflect.ValueOf(v))
}

func viewOf(v reflect.Value) any {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return nil
		}
		return viewOf(v.Elem())
	case reflect.Float32:
		return math.Float32bits(float32(v.Float()))
	case reflect.Float64:
		return math.Float64bits(v.Float())
	case reflect.Slice:
		if v.Len() == 0 {
			return nil
		}
		out := make([]any, v.Len())
		for i := range out {
			out[i] = viewOf(v.Index(i))
		}
		return out
	case reflect.Map:
		if v.Len() == 0 {
			return nil
		}
		out := map[string]any{}
		for _, k := range v.MapKeys() {
			out[fmt.Sprint(k.Interface())] = viewOf(v.MapIndex(k))
		}
		return out
	case reflect.Struct:
		out := map[string]any{}
		for i := 0; i < v.NumField(); i++ {
			if name := v.Type().Field(i).Name; name != "mkPool" {
				out[name] = viewOf(v.Field(i))
			}
		}
		return out
	}
	if v.CanInterface() {
		return v.Interface()
	}
	return fmt.Sprint(v) // unexported scalar fields (hasNext, hasDec)
}

// checkTop decodes src with the decoder and the reference, after which it overwrites the
// input: acceptance and values must agree, and the decoded value must not refer to src.
func checkTop[T any](t testing.TB, src []byte, dec func(*T, *Decoder), apply func(*T, *refNode) error) {
	t.Helper()
	buf := bytes.Clone(src)
	got, err := decodeTop(buf, dec)
	for i := range buf {
		buf[i] = 0xA5
	}
	want, errWant := refTop(src, apply)
	if (err == nil) != (errWant == nil) {
		t.Fatalf("acceptance differs for %q:\n  jsonscan:  %v\n  reference: %v", src, err, errWant)
	}
	if err != nil {
		var e *Error
		if !errors.As(err, &e) || e.Offset < 0 || e.Offset > len(src) {
			t.Fatalf("%q: bad error %T: %v", src, err, err)
		}
		return
	}
	if g, w := view(got), view(want); !reflect.DeepEqual(g, w) {
		t.Fatalf("values differ for %q:\n  jsonscan:  %v\n  reference: %v", src, g, w)
	}
}

func checkDoc(t testing.TB, src []byte) {
	t.Helper()
	checkTop(t, src, (*doc).decodeJSON, (*doc).refApply)
}

// ---------------------------------------------------------------------------------------
// Tables
// ---------------------------------------------------------------------------------------

func TestFieldValues(t *testing.T) {
	for _, c := range []struct {
		src  string
		want doc
	}{
		{`{}`, doc{}},
		{`{"s":"a\"b\u00e9\ud83d\ude00\/","ss":["\u0000","",""]}`, doc{S: "a\"bé😀/", Ss: []string{"\x00", "", ""}}},
		{`{"b":"YWJj","bb":["YWJjZA==","YWJjZA","-_8=","+/8=","","YWJj\/w=="]}`,
			doc{B: []byte("abc"), Bb: [][]byte{[]byte("abcd"), []byte("abcd"), {0xfb, 0xff}, {0xfb, 0xff}, nil, {'a', 'b', 'c', 0xff}}}},
		{`{"ns":[1,-2,3],"ns":[4],"us":["18446744073709551615",0],"fs":[1.5,"NaN",-0],"bs":[true,false],"es":[2147483647]}`,
			doc{Ns: []int32{4}, Us: []uint64{math.MaxUint64, 0}, Fs: []float64{1.5, math.NaN(), math.Copysign(0, -1)},
				Bs: []bool{true, false}, Es: []enum{math.MaxInt32}}},
		{`{"ms":{"a":1},"ms":{"b":2,"b":3},"ms":{"\u0061":4}}`, doc{MS: map[string]int32{"a": 4, "b": 3}}},
		{`{"mi":{"-9223372036854775808":"min","0":"zero"},"mu":{"4294967295":true,"0":false}}`,
			doc{MI: map[int64]string{math.MinInt64: "min", 0: "zero"}, MU: map[uint32]bool{math.MaxUint32: true, 0: false}}},
		{`{"mb":{"true":1.5,"false":-0},"mx":{"18446744073709551615":"AQID"}}`,
			doc{MB: map[bool]float32{true: 1.5, false: float32(math.Copysign(0, -1))}, MX: map[uint64][]byte{math.MaxUint64: {1, 2, 3}}}},
		{`{"kid":{"n":1},"kid":{"s":"x"},"kids":[{"n":2},{},{"s":"y","n":3}]}`,
			doc{Kid: kid{1, "x"}, Kids: []kid{{N: 2}, {}, {3, "y"}}}},
		{`{"next":{"next":{"s":"deep"}},"next":{"s":"top"}}`, doc{Next: &doc{S: "top", Next: &doc{S: "deep"}, hasNext: true}, hasNext: true}},
		{`{"mk":{"x":{"n":1},"y":{"s":"z"},"x":{"s":"again"}}}`, doc{MK: map[string]*kid{"x": {S: "again"}, "y": {S: "z"}}}},
		{`{"grid":[{"n":1},{}],"tbl":{"1":"one","\u0032":"two","-2147483648":"min"}}`,
			doc{Grid: grid{[]kid{{N: 1}, {}}}, Tbl: table{map[int32]string{1: "one", 2: "two", math.MinInt32: "min"}}}},
		{`{"mv":{"-1":"18446744073709551615","2":0}}`, doc{MV: map[int32]uint64{-1: math.MaxUint64, 2: 0}}},
		{`{"dec":1.005}`, doc{Dec: 100, hasDec: true}},
		{`{"dec":1.015}`, doc{Dec: 102, hasDec: true}},
		{`{"dec":-0.005}`, doc{Dec: 0, hasDec: true}},
		{`{"dec":1e2}`, doc{Dec: 10000, hasDec: true}},
		{`{"dec":0.125}`, doc{Dec: 12, hasDec: true}},
		{`{"dec":0.135}`, doc{Dec: 14, hasDec: true}},
		{`{"dec":92233720368547758.07}`, doc{Dec: math.MaxInt64, hasDec: true}},
		{`{"dec":-92233720368547758.07}`, doc{Dec: -math.MaxInt64, hasDec: true}},
		{`{"s":null,"b":null,"ns":null,"ms":null,"kid":null,"kids":null,"next":null,"mk":null,"grid":null,"tbl":null,"dec":null}`, doc{}},
		{`{"s\u0000":1,"\u0073":2}`, doc{}}, // escaped names are unknown members
		{` { "ns" : [ 1 , 2 ] , "ms" : { "a" : 1 } , "kids" : [ { } ] } `, doc{Ns: []int32{1, 2}, MS: map[string]int32{"a": 1}, Kids: []kid{{}}}},
	} {
		got, err := decodeTop([]byte(c.src), (*doc).decodeJSON)
		if err != nil {
			t.Fatalf("%s: %v", c.src, err)
		}
		if g, w := view(got), view(&c.want); !reflect.DeepEqual(g, w) {
			t.Fatalf("%s:\n  got  %v\n  want %v", c.src, g, w)
		}
		checkDoc(t, []byte(c.src))
	}
}

// docFieldErrors are valid JSON whose values do not fit their fields.
var docFieldErrors = []struct {
	src string
	err error
}{
	{`{"s":1}`, ErrType}, {`{"s":true}`, ErrType}, {`{"s":[]}`, ErrType}, {`{"s":{}}`, ErrType},
	{`{"b":1}`, ErrType}, {`{"b":"Y"}`, ErrType}, {`{"b":"YR=="}`, ErrType}, {`{"b":"YQ="}`, ErrType},
	{`{"b":"Y Q=="}`, ErrType}, {`{"b":"YQ==\n"}`, ErrType}, {`{"b":"YQ\r=="}`, ErrType}, {`{"b":"Y+Q-"}`, ErrType},
	{`{"b":"===="}`, ErrType}, {`{"b":"*"}`, ErrType}, {`{"b":"YWJj\u003d"}`, ErrType}, {`{"b":"YQ===="}`, ErrType},
	{`{"ns":{}}`, ErrType}, {`{"ns":1}`, ErrType}, {`{"ns":"[]"}`, ErrType}, {`{"ns":[null]}`, ErrType},
	{`{"ns":[1,null]}`, ErrType}, {`{"ns":[1.5]}`, ErrType}, {`{"ns":["1"]}`, ErrType}, {`{"ns":[2147483648]}`, ErrRange},
	{`{"us":[-1]}`, ErrRange}, {`{"fs":[true]}`, ErrType}, {`{"bs":[0]}`, ErrType}, {`{"ss":[1]}`, ErrType},
	{`{"bb":["*"]}`, ErrType}, {`{"kids":[null]}`, ErrType}, {`{"kids":[[]]}`, ErrType}, {`{"kids":[1]}`, ErrType},
	{`{"es":[2147483648]}`, ErrRange}, {`{"ms":[]}`, ErrType}, {`{"ms":{"a":null}}`, ErrType}, {`{"ms":{"a":"1"}}`, ErrType},
	{`{"mi":{"01":"x"}}`, ErrType}, {`{"mi":{"+1":"x"}}`, ErrType}, {`{"mi":{" 1":"x"}}`, ErrType},
	{`{"mi":{"1.0":"x"}}`, ErrType}, {`{"mi":{"":"x"}}`, ErrType}, {`{"mi":{"1e2":"x"}}`, ErrType},
	{`{"mi":{"9223372036854775808":"x"}}`, ErrRange}, {`{"mi":{"1":1}}`, ErrType}, {`{"mu":{"-1":true}}`, ErrRange},
	{`{"mu":{"4294967296":true}}`, ErrRange}, {`{"mu":{"-0":true}}`, ErrRange}, {`{"mb":{"True":1}}`, ErrType},
	{`{"mb":{"1":1}}`, ErrType}, {`{"mb":{"":1}}`, ErrType}, {`{"mb":{"true ":1}}`, ErrType}, {`{"mx":{"1":"*"}}`, ErrType},
	{`{"mx":{"x":"AA=="}}`, ErrType}, {`{"mk":{"a":[]}}`, ErrType}, {`{"mk":{"a":null}}`, ErrType}, {`{"mk":{"a":1}}`, ErrType},
	{`{"kid":[]}`, ErrType}, {`{"kid":1}`, ErrType}, {`{"kid":"{}"}`, ErrType}, {`{"next":[]}`, ErrType},
	{`{"grid":{}}`, ErrType}, {`{"grid":[null]}`, ErrType}, {`{"tbl":[]}`, ErrType}, {`{"tbl":{"x":"y"}}`, ErrType},
	{`{"tbl":{"2147483648":"y"}}`, ErrRange}, {`{"tbl":{"1":null}}`, ErrType}, {`{"dec":"1.5"}`, ErrType},
	{`{"dec":NaN}`, ErrType}, {`{"dec":-Inf}`, ErrType}, {`{"dec":true}`, ErrType}, {`{"dec":[]}`, ErrType},
	{`{"dec":1e30}`, ErrRange}, {`{"dec":92233720368547758.08}`, ErrRange}, {`{"dec":-92233720368547758.08}`, ErrRange},
	{`{"dec":1e99999999999999999999}`, ErrRange}, {`{"next":{"kid":{"n":"1"}}}`, ErrType}, {`{"u64":-1}`, ErrRange},
}

func TestFieldErrors(t *testing.T) {
	for _, c := range docFieldErrors {
		if !stdValid([]byte(c.src)) && !hasExtToken([]byte(c.src)) {
			t.Fatalf("test table: %q is not valid JSON", c.src)
		}
		_, err := decodeTop([]byte(c.src), (*doc).decodeJSON)
		if !errors.Is(err, c.err) {
			t.Fatalf("%s: got %v, want %v", c.src, err, c.err)
		}
		checkDoc(t, []byte(c.src))
	}
	// The top of an @AsArray or @AsMap message is an array or an object, never null.
	for _, c := range []struct {
		src  string
		grid bool
		err  error
	}{
		{`null`, true, ErrType}, {` null `, true, ErrType}, {`{}`, true, ErrType}, {`[1]`, true, ErrType}, {``, true, ErrEOF},
		{`null`, false, ErrType}, {`[]`, false, ErrType}, {`{"x":"y"}`, false, ErrType}, {`[`, true, ErrEOF}, {`{`, false, ErrEOF},
	} {
		var err error
		if c.grid {
			_, err = decodeTop([]byte(c.src), (*grid).decodeJSON)
			checkTop(t, []byte(c.src), (*grid).decodeJSON, (*grid).refApply)
		} else {
			_, err = decodeTop([]byte(c.src), (*table).decodeJSON)
			checkTop(t, []byte(c.src), (*table).decodeJSON, (*table).refApply)
		}
		if !errors.Is(err, c.err) {
			t.Fatalf("%q: got %v, want %v", c.src, err, c.err)
		}
	}
	for _, src := range []string{`[]`, ` [ {"n":1} , {} ] `, `[{"s":"\u00e9"}]`} {
		checkTop(t, []byte(src), (*grid).decodeJSON, (*grid).refApply)
	}
	for _, src := range []string{`{}`, `{"1":"a","1":"b","-1":""}`} {
		checkTop(t, []byte(src), (*table).decodeJSON, (*table).refApply)
	}
}

// TestFieldsRejectInvalidJSON puts every invalid value of the shared tables into every field
// and into every place a value can be: an array element, a map value, a member of a nested,
// recursive or @AsArray/@AsMap message.
func TestFieldsRejectInvalidJSON(t *testing.T) {
	values := append(append([]string{}, invalidValues...), moreInvalidValues...)
	for _, v := range values {
		var srcs []string
		for _, k := range docNames {
			srcs = append(srcs, `{"`+k+`":`+v+`}`)
		}
		srcs = append(srcs, `{"ns":[`+v+`]}`, `{"ns":[1,`+v+`]}`, `{"ss":["a",`+v+`]}`, `{"bb":[`+v+`]}`,
			`{"ms":{"a":`+v+`}}`, `{"mi":{"1":`+v+`}}`, `{"mx":{"1":`+v+`}}`, `{"kid":{"n":`+v+`}}`,
			`{"kid":{"s":`+v+`}}`, `{"kids":[{"s":`+v+`}]}`, `{"next":{"s":`+v+`}}`, `{"mk":{"a":{"n":`+v+`}}}`,
			`{"grid":[`+v+`]}`, `{"grid":[{"n":`+v+`}]}`, `{"tbl":{"1":`+v+`}}`, `{"ms":{`+v+`:1}}`)
		for _, src := range srcs {
			if _, err := decodeTop([]byte(src), (*doc).decodeJSON); err == nil {
				t.Fatalf("%q: no error", src)
			}
			checkDoc(t, []byte(src))
		}
	}
}

// TestScaled compares the decimal scaling with math/big: random decimals at every scale,
// the halfway points, the ends of the int64 range, and exponents far out of it.
func TestScaled(t *testing.T) {
	scaled := func(s string, scale int) (int64, error) {
		var d Decoder
		d.Reset([]byte(s))
		c, ok := Scaled(&d, scale)
		if !ok && d.Err() == nil {
			return 0, errors.New("null")
		}
		return c, d.Done()
	}
	rng := rand.New(rand.NewSource(21))
	var texts []string
	for i := 0; i < 20000; i++ {
		texts = append(texts, randomDecimal(rng))
	}
	texts = append(texts, "0", "-0", "0.5", "1.5", "2.5", "-0.5", "-1.5", "0.05", "0.051", "0.049", "0.0049", "1e-1",
		"5e-1", "15e-1", "25e-1", "9223372036854775807", "9223372036854775806.5", "9223372036854775807.5",
		"-9223372036854775807", "-9223372036854775807.5", "9223372036854775808", "-9223372036854775808",
		"0.00000000000000000000000000000000000000000000000000000000005", "1"+strings.Repeat("0", 18), "1"+strings.Repeat("0", 19),
		"123456789012345678901234567890e-20", "0e400", "0.000e-400", "1.0000000000000000000000000000000000000000000000001")
	for _, s := range texts {
		for scale := 0; scale <= 12; scale++ {
			want, ok := refScaled(s, scale)
			got, err := scaled(s, scale)
			if ok != (err == nil) || ok && got != want || !ok && !errors.Is(err, ErrRange) {
				t.Fatalf("%s at scale %d: got %d, %v; want %d, ok=%v", s, scale, got, err, want, ok)
			}
		}
	}
	for s, want := range map[string]error{
		"1e1000000": ErrRange, "1e99999999999999999999": ErrRange, "-1e400": ErrRange,
		"1e-1000000": nil, "1e-99999999999999999999": nil, "0e99999999999999999999": nil,
		`"1"`: ErrType, "NaN": ErrType, "+Inf": ErrType, "true": ErrType, "[]": ErrType, "01": ErrSyntax, "1.e5": ErrSyntax, "1.": ErrEOF,
	} {
		c, err := scaled(s, 2)
		if !errors.Is(err, want) || want == nil && c != 0 {
			t.Fatalf("%s: got %d, %v; want %v", s, c, err, want)
		}
	}
	if c, err := scaled("null", 2); c != 0 || err == nil || err.Error() != "null" {
		t.Fatalf("null: got %d, %v", c, err)
	}
}

// TestCountMembers: the hint is exact for well-formed containers, and for malformed input it
// stays below the number of bytes scanned.
func TestCountMembers(t *testing.T) {
	for src, want := range map[string]int{
		`[]`: 0, `[ ]`: 0, "[\n]": 0, `[1]`: 1, `[1,2,3]`: 3, ` [ 1 , 2 ] `: 2, `[[1,2],[3]]`: 2, `[{},{"a":[1,2]}]`: 2,
		`["a,b","c\"],d"]`: 2, `["\\",1]`: 2, `{}`: 0, `{"a":1}`: 1, `{"a":{"b":[1,2]},"c":3}`: 2, `{"a,":"b,"}`: 1,
		`[1,2`: 1, `[`: 0, `["a`: 0, `[1,]`: 2,
	} {
		var d Decoder
		d.Reset([]byte(src))
		d.skipWS()
		d.pos++ // past the opening byte
		if got := d.countMembers(); got != want {
			t.Fatalf("%q: got %d, want %d", src, got, want)
		}
	}
	rng := rand.New(rand.NewSource(22))
	for i := 0; i < 20000; i++ {
		b := make([]byte, rng.Intn(40))
		for j := range b {
			b[j] = ",[]{}\"\\a 1:"[rng.Intn(11)]
		}
		var d Decoder
		d.Reset(b)
		if got := d.countMembers(); got > len(b) {
			t.Fatalf("%q: hint %d beyond %d bytes", b, got, len(b))
		}
	}
}

// ---------------------------------------------------------------------------------------
// The arena
// ---------------------------------------------------------------------------------------

func TestArenaNil(t *testing.T) {
	var a *Arena
	src := []byte("abc")
	b := a.PutBytes(src)
	src[0] = 'x'
	if string(b) != "abc" {
		t.Fatalf("PutBytes: %q", b)
	}
	if s := a.PutString("def"); s != "def" {
		t.Fatalf("PutString: %q", s)
	}
	if r := a.Reserve(4); len(r) != 4 {
		t.Fatalf("Reserve: len %d", len(r))
	}
	if a.PutString("") != "" || len(a.PutBytes(nil)) != 0 {
		t.Fatal("empty input")
	}
	if s := a.putUnescaped([]byte(`a\nb`)); s != "a\nb" {
		t.Fatalf("putUnescaped: %q", s)
	}
	if b, ok := a.putBase64([]byte("YWJj")); !ok || string(b) != "abc" {
		t.Fatalf("putBase64: %q %v", b, ok)
	}
	// Decoding with a nil arena copies too.
	src = []byte(`{"s":"abc","ss":["d\n"],"ms":{"k":1},"b":"AQ=="}`)
	var r doc
	var d Decoder
	d.Reset(src)
	r.decodeJSON(&d)
	if err := d.Done(); err != nil {
		t.Fatal(err)
	}
	clear(src)
	if r.S != "abc" || r.Ss[0] != "d\n" || r.MS["k"] != 1 || r.B[0] != 1 {
		t.Fatalf("decoded with a nil arena, after clearing the input: %+v", r)
	}
}

// TestArenaGrowth: a full arena starts a new buffer without moving what it handed out, and
// a handed-out slice cannot be appended into the arena: appending to one, after more values
// were put, must not change them.
func TestArenaGrowth(t *testing.T) {
	a := NewArena(8)
	var strs, want []string
	var slices [][]byte
	for i := 0; i < 200; i++ {
		s := strings.Repeat(string(rune('a'+i%26)), i%37+1)
		strs = append(strs, a.PutString(s))
		want = append(want, s)
		b := a.PutBytes([]byte(s))
		slices = append(slices, b)
		r := a.Reserve(3)
		if len(r) != 3 || cap(r) != 3 {
			t.Fatalf("Reserve: len %d cap %d", len(r), cap(r))
		}
		copy(r, "rrr")
		slices = append(slices, r)
		u := a.putUnescaped([]byte(`x\ty`))
		strs = append(strs, u)
		want = append(want, "x\ty")
		v, ok := a.putBase64([]byte("AQID"))
		if !ok {
			t.Fatal("putBase64")
		}
		slices = append(slices, v)
	}
	big := strings.Repeat("z", 5000) // more than twice the buffer of a new arena: a buffer of its own
	if s := NewArena(8).PutString(big); s != big {
		t.Fatal("a value larger than twice the capacity")
	}
	if r := NewArena(0).Reserve(10); len(r) != 10 || cap(r) != 10 {
		t.Fatalf("Reserve on an empty arena: len %d cap %d", len(r), cap(r))
	}
	strs = append(strs, a.PutString(big), a.PutString("after"))
	want = append(want, big, "after")
	for _, b := range slices {
		if cap(b) != len(b) {
			t.Fatalf("a handed-out slice has cap %d > len %d", cap(b), len(b))
		}
		_ = append(b, "overwrite"...)
	}
	for i := range strs {
		if strs[i] != want[i] {
			t.Fatalf("string %d changed: %q, want %q", i, strs[i], want[i])
		}
	}
}

// TestRepeatedReplacesElements: an array replaces the elements of a repeated field, and each
// element of a repeated message starts from the zero value, even where the field's capacity
// is reused.
func TestRepeatedReplacesElements(t *testing.T) {
	var r doc
	for _, src := range []string{
		`{"kids":[{"n":1,"s":"a"},{"n":2,"s":"b"}],"ns":[1,2,3],"ss":["x","y"],"mk":{"k":{"n":1,"s":"a"}}}`,
		`{"kids":[{"n":3}],"ns":[4],"ss":["z"],"mk":{"k":{"n":5}}}`,
	} {
		var d Decoder
		d.Reset([]byte(src))
		d.SetArena(NewArena(len(src)))
		r.decodeJSON(&d)
		if err := d.Done(); err != nil {
			t.Fatal(err)
		}
	}
	if len(r.Kids) != 1 || r.Kids[0] != (kid{N: 3}) || len(r.Ns) != 1 || r.Ns[0] != 4 || len(r.Ss) != 1 || r.Ss[0] != "z" {
		t.Fatalf("got %+v %v %q", r.Kids, r.Ns, r.Ss)
	}
	if *r.MK["k"] != (kid{N: 5}) {
		t.Fatalf("map value: got %+v, want a fresh value", *r.MK["k"])
	}
}

// TestArenaOneAllocation: with an arena, n strings cost no allocation of their own; without
// one, each is an allocation. The one allocation left with an arena is the Decoder itself:
// it is passed to the nested message decoders through function values, so the compiler
// cannot keep it on the stack (one per decode, whatever the number of strings).
func TestArenaOneAllocation(t *testing.T) {
	var sb strings.Builder
	sb.WriteString(`{"s":"first","ss":[`)
	for i := 0; i < 100; i++ {
		if i > 0 {
			sb.WriteByte(',')
		}
		fmt.Fprintf(&sb, `"string number %d with an escape\n"`, i)
	}
	sb.WriteString(`],"kid":{"s":"nested"},"b":"AQIDBA=="}`)
	src := []byte(sb.String())
	r := doc{Ss: make([]string, 0, 100)}
	decode := func(a *Arena) {
		var d Decoder
		d.Reset(src)
		d.SetArena(a)
		r.Ss = r.Ss[:0]
		r.decodeJSON(&d)
		if err := d.Done(); err != nil {
			t.Fatal(err)
		}
	}
	a := NewArena(len(src))
	withArena := testing.AllocsPerRun(100, func() {
		a.b = a.b[:0] // reuse the same buffer: only the strings' own allocations would count
		decode(a)
	})
	withoutArena := testing.AllocsPerRun(100, func() { decode(nil) })
	if withArena > 1 || withoutArena < 100 {
		t.Fatalf("allocations per decode: %v with an arena (want at most 1), %v without (want >= 100)", withArena, withoutArena)
	}
	if len(r.Ss) != 100 || r.Ss[99] != "string number 99 with an escape\n" || r.S != "first" || r.Kid.S != "nested" {
		t.Fatalf("decoded: %q ... %q", r.S, r.Ss[len(r.Ss)-1])
	}
}

// ---------------------------------------------------------------------------------------
// Random documents and fuzzing
// ---------------------------------------------------------------------------------------

func pick[T any](rng *rand.Rand, s []T) T { return s[rng.Intn(len(s))] }

var keyForms = map[string][]string{
	"int":  {"0", "1", "-1", "2147483647", "-2147483648", "2147483648", "9223372036854775807", "-9223372036854775808", "9223372036854775808", "01", "+1", " 1", "1.0", "1e2", "", "-0", "\\u0031", "1\\u0030", "x"},
	"uint": {"0", "1", "4294967295", "4294967296", "18446744073709551615", "18446744073709551616", "-1", "-0", "01", "\\u0032", "1 "},
	"bool": {"true", "false", "True", "1", "", "tru\\u0065", "false "},
	"str":  {"", "a", "b", "a", "\\u0061", "é", "\\ud83d\\ude00", "\\\"", "a\\nb", "\\ud800", "k"},
}

// randomValue writes a value for a field of the given kind: mostly valid, sometimes null or
// a token from the shared pool (any type, valid or not).
func randomValue(rng *rand.Rand, kind string, depth int) string {
	switch rng.Intn(14) {
	case 0:
		return "null"
	case 1:
		return pick(rng, tokens)
	}
	str := func() string { tok, _ := randomStringToken(rng); return tok }
	b64 := func() string {
		raw := make([]byte, rng.Intn(10))
		rng.Read(raw)
		switch rng.Intn(6) {
		case 0:
			return `"` + base64.URLEncoding.EncodeToString(raw) + `"`
		case 1:
			return `"` + base64.RawStdEncoding.EncodeToString(raw) + `"`
		case 2:
			return `"` + base64.RawURLEncoding.EncodeToString(raw) + `"`
		case 3:
			return `"` + strings.ReplaceAll(base64.StdEncoding.EncodeToString(raw), "/", `\/`) + `"`
		case 4:
			return pick(rng, []string{`"Y"`, `"YR=="`, `"YQ="`, `"Y+Q-"`, `"YQ==\n"`, `"*"`, `""`, `"===="`})
		}
		return `"` + base64.StdEncoding.EncodeToString(raw) + `"`
	}
	arr := func(elem func() string) string {
		var parts []string
		for n := rng.Intn(5); n > 0; n-- {
			if rng.Intn(12) == 0 {
				parts = append(parts, "null")
			} else {
				parts = append(parts, elem())
			}
		}
		return "[" + strings.Join(parts, pick(rng, []string{",", ", ", " ,\n"})) + "]"
	}
	obj := func(key func() string, val func() string) string {
		var parts []string
		for n := rng.Intn(5); n > 0; n-- {
			parts = append(parts, `"`+key()+`":`+val())
		}
		return "{" + strings.Join(parts, ",") + "}"
	}
	num := func() string {
		return pick(rng, []string{randomDecimal(rng), strconv.Itoa(rng.Intn(1000) - 500), pick(rng, tokens)})
	}
	kidVal := func() string {
		return obj(func() string { return pick(rng, []string{"n", "s", "x", "\\u006e"}) }, func() string {
			if rng.Intn(2) == 0 {
				return strconv.Itoa(rng.Intn(100))
			}
			return str()
		})
	}
	switch kind {
	case "s":
		return str()
	case "b":
		return b64()
	case "u64", "f32":
		return num()
	case "ns", "es", "us", "fs":
		return arr(num)
	case "bs":
		return arr(func() string { return pick(rng, []string{"true", "false", "0"}) })
	case "ss":
		return arr(str)
	case "bb":
		return arr(b64)
	case "kid":
		return kidVal()
	case "kids", "grid":
		return arr(kidVal)
	case "next":
		if depth > 2 {
			return "null"
		}
		return string(randomFieldsDoc(rng, depth+1))
	case "ms":
		return obj(func() string { return pick(rng, keyForms["str"]) }, num)
	case "mi":
		return obj(func() string { return pick(rng, keyForms["int"]) }, str)
	case "mu":
		return obj(func() string { return pick(rng, keyForms["uint"]) }, func() string { return pick(rng, []string{"true", "false"}) })
	case "mb":
		return obj(func() string { return pick(rng, keyForms["bool"]) }, num)
	case "mx":
		return obj(func() string { return pick(rng, keyForms["uint"]) }, b64)
	case "mk":
		return obj(func() string { return pick(rng, keyForms["str"]) }, kidVal)
	case "tbl":
		return obj(func() string { return pick(rng, keyForms["int"]) }, str)
	case "mv":
		return obj(func() string { return pick(rng, keyForms["int"]) }, num)
	case "dec":
		return num()
	}
	return pick(rng, tokens)
}

func randomFieldsDoc(rng *rand.Rand, depth int) []byte {
	var sb strings.Builder
	ws := func() { sb.WriteString(pick(rng, wsPool)) }
	ws()
	sb.WriteByte('{')
	for j, n := 0, rng.Intn(7); j < n; j++ {
		if j > 0 {
			sb.WriteByte(',')
		}
		ws()
		key := pick(rng, docNames)
		name := key
		switch rng.Intn(12) {
		case 0:
			name = pick(rng, keyPool) // unknown, or escaped
		case 1:
			name = escapeName(rng, key, 50)
		}
		sb.WriteString(`"` + name + `"`)
		ws()
		sb.WriteByte(':')
		ws()
		sb.WriteString(randomValue(rng, key, depth))
		ws()
	}
	sb.WriteByte('}')
	ws()
	return []byte(sb.String())
}

func mutate(rng *rand.Rand, b []byte) []byte {
	switch rng.Intn(10) {
	case 0:
		return b[:rng.Intn(len(b)+1)]
	case 1, 2:
		b[rng.Intn(len(b))] = mutBytes[rng.Intn(len(mutBytes))]
	case 3:
		at := rng.Intn(len(b) + 1)
		return append(b[:at], append([]byte{mutBytes[rng.Intn(len(mutBytes))]}, b[at:]...)...)
	case 4:
		at := rng.Intn(len(b))
		return append(b[:at], b[at+1:]...)
	}
	return b
}

func TestFieldsDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2027))
	n := 200000
	if testing.Short() {
		n = 20000
	}
	accepted := 0
	for i := 0; i < n; i++ {
		src := mutate(rng, randomFieldsDoc(rng, 0))
		checkDoc(t, src)
		if _, err := decodeTop(src, (*doc).decodeJSON); err == nil {
			accepted++
		}
	}
	if accepted < n/10 {
		t.Fatalf("only %d of %d random documents are valid: the generator tests little but errors", accepted, n)
	}
}

func FuzzFields(f *testing.F) {
	rng := rand.New(rand.NewSource(9))
	for i := 0; i < 300; i++ {
		f.Add(randomFieldsDoc(rng, 0))
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		checkDoc(t, src)
	})
}

// TestFieldsNestingDepth: arrays, maps and messages count against MaxDepth the same way as
// skipped values, a scalar inside the deepest container included.
func TestFieldsNestingDepth(t *testing.T) {
	for n := MaxDepth - 4; n <= MaxDepth+1; n++ {
		for _, src := range []string{
			strings.Repeat(`{"next":`, n) + "{}" + strings.Repeat("}", n),
			strings.Repeat(`{"next":`, n) + `{"ns":[1]}` + strings.Repeat("}", n),
			strings.Repeat(`{"next":`, n) + `{"ms":{"a":1}}` + strings.Repeat("}", n),
			strings.Repeat(`{"next":`, n) + `{"kids":[{"n":1}]}` + strings.Repeat("}", n),
			strings.Repeat(`{"next":`, n) + `{"grid":[{}]}` + strings.Repeat("}", n),
			strings.Repeat(`{"next":`, n) + `{"s":"x"}` + strings.Repeat("}", n),
		} {
			checkDoc(t, []byte(src))
		}
	}
	src := strings.Repeat(`{"next":`, 1<<16)
	if _, err := decodeTop([]byte(src), (*doc).decodeJSON); !errors.Is(err, ErrDepth) {
		t.Fatalf("deep recursion: got %v, want ErrDepth", err)
	}
}

// TestOpenDepth: ArrStart and MapStart count the container against MaxDepth. (For a member,
// Next has already checked the same limit, so this is reached by direct calls.)
func TestOpenDepth(t *testing.T) {
	for _, src := range []string{`[]`, `{}`} {
		var d Decoder
		d.Reset([]byte(src))
		d.depth = MaxDepth
		var ok bool
		if src == `[]` {
			var a Arr
			ok = d.ArrStart(&a)
		} else {
			var m Map
			ok = d.MapStart(&m)
		}
		if ok || !errors.Is(d.Err(), ErrDepth) {
			t.Fatalf("%s at depth %d: got %v", src, MaxDepth+1, d.Err())
		}
	}
}
