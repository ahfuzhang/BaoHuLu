// Package jxcodec contains schema-specific encoders and decoders for the
// benchmark payloads using go-faster/jx. jx is a low-level JSON token codec
// without reflection-based struct marshaling, so this package plays the role
// that generated code plays for the other libraries.
//
// Decoding fills an ordinary baohulu.AllTypes / baohulu.ValueTypes value, the
// same way encoding/json, sonic or easyjson fill their target structs: nil
// maps are allocated on first use, nested messages are allocated with new,
// and strings, bytes and map keys are copied out of the input. Nothing is
// pooled or pre-sized across calls, so callers that reset the target to its
// zero value before each decode pay the same allocation cost as the other
// libraries in this benchmark.
package jxcodec

import (
	"strconv"
	"unsafe"

	baohulu "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/baohulu"
	"github.com/go-faster/jx"
)

// DecodeAllTypes decodes one AllTypes JSON object into v. Fields that are
// absent from the input keep their current values in v, so pass a zero value
// to get a clean decode.
func DecodeAllTypes(d *jx.Decoder, v *baohulu.AllTypes) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		switch unsafeString(key) {
		case "Scores":
			return decodeMapStringInt32(d, &v.Scores)
		case "m1":
			return decodeMapInt32Int32(d, &v.M1)
		case "m2":
			return decodeMapInt64Int32(d, &v.M2)
		case "m3":
			return decodeMapUint32Int32(d, &v.M3)
		case "m4":
			return decodeMapUint64Int32(d, &v.M4)
		case "m5":
			return decodeMapInt32Int32(d, &v.M5)
		case "m6":
			return decodeMapInt64Int32(d, &v.M6)
		case "m7":
			return decodeMapUint32Int32(d, &v.M7)
		case "m8":
			return decodeMapUint64Int32(d, &v.M8)
		case "m9":
			return decodeMapInt32Int32(d, &v.M9)
		case "m10":
			return decodeMapInt64Int32(d, &v.M10)
		case "values":
			return decodeValues(d, &v.Values)
		case "next":
			if v.Next == nil {
				v.Next = new(baohulu.AllTypes)
			}
			return DecodeAllTypes(d, v.Next)
		case "children":
			return decodeChildren(d, &v.Children)
		case "m13":
			return decodeMapStringBytes(d, &v.M13)
		case "m14":
			return decodeMapStringStatus(d, &v.M14)
		case "StringValue":
			s, err := d.Str()
			if err != nil {
				return err
			}
			v.StringValue = s
			return nil
		case "BytesValue":
			b, err := d.Base64()
			if err != nil {
				return err
			}
			v.BytesValue = b
			return nil
		case "Child":
			return decodeChild(d, &v.Child)
		case "Numbers":
			return d.Arr(func(d *jx.Decoder) error {
				x, err := d.Int32()
				if err != nil {
					return err
				}
				v.Numbers = append(v.Numbers, x)
				return nil
			})
		case "Tags":
			return d.Arr(func(d *jx.Decoder) error {
				s, err := d.Str()
				if err != nil {
					return err
				}
				v.Tags = append(v.Tags, s)
				return nil
			})
		case "DoubleValue":
			x, err := d.Float64()
			if err != nil {
				return err
			}
			v.DoubleValue = x
			return nil
		case "Int64Value":
			x, err := d.Int64()
			if err != nil {
				return err
			}
			v.Int64Value = x
			return nil
		case "Uint64Value":
			x, err := d.UInt64()
			if err != nil {
				return err
			}
			v.Uint64Value = x
			return nil
		case "Sint64Value":
			x, err := d.Int64()
			if err != nil {
				return err
			}
			v.Sint64Value = x
			return nil
		case "Fixed64Value":
			x, err := d.UInt64()
			if err != nil {
				return err
			}
			v.Fixed64Value = x
			return nil
		case "Sfixed64Value":
			x, err := d.Int64()
			if err != nil {
				return err
			}
			v.Sfixed64Value = x
			return nil
		case "FloatValue":
			x, err := d.Float32()
			if err != nil {
				return err
			}
			v.FloatValue = x
			return nil
		case "Int32Value":
			x, err := d.Int32()
			if err != nil {
				return err
			}
			v.Int32Value = x
			return nil
		case "Uint32Value":
			x, err := d.UInt32()
			if err != nil {
				return err
			}
			v.Uint32Value = x
			return nil
		case "Sint32Value":
			x, err := d.Int32()
			if err != nil {
				return err
			}
			v.Sint32Value = x
			return nil
		case "Fixed32Value":
			x, err := d.UInt32()
			if err != nil {
				return err
			}
			v.Fixed32Value = x
			return nil
		case "Sfixed32Value":
			x, err := d.Int32()
			if err != nil {
				return err
			}
			v.Sfixed32Value = x
			return nil
		case "Status":
			x, err := d.Int()
			if err != nil {
				return err
			}
			v.Status = baohulu.Status(x)
			return nil
		case "big_tag":
			x, err := d.Int32()
			if err != nil {
				return err
			}
			v.BigTag = x
			return nil
		case "BoolValue":
			x, err := d.Bool()
			if err != nil {
				return err
			}
			v.BoolValue = x
			return nil
		default:
			return d.Skip()
		}
	})
}

