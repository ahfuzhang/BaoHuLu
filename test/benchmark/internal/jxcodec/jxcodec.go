// Package jxcodec contains schema-specific encoders and decoders for the
// benchmark payloads using go-faster/jx. jx is a low-level JSON token codec
// without reflection-based struct marshaling, so this package plays the role
// that generated code plays for the other libraries.
//
// The decoder is written for throughput: it reuses maps, slices, message
// storage, and a byte arena across calls. The arena is sized before timing so
// that unsafe.String views into it remain valid for the duration of a decode.
package jxcodec

import (
	"strconv"
	"unsafe"

	baohulu "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/baohulu"
	"github.com/go-faster/jx"
)

const (
	maxMapEntries = 256
	maxSlices     = 256
	initialArena  = 256 * 1024
)

// ValueTypes is a reusable jx codec state for ValueTypes.
type ValueTypes struct {
	V baohulu.ValueTypes
}

// AllTypes is a reusable jx codec state for AllTypes. The exported V field is
// populated by Decode and consumed by EncodeAllTypes.
type AllTypes struct {
	V baohulu.AllTypes

	next         *AllTypes
	children     []*AllTypes
	childrenUsed int
	values       []baohulu.ValueTypes
	valuesUsed   int
	arena        []byte
}

// NewValueTypes returns a reusable ValueTypes codec state.
func NewValueTypes() *ValueTypes { return &ValueTypes{} }

// NewAllTypes returns a reusable AllTypes codec state with all backing storage
// preallocated.
func NewAllTypes() *AllTypes {
	a := &AllTypes{
		V: baohulu.AllTypes{
			Scores:   make(map[string]int32, maxMapEntries),
			M1:       make(map[int32]int32, maxMapEntries),
			M2:       make(map[int64]int32, maxMapEntries),
			M3:       make(map[uint32]int32, maxMapEntries),
			M4:       make(map[uint64]int32, maxMapEntries),
			M5:       make(map[int32]int32, maxMapEntries),
			M6:       make(map[int64]int32, maxMapEntries),
			M7:       make(map[uint32]int32, maxMapEntries),
			M8:       make(map[uint64]int32, maxMapEntries),
			M9:       make(map[int32]int32, maxMapEntries),
			M10:      make(map[int64]int32, maxMapEntries),
			Values:   make(map[string]*baohulu.ValueTypes, maxMapEntries),
			Children: make(map[uint64]*baohulu.AllTypes, 4),
			M13:      make(map[string][]byte, maxMapEntries),
			M14:      make(map[string]baohulu.Status, maxMapEntries),
			Numbers:  make([]int32, 0, maxSlices),
			Tags:     make([]string, 0, maxSlices),
		},
		values:   make([]baohulu.ValueTypes, 0, maxMapEntries),
		children: make([]*AllTypes, 0, 4),
		arena:    make([]byte, 0, initialArena),
	}
	a.next = newAllTypesBase()
	for i := 0; i < 4; i++ {
		a.children = append(a.children, newAllTypesBase())
	}
	return a
}

func newAllTypesBase() *AllTypes {
	return &AllTypes{
		V: baohulu.AllTypes{
			Scores:   make(map[string]int32, maxMapEntries),
			M1:       make(map[int32]int32, maxMapEntries),
			M2:       make(map[int64]int32, maxMapEntries),
			M3:       make(map[uint32]int32, maxMapEntries),
			M4:       make(map[uint64]int32, maxMapEntries),
			M5:       make(map[int32]int32, maxMapEntries),
			M6:       make(map[int64]int32, maxMapEntries),
			M7:       make(map[uint32]int32, maxMapEntries),
			M8:       make(map[uint64]int32, maxMapEntries),
			M9:       make(map[int32]int32, maxMapEntries),
			M10:      make(map[int64]int32, maxMapEntries),
			Values:   make(map[string]*baohulu.ValueTypes, maxMapEntries),
			Children: make(map[uint64]*baohulu.AllTypes, 4),
			M13:      make(map[string][]byte, maxMapEntries),
			M14:      make(map[string]baohulu.Status, maxMapEntries),
			Numbers:  make([]int32, 0, maxSlices),
			Tags:     make([]string, 0, maxSlices),
		},
		values: make([]baohulu.ValueTypes, 0, maxMapEntries),
		arena:  make([]byte, 0, initialArena),
	}
}

