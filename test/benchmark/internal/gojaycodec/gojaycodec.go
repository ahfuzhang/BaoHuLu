// Package gojaycodec contains schema-specific encoders and decoders for the
// benchmark payloads using francoispqt/gojay. gojay has no reflection-based
// struct mapping: a type is (un)marshaled by implementing
// UnmarshalerJSONObject / MarshalerJSONObject (and the *JSONArray variants),
// which is what gojay's own code generator emits. This package plays that role
// for baohulu.AllTypes / baohulu.ValueTypes, the same way internal/jxcodec does
// for go-faster/jx.
//
// The methods live on local defined types whose underlying types are the
// baohulu structs, maps and slices, so a pointer conversion such as
// (*valueTypes)(v) is free and passing it as an interface does not allocate.
//
// Decoding follows gojay's documented usage: NKeys() returns the number of
// fields of a message (0 for maps, meaning "all keys"), and strings and map
// keys are stored as gojay hands them over. With the safe API
// (gojay.UnmarshalJSONObject) those strings point into gojay's private copy of
// the input, which is why that API copies the input on every call.
package gojaycodec

import (
	"encoding/base64"
	"io"
	"strconv"
	"unsafe"

	baohulu "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/baohulu"
	"github.com/francoispqt/gojay"
)

// ── Public entry points ─────────────────────────────────────────────────────

// DecodeAllTypes decodes data into v with gojay's safe API (input is copied).
func DecodeAllTypes(data []byte, v *baohulu.AllTypes) error {
	return gojay.UnmarshalJSONObject(data, (*allTypes)(v))
}

// DecodeValueTypes decodes data into v with gojay's safe API (input is copied).
func DecodeValueTypes(data []byte, v *baohulu.ValueTypes) error {
	return gojay.UnmarshalJSONObject(data, (*valueTypes)(v))
}

// DecodeValueTypesUnsafe uses gojay.Unsafe: no input copy. gojay unescapes
// strings in place, so this is only valid for inputs without strings (true for
// ValueTypes) or inputs the caller does not reuse.
func DecodeValueTypesUnsafe(data []byte, v *baohulu.ValueTypes) error {
	return gojay.Unsafe.UnmarshalJSONObject(data, (*valueTypes)(v))
}

// Writer captures the encoder output without copying it; the bytes are valid
// until the next encode with the same gojay.Encoder.
type Writer struct{ B []byte }

func (w *Writer) Write(p []byte) (int, error) {
	w.B = p
	return len(p), nil
}

// NewEncoder returns a reusable encoder; EncodeObject flushes into w and
// resets (but keeps) the encoder's internal buffer.
func NewEncoder(w io.Writer) *gojay.Encoder { return gojay.NewEncoder(w) }

func EncodeAllTypes(enc *gojay.Encoder, v *baohulu.AllTypes) error {
	return enc.EncodeObject((*allTypes)(v))
}

func EncodeValueTypes(enc *gojay.Encoder, v *baohulu.ValueTypes) error {
	return enc.EncodeObject((*valueTypes)(v))
}

// MarshalAllTypes / MarshalValueTypes are gojay's allocating one-shot API.
func MarshalAllTypes(v *baohulu.AllTypes) ([]byte, error) {
	return gojay.MarshalJSONObject((*allTypes)(v))
}

func MarshalValueTypes(v *baohulu.ValueTypes) ([]byte, error) {
	return gojay.MarshalJSONObject((*valueTypes)(v))
}

// ── ValueTypes ──────────────────────────────────────────────────────────────

type valueTypes baohulu.ValueTypes

func (v *valueTypes) NKeys() int { return 14 }

