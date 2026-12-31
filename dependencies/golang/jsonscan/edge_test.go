package jsonscan

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
)

// Edge-case tests, one group per kind of input that tends to break a JSON decoder:
//
//   - strings: every byte after a backslash, every \uXXXX code unit, every surrogate pair,
//     every 1- and 2-byte body, every 3-byte body that starts with a lead byte, every code
//     point raw, raw binary data, and each special byte at every offset of the word loop;
//   - floats: zeros, subnormals, the float32/float64 limits and halfway points, the limits
//     of the fast paths, huge exponents and mantissas, and a round trip of what ToJSON writes;
//   - integers: the bounds of every width ±2, powers of two and ten, both fast-path digit
//     limits, the quoted 64-bit forms, and a round trip of what ToJSON writes;
//   - null, empty objects, empty arrays and empty strings;
//   - crafted invalid documents, every 1-byte mutation of valid documents, every prefix, and
//     the nesting limit;
//   - error kinds and offsets, decoder reuse, and key tables (empty, large, colliding hashes,
//     escaped names).
//
// Every expectation comes from an oracle that shares no code with the decoder: encoding/json
// and utf8.Valid for the grammar and for string values, strconv for numbers, and the
// reference decoder of jsonscan_test.go (itself checked against encoding/json) for whole
// documents.

// oneKeys is the key table of a message with the single field "v".
var oneKeys = NewKeys("v")

// decodeInto decodes `{"v":<src>}` with dec into a copy of v, as the generated FromJSON of a
// one-field message does, and returns the field afterwards.
func decodeInto[T any](src string, v T, dec func(*Decoder, *T)) (T, error) {
	var d Decoder
	var o Obj
	d.Reset([]byte(`{"v":` + src + `}`))
	if !d.ObjStart(&o, oneKeys) {
		return v, d.Err()
	}
	for {
		switch d.Next(&o) {
		case 0:
			dec(&d, &v)
		case -1:
			return v, d.Done()
		}
	}
}

// decodeOne is decodeInto starting from the zero value.
func decodeOne[T any](src string, dec func(*Decoder, *T)) (T, error) {
	var zero T
	return decodeInto(src, zero, dec)
}

// hasExtToken reports whether src contains one of the extension tokens, which
// encoding/json rejects and the decoder accepts.
func hasExtToken(src []byte) bool {
	return bytes.Contains(src, []byte("NaN")) || bytes.Contains(src, []byte("+Inf")) || bytes.Contains(src, []byte("-Inf"))
}

// ---------------------------------------------------------------------------------------
// Strings
// ---------------------------------------------------------------------------------------

// checkString checks scanString and unescape on src, a quote followed by a string body:
// src must be accepted exactly when it is one valid JSON string by encoding/json and
// utf8.Valid, and its value must be the one json.Unmarshal returns. On an error, the offset
// must be inside src, and equal to len(src) exactly for ErrEOF.
func checkString(t testing.TB, src []byte) {
	t.Helper()
	want := len(src) >= 2 && src[0] == '"' && src[len(src)-1] == '"' && stdValid(src)
	end, escaped, err := scanString(src, 1)
	if got := err == nil && end == len(src)-1; got != want {
		t.Fatalf("%q: scanString end=%d err=%v; encoding/json valid=%v", src, end, err, want)
	}
	if err != nil {
		if end < 1 || end > len(src) || errors.Is(err, ErrEOF) != (end == len(src)) {
			t.Fatalf("%q: %v at offset %d", src, err, end)
		}
		return
	}
	if !want {
		return // a complete string followed by more bytes
	}
	body := src[1:end]
	if escaped != (bytes.IndexByte(body, '\\') >= 0) {
		t.Fatalf("%q: escaped=%v", src, escaped)
	}
	if escaped {
		raw := body
		body = unescape(raw)
		checkPutUnescaped(t, raw, body)
	}
	var s string
	if err := json.Unmarshal(src, &s); err != nil {
		t.Fatalf("%q: encoding/json: %v", src, err)
	}
	if string(body) != s {
		t.Fatalf("%q: decoded to %q, encoding/json %q", src, body, s)
	}
}

// checkPutUnescaped decodes raw, an escaped string body, through the arena: in place in a
// free tail of exactly len(raw) bytes (so writing past the body panics), filled with stale
// bytes, after a value that must stay intact. It must give want and take len(want) bytes.
func checkPutUnescaped(t testing.TB, raw, want []byte) {
	t.Helper()
	a := NewArena(len("prefix") + len(raw))
	pre := a.PutString("prefix")
	tail := a.b[len(a.b):cap(a.b)]
	for i := range tail {
		tail[i] = '\\'
	}
	got := a.putUnescaped(raw)
	if got != string(want) || pre != "prefix" || len(a.b) != len("prefix")+len(want) {
		t.Fatalf("%q: putUnescaped = %q (prefix %q, arena len %d), want %q", raw, got, pre, len(a.b), want)
	}
	if got := (*Arena)(nil).putUnescaped(raw); got != string(want) {
		t.Fatalf("%q: nil arena putUnescaped = %q, want %q", raw, got, want)
	}
}

// TestUnescapeSegments puts two to four escapes of every kind at every offset and with
// every gap from 0 to 19 bytes, so that each escape, and each run shifted forward between
// two escapes, starts and ends at every position of the 8-byte word loop.
func TestUnescapeSegments(t *testing.T) {
	escapes := []string{`\n`, `\"`, `\\`, `\/`, `A`, `é`, `€`, `😀`, `\ud800`, `\udc00`}
	for k := 0; k < 9; k++ {
		for gap := 0; gap < 20; gap++ {
			for _, e1 := range escapes {
				for _, e2 := range escapes {
					mid := strings.Repeat("m", gap)
					body := strings.Repeat("a", k) + e1 + mid + e2 + "zz"
					checkString(t, []byte(`"`+body+`"`))
					checkString(t, []byte(`"`+body+mid+e1+"é"+e2+mid+`"`))
				}
			}
		}
	}
}

// checkStringAll is checkString plus the whole decoder against the reference, with src as
// the value of an unknown member, inside an array and an object, as a member name, and as
// the (quoted) value of a float and a 64-bit integer field.
func checkStringAll(t testing.TB, src []byte) {
	t.Helper()
	checkString(t, src)
	s := string(src)
	check(t, []byte(`{"x":`+s+`}`))
	check(t, []byte(`{"x":[`+s+`,1]}`))
	check(t, []byte(`{`+s+`:1}`))
	check(t, []byte(`{"d":2,`+s+`:{"a":`+s+`},"Int32Val":3}`))
	check(t, []byte(`{"d":`+s+`,"Int64Value":`+s+`}`))
}

// TestStringEscapeEveryByte puts every byte after a backslash: only \" \\ \/ \b \f \n \r \t
// and \u with four hex digits are escapes.
func TestStringEscapeEveryByte(t *testing.T) {
	for c := 0; c < 256; c++ {
		esc := `\` + string([]byte{byte(c)})
		_, _, err := scanString([]byte(`"`+esc+`"`), 1)
		if want := strings.IndexByte(`"\/bfnrt`, byte(c)) >= 0; (err == nil) != want {
			t.Fatalf("%q: err=%v, want valid=%v", esc, err, want)
		}
		for _, tail := range []string{"", "0041", "00E9", `d83d\ude00`, "12", "zzzz", `"`} {
			checkStringAll(t, []byte(`"`+esc+tail+`"`))
			checkStringAll(t, []byte(`"abcdefghij`+esc+tail+`klmnopqrst"`))
		}
	}
}

// TestUnicodeEscapeEveryCodeUnit decodes \u0000 .. \uFFFF in lower and upper case hex,
// alone, inside the word loop and doubled. A lone surrogate decodes to U+FFFD, as in
// encoding/json.
func TestUnicodeEscapeEveryCodeUnit(t *testing.T) {
	for u := 0; u <= 0xFFFF; u++ {
		want := string(rune(u))
		if utf16.IsSurrogate(rune(u)) {
			want = string(utf8.RuneError)
		}
		if got := string(unescape([]byte(fmt.Sprintf(`\u%04X`, u)))); got != want {
			t.Fatalf(`\u%04X: got %q, want %q`, u, got, want)
		}
		checkString(t, []byte(fmt.Sprintf(`"\u%04x"`, u)))
		checkString(t, []byte(fmt.Sprintf(`"\u%04X"`, u)))
		checkString(t, []byte(fmt.Sprintf(`"ab\u%04xcdefghijklmn"`, u)))
		checkString(t, []byte(fmt.Sprintf(`"abcdefg\u%04X\u%04x"`, u, u)))
		if u < 0x100 || u%257 == 0 || u >= 0xD7F0 && u <= 0xE010 || u >= 0xFFF0 {
			checkStringAll(t, []byte(fmt.Sprintf(`"\u%04x"`, u)))
		}
	}
}

// TestSurrogatePairs decodes every surrogate pair (2^20) to its code point, and every broken
// pair as encoding/json does.
func TestSurrogatePairs(t *testing.T) {
	const hexDigits = "0123456789abcdef"
	put := func(b []byte, v int) {
		b[0], b[1], b[2], b[3] = hexDigits[v>>12], hexDigits[v>>8&15], hexDigits[v>>4&15], hexDigits[v&15]
	}
	esc := []byte(`\ud800\udc00`)
	src := []byte(`"\ud800\udc00"`)
	var want [utf8.UTFMax]byte
	for hi := 0xD800; hi <= 0xDBFF; hi++ {
		put(esc[2:], hi)
		for lo := 0xDC00; lo <= 0xDFFF; lo++ {
			put(esc[8:], lo)
			r := utf16.DecodeRune(rune(hi), rune(lo))
			if r < 0x10000 || r > utf8.MaxRune {
				t.Fatalf("utf16.DecodeRune(%#x, %#x) = %#x", hi, lo, r)
			}
			n := utf8.EncodeRune(want[:], r)
			if got := unescape(esc); !bytes.Equal(got, want[:n]) {
				t.Fatalf("%s: got %q, want %q", esc, got, want[:n])
			}
		}
		put(src[3:], hi)
		put(src[9:], 0xDC00+hi&0x3FF)
		checkString(t, src)
	}
	for _, s := range []string{
		`"\ud800"`, `"\udbff"`, `"\udc00"`, `"\udfff"`, `"\ud800\ud800"`, `"\udbff\udbff"`, `"\udc00\ud800"`,
		`"\udc00\udc00"`, `"\udfff\ud800\udc00"`, `"\ud800\ud800\udc00"`, `"\ud800\udc00\udc00"`, `"\ud800x"`,
		`"x\udc00"`, `"\ud800\u0041"`, `"\ud800\n"`, `"\ud800\\udc00"`, `"\ud800\/"`, `"\ud800udc00"`,
		`"\ud800\udc0"`, `"\ud800\udc0g"`, `"\ud800\u"`, `"\ud800\"`, `"\ud800é"`, `"\uD83D\uDE00"`,
		`"\uD83d\udE00"`, `"\ud83d\ude00\ud83d\ude00"`, `"\ud7ff\ue000"`, `"\ud800\ue000"`, `"\ud800\udbff\udc00"`,
		`"\uDBFF\uDFFF"`, `"\uD800\uDC00"`, `"\ud83d\ude00abcdefghij\ud83d"`, `"abcdefghij\ud83d"`,
		`"\ud800\u0000"`, `"\ud800\uffff"`, `"\ud800\ud7ff"`, `"\ud800\ude00\ud800"`,
	} {
		checkStringAll(t, []byte(s))
	}
}