func decodeValues(d *jx.Decoder, m *map[string]*baohulu.ValueTypes) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		if *m == nil {
			*m = make(map[string]*baohulu.ValueTypes)
		}
		v := new(baohulu.ValueTypes)
		if err := decodeValueTypesObject(d, v); err != nil {
			return err
		}
		(*m)[string(key)] = v
		return nil
	})
}

func decodeChildren(d *jx.Decoder, m *map[uint64]*baohulu.AllTypes) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		k, err := parseUint64(key)
		if err != nil {
			return err
		}
		if *m == nil {
			*m = make(map[uint64]*baohulu.AllTypes)
		}
		child := new(baohulu.AllTypes)
		if err := DecodeAllTypes(d, child); err != nil {
			return err
		}
		(*m)[k] = child
		return nil
	})
}

// DecodeValueTypes decodes one ValueTypes JSON object into v.
func DecodeValueTypes(d *jx.Decoder, v *baohulu.ValueTypes) error {
	return decodeValueTypesObject(d, v)
}

func decodeValueTypesObject(d *jx.Decoder, v *baohulu.ValueTypes) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		switch unsafeString(key) {
		case "DoubleValue":
			x, err := d.Float64()
			if err != nil {
				return err
			}
			v.DoubleValue = x
			return nil
		case "Int64Value":
			x, err := d.Int64()
			if err != nil {
				return err
			}
			v.Int64Value = x
			return nil
		case "Uint64Value":
			x, err := d.UInt64()
			if err != nil {
				return err
			}
			v.Uint64Value = x
			return nil
		case "Sint64Value":
			x, err := d.Int64()
			if err != nil {
				return err
			}
			v.Sint64Value = x
			return nil
		case "Fixed64Value":
			x, err := d.UInt64()
			if err != nil {
				return err
			}
			v.Fixed64Value = x
			return nil
		case "Sfixed64Value":
			x, err := d.Int64()
			if err != nil {
				return err
			}
			v.Sfixed64Value = x
			return nil
		case "FloatValue":
			x, err := d.Float32()
			if err != nil {
				return err
			}
			v.FloatValue = x
			return nil
		case "Int32Value":
			x, err := d.Int32()
			if err != nil {
				return err
			}
			v.Int32Value = x
			return nil
		case "Uint32Value":
			x, err := d.UInt32()
			if err != nil {
				return err
			}
			v.Uint32Value = x
			return nil
		case "Sint32Value":
			x, err := d.Int32()
			if err != nil {
				return err
			}
			v.Sint32Value = x
			return nil
		case "Fixed32Value":
			x, err := d.UInt32()
			if err != nil {
				return err
			}
			v.Fixed32Value = x
			return nil
		case "Sfixed32Value":
			x, err := d.Int32()
			if err != nil {
				return err
			}
			v.Sfixed32Value = x
			return nil
		case "Status":
			x, err := d.Int()
			if err != nil {
				return err
			}
			v.Status = baohulu.Status(x)
			return nil
		case "BoolValue":
			x, err := d.Bool()
			if err != nil {
				return err
			}
			v.BoolValue = x
			return nil
		default:
			return d.Skip()
		}
	})
}

func decodeChild(d *jx.Decoder, v *baohulu.Child) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		switch unsafeString(key) {
		case "ChildName":
			s, err := d.Str()
			if err != nil {
				return err
			}
			v.ChildName = s
			return nil
		case "childid":
			x, err := d.Int32()
			if err != nil {
				return err
			}
			v.ChildID = x
			return nil
		default:
			return d.Skip()
		}
	})
}