func (v *valueTypes) UnmarshalJSONObject(dec *gojay.Decoder, k string) error {
	switch k {
	case "DoubleValue":
		return dec.Float64(&v.DoubleValue)
	case "Int64Value":
		return dec.Int64(&v.Int64Value)
	case "Uint64Value":
		return dec.Uint64(&v.Uint64Value)
	case "Sint64Value":
		return dec.Int64(&v.Sint64Value)
	case "Fixed64Value":
		return dec.Uint64(&v.Fixed64Value)
	case "Sfixed64Value":
		return dec.Int64(&v.Sfixed64Value)
	case "FloatValue":
		return dec.Float32(&v.FloatValue)
	case "Int32Value":
		return dec.Int32(&v.Int32Value)
	case "Uint32Value":
		return dec.Uint32(&v.Uint32Value)
	case "Sint32Value":
		return dec.Int32(&v.Sint32Value)
	case "Fixed32Value":
		return dec.Uint32(&v.Fixed32Value)
	case "Sfixed32Value":
		return dec.Int32(&v.Sfixed32Value)
	case "Status":
		return dec.Int32((*int32)(&v.Status))
	case "BoolValue":
		return dec.Bool(&v.BoolValue)
	}
	return nil // unknown key: gojay skips the value
}

func (v *valueTypes) IsNil() bool { return v == nil }

func (v *valueTypes) MarshalJSONObject(enc *gojay.Encoder) {
	enc.Float64KeyOmitEmpty("DoubleValue", v.DoubleValue)
	enc.Int64KeyOmitEmpty("Int64Value", v.Int64Value)
	enc.Uint64KeyOmitEmpty("Uint64Value", v.Uint64Value)
	enc.Int64KeyOmitEmpty("Sint64Value", v.Sint64Value)
	enc.Uint64KeyOmitEmpty("Fixed64Value", v.Fixed64Value)
	enc.Int64KeyOmitEmpty("Sfixed64Value", v.Sfixed64Value)
	enc.Float32KeyOmitEmpty("FloatValue", v.FloatValue)
	enc.Int32KeyOmitEmpty("Int32Value", v.Int32Value)
	enc.Uint32KeyOmitEmpty("Uint32Value", v.Uint32Value)
	enc.Int32KeyOmitEmpty("Sint32Value", v.Sint32Value)
	enc.Uint32KeyOmitEmpty("Fixed32Value", v.Fixed32Value)
	enc.Int32KeyOmitEmpty("Sfixed32Value", v.Sfixed32Value)
	enc.Int32KeyOmitEmpty("Status", int32(v.Status))
	enc.BoolKeyOmitEmpty("BoolValue", v.BoolValue)
}

// ── Child ───────────────────────────────────────────────────────────────────

type child baohulu.Child

func (v *child) NKeys() int { return 2 }

func (v *child) UnmarshalJSONObject(dec *gojay.Decoder, k string) error {
	switch k {
	case "ChildName":
		return dec.String(&v.ChildName)
	case "childid":
		return dec.Int32(&v.ChildID)
	}
	return nil
}

func (v *child) IsNil() bool { return v == nil }

func (v *child) MarshalJSONObject(enc *gojay.Encoder) {
	enc.StringKeyOmitEmpty("ChildName", v.ChildName)
	enc.Int32KeyOmitEmpty("childid", v.ChildID)
}

// ── AllTypes ────────────────────────────────────────────────────────────────

type allTypes baohulu.AllTypes

func (v *allTypes) NKeys() int { return 36 }

