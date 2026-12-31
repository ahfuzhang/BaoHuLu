package jsonscan

import (
	"strconv"
)

// This file has the helpers for the fields that are not a single number or bool: strings,
// bytes, repeated fields, maps, nested messages and decimals. As for the scalars, the
// generated code calls one helper per field; a helper that needs the element type's decoder
// takes it as a function value (a message's decodeJSON method, or a value helper such as
// IntVal[int32]).
//
// A field set to null keeps its value. Inside a repeated field or a map, null is not a value
// (the protobuf JSON mapping has no null elements) and is ErrType.

// ---------------------------------------------------------------------------------------
// Arrays and maps
// ---------------------------------------------------------------------------------------

// Arr iterates the elements of one JSON array; it lives on the stack of the caller.
type Arr struct {
	first bool
}

// ArrStart consumes the `[` that opens an array and returns true. A null is consumed and
// returns false without an error; anything else is ErrType.
func (d *Decoder) ArrStart(a *Arr) bool {
	a.first = true
	return d.open('[')
}

// ArrNext moves the cursor to the next element and returns true, or consumes the closing
// `]` and returns false (also on error).
func (d *Decoder) ArrNext(a *Arr) bool {
	i, ok := d.member(&a.first, ']')
	if !ok {
		return false
	}
	d.pos = i
	return true
}

// MapKey is the name of the current member of a map object, before decoding.
type MapKey struct {
	raw     []byte // the string body, escapes not decoded
	at      int    // offset of raw in the input
	escaped bool
}

// text is the key with its escapes decoded (a new buffer; rare).
func (k MapKey) text() string {
	if k.escaped {
		return b2s(unescape(k.raw))
	}
	return b2s(k.raw)
}

// Map iterates the members of a JSON object that encodes a protobuf map: unlike a message,
// any name is a key, and names with escapes are decoded.
type Map struct {
	MapKey
	first bool
}

// MapStart consumes the `{` that opens a map and returns true. A null is consumed and
// returns false without an error; anything else is ErrType.
func (d *Decoder) MapStart(m *Map) bool {
	m.first = true
	return d.open('{')
}

// MapNext reads the next member name into m.MapKey and moves the cursor to its value, or
// consumes the closing `}` and returns false (also on error).
func (d *Decoder) MapNext(m *Map) bool {
	i, ok := d.member(&m.first, '}')
	if !ok {
		return false
	}
	b := d.buf
	if b[i] != '"' {
		d.failAt(i, ErrSyntax)
		return false
	}
	end, escaped, err := scanString(b, i+1)
	if err != nil {
		d.failAt(end, err)
		return false
	}
	m.raw, m.at, m.escaped = b[i+1:end], i+1, escaped
	d.pos = end + 1
	d.skipWS()
	i = d.pos
	if i >= len(b) {
		d.fail(ErrEOF)
		return false
	}
	if b[i] != ':' {
		d.failAt(i, ErrSyntax)
		return false
	}
	d.pos = i + 1
	d.skipWS()
	if d.pos >= len(b) {
		d.fail(ErrEOF)
		return false
	}
	return true
}

// open consumes the opening byte c of an object or array, after optional whitespace.
func (d *Decoder) open(c byte) bool {
	d.skipWS()
	b := d.buf
	i := d.pos
	if i >= len(b) {
		d.fail(ErrEOF)
		return false
	}
	if b[i] != c {
		if hasPrefixAt(b, i, "null") {
			d.pos = i + 4
			return false
		}
		d.fail(ErrType)
		return false
	}
	if d.depth >= MaxDepth {
		d.fail(ErrDepth)
		return false
	}
	d.depth++
	d.pos = i + 1
	return true
}

// member is the separator logic shared by ArrNext and MapNext: it returns the offset of the
// next member, or consumes the closing byte and returns false. After a ',' a member is
// required, so "[1,]" fails on the ']' (in the member's own decoder).
func (d *Decoder) member(first *bool, closing byte) (int, bool) {
	d.skipWS()
	b := d.buf
	i := d.pos
	if i >= len(b) {
		d.fail(ErrEOF)
		return 0, false
	}
	if b[i] == closing { // "[]", or the end after a member
		d.pos = i + 1
		d.depth--
		return 0, false
	}
	if !*first {
		if b[i] != ',' {
			d.failAt(i, ErrSyntax)
			return 0, false
		}
		d.pos = i + 1
		d.skipWS()
		i = d.pos
		if i >= len(b) {
			d.fail(ErrEOF)
			return 0, false
		}
	} else if d.depth >= MaxDepth { // the members are at depth d.depth+1: checked at the first
		d.fail(ErrDepth)
		return 0, false
	}
	*first = false
	return i, true
}