func decodeMapStringInt32(d *jx.Decoder, m *map[string]int32) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		v, err := d.Int32()
		if err != nil {
			return err
		}
		if *m == nil {
			*m = make(map[string]int32)
		}
		(*m)[string(key)] = v
		return nil
	})
}

func decodeMapInt32Int32(d *jx.Decoder, m *map[int32]int32) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		k, err := parseInt32(key)
		if err != nil {
			return err
		}
		v, err := d.Int32()
		if err != nil {
			return err
		}
		if *m == nil {
			*m = make(map[int32]int32)
		}
		(*m)[k] = v
		return nil
	})
}

func decodeMapInt64Int32(d *jx.Decoder, m *map[int64]int32) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		k, err := parseInt64(key)
		if err != nil {
			return err
		}
		v, err := d.Int32()
		if err != nil {
			return err
		}
		if *m == nil {
			*m = make(map[int64]int32)
		}
		(*m)[k] = v
		return nil
	})
}

func decodeMapUint32Int32(d *jx.Decoder, m *map[uint32]int32) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		k, err := parseUint32(key)
		if err != nil {
			return err
		}
		v, err := d.Int32()
		if err != nil {
			return err
		}
		if *m == nil {
			*m = make(map[uint32]int32)
		}
		(*m)[k] = v
		return nil
	})
}

func decodeMapUint64Int32(d *jx.Decoder, m *map[uint64]int32) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		k, err := parseUint64(key)
		if err != nil {
			return err
		}
		v, err := d.Int32()
		if err != nil {
			return err
		}
		if *m == nil {
			*m = make(map[uint64]int32)
		}
		(*m)[k] = v
		return nil
	})
}

func decodeMapStringStatus(d *jx.Decoder, m *map[string]baohulu.Status) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		v, err := d.Int()
		if err != nil {
			return err
		}
		if *m == nil {
			*m = make(map[string]baohulu.Status)
		}
		(*m)[string(key)] = baohulu.Status(v)
		return nil
	})
}

func decodeMapStringBytes(d *jx.Decoder, m *map[string][]byte) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		b, err := d.Base64()
		if err != nil {
			return err
		}
		if *m == nil {
			*m = make(map[string][]byte)
		}
		(*m)[string(key)] = b
		return nil
	})
}

// parse* helpers only read the key bytes, so an unsafe string view is fine:
// the parsed number does not retain it.
func parseInt32(b []byte) (int32, error) {
	v, err := strconv.ParseInt(unsafeString(b), 10, 32)
	return int32(v), err
}

func parseInt64(b []byte) (int64, error) {
	return strconv.ParseInt(unsafeString(b), 10, 64)
}

func parseUint32(b []byte) (uint32, error) {
	v, err := strconv.ParseUint(unsafeString(b), 10, 32)
	return uint32(v), err
}

func parseUint64(b []byte) (uint64, error) {
	return strconv.ParseUint(unsafeString(b), 10, 64)
}

func unsafeString(b []byte) string {
	return unsafe.String(unsafe.SliceData(b), len(b))
}