// TestStringRawBytes checks raw bytes in a string body against encoding/json: every 1- and
// 2-byte body, alone (the byte-by-byte tail) and padded so that it sits in the 8-byte word
// loop or straddles a word boundary; every 3-byte body that starts with a lead byte; every
// code point raw, surrogates (invalid in UTF-8) included; and multi-byte sequences cut by
// the end of the input.
func TestStringRawBytes(t *testing.T) {
	pads := [][2]string{{"", ""}, {"", "abcdefghijkl"}, {"abcdef", ""}, {"abcdefg", "hijklmnopq"}}
	var buf []byte
	mk := func(p [2]string, body ...byte) []byte {
		buf = append(buf[:0], '"')
		buf = append(buf, p[0]...)
		buf = append(buf, body...)
		buf = append(buf, p[1]...)
		return append(buf, '"')
	}
	for _, p := range pads {
		for c := 0; c < 256; c++ {
			checkString(t, mk(p, byte(c)))
			for c2 := 0; c2 < 256; c2++ {
				checkString(t, mk(p, byte(c), byte(c2)))
			}
		}
	}

	// With a lead byte first, a 3-byte body is valid exactly when it is valid UTF-8 with no
	// quote, backslash or control byte (an ASCII byte can only follow a complete sequence).
	for _, p := range [][2]string{{"", ""}, {"abcdef", "ghijklmnop"}} {
		src := mk(p, 'x', 'y', 'z')
		at := 1 + len(p[0])
		body := src[at : at+3]
		for c0 := 0xC0; c0 < 0x100; c0++ {
			for c1 := 0; c1 < 0x100; c1++ {
				for c2 := 0; c2 < 0x100; c2++ {
					body[0], body[1], body[2] = byte(c0), byte(c1), byte(c2)
					want := utf8.Valid(body) && c1 >= 0x20 && c2 >= 0x20 && c1 != '"' && c2 != '"' && c1 != '\\' && c2 != '\\'
					end, _, err := scanString(src, 1)
					if got := err == nil && end == len(src)-1; got != want {
						t.Fatalf("%q: scanString end=%d err=%v, want valid=%v", src, end, err, want)
					}
					if err != nil && (end < at || end > len(src)) {
						t.Fatalf("%q: error offset %d outside the body", src, end)
					}
				}
			}
		}
	}

	// Every code point, raw, at the start of the word loop, across a word boundary and in the
	// tail. A surrogate written in UTF-8 form (ED A0 80 ..) is not valid UTF-8.
	for _, p := range [][2]string{{"", ""}, {"abcdef", "ghijklmnop"}, {"a", "bcdefghijklmnopq"}} {
		for r := rune(0x80); r <= utf8.MaxRune; r++ {
			var enc []byte
			if utf16.IsSurrogate(r) {
				enc = []byte{0xE0 | byte(r>>12), 0x80 | byte(r>>6)&0x3F, 0x80 | byte(r)&0x3F}
			} else {
				enc = utf8.AppendRune(nil, r)
			}
			src := mk(p, enc...)
			end, _, err := scanString(src, 1)
			if valid := !utf16.IsSurrogate(r); (err == nil && end == len(src)-1) != valid {
				t.Fatalf("U+%04X %q: end=%d err=%v, want valid=%v", r, src, end, err, valid)
			}
		}
	}

	// A multi-byte sequence cut by the end of the input is ErrEOF; cut by the closing quote,
	// it is a syntax error at its first byte.
	for _, r := range []rune{0x80, 0x7FF, 0x800, 0xFFFF, 0x10000, utf8.MaxRune, 'é', '€', '中', '😀'} {
		enc := string(r)
		for cut := 1; cut < len(enc); cut++ {
			for _, pre := range []string{"", "abcdefgh"} {
				src := `"` + pre + enc[:cut]
				end, _, err := scanString([]byte(src), 1)
				if !errors.Is(err, ErrEOF) || end != len(src) {
					t.Fatalf("%q: end=%d err=%v, want ErrEOF at %d", src, end, err, len(src))
				}
				end, _, err = scanString([]byte(src+`"`), 1)
				if !errors.Is(err, ErrSyntax) || end != 1+len(pre) {
					t.Fatalf("%q: end=%d err=%v, want ErrSyntax at %d", src+`"`, end, err, 1+len(pre))
				}
				checkString(t, []byte(src+`"`))
				check(t, []byte(`{"x":`+src))
				check(t, []byte(`{"x":`+src+`"}`))
			}
		}
	}
}