func (v *allTypes) UnmarshalJSONObject(dec *gojay.Decoder, k string) error {
	switch k {
	case "Scores":
		return dec.Object((*mapStringInt32)(&v.Scores))
	case "m1":
		return dec.Object((*mapInt32Int32)(&v.M1))
	case "m2":
		return dec.Object((*mapInt64Int32)(&v.M2))
	case "m3":
		return dec.Object((*mapUint32Int32)(&v.M3))
	case "m4":
		return dec.Object((*mapUint64Int32)(&v.M4))
	case "m5":
		return dec.Object((*mapInt32Int32)(&v.M5))
	case "m6":
		return dec.Object((*mapInt64Int32)(&v.M6))
	case "m7":
		return dec.Object((*mapUint32Int32)(&v.M7))
	case "m8":
		return dec.Object((*mapUint64Int32)(&v.M8))
	case "m9":
		return dec.Object((*mapInt32Int32)(&v.M9))
	case "m10":
		return dec.Object((*mapInt64Int32)(&v.M10))
	case "values":
		return dec.Object((*mapStringValueTypes)(&v.Values))
	case "next":
		if v.Next == nil {
			v.Next = new(baohulu.AllTypes)
		}
		return dec.Object((*allTypes)(v.Next))
	case "children":
		return dec.Object((*mapUint64AllTypes)(&v.Children))
	case "m13":
		return dec.Object((*mapStringBytes)(&v.M13))
	case "m14":
		return dec.Object((*mapStringStatus)(&v.M14))
	case "StringValue":
		return dec.String(&v.StringValue)
	case "BytesValue":
		return decodeBase64(dec, &v.BytesValue)
	case "Child":
		return dec.Object((*child)(&v.Child))
	case "Numbers":
		return dec.Array((*int32Slice)(&v.Numbers))
	case "Tags":
		return dec.Array((*stringSlice)(&v.Tags))
	case "DoubleValue":
		return dec.Float64(&v.DoubleValue)
	case "Int64Value":
		return dec.Int64(&v.Int64Value)
	case "Uint64Value":
		return dec.Uint64(&v.Uint64Value)
	case "Sint64Value":
		return dec.Int64(&v.Sint64Value)
	case "Fixed64Value":
		return dec.Uint64(&v.Fixed64Value)
	case "Sfixed64Value":
		return dec.Int64(&v.Sfixed64Value)
	case "FloatValue":
		return dec.Float32(&v.FloatValue)
	case "Int32Value":
		return dec.Int32(&v.Int32Value)
	case "Uint32Value":
		return dec.Uint32(&v.Uint32Value)
	case "Sint32Value":
		return dec.Int32(&v.Sint32Value)
	case "Fixed32Value":
		return dec.Uint32(&v.Fixed32Value)
	case "Sfixed32Value":
		return dec.Int32(&v.Sfixed32Value)
	case "Status":
		return dec.Int32((*int32)(&v.Status))
	case "big_tag":
		return dec.Int32(&v.BigTag)
	case "BoolValue":
		return dec.Bool(&v.BoolValue)
	}
	return nil
}

func (v *allTypes) IsNil() bool { return v == nil }