// EncodeAllTypes writes one AllTypes value using the same field names and
// omit-empty rules as BaoHuLu's generated ToJSON.
func EncodeAllTypes(e *jx.Encoder, m *baohulu.AllTypes) {
	e.ObjStart()
	if len(m.Scores) > 0 {
		e.FieldStart("Scores")
		e.ObjStart()
		for k, v := range m.Scores {
			e.FieldStart(k)
			e.Int(int(v))
		}
		e.ObjEnd()
	}
	if len(m.M1) > 0 {
		e.FieldStart("m1")
		encodeMapInt32(e, m.M1)
	}
	if len(m.M2) > 0 {
		e.FieldStart("m2")
		encodeMapInt64(e, m.M2)
	}
	if len(m.M3) > 0 {
		e.FieldStart("m3")
		encodeMapUint32(e, m.M3)
	}
	if len(m.M4) > 0 {
		e.FieldStart("m4")
		encodeMapUint64(e, m.M4)
	}
	if len(m.M5) > 0 {
		e.FieldStart("m5")
		encodeMapInt32(e, m.M5)
	}
	if len(m.M6) > 0 {
		e.FieldStart("m6")
		encodeMapInt64(e, m.M6)
	}
	if len(m.M7) > 0 {
		e.FieldStart("m7")
		encodeMapUint32(e, m.M7)
	}
	if len(m.M8) > 0 {
		e.FieldStart("m8")
		encodeMapUint64(e, m.M8)
	}
	if len(m.M9) > 0 {
		e.FieldStart("m9")
		encodeMapInt32(e, m.M9)
	}
	if len(m.M10) > 0 {
		e.FieldStart("m10")
		encodeMapInt64(e, m.M10)
	}
	if len(m.Values) > 0 {
		e.FieldStart("values")
		e.ObjStart()
		for k, v := range m.Values {
			e.FieldStart(k)
			if v == nil {
				e.ObjEmpty()
			} else {
				encodeValueTypesObject(e, v)
			}
		}
		e.ObjEnd()
	}
	if m.Next != nil {
		e.FieldStart("next")
		EncodeAllTypes(e, m.Next)
	}
	if len(m.Children) > 0 {
		e.FieldStart("children")
		e.ObjStart()
		for k, v := range m.Children {
			fieldUint64(e, k)
			if v == nil {
				e.ObjEmpty()
			} else {
				EncodeAllTypes(e, v)
			}
		}
		e.ObjEnd()
	}
	if len(m.M13) > 0 {
		e.FieldStart("m13")
		e.ObjStart()
		for k, v := range m.M13 {
			e.FieldStart(k)
			e.Base64(v)
		}
		e.ObjEnd()
	}
	if len(m.M14) > 0 {
		e.FieldStart("m14")
		e.ObjStart()
		for k, v := range m.M14 {
			e.FieldStart(k)
			e.Int(int(v))
		}
		e.ObjEnd()
	}
	if m.StringValue != "" {
		e.FieldStart("StringValue")
		e.Str(m.StringValue)
	}
	if len(m.BytesValue) > 0 {
		e.FieldStart("BytesValue")
		e.Base64(m.BytesValue)
	}
	e.FieldStart("Child")
	encodeChildObject(e, &m.Child)
	if len(m.Numbers) > 0 {
		e.FieldStart("Numbers")
		e.ArrStart()
		for _, v := range m.Numbers {
			e.Int(int(v))
		}
		e.ArrEnd()
	}
	if len(m.Tags) > 0 {
		e.FieldStart("Tags")
		e.ArrStart()
		for _, v := range m.Tags {
			e.Str(v)
		}
		e.ArrEnd()
	}
	if m.DoubleValue != 0 {
		e.FieldStart("DoubleValue")
		e.Float64(m.DoubleValue)
	}
	if m.Int64Value != 0 {
		e.FieldStart("Int64Value")
		rawInt64(e, m.Int64Value)
	}
	if m.Uint64Value != 0 {
		e.FieldStart("Uint64Value")
		rawUint64(e, m.Uint64Value)
	}
	if m.Sint64Value != 0 {
		e.FieldStart("Sint64Value")
		rawInt64(e, m.Sint64Value)
	}
	if m.Fixed64Value != 0 {
		e.FieldStart("Fixed64Value")
		rawUint64(e, m.Fixed64Value)
	}
	if m.Sfixed64Value != 0 {
		e.FieldStart("Sfixed64Value")
		rawInt64(e, m.Sfixed64Value)
	}
	if m.FloatValue != 0 {
		e.FieldStart("FloatValue")
		e.Float32(m.FloatValue)
	}
	if m.Int32Value != 0 {
		e.FieldStart("Int32Value")
		e.Int(int(m.Int32Value))
	}
	if m.Uint32Value != 0 {
		e.FieldStart("Uint32Value")
		e.UInt(uint(m.Uint32Value))
	}
	if m.Sint32Value != 0 {
		e.FieldStart("Sint32Value")
		e.Int(int(m.Sint32Value))
	}
	if m.Fixed32Value != 0 {
		e.FieldStart("Fixed32Value")
		e.UInt(uint(m.Fixed32Value))
	}
	if m.Sfixed32Value != 0 {
		e.FieldStart("Sfixed32Value")
		e.Int(int(m.Sfixed32Value))
	}
	if m.Status != 0 {
		e.FieldStart("Status")
		e.Int(int(m.Status))
	}
	if m.BigTag != 0 {
		e.FieldStart("big_tag")
		e.Int(int(m.BigTag))
	}
	if m.BoolValue {
		e.FieldStart("BoolValue")
		e.Bool(true)
	}
	e.ObjEnd()
}

// EncodeValueTypes writes one ValueTypes value.
func EncodeValueTypes(e *jx.Encoder, m *baohulu.ValueTypes) {
	encodeValueTypesObject(e, m)
}