// NotNull fails with ErrType when the value at the cursor (after whitespace) is null: the
// top level of a message written as an array or a map (@AsArray, @AsMap) is never null.
func (d *Decoder) NotNull() bool {
	d.skipWS()
	if hasPrefixAt(d.buf, d.pos, "null") {
		d.fail(ErrType)
		return false
	}
	return d.err == nil
}

// nullElem reports a null element of a repeated field or a map, which is ErrType.
func (d *Decoder) nullElem() bool {
	if hasPrefixAt(d.buf, d.pos, "null") {
		d.fail(ErrType)
		return true
	}
	return false
}

// skipNull consumes a null at the cursor.
func (d *Decoder) skipNull() bool {
	if hasPrefixAt(d.buf, d.pos, "null") {
		d.pos += 4
		return true
	}
	return false
}

// ---------------------------------------------------------------------------------------
// Strings and bytes
// ---------------------------------------------------------------------------------------

// String decodes a string field into the arena.
func String(d *Decoder, p *string) {
	b := d.buf
	i := d.pos
	if i < len(b) && b[i] == '"' {
		end, escaped, err := scanString(b, i+1)
		if err != nil {
			d.failAt(end, err)
			return
		}
		d.pos = end + 1
		if escaped {
			*p = d.arena.putUnescaped(b[i+1 : end])
		} else {
			*p = d.arena.PutString(b2s(b[i+1 : end]))
		}
		return
	}
	d.notString()
}

// Bytes decodes a bytes field (a base64 string, see base64For) into the arena.
func Bytes(d *Decoder, p *[]byte) {
	b := d.buf
	i := d.pos
	if i < len(b) && b[i] == '"' {
		end, escaped, err := scanString(b, i+1)
		if err != nil {
			d.failAt(end, err)
			return
		}
		d.pos = end + 1
		text := b[i+1 : end]
		if escaped {
			text = unescape(text) // rare: base64 has no byte to escape, except '/' as "\/"
		}
		v, ok := d.arena.putBase64(text)
		if !ok {
			d.failAt(i, ErrType)
			return
		}
		*p = v
		return
	}
	d.notString()
}

// notString handles a value that is not a string where one is expected: null keeps the
// field, anything else is an error.
func (d *Decoder) notString() {
	if d.skipNull() {
		return
	}
	if d.pos >= len(d.buf) {
		d.fail(ErrEOF)
		return
	}
	d.fail(ErrType)
}

// ---------------------------------------------------------------------------------------
// Value helpers for map values (by value, so that nothing escapes to the heap)
// ---------------------------------------------------------------------------------------

// IntVal decodes a signed integer map value.
func IntVal[T signed](d *Decoder) (v T, ok bool) {
	Int(d, &v)
	return v, d.err == nil
}

// UintVal decodes an unsigned integer map value.
func UintVal[T unsigned](d *Decoder) (v T, ok bool) {
	Uint(d, &v)
	return v, d.err == nil
}

// FloatVal decodes a float or double map value.
func FloatVal[T float](d *Decoder) (v T, ok bool) {
	Float(d, &v)
	return v, d.err == nil
}

// BoolVal decodes a bool map value.
func BoolVal[T ~bool](d *Decoder) (v T, ok bool) {
	Bool(d, &v)
	return v, d.err == nil
}

// StringVal decodes a string map value.
func StringVal(d *Decoder) (v string, ok bool) {
	String(d, &v)
	return v, d.err == nil
}

// BytesVal decodes a bytes map value.
func BytesVal(d *Decoder) (v []byte, ok bool) {
	Bytes(d, &v)
	return v, d.err == nil
}

// ---------------------------------------------------------------------------------------
// Map keys: the member name, as the protobuf JSON mapping writes each key type
// ---------------------------------------------------------------------------------------

// KeyString is a string key, copied into the arena.
func KeyString(d *Decoder, k MapKey) (string, bool) {
	if k.escaped {
		return d.arena.putUnescaped(k.raw), true
	}
	return d.arena.PutString(b2s(k.raw)), true
}

// KeyBool is a bool key: exactly "true" or "false".
func KeyBool[K ~bool](d *Decoder, k MapKey) (K, bool) {
	switch k.text() {
	case "true":
		return true, true
	case "false":
		return false, true
	}
	d.failAt(k.at, ErrType)
	return false, false
}