// MarshalJSONObject uses the same field names and omit-empty rules as
// BaoHuLu's generated ToJSON (Child is always written, like internal/jxcodec).
func (v *allTypes) MarshalJSONObject(enc *gojay.Encoder) {
	if len(v.Scores) > 0 {
		enc.ObjectKey("Scores", (*mapStringInt32)(&v.Scores))
	}
	if len(v.M1) > 0 {
		enc.ObjectKey("m1", (*mapInt32Int32)(&v.M1))
	}
	if len(v.M2) > 0 {
		enc.ObjectKey("m2", (*mapInt64Int32)(&v.M2))
	}
	if len(v.M3) > 0 {
		enc.ObjectKey("m3", (*mapUint32Int32)(&v.M3))
	}
	if len(v.M4) > 0 {
		enc.ObjectKey("m4", (*mapUint64Int32)(&v.M4))
	}
	if len(v.M5) > 0 {
		enc.ObjectKey("m5", (*mapInt32Int32)(&v.M5))
	}
	if len(v.M6) > 0 {
		enc.ObjectKey("m6", (*mapInt64Int32)(&v.M6))
	}
	if len(v.M7) > 0 {
		enc.ObjectKey("m7", (*mapUint32Int32)(&v.M7))
	}
	if len(v.M8) > 0 {
		enc.ObjectKey("m8", (*mapUint64Int32)(&v.M8))
	}
	if len(v.M9) > 0 {
		enc.ObjectKey("m9", (*mapInt32Int32)(&v.M9))
	}
	if len(v.M10) > 0 {
		enc.ObjectKey("m10", (*mapInt64Int32)(&v.M10))
	}
	if len(v.Values) > 0 {
		enc.ObjectKey("values", (*mapStringValueTypes)(&v.Values))
	}
	if v.Next != nil {
		enc.ObjectKey("next", (*allTypes)(v.Next))
	}
	if len(v.Children) > 0 {
		enc.ObjectKey("children", (*mapUint64AllTypes)(&v.Children))
	}
	if len(v.M13) > 0 {
		enc.ObjectKey("m13", (*mapStringBytes)(&v.M13))
	}
	if len(v.M14) > 0 {
		enc.ObjectKey("m14", (*mapStringStatus)(&v.M14))
	}
	enc.StringKeyOmitEmpty("StringValue", v.StringValue)
	if len(v.BytesValue) > 0 {
		base64Key(enc, "BytesValue", v.BytesValue)
	}
	enc.ObjectKey("Child", (*child)(&v.Child))
	if len(v.Numbers) > 0 {
		enc.ArrayKey("Numbers", (*int32Slice)(&v.Numbers))
	}
	if len(v.Tags) > 0 {
		enc.ArrayKey("Tags", (*stringSlice)(&v.Tags))
	}
	enc.Float64KeyOmitEmpty("DoubleValue", v.DoubleValue)
	enc.Int64KeyOmitEmpty("Int64Value", v.Int64Value)
	enc.Uint64KeyOmitEmpty("Uint64Value", v.Uint64Value)
	enc.Int64KeyOmitEmpty("Sint64Value", v.Sint64Value)
	enc.Uint64KeyOmitEmpty("Fixed64Value", v.Fixed64Value)
	enc.Int64KeyOmitEmpty("Sfixed64Value", v.Sfixed64Value)
	enc.Float32KeyOmitEmpty("FloatValue", v.FloatValue)
	enc.Int32KeyOmitEmpty("Int32Value", v.Int32Value)
	enc.Uint32KeyOmitEmpty("Uint32Value", v.Uint32Value)
	enc.Int32KeyOmitEmpty("Sint32Value", v.Sint32Value)
	enc.Uint32KeyOmitEmpty("Fixed32Value", v.Fixed32Value)
	enc.Int32KeyOmitEmpty("Sfixed32Value", v.Sfixed32Value)
	enc.Int32KeyOmitEmpty("Status", int32(v.Status))
	enc.Int32KeyOmitEmpty("big_tag", v.BigTag)
	enc.BoolKeyOmitEmpty("BoolValue", v.BoolValue)
}

// ── Repeated fields ─────────────────────────────────────────────────────────

type int32Slice []int32

func (s *int32Slice) UnmarshalJSONArray(dec *gojay.Decoder) error {
	var x int32
	if err := dec.Int32(&x); err != nil {
		return err
	}
	*s = append(*s, x)
	return nil
}

func (s *int32Slice) MarshalJSONArray(enc *gojay.Encoder) {
	for _, x := range *s {
		enc.Int32(x)
	}
}

func (s *int32Slice) IsNil() bool { return len(*s) == 0 }

type stringSlice []string

func (s *stringSlice) UnmarshalJSONArray(dec *gojay.Decoder) error {
	var x string
	if err := dec.String(&x); err != nil {
		return err
	}
	*s = append(*s, x)
	return nil
}

func (s *stringSlice) MarshalJSONArray(enc *gojay.Encoder) {
	for _, x := range *s {
		enc.String(x)
	}
}

func (s *stringSlice) IsNil() bool { return len(*s) == 0 }

// ── Maps ────────────────────────────────────────────────────────────────────
// gojay decodes a map by implementing UnmarshalJSONObject on the map type;
// NKeys() == 0 means "decode every key".

type mapStringInt32 map[string]int32

func (m *mapStringInt32) NKeys() int { return 0 }
func (m *mapStringInt32) IsNil() bool { return *m == nil }

func (m *mapStringInt32) UnmarshalJSONObject(dec *gojay.Decoder, k string) error {
	var x int32
	if err := dec.Int32(&x); err != nil {
		return err
	}
	if *m == nil {
		*m = make(mapStringInt32)
	}
	(*m)[k] = x
	return nil
}

func (m *mapStringInt32) MarshalJSONObject(enc *gojay.Encoder) {
	for k, x := range *m {
		enc.Int32Key(k, x)
	}
}