// Reset clears the reusable state while preserving backing storage.
func (a *AllTypes) Reset() {
	clear(a.V.Scores)
	clear(a.V.M1)
	clear(a.V.M2)
	clear(a.V.M3)
	clear(a.V.M4)
	clear(a.V.M5)
	clear(a.V.M6)
	clear(a.V.M7)
	clear(a.V.M8)
	clear(a.V.M9)
	clear(a.V.M10)
	clear(a.V.Values)
	a.V.Next = nil
	clear(a.V.Children)
	clear(a.V.M13)
	clear(a.V.M14)
	a.V.StringValue = ""
	a.V.BytesValue = a.V.BytesValue[:0]
	a.V.Child = baohulu.Child{}
	a.V.Numbers = a.V.Numbers[:0]
	a.V.Tags = a.V.Tags[:0]
	a.V.DoubleValue = 0
	a.V.Int64Value = 0
	a.V.Uint64Value = 0
	a.V.Sint64Value = 0
	a.V.Fixed64Value = 0
	a.V.Sfixed64Value = 0
	a.V.FloatValue = 0
	a.V.Int32Value = 0
	a.V.Uint32Value = 0
	a.V.Sint32Value = 0
	a.V.Fixed32Value = 0
	a.V.Sfixed32Value = 0
	a.V.Status = 0
	a.V.BigTag = 0
	a.V.BoolValue = false

	a.valuesUsed = 0
	a.childrenUsed = 0
	a.arena = a.arena[:0]
	if a.next != nil {
		a.next.resetBase()
	}
}

func (a *AllTypes) resetBase() {
	clear(a.V.Scores)
	clear(a.V.M1)
	clear(a.V.M2)
	clear(a.V.M3)
	clear(a.V.M4)
	clear(a.V.M5)
	clear(a.V.M6)
	clear(a.V.M7)
	clear(a.V.M8)
	clear(a.V.M9)
	clear(a.V.M10)
	clear(a.V.Values)
	a.V.Next = nil
	clear(a.V.Children)
	clear(a.V.M13)
	clear(a.V.M14)
	a.V.StringValue = ""
	a.V.BytesValue = a.V.BytesValue[:0]
	a.V.Child = baohulu.Child{}
	a.V.Numbers = a.V.Numbers[:0]
	a.V.Tags = a.V.Tags[:0]
	a.V.DoubleValue = 0
	a.V.Int64Value = 0
	a.V.Uint64Value = 0
	a.V.Sint64Value = 0
	a.V.Fixed64Value = 0
	a.V.Sfixed64Value = 0
	a.V.FloatValue = 0
	a.V.Int32Value = 0
	a.V.Uint32Value = 0
	a.V.Sint32Value = 0
	a.V.Fixed32Value = 0
	a.V.Sfixed32Value = 0
	a.V.Status = 0
	a.V.BigTag = 0
	a.V.BoolValue = false
	a.valuesUsed = 0
	a.childrenUsed = 0
	a.arena = a.arena[:0]
}

// Decode resets the state and decodes one AllTypes JSON object.
func (a *AllTypes) Decode(d *jx.Decoder) error {
	a.Reset()
	return a.decodeObject(d)
}