// KeyInt is a signed integer key: exactly -?(0|[1-9][0-9]*), in the range of K.
func KeyInt[K signed](d *Decoder, k MapKey) (K, bool) {
	s := k.text()
	if !isInteger(s, true) {
		d.failAt(k.at, ErrType)
		return 0, false
	}
	x, err := strconv.ParseInt(s, 10, 64)
	if err != nil || int64(K(x)) != x {
		d.failAt(k.at, ErrRange)
		return 0, false
	}
	return K(x), true
}

// KeyUint is an unsigned integer key: exactly 0|[1-9][0-9]*, in the range of K. A negative
// integer is ErrRange.
func KeyUint[K unsigned](d *Decoder, k MapKey) (K, bool) {
	s := k.text()
	if !isInteger(s, false) {
		if isInteger(s, true) {
			d.failAt(k.at, ErrRange)
		} else {
			d.failAt(k.at, ErrType)
		}
		return 0, false
	}
	x, err := strconv.ParseUint(s, 10, 64)
	if err != nil || uint64(K(x)) != x {
		d.failAt(k.at, ErrRange)
		return 0, false
	}
	return K(x), true
}

// ---------------------------------------------------------------------------------------
// Repeated fields: an array replaces the field's elements (reusing its capacity; a field
// without capacity is made with the number of elements, see countMembers)
// ---------------------------------------------------------------------------------------

// RepeatedInt decodes a repeated signed integer or enum field.
func RepeatedInt[T signed](d *Decoder, p *[]T) {
	var a Arr
	if !d.ArrStart(&a) {
		return
	}
	s := (*p)[:0]
	if cap(s) == 0 {
		s = make([]T, 0, d.countMembers())
	}
	for d.ArrNext(&a) && !d.nullElem() {
		s = append(s, 0)
		Int(d, &s[len(s)-1])
	}
	*p = s
}

// RepeatedUint decodes a repeated unsigned integer field.
func RepeatedUint[T unsigned](d *Decoder, p *[]T) {
	var a Arr
	if !d.ArrStart(&a) {
		return
	}
	s := (*p)[:0]
	if cap(s) == 0 {
		s = make([]T, 0, d.countMembers())
	}
	for d.ArrNext(&a) && !d.nullElem() {
		s = append(s, 0)
		Uint(d, &s[len(s)-1])
	}
	*p = s
}

// RepeatedFloat decodes a repeated float or double field.
func RepeatedFloat[T float](d *Decoder, p *[]T) {
	var a Arr
	if !d.ArrStart(&a) {
		return
	}
	s := (*p)[:0]
	if cap(s) == 0 {
		s = make([]T, 0, d.countMembers())
	}
	for d.ArrNext(&a) && !d.nullElem() {
		s = append(s, 0)
		Float(d, &s[len(s)-1])
	}
	*p = s
}

// RepeatedBool decodes a repeated bool field.
func RepeatedBool[T ~bool](d *Decoder, p *[]T) {
	var a Arr
	if !d.ArrStart(&a) {
		return
	}
	s := (*p)[:0]
	if cap(s) == 0 {
		s = make([]T, 0, d.countMembers())
	}
	for d.ArrNext(&a) && !d.nullElem() {
		s = append(s, false)
		Bool(d, &s[len(s)-1])
	}
	*p = s
}

// RepeatedString decodes a repeated string field; the strings go to the arena.
func RepeatedString(d *Decoder, p *[]string) {
	var a Arr
	if !d.ArrStart(&a) {
		return
	}
	s := (*p)[:0]
	if cap(s) == 0 {
		s = make([]string, 0, d.countMembers())
	}
	for d.ArrNext(&a) && !d.nullElem() {
		s = append(s, "")
		String(d, &s[len(s)-1])
	}
	*p = s
}

// RepeatedBytes decodes a repeated bytes field; the bytes go to the arena.
func RepeatedBytes(d *Decoder, p *[][]byte) {
	var a Arr
	if !d.ArrStart(&a) {
		return
	}
	s := (*p)[:0]
	if cap(s) == 0 {
		s = make([][]byte, 0, d.countMembers())
	}
	for d.ArrNext(&a) && !d.nullElem() {
		s = append(s, nil)
		Bytes(d, &s[len(s)-1])
	}
	*p = s
}