// TestStringSpecialAtEveryOffset puts each special sequence at every offset of a string long
// enough for the 8-byte word loop, with tails of every length after it, closed and cut by
// the end of the input. For the invalid sequences the error offset must be the bad byte.
func TestStringSpecialAtEveryOffset(t *testing.T) {
	specials := []struct {
		s   string
		bad int // offset of the bad byte inside s, or -1 when s is valid or depends on the tail
	}{
		{`\"`, -1}, {`\\`, -1}, {`\/`, -1}, {`\b`, -1}, {`\u00e9`, -1}, {`\uD83D\uDE00`, -1}, {`\ud800`, -1},
		{"\x7f", -1}, {"\xc3\xa9", -1}, {"\xe2\x82\xac", -1}, {"\xf0\x9f\x98\x80", -1}, {"\xef\xbf\xbd", -1},
		{`\`, -1}, {`"`, -1},
		{`\x`, 1}, {`\u12`, 4}, {`\U0041`, 1}, {"\\\x00", 1}, {"\\\xc3\xa9", 1},
		{"\x00", 0}, {"\x09", 0}, {"\x0a", 0}, {"\x1f", 0}, {"\x80", 0}, {"\xbf", 0}, {"\xc3", 0}, {"\xc0\x80", 0},
		{"\xc1\xbf", 0}, {"\xe2\x82", 0}, {"\xe0\x80\xaf", 0}, {"\xed\xa0\x80", 0}, {"\xf0\x9f\x98", 0},
		{"\xf4\x90\x80\x80", 0}, {"\xf5\x80\x80\x80", 0}, {"\xf8\x88\x80\x80\x80", 0}, {"\xfe", 0}, {"\xff", 0},
	}
	for _, sp := range specials {
		for k := 0; k <= 24; k++ {
			for _, after := range []int{0, 1, 7, 8, 20} {
				body := strings.Repeat("a", k) + sp.s + strings.Repeat("z", after)
				src := []byte(`"` + body + `"`)
				checkStringAll(t, src)
				checkString(t, src[:len(src)-1]) // cut by the end of the input
				if sp.bad >= 0 {
					end, _, err := scanString(src, 1)
					if !errors.Is(err, ErrSyntax) || end != 1+k+sp.bad {
						t.Fatalf("%q: end=%d err=%v, want ErrSyntax at %d", src, end, err, 1+k+sp.bad)
					}
				}
			}
		}
	}
}

// shortEscapes are the two-byte escapes of the runes that have one.
var shortEscapes = map[rune]string{'"': `\"`, '\\': `\\`, '/': `\/`, '\b': `\b`, '\f': `\f`, '\n': `\n`, '\r': `\r`, '\t': `\t`}

// randomStringToken returns a valid JSON string token and its value. Each rune is written
// raw, with a short escape or as \uXXXX (a surrogate pair above U+FFFF), at random; control
// bytes, quotes and backslashes are always escaped.
func randomStringToken(rng *rand.Rand) (tok, val string) {
	var tb, vb strings.Builder
	tb.WriteByte('"')
	n := rng.Intn(30)
	for i := 0; i < n; i++ {
		var r rune
		switch rng.Intn(8) {
		case 0:
			r = rune(rng.Intn(0x20)) // control
		case 1:
			r = rune(`"\/`[rng.Intn(3)])
		case 2:
			r = rune(0x80 + rng.Intn(0x780)) // 2 bytes
		case 3:
			r = rune(0x800 + rng.Intn(0xD800-0x800)) // 3 bytes below the surrogates
		case 4:
			r = rune(0xE000 + rng.Intn(0x2000)) // 3 bytes above the surrogates
		case 5:
			r = rune(0x10000 + rng.Intn(utf8.MaxRune-0xFFFF)) // 4 bytes
		case 6:
			r = []rune{0x7F, 0xFFFD, 0xFEFF, 0x2028, 0x2029, 0xFFFF, utf8.MaxRune}[rng.Intn(7)]
		default:
			r = rune(0x20 + rng.Intn(0x5F)) // printable ASCII
		}
		vb.WriteRune(r)
		mustEscape := r < 0x20 || r == '"' || r == '\\'
		switch mode := rng.Intn(3); {
		case !mustEscape && mode == 0:
			tb.WriteRune(r)
		case shortEscapes[r] != "" && mode == 1:
			tb.WriteString(shortEscapes[r])
		case r > 0xFFFF:
			hi, lo := utf16.EncodeRune(r)
			fmt.Fprintf(&tb, `\u%04x\u%04X`, hi, lo)
		default:
			fmt.Fprintf(&tb, `\u%04x`, r)
		}
	}
	tb.WriteByte('"')
	return tb.String(), vb.String()
}

// TestStringBinaryData feeds binary data: raw random bytes (valid only when they happen to be
// text), the same bytes as encoding/json writes them (control bytes escaped, invalid UTF-8
// replaced, <>& escaped), as base64 (protobuf JSON for bytes fields), and random text with
// every escape form, whose value is known.
func TestStringBinaryData(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	n := 20000
	if testing.Short() {
		n = 2000
	}
	raw := make([]byte, 64)
	for i := 0; i < n; i++ {
		b := raw[:rng.Intn(len(raw))]
		for j := range b {
			b[j] = byte(rng.Intn(256))
			if rng.Intn(3) == 0 {
				b[j] &= 0x7F // more ASCII, so that some bodies are valid
			}
		}
		checkString(t, append(append([]byte{'"'}, b...), '"'))
		enc, err := json.Marshal(string(b))
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := scanString(enc, 1); err != nil {
			t.Fatalf("%q from encoding/json: %v", enc, err)
		}
		checkStringAll(t, enc)
		var sb strings.Builder
		e := json.NewEncoder(&sb)
		e.SetEscapeHTML(false)
		if err := e.Encode(string(b)); err != nil {
			t.Fatal(err)
		}
		checkString(t, []byte(strings.TrimSuffix(sb.String(), "\n")))
		checkStringAll(t, []byte(`"`+base64.StdEncoding.EncodeToString(b)+`"`))

		tok, val := randomStringToken(rng)
		end, escaped, err := scanString([]byte(tok), 1)
		if err != nil || end != len(tok)-1 {
			t.Fatalf("%q: end=%d err=%v", tok, end, err)
		}
		got := []byte(tok[1:end])
		if escaped {
			got = unescape(got)
		}
		if string(got) != val {
			t.Fatalf("%q: decoded to %q, want %q", tok, got, val)
		}
		checkStringAll(t, []byte(tok))
	}
	// Every printable ASCII byte raw (DEL needs no escape), and every byte value escaped.
	var all, escAll []byte
	for c := 0x20; c < 0x80; c++ {
		if c != '"' && c != '\\' {
			all = append(all, byte(c))
		}
	}
	for c := 0; c < 0x100; c++ {
		escAll = fmt.Appendf(escAll, `\u%04x`, c)
	}
	for _, s := range [][]byte{all, escAll} {
		src := append(append([]byte{'"'}, s...), '"')
		if _, _, err := scanString(src, 1); err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		checkStringAll(t, src)
	}
}

// TestEscapedKeys: a member name written with escapes is never a field name, even when it
// decodes to one (field names never need escaping, and hulu rejects JSON names that an
// encoder could escape). Every escaped form of every known name (every byte, one byte at
// each position, lower and upper case hex) is an unknown member: skipped, its value still
// checked, and the raw name in the same document still matches.
func TestEscapedKeys(t *testing.T) {
	vals := []string{"1.5", "2.5", "-3", "4", "5", "6", "true", "1"}
	escByte := func(c byte, upper bool) string {
		if upper {
			return fmt.Sprintf(`\u%04X`, c)
		}
		return fmt.Sprintf(`\u%04x`, c)
	}
	for idx, name := range recNames {
		var plain rec
		if err := plain.fromJSON([]byte(`{"` + name + `":` + vals[idx] + `}`)); err != nil {
			t.Fatal(err)
		}
		var forms []string
		for _, upper := range []bool{false, true} {
			var sb strings.Builder
			for j := 0; j < len(name); j++ {
				sb.WriteString(escByte(name[j], upper))
			}
			forms = append(forms, sb.String())
		}
		for j := 0; j < len(name); j++ {
			forms = append(forms, name[:j]+escByte(name[j], j%2 == 0)+name[j+1:])
		}
		forms = append(forms, name+`\u0000`, name+`\"`, `\u0020`+name)
		for _, f := range forms {
			for _, src := range []string{
				`{"` + f + `":` + vals[idx] + `}`,
				`{"` + f + `":"not a number","x":[1]}`, // any valid value: it is an unknown member
			} {
				var got rec
				if err := got.fromJSON([]byte(src)); err != nil || !sameRec(&got, &rec{}) {
					t.Fatalf("%s: got %+v, %v; want an unknown member", src, got, err)
				}
				check(t, []byte(src))
			}
			// The raw name after the escaped one still matches.
			src := `{"` + f + `":0,"` + name + `":` + vals[idx] + `}`
			var got rec
			if err := got.fromJSON([]byte(src)); err != nil || !sameRec(&got, &plain) {
				t.Fatalf("%s: got %+v, %v; want %+v", src, got, err, plain)
			}
			check(t, []byte(src))
			// Skipped, but still checked.
			for _, bad := range []string{`01`, `"\q"`, `[1,]`, `tru`} {
				src := `{"` + f + `":` + bad + `}`
				if err := new(rec).fromJSON([]byte(src)); err == nil {
					t.Fatalf("%s: no error", src)
				}
				check(t, []byte(src))
			}
		}
	}
	for src, want := range map[string]int32{
		`{"Int32Val":1,"Int32\u0056al":2}`:                     1,
		`{"Int32\u0056al":1,"Int32Val":2}`:                     2,
		`{"Int32\u0056al":1,"Int32Val":2,"\u0049nt32Val":3}`:   2,
		`{"Int32Val":1,"d":0,"Int32Val":2,"x":0,"Int32Val":3}`: 3,
	} {
		var got rec
		if err := got.fromJSON([]byte(src)); err != nil || got.I32 != want {
			t.Fatalf("%s: got %d, %v; want %d", src, got.I32, err, want)
		}
		check(t, []byte(src))
	}
}

// ---------------------------------------------------------------------------------------
// Floats
// ---------------------------------------------------------------------------------------

// floatEdgeTexts are valid JSON numbers at the edges of float32 and float64: zeros,
// subnormals, the normal boundary, the largest values and the first ones that overflow,
// halfway points, integers around 2^24 and 2^53, exponent forms and long mantissas.
func floatEdgeTexts() []string {
	return []string{
		// zeros
		"0", "-0", "0.0", "-0.0", "0e0", "-0e0", "0E+0", "0e-0", "0.000", "0e999999999999999999999",
		"-0e-999999999999999999999", "0." + strings.Repeat("0", 500),
		// float64 subnormals and the normal boundary
		"5e-324", "4.9406564584124654e-324", "2.4703282292062327e-324", "2.4703282292062328e-324",
		"2.4703282292062327208828439643411068618252990130716238221279284125033775363510437593264991818081799618989828234772285886546332835517796989819938739800539093906315035659515570226392290858392449105184435931802849936536152500319370457678249219365623669863658480757001585769269903706311928279558551332927834338409351978015531246597263579574622766465272827220056374006485499977096599470454020828166226237857393450736339007967761930577506740176324673600968951340535537458516661134223766678604162159680461914467291840300530057530849048765391711386591646239524912623653881879636239373280423891018672348497668235089863388587925628302755995657524455507255189313690836254779186948667994968324049705821028513185451396213837722826145437693412532098591327667236328125e-324",
		"1e-323", "2.2250738585072011e-308", "2.2250738585072012e-308", "2.2250738585072014e-308", "1e-307",
		"0." + strings.Repeat("0", 323) + "5", "0." + strings.Repeat("0", 400) + "1", "1e-400", "1e-99999999999999999999",
		// float64 max and overflow
		"1.7976931348623157e308", "1.7976931348623158e308", "1.7976931348623159e308", "1e308", "1e309",
		"179769313486231570814527423731704356798070567525844996598917476803157260780028538760589558632766878171540458953514382464234321326889464182768467546703537516986049910576551282076245490090389328944075868508455133942304583236903222948165808559332123348274797826204144723168738177180919299881250404026184124858368",
		"179769313486231580793728971405303415079934132710037826936173778980444968292764750946649017977587207096330286416692887910946555547851940402630657488671505820681908902000708383676273854845817711531764475730270069855571366959622842914819860834936475292719074168444365510704342711559699508093042880177904174497792",
		"1" + strings.Repeat("0", 309), strings.Repeat("9", 400), "1e99999999999999999999", "1E+0000000000000000000400",
		// integers around 2^53 and 2^64
		"9007199254740991", "9007199254740992", "9007199254740993", "9007199254740994", "9007199254740995",
		"9223372036854775807", "9223372036854775808", "18446744073709551615", "18446744073709551616",
		// float64 halfway points: exactly halfway rounds to even
		"1.00000000000000011102230246251565404236316680908203125",
		"1.00000000000000011102230246251565404236316680908203124",
		"1.00000000000000011102230246251565404236316680908203126",
		"0.1000000000000000055511151231257827021181583404541015625", "0.1", "0.2", "0.3", "0.30000000000000004",
		"1e23", "8.41e21", "5e-1", "4.35", "2.675", "123456.789e3", "3.141592653589793", "2.718281828459045",
		// float32: max, the first value that overflows, the normal boundary, subnormals
		"3.4028234663852886e38", "3.4028235e38", "3.40282356e38", "3.4028235677973366e38", "3.4028235677973367e38",
		"340282356779733661637539395458142568447", "340282356779733661637539395458142568448", "1e39",
		"1.17549435e-38", "1.1754942e-38", "1.17549421069244107548702944484928734882705242874589333385717453057158887047561890426550235133618116378784179687e-38",
		"1.4e-45", "1.401298464324817e-45", "7.006492321624085e-46", "7.006492321624086e-46", "7e-46", "1e-46",
		// float32 integers around 2^24 and double-rounding traps (decimal -> float64 -> float32)
		"16777215", "16777216", "16777217", "16777218", "16777219", "16777217.0", "1677721.75", "0.16777217",
		"1.00000017881393432617187499", "1.000000178813934326171875", "1.00000017881393432617187501",
		"1.0000000596046447753906250", "1.0000000596046447753906251", "0.10000000149011612",
		"1.4012984643248170709237295832899161312802619418765e-45", "7.0064923216240853546186479164495806564013097093825e-46",
		// exponent forms
		"1e0", "1E0", "1e+0", "1e-0", "1e007", "1E+0010", "1e-0001", "10e-1", "0.5e1", "1.5E-3", "123e-2",
		"0.000001e6", "1000000e-6", "1e-7", "1e21", "1e22", "1e-22",
		// long mantissas
		"0." + strings.Repeat("3", 800), strings.Repeat("1", 30) + "e-29", "1" + strings.Repeat("0", 400) + "e-400",
		"0." + strings.Repeat("9", 800), "4" + strings.Repeat("9", 800) + "e-801",
	}
}

func expectFloat(t *testing.T, src string, bitSize int, got float64, err error, want float64, werr error) {
	t.Helper()
	if werr != nil {
		if !errors.Is(err, ErrRange) {
			t.Fatalf("%.80s as float%d: got %v, %v; want ErrRange", src, bitSize, got, err)
		}
		return
	}
	if err != nil || math.Float64bits(got) != math.Float64bits(want) {
		t.Fatalf("%.80s as float%d: got %v (%#x), %v; want %v (%#x)", src, bitSize, got, math.Float64bits(got), err,
			want, math.Float64bits(want))
	}
}

// TestFloatEdgeValues decodes every edge text, its negation and its quoted form into float32
// and float64 fields, bit for bit against strconv.ParseFloat; a finite number too large for
// the type is ErrRange.
func TestFloatEdgeValues(t *testing.T) {
	var texts []string
	for _, s := range floatEdgeTexts() {
		texts = append(texts, s)
		if s[0] != '-' {
			texts = append(texts, "-"+s)
		}
	}
	for _, s := range texts {
		w64, e64 := strconv.ParseFloat(s, 64)
		w32, e32 := strconv.ParseFloat(s, 32)
		if e64 != nil && !errors.Is(e64, strconv.ErrRange) || !reNumber.MatchString(s) {
			t.Fatalf("test input %.80q is not a JSON number: %v", s, e64)
		}
		for _, src := range []string{s, `"` + s + `"`} {
			g64, err := decodeOne(src, Float[float64])
			expectFloat(t, src, 64, g64, err, w64, e64)
			g32, err := decodeOne(src, Float[float32])
			expectFloat(t, src, 32, float64(g32), err, w32, e32)
		}
		check(t, []byte(`{"d":`+s+`,"Float32":`+s+`}`))
		check(t, []byte(`{"Float32":"`+s+`","d":"`+s+`"}`))
		for _, k := range []string{"Int32Val", "Int64Value", "Uint32ValueXYZ1", "Uint64ValueXYZ12", "x"} {
			check(t, []byte(`{"`+k+`":`+s+`}`))
		}
	}
}

// TestFloatNonFinite: the bare tokens ToJSON writes and the protobuf JSON strings (also
// written with escapes) are accepted; every other spelling is rejected, and none of them is
// an integer.
func TestFloatNonFinite(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	ok := map[string]float64{
		`NaN`: nan, `+Inf`: inf, `-Inf`: -inf, `"NaN"`: nan, `"Infinity"`: inf, `"-Infinity"`: -inf,
		`"\u004eaN"`: nan, `"\u0049nfinity"`: inf, `"-Infinit\u0079"`: -inf, `"\u002dInfinity"`: -inf,
	}
	for src, want := range ok {
		g64, err := decodeOne(src, Float[float64])
		g32, err32 := decodeOne(src, Float[float32])
		same := func(g float64) bool { return math.IsNaN(want) && math.IsNaN(g) || g == want }
		if err != nil || err32 != nil || !same(g64) || !same(float64(g32)) {
			t.Fatalf("%s: got %v, %v / %v, %v; want %v", src, g64, err, g32, err32, want)
		}
		for _, k := range []string{"Int32Val", "Int64Value", "Uint32ValueXYZ1", "Uint64ValueXYZ12", "EnumValueWithAVeryLongName"} {
			var r rec
			if err := r.fromJSON([]byte(`{"` + k + `":` + src + `}`)); !errors.Is(err, ErrType) {
				t.Fatalf("%s for %s: got %v, want ErrType", src, k, err)
			}
		}
		check(t, []byte(`{"d":`+src+`,"Float32":`+src+`}`))
	}
	for _, src := range []string{
		`"+Infinity"`, `"Inf"`, `"inf"`, `"-inf"`, `"nan"`, `"-NaN"`, `"+NaN"`, `"NaN "`, `" NaN"`, `"NaN\u0000"`,
		`"Infinity\n"`, `"INFINITY"`, `"infinity"`, `"-Infinityx"`, `"+Inf"`, `"-Inf"`, `"Infinity "`, `""`, `"-"`,
		`Infinity`, `-Infinity`, `+Infinity`, `NaN0`, `NaN.5`, `-NaN`, `+NaN`, `nan`, `+inf`, `-inf`, `INF`, `Inf`,
		`+Inf0`, `-Inf-Inf`, `++Inf`, `--Inf`, `+-Inf`, `+ Inf`, `- Inf`, `NaNe1`, `+Inf.0`, `Na`, `+In`, `-I`, `+`,
	} {
		if _, err := decodeOne(src, Float[float64]); err == nil {
			t.Fatalf("%s: float64 accepted", src)
		}
		if _, err := decodeOne(src, Float[float32]); err == nil {
			t.Fatalf("%s: float32 accepted", src)
		}
		check(t, []byte(`{"d":`+src+`}`))
		check(t, []byte(`{"Float32":`+src+`}`))
		check(t, []byte(`{"x":`+src+`}`))
	}
}

// TestFloatFastPathLimits decodes decimals on both sides of every fast-path limit: 15
// significant digits for float64, m < 2^24 and at most 10 fraction digits for float32, and
// mantissas around 2^53 and 2^64, with every position of the decimal point, bit for bit
// against strconv.ParseFloat.
func TestFloatFastPathLimits(t *testing.T) {
	ms := []uint64{0, 1, 5, 9, 10, 1<<24 - 1, 1 << 24, 1<<24 + 1, 99999999, 123456789012345, 999999999999999,
		1e15, 1e15 + 1, 1<<53 - 1, 1 << 53, 1<<53 + 1, 1e16, 12345678901234567, 1e18, 1<<63 - 1, 1 << 63, math.MaxUint64}
	for _, m := range ms {
		digits := strconv.FormatUint(m, 10)
		for frac := 0; frac <= len(digits)+12; frac++ {
			var s string
			switch {
			case frac == 0:
				s = digits
			case frac < len(digits):
				s = digits[:len(digits)-frac] + "." + digits[len(digits)-frac:]
			default:
				s = "0." + strings.Repeat("0", frac-len(digits)) + digits
			}
			for _, v := range []string{s, "-" + s, s + "0", s + "e0", "-" + s + "e-1"} {
				if !reNumber.MatchString(v) {
					continue // "00" and the like
				}
				w64, e64 := strconv.ParseFloat(v, 64)
				w32, e32 := strconv.ParseFloat(v, 32)
				g64, err := decodeOne(v, Float[float64])
				expectFloat(t, v, 64, g64, err, w64, e64)
				g32, err := decodeOne(v, Float[float32])
				expectFloat(t, v, 32, float64(g32), err, w32, e32)
			}
		}
	}
}

// toJSONFloat writes f as the generated ToJSON does (templates/golang/methods/ToJSON.go.tpl):
// an integral value that fits int64 as an integer, anything else with
// strconv.AppendFloat(f, 'f', -1, bitSize), which writes NaN, +Inf and -Inf bare and
// subnormals as long decimals.
func toJSONFloat(f float64, bitSize int) string {
	iv := int64(f)
	if math.Round(f) == f && float64(iv) == f {
		return strconv.FormatInt(iv, 10)
	}
	return strconv.FormatFloat(f, 'f', -1, bitSize)
}

// TestFloatToJSONRoundTrip: whatever ToJSON writes for a float or double field decodes to
// the same bits (NaN to NaN), for random bit patterns of every exponent and for the edges.
func TestFloatToJSONRoundTrip(t *testing.T) {
	specials := []float64{math.MaxFloat64, -math.MaxFloat64, math.SmallestNonzeroFloat64, 2.2250738585072014e-308,
		1 << 53, 1<<53 + 2, 1 << 63, -(1 << 63), 1 << 64, 1e15, 1e16, 1e21, 1e22, 1e23, 0.1, 1.0 / 3, math.Pi,
		math.NaN(), math.Inf(1), math.Inf(-1), math.MaxFloat32, math.SmallestNonzeroFloat32, 1.17549435e-38,
		16777217, 9007199254740993, 0.5, -0.5, 1.5, 2.5}
	rng := rand.New(rand.NewSource(3))
	n := 200000
	if testing.Short() {
		n = 20000
	}
	for i := 0; i < len(specials)+n; i++ {
		var f64 float64
		var f32 float32
		if i < len(specials) {
			f64, f32 = specials[i], float32(specials[i])
		} else {
			f64, f32 = math.Float64frombits(rng.Uint64()), math.Float32frombits(rng.Uint32())
		}
		if f64 != 0 { // ToJSON writes no member for zero
			text := toJSONFloat(f64, 64)
			got, err := decodeOne(text, Float[float64])
			if err != nil || math.Float64bits(got) != math.Float64bits(f64) && !(math.IsNaN(got) && math.IsNaN(f64)) {
				t.Fatalf("float64 %v (%#x) written as %.80s: got %v, %v", f64, math.Float64bits(f64), text, got, err)
			}
		}
		if f32 != 0 {
			text := toJSONFloat(float64(f32), 32)
			got, err := decodeOne(text, Float[float32])
			if err != nil || math.Float32bits(got) != math.Float32bits(f32) && !(got != got && f32 != f32) {
				t.Fatalf("float32 %v (%#x) written as %.80s: got %v, %v", f32, math.Float32bits(f32), text, got, err)
			}
		}
	}
}

// ---------------------------------------------------------------------------------------
// Integers
// ---------------------------------------------------------------------------------------

// intEdgeTexts are canonical integers: ±2 around ±2^k for the bounds of every width and the
// fast-path digit limits, ±2 around ±10^k, and numbers far out of every range.
func intEdgeTexts() []string {
	var out []string
	add := func(x *big.Int) {
		for d := int64(-2); d <= 2; d++ {
			out = append(out, new(big.Int).Add(x, big.NewInt(d)).String())
		}
	}
	for _, k := range []uint{0, 7, 8, 15, 16, 24, 31, 32, 53, 59, 60, 63, 64, 65, 100} {
		p := new(big.Int).Lsh(big.NewInt(1), k)
		add(p)
		add(new(big.Int).Neg(p))
	}
	for k := int64(0); k <= 25; k++ {
		p := new(big.Int).Exp(big.NewInt(10), big.NewInt(k), nil)
		add(p)
		add(new(big.Int).Neg(p))
	}
	return append(out, "0", "-0", strings.Repeat("9", 18), strings.Repeat("9", 19), strings.Repeat("9", 20),
		"-"+strings.Repeat("9", 18), "-"+strings.Repeat("9", 19), "1"+strings.Repeat("0", 400), "-1"+strings.Repeat("0", 400))
}

// checkIntText decodes the canonical integer s, bare and quoted, into a signed field of
// bitSize bits, against strconv.ParseInt: out of range is ErrRange, and only 64-bit fields
// take the quoted form (a string is ErrType for the others). A failed field keeps its value.
func checkIntText[T signed](t *testing.T, s string, bitSize int) {
	t.Helper()
	want, werr := strconv.ParseInt(s, 10, bitSize)
	if werr != nil && !errors.Is(werr, strconv.ErrRange) {
		t.Fatalf("test input %q: %v", s, werr)
	}
	for _, quoted := range []bool{false, true} {
		src := s
		if quoted {
			src = `"` + s + `"`
		}
		got, err := decodeInto(src, T(7), Int[T])
		switch {
		case quoted && bitSize < 64:
			if !errors.Is(err, ErrType) || got != 7 {
				t.Fatalf("%.40s as int%d: got %d, %v; want ErrType", src, bitSize, got, err)
			}
		case werr != nil:
			if !errors.Is(err, ErrRange) || got != 7 {
				t.Fatalf("%.40s as int%d: got %d, %v; want ErrRange", src, bitSize, got, err)
			}
		default:
			if err != nil || int64(got) != want {
				t.Fatalf("%.40s as int%d: got %d, %v; want %d", src, bitSize, got, err, want)
			}
		}
	}
}

// checkUintText is checkIntText for unsigned fields; a negative number (-0 included) is
// ErrRange.
func checkUintText[T unsigned](t *testing.T, s string, bitSize int) {
	t.Helper()
	want, werr := strconv.ParseUint(s, 10, bitSize)
	if werr != nil && s[0] != '-' && !errors.Is(werr, strconv.ErrRange) {
		t.Fatalf("test input %q: %v", s, werr)
	}
	for _, quoted := range []bool{false, true} {
		src := s
		if quoted {
			src = `"` + s + `"`
		}
		got, err := decodeInto(src, T(7), Uint[T])
		switch {
		case quoted && bitSize < 64:
			if !errors.Is(err, ErrType) || got != 7 {
				t.Fatalf("%.40s as uint%d: got %d, %v; want ErrType", src, bitSize, got, err)
			}
		case werr != nil:
			if !errors.Is(err, ErrRange) || got != 7 {
				t.Fatalf("%.40s as uint%d: got %d, %v; want ErrRange", src, bitSize, got, err)
			}
		default:
			if err != nil || uint64(got) != want {
				t.Fatalf("%.40s as uint%d: got %d, %v; want %d", src, bitSize, got, err, want)
			}
		}
	}
}

// TestIntegerEdgeValues decodes every edge integer into every integer width, the generic
// helpers' int8/int16/int and their unsigned forms included.
func TestIntegerEdgeValues(t *testing.T) {
	for _, s := range intEdgeTexts() {
		checkIntText[int8](t, s, 8)
		checkIntText[int16](t, s, 16)
		checkIntText[int32](t, s, 32)
		checkIntText[int64](t, s, 64)
		checkIntText[int](t, s, strconv.IntSize)
		checkIntText[enum](t, s, 32)
		checkUintText[uint8](t, s, 8)
		checkUintText[uint16](t, s, 16)
		checkUintText[uint32](t, s, 32)
		checkUintText[uint64](t, s, 64)
		checkUintText[uint](t, s, strconv.IntSize)
		for _, k := range append([]string{"x"}, recNames...) {
			check(t, []byte(`{"`+k+`":`+s+`}`))
			check(t, []byte(`{"`+k+`":"`+s+`"}`))
		}
	}
}

// TestIntegerRejectsNonIntegers: a number with a fraction or an exponent is ErrType even when
// its value is integral, so is every other JSON type and any string that is not exactly a
// canonical integer; malformed numbers are errors; null keeps the field.
func TestIntegerRejectsNonIntegers(t *testing.T) {
	typeErrs := []string{"1.0", "1.5", "-1.5", "0.0", "-0.0", "1e0", "1E2", "1e-2", "0e0", "1e+2", "1.0e2",
		"9223372036854775807.0", "4294967295e0", "NaN", "+Inf", "-Inf", "true", "false", "{}", "[]", "[1]", `{"a":1}`,
		`"1.0"`, `"1e2"`, `" 1"`, `"1 "`, `""`, `"+1"`, `"01"`, `"-01"`, `"00"`, `"0x10"`, `"1_000"`, `"١"`, `"１"`,
		`"NaN"`, `"Infinity"`, `"-"`, `"--1"`, `"1-"`, `"true"`, `"null"`, `"1\u0000"`, `"\u0031\u002e\u0030"`, `"\n1"`}
	syntaxErrs := []string{"01", "-01", "00", "-00", "+1", "1.", ".1", "-", "--1", "1e", "1e+", "0x10", "- 1", "١", "−1",
		"1_000", "tru", "nul", "nulll", "Infinity", "-Infinity", "nan", `"1`, `"\q"`, "\"\xff\"", "[", "{", ""}
	type intCase struct {
		name string
		dec  func(src string) (int64, error) // starts from 7
	}
	cases := []intCase{
		{"int8", func(s string) (int64, error) { v, err := decodeInto(s, int8(7), Int[int8]); return int64(v), err }},
		{"int32", func(s string) (int64, error) { v, err := decodeInto(s, int32(7), Int[int32]); return int64(v), err }},
		{"int64", func(s string) (int64, error) { v, err := decodeInto(s, int64(7), Int[int64]); return v, err }},
		{"enum", func(s string) (int64, error) { v, err := decodeInto(s, enum(7), Int[enum]); return int64(v), err }},
		{"uint8", func(s string) (int64, error) { v, err := decodeInto(s, uint8(7), Uint[uint8]); return int64(v), err }},
		{"uint32", func(s string) (int64, error) { v, err := decodeInto(s, uint32(7), Uint[uint32]); return int64(v), err }},
		{"uint64", func(s string) (int64, error) { v, err := decodeInto(s, uint64(7), Uint[uint64]); return int64(v), err }},
	}
	for _, c := range cases {
		for _, s := range typeErrs {
			if v, err := c.dec(s); !errors.Is(err, ErrType) || v != 7 {
				t.Fatalf("%s as %s: got %d, %v; want ErrType", s, c.name, v, err)
			}
		}
		// A syntax error after a valid prefix ("0" of "01") is found by Next, after the
		// helper wrote the prefix: only the error is checked.
		for _, s := range syntaxErrs {
			if v, err := c.dec(s); err == nil {
				t.Fatalf("%s as %s: got %d, %v; want an error", s, c.name, v, err)
			}
		}
		if v, err := c.dec("null"); err != nil || v != 7 {
			t.Fatalf("null as %s: got %d, %v; want the field unchanged", c.name, v, err)
		}
		if v, err := c.dec(" 5 "); err != nil || v != 5 {
			t.Fatalf("' 5 ' as %s: got %d, %v", c.name, v, err)
		}
	}
	// Escapes in a quoted 64-bit integer are decoded before the number is checked.
	if v, err := decodeOne(`"\u0031\u0032"`, Int[int64]); err != nil || v != 12 {
		t.Fatalf(`"\u0031\u0032": got %d, %v`, v, err)
	}
	if v, err := decodeOne(`"-\u0030"`, Int[int64]); err != nil || v != 0 {
		t.Fatalf(`"-\u0030": got %d, %v`, v, err)
	}
	if _, err := decodeOne(`"-\u0030"`, Uint[uint64]); !errors.Is(err, ErrRange) {
		t.Fatalf(`"-\u0030" as uint64: got %v, want ErrRange`, err)
	}
	for _, s := range append(typeErrs, syntaxErrs...) {
		for _, k := range append([]string{"x"}, recNames...) {
			check(t, []byte(`{"`+k+`":`+s+`}`))
		}
	}
}

// TestIntegerToJSONRoundTrip: what ToJSON writes for integer fields decodes to the same
// value. 64-bit values outside ±(2^53-1) are written quoted.
func TestIntegerToJSONRoundTrip(t *testing.T) {
	const safe = 1<<53 - 1
	i64 := func(v int64) string {
		if v > safe || v < -safe {
			return `"` + strconv.FormatInt(v, 10) + `"`
		}
		return strconv.FormatInt(v, 10)
	}
	u64 := func(v uint64) string {
		if v > safe {
			return `"` + strconv.FormatUint(v, 10) + `"`
		}
		return strconv.FormatUint(v, 10)
	}
	rng := rand.New(rand.NewSource(4))
	signed64 := []int64{math.MinInt64, math.MinInt64 + 1, math.MaxInt64, math.MaxInt64 - 1, safe, safe + 1, -safe, -safe - 1, 1, -1}
	unsigned64 := []uint64{math.MaxUint64, math.MaxUint64 - 1, safe, safe + 1, 1, math.MaxInt64, math.MaxInt64 + 1}
	for i := 0; i < 100000; i++ {
		x := int64(rng.Uint64()) >> rng.Intn(64)
		u := rng.Uint64() >> rng.Intn(64)
		if i < len(signed64) {
			x = signed64[i]
		}
		if i < len(unsigned64) {
			u = unsigned64[i]
		}
		if got, err := decodeOne(i64(x), Int[int64]); err != nil || got != x {
			t.Fatalf("int64 %d written as %s: got %d, %v", x, i64(x), got, err)
		}
		if got, err := decodeOne(u64(u), Uint[uint64]); err != nil || got != u {
			t.Fatalf("uint64 %d written as %s: got %d, %v", u, u64(u), got, err)
		}
		x32, u32 := int32(x), uint32(u)
		if got, err := decodeOne(strconv.FormatInt(int64(x32), 10), Int[int32]); err != nil || got != x32 {
			t.Fatalf("int32 %d: got %d, %v", x32, got, err)
		}
		if got, err := decodeOne(strconv.FormatUint(uint64(u32), 10), Uint[uint32]); err != nil || got != u32 {
			t.Fatalf("uint32 %d: got %d, %v", u32, got, err)
		}
	}
}

// ---------------------------------------------------------------------------------------
// null and empty values
// ---------------------------------------------------------------------------------------

// TestNullAndEmpty: null keeps every field as it was (alone, after a value, before a value);
// empty objects, arrays and strings are valid unknown members, but not values of a known
// field; and the document must be an object.
func TestNullAndEmpty(t *testing.T) {
	full := rec{F64: 1.5, F32: 2.5, I32: -3, I64: 4, U32: 5, U64: 6, B: true, E: 7}
	decodeOver := func(src string) (rec, error) {
		r := full
		err := r.fromJSON([]byte(src))
		return r, err
	}
	var allNull strings.Builder
	allNull.WriteByte('{')
	for i, k := range recNames {
		if i > 0 {
			allNull.WriteByte(',')
		}
		allNull.WriteString(`"` + k + `":null`)
	}
	allNull.WriteByte('}')
	for _, src := range []string{
		allNull.String(), `{}`, ` {  } `, "{\n}", "{\t\r\n }", `{"x":{}}`, `{"x":[]}`, `{"x":[{}]}`, `{"x":[[]]}`,
		`{"x":[[],{},[{}],{"a":[]}]}`, `{"x":{"":{}}}`, `{"":0}`, `{"":""}`, `{"":null}`, `{"x":""}`, `{"x":null}`,
		`{"x":[null]}`, `{"x":[null,null]}`, `{"x":{"a":null}}`, `{"x" : [ ] , "y" : { } }`, `{"x":[ [ ] , { } ]}`,
		`{"x":[""]}`, `{"x":{"":""}}`, `{"":{"":[{"":null}]}}`, `{"d":null,"d":null}`,
	} {
		got, err := decodeOver(src)
		if err != nil || !sameRec(&got, &full) {
			t.Fatalf("%s: got %+v, %v; want the fields unchanged", src, got, err)
		}
		check(t, []byte(src))
	}
	for src, want := range map[string]rec{
		`{"Int32Val":9,"Int32Val":null}`:                                      {I32: 9},
		`{"Int32Val":null,"Int32Val":9}`:                                      {I32: 9},
		`{"BoolValue":true,"BoolValue":null}`:                                 {B: true},
		`{"d":-0,"d":null}`:                                                   {F64: math.Copysign(0, -1)},
		`{"Uint64ValueXYZ12":"18446744073709551615","Uint64ValueXYZ12":null}`: {U64: math.MaxUint64},
	} {
		var got rec
		if err := got.fromJSON([]byte(src)); err != nil || !sameRec(&got, &want) {
			t.Fatalf("%s: got %+v, %v; want %+v", src, got, err, want)
		}
	}
	for _, k := range recNames {
		for _, v := range []string{`{}`, `[]`, `[null]`, `{"a":null}`, `""`, `[1]`, `{"":1}`, `[[]]`, `[{}]`} {
			src := `{"` + k + `":` + v + `}`
			if _, err := decodeOver(src); !errors.Is(err, ErrType) {
				t.Fatalf("%s: got %v, want ErrType", src, err)
			}
			check(t, []byte(src))
		}
	}
	for src, want := range map[string]error{
		``: ErrEOF, ` `: ErrEOF, "\n\t\r ": ErrEOF, `null`: ErrType, `[]`: ErrType, `""`: ErrType, `0`: ErrType,
		`true`: ErrType, `[{}]`: ErrType, `"{}"`: ErrType, ` null `: ErrType,
	} {
		if _, err := decodeOver(src); !errors.Is(err, want) {
			t.Fatalf("%q: got %v, want %v", src, err, want)
		}
		check(t, []byte(src))
	}
}

// ---------------------------------------------------------------------------------------
// Invalid documents
// ---------------------------------------------------------------------------------------

// invalidJSONDocs are not valid JSON objects (TestInvalidDocuments checks that against
// encoding/json too).
var invalidJSONDocs = []string{
	// not one object
	``, ` `, "\t\r\n ", `null`, `true`, `0`, `-1`, `"{}"`, `[]`, `[{}]`, `{}{}`, `{}[]`, `{} {}`, `{},`, `{}}`, `{}]`,
	`{} x`, `{}0`, "{}\x00", "{}\x1a", "{}\xc2\xa0", "\xef\xbb\xbf{}", "\xfe\xff\x00{\x00}", "\x00{}", "{}\n\n\x00",
	"\x0c{}", "{}\x0b", "\xc2\xa0{}", "\xe2\x80\xa8{}", "{}\r\n\x7f",
	// cut short
	`{`, `}`, `{{`, `{"`, `{"d`, `{"d"`, `{"d":`, `{"d":1`, `{"d":1,`, `{"d":1,"`, `{"d":1 `, `{"d":-`, `{"d":1.`,
	`{"d":1e`, `{"BoolValue":t`, `{"BoolValue":fals`, `{"d":nul`, `{"d":Na`, `{"d":-In`, `{"Int64Value":"12`, `{"x":[`,
	`{"x":{`, `{"x":{"a"`, `{"x":"\u00`, `{"Int32Val`, `{"EnumValueWithAVeryLongName`, `{"EnumValueWithAVeryLongName"`,
	`{"EnumValueWithAVeryLongName":`, `{"Uint64ValueXYZ12":"184467440737095516`,
	// member syntax
	`{"d":1,}`, `{,"d":1}`, `{,}`, `{"d":1,,"Float32":2}`, `{"d":1 "Float32":2}`, `{"d":1;"Float32":2}`, `{"d"::1}`,
	`{"d":1:2}`, `{"d",1}`, `{"d"}`, `{"d":}`, `{"d" 1}`, `{"d"=1}`, `{"d"=>1}`, `{d:1}`, `{'d':1}`, `{"d":'1'}`,
	`{"d":1}}`, `{"d":1]`, `{"d":[1}`, `{"d":{}`, `{1:1}`, `{null:1}`, `{true:1}`, `{[]:1}`, `{{}:1}`, `{"":}`, `{:1}`,
	`{"d":1,"Float32"}`, `{"d":1 /* c */}`, "{\"d\":1 // c\n}", "{\"d\":1 # c\n}", `{"d":(1)}`, `{"d":1,"d"}`,
	// a known name followed by bytes that do not close it
	`{"d\":1}`, "{\"d\x00\":1}", "{\"d\x1f\":1}", "{\"Int32Val\xff\":1}", "{\"Int32Val\xc3\":1}", `{"Int32Val\q":1}`,
	`{"Int32Val\u004":1}`, "{\"Int32Val\n\":1}", "{\"\xffInt32Val\":1}", "{\"EnumValueWithAVeryLongName\x00\":1}",
	"{\"Float32\t\":1}",
	// a value followed directly by more bytes
	`{"d":1x}`, `{"d":1.5x}`, `{"d":1.5.5}`, `{"d":1e5e5}`, `{"d":1e5.5}`, `{"Int32Val":1-1}`, `{"Int32Val":1+1}`,
	`{"Int32Val":12a}`, `{"Int32Val":0x1F}`, `{"Uint32ValueXYZ1":1e}`, `{"BoolValue":truex}`, `{"BoolValue":true1}`,
	`{"BoolValue":nullx}`, `{"BoolValue":falsee}`, `{"BoolValue":true false}`, `{"d":NaNx}`, `{"d":NaN1}`,
	`{"d":+Infinity}`, `{"d":-Infinity}`, `{"d":Infinity}`, `{"d":-Inff}`, `{"d":"1"x}`, `{"Int64Value":"1""2"}`,
	`{"d":nullnull}`, `{"d":null1}`, `{"Int32Val":-0-0}`, `{"Int32Val":0 0}`, `{"d":00}`, `{"Uint64ValueXYZ12":01}`,
	`{"d":123456789012345678901234567890.5x}`,
	// invalid deep inside an unknown member
	`{"x":[[[[[1,]]]]]}`, `{"x":{"a":{"b":{"c":[01]}}}}`, `{"x":[{"a":"\x"}]}`, `{"x":[1,{"a":tru}]}`,
	`{"x":{"a":1,"b":}}`, "{\"x\":[\"\xff\"]}", `{"x":[[[]]}`, `{"x":[[]]]}`, `{"x":[{]}`, `{"x":{"a":[}}`,
	`{"x":{"a":1,}}`, `{"x":{"a" 1}}`, `{"x":{"a"}}`, `{"x":{,}}`, `{"x":[,]}`, `{"x":[1 2]}`, `{"x":[1:2]}`,
	`{"x":{"a":1 "b":2}}`, `{"x":"a"b"}`, `{"x":{"\ud800":01}}`, "{\"x\":{\"a\x00\":1}}", "{\"x\":{\"\xc0\x80\":1}}",
	`{"x":[NaN,Infinity]}`, `{"x":[nan]}`, `{"x":-}`, `{"x":--1}`, `{"x":[1]x}`, `{"x":{}x}`, `{"x":""x}`,
	`{"x":truefalse}`, `{"x":[true,fals]}`, `{"x":{"a":nul}}`, `{"x":[1,2,3,]}`, `{"x":[1.]}`, `{"x":[.1]}`,
	`{"x":{"y":{"z":"\u12"}}}`, "{\"x\":[\"a\tb\"]}", `{"x":[],}`, `{"x":{},}`, `{"x":[] "d":1}`,
}

// invalidFieldDocs are valid JSON, but a value does not fit its field.
var invalidFieldDocs = []string{
	`{"d":true}`, `{"d":false}`, `{"d":{}}`, `{"d":[]}`, `{"d":[1]}`, `{"d":""}`, `{"d":" 1"}`, `{"d":"1 "}`,
	`{"d":"1."}`, `{"d":".5"}`, `{"d":"+1"}`, `{"d":"01"}`, `{"d":"0x10"}`, `{"d":"Inf"}`, `{"d":"-NaN"}`, `{"d":"1e"}`,
	`{"d":"\u0031\u002e"}`, `{"Float32":"abc"}`, `{"Float32":1e39}`, `{"Float32":-3.4028236e38}`, `{"d":1e309}`,
	`{"d":"-1e309"}`, `{"Int32Val":1.5}`, `{"Int32Val":1.0}`, `{"Int32Val":1e2}`, `{"Int32Val":"1"}`,
	`{"Int32Val":true}`, `{"Int32Val":2147483648}`, `{"Int32Val":-2147483649}`, `{"Int64Value":"1.0"}`,
	`{"Int64Value":"1e2"}`, `{"Int64Value":""}`, `{"Int64Value":" 1"}`, `{"Int64Value":"9223372036854775808"}`,
	`{"Int64Value":-9223372036854775809}`, `{"Int64Value":"-9223372036854775809"}`, `{"Uint32ValueXYZ1":-1}`,
	`{"Uint32ValueXYZ1":4294967296}`, `{"Uint32ValueXYZ1":"1"}`, `{"Uint64ValueXYZ12":-0}`, `{"Uint64ValueXYZ12":"-1"}`,
	`{"Uint64ValueXYZ12":18446744073709551616}`, `{"Uint64ValueXYZ12":"18446744073709551616"}`,
	`{"Uint64ValueXYZ12":12345678901234567890123}`, `{"BoolValue":0}`, `{"BoolValue":1}`, `{"BoolValue":"true"}`,
	`{"BoolValue":"false"}`, `{"BoolValue":[]}`, `{"BoolValue":{}}`, `{"EnumValueWithAVeryLongName":"1"}`,
	`{"EnumValueWithAVeryLongName":"ENUM_VALUE"}`, `{"EnumValueWithAVeryLongName":1.5}`,
	`{"EnumValueWithAVeryLongName":2147483648}`, `{"d":1,"Int32Val":1.5}`, `{"x":{"a":[1,2,3]},"BoolValue":"x"}`,
	`{"Int32Val":1,"Int32Val":1.5}`,
}

// moreInvalidValues are not JSON values; each is tested as the value of every field, of an
// unknown member, and nested in arrays and objects.
var moreInvalidValues = []string{
	// numbers
	`-`, `-.`, `-e1`, `+0`, `+.5`, `.e1`, `0.e`, `00.0`, `-00`, `1e+-1`, `1e-+1`, `1E++1`, `0..1`, `1.5.`, `e`, `E`,
	`1 .5`, `1. 5`, `1 e5`, `1e 5`, `- 0`, `1.0e`, `1.0e+`, `1e1.5`, `1e1e1`, `0x1p3`, `0b1`, `0o7`, `0X10`, `1_0`,
	`١`, `１`, `1e٣`, `−1`, `Infinity`, `-Infinity`, `+Infinity`, `NaN1`, `NaNa`, `+Inf1`, `-Inf.5`, `-NaN`, `+NaN`,
	`++Inf`, `--Inf`, `+-Inf`, `+ Inf`, `- Inf`, `0-`, `0+`, `0e`, `-0.`, `-0e`, `1e-`, `.0`, `0.0.0`,
	// literals
	`t`, `tr`, `tRue`, `TRUE`, `f`, `fa`, `falsE`, `FALSE`, `False`, `n`, `nu`, `nULL`, `Null`, `None`, `nan`, `NAN`,
	`inf`, `Inf`, `-inf`, `+INF`, `undefined`, `true1`, `nulll`, `falsefalse`,
	// strings
	`"`, `"\"`, `"\\\"`, `"\u"`, `"\u0"`, `"\u00"`, `"\u000"`, `"\u000g"`, `"\U0041"`, `"\u{41}"`, `"\a"`, `"\v"`,
	`"\0"`, `"\e"`, `"\ "`, "\"\\\n\"", `'abc'`, "\"a\x7f", "\"a\tb\"", "\"\r\"", "\"\x1b\"", "\"\x00\"", "\"\xc3\x28\"",
	"\"\xe2\x28\xa1\"", "\"\xf0\x28\x8c\xbc\"", "\"\xf8\xa1\xa1\xa1\xa1\"", "\"\xfc\xa1\xa1\xa1\xa1\xa1\"", "\"\xfe\"",
	"\"\xef\xbb\"", "\"\xf4\x90\x80\x80\"", "\"\xe0\x80\xaf\"", "\"\xc1\xbf\"", "\"\xed\xbf\xbf\"", "\"\xa0\xa1\"",
	"\"abcdefgh\xff\"", "\"abcdefgh\\x\"", "\"abcdefg\x01hijklmn\"", "\"abcdefghijklmnop\xc3\"", `"abc"def"`,
	// structure
	`[`, `]`, `{`, `}`, `[,]`, `[1 2]`, `[1;2]`, `[1:2]`, `{"a":1;"b":2}`, `{"a"=1}`, `{"a"}`, `{"a":}`, `{:1}`,
	`{"a":[}`, `{"a":{]}`, `[[]`, `[]]`, `{{}}`, `{[]}`, `[{]}`, `{null:1}`, `{1:1}`, `[1]]`, `{}}`, `(1)`, `<1>`,
	`[1 /*c*/]`, `{"a" 1}`, `[1,]`, `{"a":1,}`, `[,1]`, `{,"a":1}`, `{"a":1,,"b":2}`, `[1,,2]`,
	// whitespace JSON does not have
	"[\x0b1]", "[\x0c1]", "[\xc2\xa01]", "[\xe2\x80\xa81]", "[\xef\xbb\xbf1]", "[1\x00]", "\x0b1", "1\x0c", "[\x001]",
}

func TestInvalidDocuments(t *testing.T) {
	reject := func(src string) {
		t.Helper()
		var got rec
		err := got.fromJSON([]byte(src))
		var e *Error
		if !errors.As(err, &e) || e.Offset < 0 || e.Offset > len(src) {
			t.Fatalf("%q: got %v (%+v), want an *Error", src, err, got)
		}
		check(t, []byte(src))
	}
	for _, src := range invalidJSONDocs {
		if stdValid([]byte(src)) && strings.TrimLeft(src, " \t\r\n")[0] == '{' {
			t.Fatalf("test table: %q is a valid JSON object", src)
		}
		reject(src)
	}
	for _, src := range invalidFieldDocs {
		if !stdValid([]byte(src)) {
			t.Fatalf("test table: %q is not valid JSON", src)
		}
		reject(src)
	}
	for _, v := range moreInvalidValues {
		if stdValid([]byte(v)) || refValid([]byte(v), true, MaxDepth) {
			t.Fatalf("test table: %q is a valid value", v)
		}
		for _, k := range append([]string{"x"}, recNames...) {
			reject(`{"` + k + `":` + v + `}`)
			reject(`{"` + k + `":` + v + `,"d":1}`)
		}
		reject(`{"x":[` + v + `]}`)
		reject(`{"x":[1,` + v + `]}`)
		reject(`{"x":{"y":` + v + `}}`)
		reject(`{"x":[{"y":[` + v + `]}],"d":1}`)
		reject(`{"Int32Val":1,"x":{"a":[[{"b":` + v + `}]]},"d":2}`)
	}
}

// mutationDocs are valid documents that use every token kind; TestEveryByteMutation and
// TestEveryPrefixRejected change them byte by byte.
var mutationDocs = []string{
	`{"d":1.5,"Float32":-2.25e-3,"Int32Val":-7,"Int64Value":"9007199254740993","Uint32ValueXYZ1":7,"Uint64ValueXYZ12":18446744073709551615,"BoolValue":true,"EnumValueWithAVeryLongName":2}`,
	`{"x":[{"a":"b\"\\\/\b\f\n\r\t\u00e9\ud83d\ude00é"},[],{},null,true,false,-0.5E+3],"Int32\u0056al":3,"d":null}`,
	"{ \"BoolValue\" : false ,\n\t\"Float32\" : \"1e-3\" , \"y\" : { \"z\" : [ 0 , -0 ] } }",
}

// TestEveryByteMutation replaces every byte of valid documents with each of the 256 values,
// inserts each value at every position, and deletes every byte. The decoder must agree with
// the reference on every result, and anything it accepts must be valid for encoding/json
// (unless the mutation spelled an extension token).
func TestEveryByteMutation(t *testing.T) {
	docs := mutationDocs
	if testing.Short() {
		docs = docs[:1]
	}
	try := func(src []byte) {
		t.Helper()
		check(t, src)
		var r rec
		if r.fromJSON(src) == nil && !stdValid(src) && !hasExtToken(src) {
			t.Fatalf("%q: accepted, but encoding/json rejects it", src)
		}
	}
	for _, doc := range docs {
		b := []byte(doc)
		if err := new(rec).fromJSON(b); err != nil {
			t.Fatalf("%s: %v", doc, err)
		}
		for i := 0; i <= len(b); i++ {
			for c := 0; c < 256; c++ {
				if i < len(b) {
					m := bytes.Clone(b)
					m[i] = byte(c)
					try(m)
				}
				m := make([]byte, 0, len(b)+1)
				m = append(append(append(m, b[:i]...), byte(c)), b[i:]...)
				try(m)
			}
			if i < len(b) {
				try(append(bytes.Clone(b[:i]), b[i+1:]...))
			}
		}
	}
}

// TestEveryPrefixRejected cuts valid documents at every byte, into a buffer of exactly that
// length: every proper prefix is an error, at an offset inside the prefix.
func TestEveryPrefixRejected(t *testing.T) {
	for _, doc := range mutationDocs {
		doc = strings.TrimSpace(doc)
		for i := 0; i < len(doc); i++ {
			b := make([]byte, i)
			copy(b, doc)
			var r rec
			err := r.fromJSON(b)
			var e *Error
			if !errors.As(err, &e) || e.Offset > i {
				t.Fatalf("%q: got %v", b, err)
			}
		}
	}
}

// TestNestingDepth: the top-level object has depth 1 and a value at depth MaxDepth is the
// deepest allowed, for arrays, objects and both mixed; a scalar counts as one level. A
// deeper document is ErrDepth, found without recursing further and without reading on.
func TestNestingDepth(t *testing.T) {
	nest := func(open, mid, close string, n int) string {
		return `{"x":` + strings.Repeat(open, n) + mid + strings.Repeat(close, n) + `}`
	}
	for _, c := range []struct {
		open, mid, close string
		max              int // the largest n that is accepted
	}{
		{"[", "", "]", MaxDepth - 1},
		{"[", "1", "]", MaxDepth - 2},
		{`{"a":`, "{}", "}", MaxDepth - 2},
		{`{"a":`, "0", "}", MaxDepth - 2},
		{`[{"a":`, "[]", "}]", (MaxDepth - 2) / 2},
		{` [ { "" : `, ` "s" `, ` } ] `, (MaxDepth - 2) / 2},
	} {
		for n := c.max - 1; n <= c.max+1; n++ {
			src := nest(c.open, c.mid, c.close, n)
			var r rec
			err := r.fromJSON([]byte(src))
			if (err == nil) != (n <= c.max) || err != nil && !errors.Is(err, ErrDepth) {
				t.Fatalf("%q nested %d times: got %v", c.open, n, err)
			}
			check(t, []byte(src))
		}
	}
	// Deep input fails fast with ErrDepth, not EOF, even though it is cut short.
	for _, open := range []string{"[", `{"a":`, `[{"a":`} {
		src := `{"x":` + strings.Repeat(open, 1<<20)
		var r rec
		if err := r.fromJSON([]byte(src)); !errors.Is(err, ErrDepth) {
			t.Fatalf("%q x 2^20: got %v, want ErrDepth", open, err)
		}
	}
	// Depth is per branch: siblings at the deepest level are fine, and a known member after a
	// deep unknown one is still decoded.
	deep := func(n int) string { return strings.Repeat("[", n) + strings.Repeat("]", n) }
	src := `{"x":[` + deep(MaxDepth-2) + `,` + deep(MaxDepth-2) + `,{"a":` + deep(MaxDepth-3) + `}],"Int32Val":5,"y":` +
		deep(MaxDepth-1) + `,"d":2}`
	var r rec
	if err := r.fromJSON([]byte(src)); err != nil || r.I32 != 5 || r.F64 != 2 {
		t.Fatalf("siblings at depth %d: got %+v, %v", MaxDepth, r, err)
	}
	check(t, []byte(src))
}

// ---------------------------------------------------------------------------------------
// Errors and the decoder API
// ---------------------------------------------------------------------------------------

// TestErrorOffsets checks the kind and the offset of the error for each class of failure:
// the offset is the byte where the input stops making sense (the start of the value for a
// value that does not fit its field).
func TestErrorOffsets(t *testing.T) {
	for _, c := range []struct {
		src    string
		err    error
		offset int
	}{
		{``, ErrEOF, 0},
		{`   `, ErrEOF, 3},
		{`null`, ErrType, 0},
		{` [1]`, ErrType, 1},
		{`{"d":1,}`, ErrSyntax, 7},
		{`{"d":01}`, ErrSyntax, 6},
		{`{"d":1} x`, ErrSyntax, 8},
		{`{"d":1`, ErrEOF, 6},
		{`{"d":`, ErrEOF, 5},
		{`{"x":"a\qb"}`, ErrSyntax, 8},
		{`{"x":"\u12G4"}`, ErrSyntax, 10},
		{"{\"x\":\"a\tb\"}", ErrSyntax, 7},
		{"{\"x\":\"\xff\"}", ErrSyntax, 6},
		{`{"x":"abc`, ErrEOF, 9},
		{`{"x":[1,]}`, ErrSyntax, 8},
		{`{"x":{"a" 1}}`, ErrSyntax, 10},
		{`{"d" 1}`, ErrSyntax, 5},
		{`{"d":-}`, ErrSyntax, 6},
		{`{"d":-`, ErrEOF, 6},
		{`{"d":1.}`, ErrSyntax, 7},
		{`{"d":1e+}`, ErrSyntax, 8},
		{`{"d":1e400}`, ErrRange, 5},
		{`{"Float32":1e39}`, ErrRange, 11},
		{`{"Int32Val":2147483648}`, ErrRange, 12},
		{`{"Int32Val":1.5}`, ErrType, 12},
		{`{"Int64Value":"12x"}`, ErrType, 14},
		{`{"Uint32ValueXYZ1":-1}`, ErrRange, 19},
		{`{"BoolValue":1}`, ErrType, 13},
		{`{"x":` + strings.Repeat("[", MaxDepth), ErrDepth, 5 + MaxDepth - 1},
		{`{"Int32Val":1.5,"BoolValue":3,"d":01}`, ErrType, 12}, // the first error wins
	} {
		var r rec
		err := r.fromJSON([]byte(c.src))
		var e *Error
		if !errors.As(err, &e) || !errors.Is(err, c.err) || e.Offset != c.offset {
			t.Errorf("%.40q: got %v, want %v at offset %d", c.src, err, c.err, c.offset)
		}
	}
}

func TestErrorString(t *testing.T) {
	e := &Error{Offset: 7, Err: ErrSyntax}
	if got, want := e.Error(), "jsonscan: syntax error at offset 7"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	var r rec
	err := r.fromJSON([]byte(`{"Int32Val":2147483648}`))
	if got, want := err.Error(), "jsonscan: number out of range for the field type at offset 12"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if !errors.Is(err, ErrRange) || errors.Unwrap(err) != ErrRange {
		t.Fatalf("%v does not unwrap to ErrRange", err)
	}
}

// fromJSONWith is rec.fromJSON on a caller's decoder, to test Reset.
func (r *rec) fromJSONWith(d *Decoder, src []byte) error {
	var o Obj
	d.Reset(src)
	if !d.ObjStart(&o, recKeys) {
		return d.Err()
	}
	for {
		switch d.Next(&o) {
		case 0:
			Float(d, &r.F64)
		case 1:
			Float(d, &r.F32)
		case 2:
			Int(d, &r.I32)
		case 3:
			Int(d, &r.I64)
		case 4:
			Uint(d, &r.U32)
		case 5:
			Uint(d, &r.U64)
		case 6:
			Bool(d, &r.B)
		case 7:
			Int(d, &r.E)
		case -1:
			return d.Done()
		}
	}
}

// TestDecoderReuse: a failure leaves the cursor, the depth and the error behind, and Reset
// clears all three, so a document at the depth limit decodes after any failure.
func TestDecoderReuse(t *testing.T) {
	var d Decoder
	deep := `{"x":` + strings.Repeat("[", MaxDepth-1) + strings.Repeat("]", MaxDepth-1) + `,"Int32Val":5}`
	for _, bad := range []string{`{"d":1,`, `{"x":[[[`, `{"Int32Val":1.5}`, `{"x":{"a":[1,{"b":`, `[`, `{"d":1}x`} {
		var r rec
		if err := r.fromJSONWith(&d, []byte(bad)); err == nil {
			t.Fatalf("%s: no error", bad)
		}
		r = rec{}
		if err := r.fromJSONWith(&d, []byte(deep)); err != nil || r.I32 != 5 || d.Err() != nil {
			t.Fatalf("after %s: got %+v, %v, %v", bad, r, err, d.Err())
		}
	}
}

// TestObjStartDepthLimit: ObjStart counts the object it opens against MaxDepth.
func TestObjStartDepthLimit(t *testing.T) {
	var d Decoder
	var o Obj
	d.Reset([]byte(`{}`))
	d.depth = MaxDepth - 1
	if !d.ObjStart(&o, recKeys) || d.Next(&o) != -1 || d.Done() != nil {
		t.Fatalf("object at depth %d: %v", MaxDepth, d.Err())
	}
	d.Reset([]byte(`{}`))
	d.depth = MaxDepth
	if d.ObjStart(&o, recKeys) || !errors.Is(d.Err(), ErrDepth) {
		t.Fatalf("object at depth %d: got %v, want ErrDepth", MaxDepth+1, d.Err())
	}
}

// TestFirstErrorSticks: after a failure every helper keeps the first error and leaves its
// field alone, and Next ends the member loop.
func TestFirstErrorSticks(t *testing.T) {
	var d Decoder
	var o Obj
	d.Reset([]byte(`{"Int32Val":1.5,"d":1}`))
	if !d.ObjStart(&o, recKeys) || d.Next(&o) != 2 {
		t.Fatal("setup")
	}
	i32 := int32(9)
	Int(&d, &i32)
	first := d.Err()
	if !errors.Is(first, ErrType) || i32 != 9 {
		t.Fatalf("got %v, %d", first, i32)
	}
	u64, f64, f32, b := uint64(9), 9.0, float32(9), true
	Int(&d, &i32)
	Uint(&d, &u64)
	Float(&d, &f64)
	Float(&d, &f32)
	Bool(&d, &b)
	if d.Next(&o) != -1 || d.Err() != first || d.Done() != first {
		t.Fatalf("got %v, want the first error %v", d.Err(), first)
	}
	if i32 != 9 || u64 != 9 || f64 != 9 || f32 != 9 || !b {
		t.Fatalf("fields changed after the error: %d %d %v %v %v", i32, u64, f64, f32, b)
	}
}

// ---------------------------------------------------------------------------------------
// Key tables
// ---------------------------------------------------------------------------------------

// tableNames covers what the key matcher treats differently: every length 1..40 (the one-
// and two-word compares and the slow compare above 16 bytes), names sharing their first 8
// bytes (one long hash chain), names that are prefixes of each other, non-ASCII names, and
// bytes that are structural outside a string.
func tableNames() []string {
	var names []string
	for n := 1; n <= 40; n++ {
		names = append(names, strings.Repeat(string(rune('a'+n%26)), n))
	}
	for i := 0; i < 40; i++ {
		names = append(names, fmt.Sprintf("SharedPr%d", i))
	}
	names = append(names, "SharedPr", "SharedP", "Shared")
	for n := 1; n <= 20; n++ {
		names = append(names, "pqrstuvwxyzABCDEFGHI"[:n])
	}
	names = append(names, "é", "名字", "😀", "😀key", "ключ", "\u00a0", "a\u2028b", "\ufeff", "\uffff", "\U0010FFFF",
		" ", "a b", "{", "}", "[", "]", ":", ",", "/", "'", "a:b", "a,b", "\x7f", "null", "true", "0", "-1",
		strings.Repeat("Long", 50), strings.Repeat("Long", 50)+"X")
	seen := map[string]bool{}
	out := names[:0]
	for _, n := range names {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

// escapeName writes name as a JSON key body: each rune is escaped (as \uXXXX, a surrogate
// pair above U+FFFF, and '/' sometimes as \/) with probability p percent, else raw.
func escapeName(rng *rand.Rand, name string, p int) string {
	var sb strings.Builder
	for _, r := range name {
		switch {
		case rng.Intn(100) >= p:
			sb.WriteRune(r)
		case r == '/' && rng.Intn(2) == 0:
			sb.WriteString(`\/`)
		case r > 0xFFFF:
			hi, lo := utf16.EncodeRune(r)
			fmt.Fprintf(&sb, `\u%04X\u%04x`, hi, lo)
		default:
			fmt.Fprintf(&sb, `\u%04x`, r)
		}
	}
	return sb.String()
}

// decodeTable decodes src with the table ks, every known member into an int64.
func decodeTable(ks *Keys, n int, src []byte) ([]int64, error) {
	vals := make([]int64, n)
	var d Decoder
	var o Obj
	d.Reset(src)
	if !d.ObjStart(&o, ks) {
		return nil, d.Err()
	}
	for {
		idx := d.Next(&o)
		if idx < 0 {
			return vals, d.Done()
		}
		Int(&d, &vals[idx])
	}
}

// refInt64 is the value of a raw JSON value for an int64 field, by encoding/json and strconv.
func refInt64(raw json.RawMessage) (int64, bool) {
	s := string(raw)
	if len(s) > 0 && s[0] == '"' {
		if json.Unmarshal(raw, &s) != nil {
			return 0, false
		}
	}
	if !reInt.MatchString(s) {
		return 0, false
	}
	v, err := strconv.ParseInt(s, 10, 64)
	return v, err == nil
}

// refTable decodes src as decodeTable must, with encoding/json: the members of the top-level
// object in order (json.Decoder tokens), every known member an int64 (bare or quoted) or
// null, which keeps the value. A member name written with escapes is not a field name
// (escapedNames tells which ones were, in order). ok is false when the document is not valid
// JSON, not an object, deeper than MaxDepth, or a known member is not an int64.
func refTable(index map[string]int, src []byte) (vals []int64, ok bool) {
	if !stdValid(src) || !refValid(src, false, MaxDepth) {
		return nil, false
	}
	escaped := escapedNames(src)
	vals = make([]int64, len(index))
	dec := json.NewDecoder(bytes.NewReader(src))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, false
	}
	for member := 0; dec.More(); member++ {
		tok, err := dec.Token()
		if err != nil {
			return nil, false
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, false
		}
		j, known := index[tok.(string)]
		if !known || escaped[member] || string(raw) == "null" {
			continue
		}
		v, ok := refInt64(raw)
		if !ok {
			return nil, false
		}
		vals[j] = v
	}
	return vals, true
}

// escapedNames lists, for each member of the top-level object of a valid document, whether
// its name was written with an escape (read with the reference parser).
func escapedNames(src []byte) []bool {
	var out []bool
	p := &refParser{b: src, maxDepth: 1 << 20}
	p.ws()
	if !p.lit("{") {
		return nil
	}
	p.ws()
	if p.lit("}") {
		return nil
	}
	for {
		p.ws()
		if _, err := p.str(); err != nil {
			return out
		}
		out = append(out, p.escaped)
		p.ws()
		p.lit(":")
		p.ws()
		if _, err := p.value(2); err != nil {
			return out
		}
		p.ws()
		if !p.lit(",") {
			return out
		}
	}
}

// checkTableDoc decodes src with the table and compares with refTable. Beyond encoding/json,
// the decoder also accepts the extension tokens in unknown members.
func checkTableDoc(t testing.TB, ks *Keys, index map[string]int, src []byte) {
	t.Helper()
	got, err := decodeTable(ks, len(index), src)
	want, ok := refTable(index, src)
	if err != nil {
		if ok {
			t.Fatalf("%q: %v, but encoding/json accepts it", src, err)
		}
		return
	}
	if !ok {
		if !hasExtToken(src) || !refValid(src, true, MaxDepth) {
			t.Fatalf("%q: accepted, but encoding/json rejects it", src)
		}
		return
	}
	for j := range got {
		if got[j] != want[j] {
			t.Fatalf("%q: member %d got %d, want %d", src, j, got[j], want[j])
		}
	}
}

func tableIndex(names []string) map[string]int {
	index := make(map[string]int, len(names))
	for j, n := range names {
		index[n] = j
	}
	return index
}

// randomTableDoc writes members with known names (raw or escaped) and with names next to
// them (cut, extended, one byte changed), in table order, shuffled or at random.
func randomTableDoc(rng *rand.Rand, names []string, index map[string]int) []byte {
	ws := func() string { return []string{"", "", " ", "\n", "\t "}[rng.Intn(5)] }
	n := rng.Intn(14)
	order := rng.Perm(len(names))
	start := rng.Intn(len(names))
	var sb strings.Builder
	sb.WriteString(ws() + "{")
	for j := 0; j < n; j++ {
		if j > 0 {
			sb.WriteString(ws() + "," + ws())
		}
		var name string
		switch rng.Intn(3) {
		case 0:
			name = names[(start+j)%len(names)] // table order: the prediction path
		case 1:
			name = names[order[j%len(order)]]
		default:
			name = names[rng.Intn(len(names))]
		}
		key := name
		switch rng.Intn(8) {
		case 0, 1:
			key = escapeName(rng, name, 40)
		case 2:
			key = escapeName(rng, name, 100)
		case 3:
			key = name + "x"
		case 4:
			if len(name) > 1 {
				key = name[:len(name)-1]
			}
		case 5:
			b := []byte(name)
			b[len(b)-1] ^= 1
			if c := b[len(b)-1]; utf8.Valid(b) && c >= 0x20 && c != '"' && c != '\\' {
				key = string(b)
			}
		}
		sb.WriteString(`"` + key + `"` + ws() + ":" + ws())
		plain := strings.ReplaceAll(key, `\/`, "/")
		if _, known := index[plain]; known || strings.Contains(plain, `\`) {
			// possibly a known name: an integer, sometimes quoted or null
			v := int64(rng.Uint64()) >> rng.Intn(64)
			switch rng.Intn(10) {
			case 0:
				sb.WriteString(`"` + strconv.FormatInt(v, 10) + `"`)
			case 1:
				sb.WriteString("null")
			default:
				sb.WriteString(strconv.FormatInt(v, 10))
			}
		} else {
			sb.WriteString([]string{"1", `"s"`, `[1,{"a":2}]`, "{}", "null", "true", "-0.5e3", `"\u00e9\ud83d\ude00"`}[rng.Intn(8)])
		}
	}
	sb.WriteString(ws() + "}" + ws())
	return []byte(sb.String())
}

// TestKeyTables decodes random documents with a large table (every key length, a long hash
// chain, prefixes, non-ASCII names) and with the empty table, against encoding/json.
func TestKeyTables(t *testing.T) {
	names := tableNames()
	ks := NewKeys(names...)
	index := tableIndex(names)
	rng := rand.New(rand.NewSource(12))
	n := 50000
	if testing.Short() {
		n = 5000
	}
	for i := 0; i < n; i++ {
		src := randomTableDoc(rng, names, index)
		checkTableDoc(t, ks, index, src)
		if i%4 == 0 { // cut, or one byte changed
			b := bytes.Clone(src)
			if rng.Intn(2) == 0 {
				b = b[:rng.Intn(len(b))]
			} else {
				b[rng.Intn(len(b))] = mutBytes[rng.Intn(len(mutBytes))]
			}
			checkTableDoc(t, ks, index, b)
		}
	}
	// Every name alone, raw and fully escaped (an unknown member), as the last member (a key near the end of the
	// input takes the slow compares) and followed by more members.
	for j, name := range names {
		for _, key := range []string{name, escapeName(rng, name, 100)} {
			want := int64(j + 1)
			if key != name {
				want = 0 // written with escapes: not a field name
			}
			for _, src := range []string{
				`{"` + key + `":` + strconv.Itoa(j+1) + `}`,
				`{"` + key + `":` + strconv.Itoa(j+1) + `,"zz":[1,2,3,4,5,6,7,8,9,10]}`,
				`{"zz":0,"` + key + `":` + strconv.Itoa(j+1) + "}",
			} {
				vals, err := decodeTable(ks, len(names), []byte(src))
				if err != nil || vals[j] != want {
					t.Fatalf("%s: got %v, %v; want %d", src, vals[j], err, want)
				}
				checkTableDoc(t, ks, index, []byte(src))
			}
		}
	}

	// The empty table: every member is skipped, and checked.
	empty := NewKeys()
	rng = rand.New(rand.NewSource(13))
	for i := 0; i < n; i++ {
		src := randomDoc(rng)
		_, err := decodeTable(empty, 0, src)
		p := &refParser{b: src}
		p.ws()
		want := p.i < len(src) && src[p.i] == '{' && refValid(src, true, MaxDepth)
		if (err == nil) != want {
			t.Fatalf("%q with no names: got %v, want valid=%v", src, err, want)
		}
	}
}

// ---------------------------------------------------------------------------------------
// Exhaustive number grammar and the fuzz targets
// ---------------------------------------------------------------------------------------

// checkNumberText checks s as a number: isNumber against encoding/json, and (when fields is
// set) s as the value of every field class, bare and quoted, against the reference.
func checkNumberText(t testing.TB, s string, fields bool) {
	t.Helper()
	if len(s) > 0 && (s[0] == '-' || isDigit(s[0])) && !isWS(s[len(s)-1]) {
		if got, want := isNumber(s), json.Valid([]byte(s)); got != want {
			t.Fatalf("%q: isNumber=%v, encoding/json valid=%v", s, got, want)
		}
	}
	if fields {
		for _, k := range append([]string{"x"}, recNames...) {
			check(t, []byte(`{"`+k+`":`+s+`}`))
		}
		check(t, []byte(`{"d":"`+s+`","Int64Value":"`+s+`","Uint64ValueXYZ12":"`+s+`"}`))
	}
}

// TestNumberGrammarExhaustive enumerates every string over the bytes numbers are made of, up
// to 6 bytes for the grammar and up to 4 bytes through every field class.
func TestNumberGrammarExhaustive(t *testing.T) {
	const alphabet = "019.-+eE"
	maxLen := 6
	if testing.Short() {
		maxLen = 5
	}
	var walk func(prefix []byte)
	walk = func(prefix []byte) {
		if len(prefix) > 0 {
			checkNumberText(t, string(prefix), len(prefix) <= 4)
		}
		if len(prefix) == maxLen {
			return
		}
		for i := 0; i < len(alphabet); i++ {
			walk(append(prefix, alphabet[i]))
		}
	}
	walk(make([]byte, 0, maxLen))
}

func FuzzString(f *testing.F) {
	for _, s := range []string{``, `a`, `\"`, `\u00e9`, `\ud83d\ude00`, `\ud800`, "é😀", "\xff", "\x00", `\x`,
		`abcdefgh\u0041ijklmnop`, "\xe2\x82", `\u12`} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, body []byte) {
		src := append(append([]byte{'"'}, body...), '"')
		checkString(t, src)
		checkString(t, src[:len(src)-1])
		check(t, append(append([]byte(`{"x":`), src...), '}'))
		check(t, append(append([]byte(`{`), src...), []byte(`:1}`)...))
	})
}

func FuzzNumber(f *testing.F) {
	for _, s := range []string{"0", "-0", "1.5", "1e5", "1E-5", "-1.5e+3", "01", "1.", ".5", "NaN", "+Inf", "-Inf",
		"18446744073709551615", "9223372036854775808", "3.4028235677973366e38", "5e-324", "1e400", "0.1"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		checkNumberText(t, s, true)
	})
}

func FuzzKeyTable(f *testing.F) {
	names := tableNames()
	ks := NewKeys(names...)
	index := tableIndex(names)
	rng := rand.New(rand.NewSource(14))
	for i := 0; i < 200; i++ {
		f.Add(randomTableDoc(rng, names, index))
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		checkTableDoc(t, ks, index, src)
	})
}