func (a *AllTypes) decodeObject(d *jx.Decoder) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		switch unsafeString(key) {
		case "Scores":
			return decodeMapStringInt32(d, a.V.Scores)
		case "m1":
			return decodeMapInt32Int32(d, a.V.M1)
		case "m2":
			return decodeMapInt64Int32(d, a.V.M2)
		case "m3":
			return decodeMapUint32Int32(d, a.V.M3)
		case "m4":
			return decodeMapUint64Int32(d, a.V.M4)
		case "m5":
			return decodeMapInt32Int32(d, a.V.M5)
		case "m6":
			return decodeMapInt64Int32(d, a.V.M6)
		case "m7":
			return decodeMapUint32Int32(d, a.V.M7)
		case "m8":
			return decodeMapUint64Int32(d, a.V.M8)
		case "m9":
			return decodeMapInt32Int32(d, a.V.M9)
		case "m10":
			return decodeMapInt64Int32(d, a.V.M10)
		case "values":
			return a.decodeValues(d)
		case "next":
			a.next.resetBase()
			if err := a.next.decodeObject(d); err != nil {
				return err
			}
			a.V.Next = &a.next.V
			return nil
		case "children":
			return a.decodeChildren(d)
		case "m13":
			return decodeMapStringBytes(d, a.V.M13, &a.arena)
		case "m14":
			return decodeMapStringStatus(d, a.V.M14)
		case "StringValue":
			s, err := decodeString(d, &a.arena)
			if err != nil {
				return err
			}
			a.V.StringValue = s
			return nil
		case "BytesValue":
			b, err := decodeBase64(d, &a.arena)
			if err != nil {
				return err
			}
			a.V.BytesValue = b
			return nil
		case "Child":
			return decodeChild(d, &a.V.Child, &a.arena)
		case "Numbers":
			return d.Arr(func(d *jx.Decoder) error {
				v, err := d.Int32()
				if err != nil {
					return err
				}
				a.V.Numbers = append(a.V.Numbers, v)
				return nil
			})
		case "Tags":
			return d.Arr(func(d *jx.Decoder) error {
				s, err := decodeString(d, &a.arena)
				if err != nil {
					return err
				}
				a.V.Tags = append(a.V.Tags, s)
				return nil
			})
		case "DoubleValue":
			v, err := d.Float64()
			if err != nil {
				return err
			}
			a.V.DoubleValue = v
			return nil
		case "Int64Value":
			v, err := d.Int64()
			if err != nil {
				return err
			}
			a.V.Int64Value = v
			return nil
		case "Uint64Value":
			v, err := d.UInt64()
			if err != nil {
				return err
			}
			a.V.Uint64Value = v
			return nil
		case "Sint64Value":
			v, err := d.Int64()
			if err != nil {
				return err
			}
			a.V.Sint64Value = v
			return nil
		case "Fixed64Value":
			v, err := d.UInt64()
			if err != nil {
				return err
			}
			a.V.Fixed64Value = v
			return nil
		case "Sfixed64Value":
			v, err := d.Int64()
			if err != nil {
				return err
			}
			a.V.Sfixed64Value = v
			return nil
		case "FloatValue":
			v, err := d.Float32()
			if err != nil {
				return err
			}
			a.V.FloatValue = v
			return nil
		case "Int32Value":
			v, err := d.Int32()
			if err != nil {
				return err
			}
			a.V.Int32Value = v
			return nil
		case "Uint32Value":
			v, err := d.UInt32()
			if err != nil {
				return err
			}
			a.V.Uint32Value = v
			return nil
		case "Sint32Value":
			v, err := d.Int32()
			if err != nil {
				return err
			}
			a.V.Sint32Value = v
			return nil
		case "Fixed32Value":
			v, err := d.UInt32()
			if err != nil {
				return err
			}
			a.V.Fixed32Value = v
			return nil
		case "Sfixed32Value":
			v, err := d.Int32()
			if err != nil {
				return err
			}
			a.V.Sfixed32Value = v
			return nil
		case "Status":
			v, err := d.Int()
			if err != nil {
				return err
			}
			a.V.Status = baohulu.Status(v)
			return nil
		case "big_tag":
			v, err := d.Int32()
			if err != nil {
				return err
			}
			a.V.BigTag = v
			return nil
		case "BoolValue":
			v, err := d.Bool()
			if err != nil {
				return err
			}
			a.V.BoolValue = v
			return nil
		default:
			return d.Skip()
		}
	})
}