type mapStringStatus map[string]baohulu.Status

func (m *mapStringStatus) NKeys() int { return 0 }
func (m *mapStringStatus) IsNil() bool { return *m == nil }

func (m *mapStringStatus) UnmarshalJSONObject(dec *gojay.Decoder, k string) error {
	var x int32
	if err := dec.Int32(&x); err != nil {
		return err
	}
	if *m == nil {
		*m = make(mapStringStatus)
	}
	(*m)[k] = baohulu.Status(x)
	return nil
}

func (m *mapStringStatus) MarshalJSONObject(enc *gojay.Encoder) {
	for k, x := range *m {
		enc.Int32Key(k, int32(x))
	}
}

type mapStringBytes map[string][]byte

func (m *mapStringBytes) NKeys() int { return 0 }
func (m *mapStringBytes) IsNil() bool { return *m == nil }

func (m *mapStringBytes) UnmarshalJSONObject(dec *gojay.Decoder, k string) error {
	var b []byte
	if err := decodeBase64(dec, &b); err != nil {
		return err
	}
	if *m == nil {
		*m = make(mapStringBytes)
	}
	(*m)[k] = b
	return nil
}

func (m *mapStringBytes) MarshalJSONObject(enc *gojay.Encoder) {
	for k, b := range *m {
		base64Key(enc, k, b)
	}
}

type mapStringValueTypes map[string]*baohulu.ValueTypes

func (m *mapStringValueTypes) NKeys() int { return 0 }
func (m *mapStringValueTypes) IsNil() bool { return *m == nil }

func (m *mapStringValueTypes) UnmarshalJSONObject(dec *gojay.Decoder, k string) error {
	v := new(baohulu.ValueTypes)
	if err := dec.Object((*valueTypes)(v)); err != nil {
		return err
	}
	if *m == nil {
		*m = make(mapStringValueTypes)
	}
	(*m)[k] = v
	return nil
}

func (m *mapStringValueTypes) MarshalJSONObject(enc *gojay.Encoder) {
	for k, v := range *m {
		enc.ObjectKey(k, (*valueTypes)(v)) // nil -> {}
	}
}

type mapUint64AllTypes map[uint64]*baohulu.AllTypes

func (m *mapUint64AllTypes) NKeys() int { return 0 }
func (m *mapUint64AllTypes) IsNil() bool { return *m == nil }

func (m *mapUint64AllTypes) UnmarshalJSONObject(dec *gojay.Decoder, k string) error {
	key, err := strconv.ParseUint(k, 10, 64)
	if err != nil {
		return err
	}
	v := new(baohulu.AllTypes)
	if err := dec.Object((*allTypes)(v)); err != nil {
		return err
	}
	if *m == nil {
		*m = make(mapUint64AllTypes)
	}
	(*m)[key] = v
	return nil
}

func (m *mapUint64AllTypes) MarshalJSONObject(enc *gojay.Encoder) {
	var buf [24]byte
	for k, v := range *m {
		enc.ObjectKey(unsafeString(strconv.AppendUint(buf[:0], k, 10)), (*allTypes)(v))
	}
}

type mapInt32Int32 map[int32]int32

func (m *mapInt32Int32) NKeys() int { return 0 }
func (m *mapInt32Int32) IsNil() bool { return *m == nil }

func (m *mapInt32Int32) UnmarshalJSONObject(dec *gojay.Decoder, k string) error {
	key, err := strconv.ParseInt(k, 10, 32)
	if err != nil {
		return err
	}
	var x int32
	if err := dec.Int32(&x); err != nil {
		return err
	}
	if *m == nil {
		*m = make(mapInt32Int32)
	}
	(*m)[int32(key)] = x
	return nil
}

func (m *mapInt32Int32) MarshalJSONObject(enc *gojay.Encoder) {
	var buf [16]byte
	for k, x := range *m {
		enc.Int32Key(unsafeString(strconv.AppendInt(buf[:0], int64(k), 10)), x)
	}
}