func encodeValueTypesObject(e *jx.Encoder, m *baohulu.ValueTypes) {
	e.ObjStart()
	if m.DoubleValue != 0 {
		e.FieldStart("DoubleValue")
		e.Float64(m.DoubleValue)
	}
	if m.Int64Value != 0 {
		e.FieldStart("Int64Value")
		rawInt64(e, m.Int64Value)
	}
	if m.Uint64Value != 0 {
		e.FieldStart("Uint64Value")
		rawUint64(e, m.Uint64Value)
	}
	if m.Sint64Value != 0 {
		e.FieldStart("Sint64Value")
		rawInt64(e, m.Sint64Value)
	}
	if m.Fixed64Value != 0 {
		e.FieldStart("Fixed64Value")
		rawUint64(e, m.Fixed64Value)
	}
	if m.Sfixed64Value != 0 {
		e.FieldStart("Sfixed64Value")
		rawInt64(e, m.Sfixed64Value)
	}
	if m.FloatValue != 0 {
		e.FieldStart("FloatValue")
		e.Float32(m.FloatValue)
	}
	if m.Int32Value != 0 {
		e.FieldStart("Int32Value")
		e.Int(int(m.Int32Value))
	}
	if m.Uint32Value != 0 {
		e.FieldStart("Uint32Value")
		e.UInt(uint(m.Uint32Value))
	}
	if m.Sint32Value != 0 {
		e.FieldStart("Sint32Value")
		e.Int(int(m.Sint32Value))
	}
	if m.Fixed32Value != 0 {
		e.FieldStart("Fixed32Value")
		e.UInt(uint(m.Fixed32Value))
	}
	if m.Sfixed32Value != 0 {
		e.FieldStart("Sfixed32Value")
		e.Int(int(m.Sfixed32Value))
	}
	if m.Status != 0 {
		e.FieldStart("Status")
		e.Int(int(m.Status))
	}
	if m.BoolValue {
		e.FieldStart("BoolValue")
		e.Bool(true)
	}
	e.ObjEnd()
}

func encodeChildObject(e *jx.Encoder, m *baohulu.Child) {
	e.ObjStart()
	if m.ChildName != "" {
		e.FieldStart("ChildName")
		e.Str(m.ChildName)
	}
	if m.ChildID != 0 {
		e.FieldStart("childid")
		e.Int(int(m.ChildID))
	}
	e.ObjEnd()
}

func encodeMapInt32(e *jx.Encoder, m map[int32]int32) {
	e.ObjStart()
	for k, v := range m {
		fieldInt32(e, k)
		e.Int(int(v))
	}
	e.ObjEnd()
}

func encodeMapInt64(e *jx.Encoder, m map[int64]int32) {
	e.ObjStart()
	for k, v := range m {
		fieldInt64(e, k)
		e.Int(int(v))
	}
	e.ObjEnd()
}

func encodeMapUint32(e *jx.Encoder, m map[uint32]int32) {
	e.ObjStart()
	for k, v := range m {
		fieldUint32(e, k)
		e.Int(int(v))
	}
	e.ObjEnd()
}

func encodeMapUint64(e *jx.Encoder, m map[uint64]int32) {
	e.ObjStart()
	for k, v := range m {
		fieldUint64(e, k)
		e.Int(int(v))
	}
	e.ObjEnd()
}

func rawInt64(e *jx.Encoder, v int64) {
	var buf [24]byte
	e.Raw(strconv.AppendInt(buf[:0], v, 10))
}

func rawUint64(e *jx.Encoder, v uint64) {
	var buf [24]byte
	e.Raw(strconv.AppendUint(buf[:0], v, 10))
}

func fieldInt32(e *jx.Encoder, v int32) {
	var buf [16]byte
	b := strconv.AppendInt(buf[:0], int64(v), 10)
	e.FieldStart(unsafeString(b))
}

func fieldInt64(e *jx.Encoder, v int64) {
	var buf [24]byte
	b := strconv.AppendInt(buf[:0], v, 10)
	e.FieldStart(unsafeString(b))
}

func fieldUint32(e *jx.Encoder, v uint32) {
	var buf [16]byte
	b := strconv.AppendUint(buf[:0], uint64(v), 10)
	e.FieldStart(unsafeString(b))
}

func fieldUint64(e *jx.Encoder, v uint64) {
	var buf [24]byte
	b := strconv.AppendUint(buf[:0], v, 10)
	e.FieldStart(unsafeString(b))
}