func (a *AllTypes) decodeValues(d *jx.Decoder) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		var v *baohulu.ValueTypes
		if a.valuesUsed < cap(a.values) {
			if a.valuesUsed == len(a.values) {
				a.values = append(a.values, baohulu.ValueTypes{})
			}
			v = &a.values[a.valuesUsed]
			*v = baohulu.ValueTypes{}
		} else {
			v = new(baohulu.ValueTypes)
		}
		a.valuesUsed++
		if err := decodeValueTypesObject(d, v); err != nil {
			return err
		}
		a.V.Values[unsafeString(key)] = v
		return nil
	})
}

func (a *AllTypes) decodeChildren(d *jx.Decoder) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		k, err := parseUint64(key)
		if err != nil {
			return err
		}
		var child *AllTypes
		if a.childrenUsed < len(a.children) {
			child = a.children[a.childrenUsed]
		} else {
			child = newAllTypesBase()
			a.children = append(a.children, child)
		}
		a.childrenUsed++
		child.resetBase()
		if err := child.decodeObject(d); err != nil {
			return err
		}
		a.V.Children[k] = &child.V
		return nil
	})
}

// Decode resets the state and decodes one ValueTypes JSON object.
func (m *ValueTypes) Decode(d *jx.Decoder) error {
	m.V = baohulu.ValueTypes{}
	return decodeValueTypesObject(d, &m.V)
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

func decodeChild(d *jx.Decoder, v *baohulu.Child, arena *[]byte) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		switch unsafeString(key) {
		case "ChildName":
			s, err := decodeString(d, arena)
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

func decodeMapStringInt32(d *jx.Decoder, m map[string]int32) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		v, err := d.Int32()
		if err != nil {
			return err
		}
		m[unsafeString(key)] = v
		return nil
	})
}

func decodeMapInt32Int32(d *jx.Decoder, m map[int32]int32) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		k, err := parseInt32(key)
		if err != nil {
			return err
		}
		v, err := d.Int32()
		if err != nil {
			return err
		}
		m[k] = v
		return nil
	})
}

func decodeMapInt64Int32(d *jx.Decoder, m map[int64]int32) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		k, err := parseInt64(key)
		if err != nil {
			return err
		}
		v, err := d.Int32()
		if err != nil {
			return err
		}
		m[k] = v
		return nil
	})
}

func decodeMapUint32Int32(d *jx.Decoder, m map[uint32]int32) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		k, err := parseUint32(key)
		if err != nil {
			return err
		}
		v, err := d.Int32()
		if err != nil {
			return err
		}
		m[k] = v
		return nil
	})
}

func decodeMapUint64Int32(d *jx.Decoder, m map[uint64]int32) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		k, err := parseUint64(key)
		if err != nil {
			return err
		}
		v, err := d.Int32()
		if err != nil {
			return err
		}
		m[k] = v
		return nil
	})
}

func decodeMapStringStatus(d *jx.Decoder, m map[string]baohulu.Status) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		v, err := d.Int()
		if err != nil {
			return err
		}
		m[unsafeString(key)] = baohulu.Status(v)
		return nil
	})
}

func decodeMapStringBytes(d *jx.Decoder, m map[string][]byte, arena *[]byte) error {
	return d.ObjBytes(func(d *jx.Decoder, key []byte) error {
		b, err := decodeBase64(d, arena)
		if err != nil {
			return err
		}
		m[unsafeString(key)] = b
		return nil
	})
}

func decodeString(d *jx.Decoder, arena *[]byte) (string, error) {
	start := len(*arena)
	var err error
	*arena, err = d.StrAppend(*arena)
	if err != nil {
		return "", err
	}
	b := (*arena)[start:]
	return unsafe.String(unsafe.SliceData(b), len(b)), nil
}

func decodeBase64(d *jx.Decoder, arena *[]byte) ([]byte, error) {
	start := len(*arena)
	var err error
	*arena, err = d.Base64Append(*arena)
	if err != nil {
		return nil, err
	}
	return (*arena)[start:], nil
}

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