// RepeatedMsg decodes a repeated message field: each element starts from the zero value and
// is decoded in place by dec (the element type's decodeJSON).
func RepeatedMsg[T any](d *Decoder, p *[]T, dec func(*T, *Decoder)) {
	var a Arr
	if !d.ArrStart(&a) {
		return
	}
	s := (*p)[:0]
	if cap(s) == 0 {
		s = make([]T, 0, d.countMembers())
	}
	var zero T
	for d.ArrNext(&a) && !d.nullElem() {
		s = append(s, zero)
		dec(&s[len(s)-1], d)
	}
	*p = s
}

// ---------------------------------------------------------------------------------------
// Maps: the members are added to the field's map (made when nil); a repeated key keeps the
// last value
// ---------------------------------------------------------------------------------------

// MapOf decodes a map field with scalar, string or bytes values: key decodes the member
// name (KeyString, KeyInt[K], ...) and val the value (IntVal[V], StringVal, ...).
func MapOf[K comparable, V any](d *Decoder, p *map[K]V, key func(*Decoder, MapKey) (K, bool), val func(*Decoder) (V, bool)) {
	var m Map
	if !d.MapStart(&m) {
		return
	}
	mp := *p
	if mp == nil {
		mp = make(map[K]V, d.countMembers())
		*p = mp
	}
	for d.MapNext(&m) {
		k, ok := key(d, m.MapKey)
		if !ok || d.nullElem() {
			return
		}
		v, ok := val(d)
		if !ok {
			return
		}
		mp[k] = v
	}
}

// MapMsg decodes a map field with message values. The values live in pool (appended, from
// the zero value) and the map holds pointers to them: when pool grows, the values already
// decoded stay where they are, in the previous backing array.
func MapMsg[K comparable, T any](d *Decoder, p *map[K]*T, pool *[]T, key func(*Decoder, MapKey) (K, bool), dec func(*T, *Decoder)) {
	var m Map
	if !d.MapStart(&m) {
		return
	}
	mp := *p
	if mp == nil {
		n := d.countMembers()
		mp = make(map[K]*T, n)
		*p = mp
		if cap(*pool)-len(*pool) < n {
			grown := make([]T, len(*pool), len(*pool)+n)
			copy(grown, *pool)
			*pool = grown
		}
	}
	var zero T
	for d.MapNext(&m) {
		k, ok := key(d, m.MapKey)
		if !ok || d.nullElem() {
			return
		}
		s := append(*pool, zero)
		*pool = s
		v := &s[len(s)-1]
		dec(v, d)
		if d.err != nil {
			return
		}
		mp[k] = v
	}
}

// ---------------------------------------------------------------------------------------
// Nested messages
// ---------------------------------------------------------------------------------------

// Msg decodes a message field stored by value: null keeps it, anything else goes to dec
// (the field type's decodeJSON), which decodes into the field as it is.
func Msg[T any](d *Decoder, p *T, dec func(*T, *Decoder)) {
	if d.skipNull() {
		return
	}
	dec(p, d)
}

// MsgPtr decodes a message field stored by pointer (a recursive message): null keeps it;
// otherwise the message is allocated when nil, has is set, and dec decodes into it.
func MsgPtr[T any](d *Decoder, pp **T, has *bool, dec func(*T, *Decoder)) {
	if d.skipNull() {
		return
	}
	if *pp == nil {
		*pp = new(T)
	}
	*has = true
	dec(*pp, d)
}

// ---------------------------------------------------------------------------------------
// Decimals
// ---------------------------------------------------------------------------------------

// Scaled decodes a number for a fixed-point (decimal) field with the given number of
// decimal places. It returns the coefficient, the value times 10^scale, computed exactly
// from the digits of the number and rounded half to even (as decimal.Round, which ToJSON
// uses before writing). null returns ok=false without an error; strings and the NaN/Inf
// tokens are ErrType; a coefficient beyond ±(2^63-1) is ErrRange.
func Scaled(d *Decoder, scale int) (coef int64, ok bool) {
	start := d.pos
	s, kind := d.numberText(false)
	switch kind {
	case textNone:
		return 0, false
	case textExt:
		d.failAt(start, ErrType)
		return 0, false
	}
	coef, ok = scaledCoef(s, scale)
	if !ok {
		d.failAt(start, ErrRange)
	}
	return coef, ok
}