type mapInt64Int32 map[int64]int32

func (m *mapInt64Int32) NKeys() int { return 0 }
func (m *mapInt64Int32) IsNil() bool { return *m == nil }

func (m *mapInt64Int32) UnmarshalJSONObject(dec *gojay.Decoder, k string) error {
	key, err := strconv.ParseInt(k, 10, 64)
	if err != nil {
		return err
	}
	var x int32
	if err := dec.Int32(&x); err != nil {
		return err
	}
	if *m == nil {
		*m = make(mapInt64Int32)
	}
	(*m)[key] = x
	return nil
}

func (m *mapInt64Int32) MarshalJSONObject(enc *gojay.Encoder) {
	var buf [24]byte
	for k, x := range *m {
		enc.Int32Key(unsafeString(strconv.AppendInt(buf[:0], k, 10)), x)
	}
}

type mapUint32Int32 map[uint32]int32

func (m *mapUint32Int32) NKeys() int { return 0 }
func (m *mapUint32Int32) IsNil() bool { return *m == nil }

func (m *mapUint32Int32) UnmarshalJSONObject(dec *gojay.Decoder, k string) error {
	key, err := strconv.ParseUint(k, 10, 32)
	if err != nil {
		return err
	}
	var x int32
	if err := dec.Int32(&x); err != nil {
		return err
	}
	if *m == nil {
		*m = make(mapUint32Int32)
	}
	(*m)[uint32(key)] = x
	return nil
}

func (m *mapUint32Int32) MarshalJSONObject(enc *gojay.Encoder) {
	var buf [16]byte
	for k, x := range *m {
		enc.Int32Key(unsafeString(strconv.AppendUint(buf[:0], uint64(k), 10)), x)
	}
}

type mapUint64Int32 map[uint64]int32

func (m *mapUint64Int32) NKeys() int { return 0 }
func (m *mapUint64Int32) IsNil() bool { return *m == nil }

func (m *mapUint64Int32) UnmarshalJSONObject(dec *gojay.Decoder, k string) error {
	key, err := strconv.ParseUint(k, 10, 64)
	if err != nil {
		return err
	}
	var x int32
	if err := dec.Int32(&x); err != nil {
		return err
	}
	if *m == nil {
		*m = make(mapUint64Int32)
	}
	(*m)[key] = x
	return nil
}

func (m *mapUint64Int32) MarshalJSONObject(enc *gojay.Encoder) {
	var buf [24]byte
	for k, x := range *m {
		enc.Int32Key(unsafeString(strconv.AppendUint(buf[:0], k, 10)), x)
	}
}

// ── Helpers ─────────────────────────────────────────────────────────────────

// decodeBase64 reads a JSON string and base64-decodes it into a new slice
// (gojay has no bytes/base64 type).
func decodeBase64(dec *gojay.Decoder, dst *[]byte) error {
	var s string
	if err := dec.String(&s); err != nil {
		return err
	}
	b, err := base64.StdEncoding.AppendDecode(make([]byte, 0, base64.StdEncoding.DecodedLen(len(s))), unsafeBytes(s))
	if err != nil {
		return err
	}
	*dst = b
	return nil
}

// base64Key writes "key":"<base64>" through gojay's EmbeddedJSON API, encoding
// into a stack buffer when it fits (gojay has no bytes/base64 writer).
func base64Key(enc *gojay.Encoder, key string, b []byte) {
	var stack [256]byte
	n := base64.StdEncoding.EncodedLen(len(b)) + 2
	buf := stack[:0]
	if n > len(stack) {
		buf = make([]byte, 0, n)
	}
	buf = append(buf, '"')
	buf = base64.StdEncoding.AppendEncode(buf, b)
	buf = append(buf, '"')
	ej := gojay.EmbeddedJSON(buf)
	enc.AddEmbeddedJSONKey(key, &ej)
}

func unsafeString(b []byte) string { return unsafe.String(unsafe.SliceData(b), len(b)) }

func unsafeBytes(s string) []byte { return unsafe.Slice(unsafe.StringData(s), len(s)) }