// scaledCoef rounds the RFC 8259 number s times 10^scale to an integer, half to even.
// It returns false when the result is beyond ±(2^63-1).
//
// With D the digits of the number (integer part, then fraction) and point the number of
// leading digits of D that form the integer part of the result, the result is D[:point]
// (D extended with zeros), rounded by the digit at point and the digits after it.
func scaledCoef(s string, scale int) (int64, bool) {
	neg := s[0] == '-'
	if neg {
		s = s[1:]
	}
	mant, exp := s, 0
	for j := 0; j < len(s); j++ {
		if s[j]|0x20 == 'e' {
			mant = s[:j]
			// Beyond this bound the result is zero or out of range whatever the exact value.
			exp = parseExp(s[j+1:], len(s)+64+max(scale, -scale))
			break
		}
	}
	whole, frac := mant, ""
	for j := 0; j < len(mant); j++ {
		if mant[j] == '.' {
			whole, frac = mant[:j], mant[j+1:]
			break
		}
	}
	n := len(whole) + len(frac)
	digit := func(j int) uint64 { // D[j], zero beyond the end
		switch {
		case j < len(whole):
			return uint64(whole[j] - '0')
		case j < n:
			return uint64(frac[j-len(whole)] - '0')
		}
		return 0
	}
	z := 0 // the first non-zero digit
	for z < n && digit(z) == 0 {
		z++
	}
	if z == n {
		return 0, true
	}
	point := len(whole) + exp + scale
	var v uint64
	for j := z; j < point; j++ {
		if j-z == 19 { // a 20th digit: at least 10^19 > 2^63-1
			return 0, false
		}
		v = v*10 + digit(j)
	}
	var r uint64 // the first digit after the point
	if point >= 0 {
		r = digit(point)
	}
	if r > 5 || r == 5 && v%2 == 1 {
		v++
	} else if r == 5 {
		for j := point + 1; j < n; j++ { // exactly half only when all the rest is zero
			if digit(j) != 0 {
				v++
				break
			}
		}
	}
	if v > 1<<63-1 {
		return 0, false
	}
	if neg {
		return -int64(v), true
	}
	return int64(v), true
}

// parseExp parses the exponent of a number that scanNumber accepted, clamped to ±limit (the
// caller picks a limit past which the exact value no longer matters), so that a huge
// exponent cannot overflow the arithmetic.
func parseExp(s string, limit int) int {
	neg := s[0] == '-'
	if s[0] == '+' || s[0] == '-' {
		s = s[1:]
	}
	e := 0
	for j := 0; j < len(s) && e <= limit; j++ {
		e = e*10 + int(s[j]-'0')
	}
	e = min(e, limit)
	if neg {
		return -e
	}
	return e
}

// ---------------------------------------------------------------------------------------
// Capacity hints
// ---------------------------------------------------------------------------------------

// Byte classes for countMembers.
const (
	ccOther = iota
	ccQuote
	ccOpen
	ccClose
	ccComma
)

var countClass = [256]uint8{'"': ccQuote, '{': ccOpen, '[': ccOpen, '}': ccClose, ']': ccClose, ',': ccComma}

// countMembers returns the number of members of the object or array just opened (the cursor
// is after its `{` or `[`), as a size hint for a field that has no capacity yet. Without a
// parse tree there is no length up front, and growing a map or a slice from empty costs an
// allocation and a copy per doubling.
//
// It is only a hint: it counts the commas at the top level up to the closing byte without
// checking anything, and the members are checked when they are decoded. Malformed input only
// gives a wrong hint; the count never exceeds the bytes scanned, so the allocation stays
// proportional to the input.
//
// For a map or array of messages the count re-scans the messages too. On the AllTypes
// benchmark that costs about 3% of the decode time against growing, but saves 14 of 76
// allocations and 13% of the bytes, so the decoder allocates no more than the former
// fastjson path (which knew the length from its parse tree); it is counted as well.
func (d *Decoder) countMembers() int {
	b := d.buf
	i := d.pos
	n, depth, nonEmpty := 0, 0, false
	for i < len(b) {
		switch countClass[b[i]] {
		case ccOther:
			if b[i] > ' ' {
				nonEmpty = true
			}
		case ccQuote:
			nonEmpty = true
			for i++; i < len(b) && b[i] != '"'; i++ {
				if b[i] == '\\' {
					i++
				}
			}
		case ccOpen:
			nonEmpty = true
			depth++
		case ccClose:
			if depth == 0 {
				if nonEmpty {
					n++
				}
				return n
			}
			depth--
		case ccComma:
			if depth == 0 {
				n++
			}
		}
		i++
	}
	return n
}
