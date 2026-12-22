package benchdata

import (
	bhl "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/baohulu"
	gogo "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/gogo"
)

// NewGogoValueTypes returns the gogo/protobuf representation of NewValueTypes.
func NewGogoValueTypes() *gogo.ValueTypes {
	v := NewValueTypes()
	return &gogo.ValueTypes{
		DoubleValue:   v.DoubleValue,
		FloatValue:    v.FloatValue,
		Int32Value:    v.Int32Value,
		Int64Value:    v.Int64Value,
		Uint32Value:   v.Uint32Value,
		Uint64Value:   v.Uint64Value,
		Sint32Value:   v.Sint32Value,
		Sint64Value:   v.Sint64Value,
		Fixed32Value:  v.Fixed32Value,
		Fixed64Value:  v.Fixed64Value,
		Sfixed32Value: v.Sfixed32Value,
		Sfixed64Value: v.Sfixed64Value,
		BoolValue:     v.BoolValue,
		Status:        gogo.Status(v.Status),
	}
}

// NewGogoAllTypes returns the gogo/protobuf representation of NewAllTypes.
func NewGogoAllTypes() *gogo.AllTypes {
	w := NewAllTypes()
	return gogoAllTypesBase(w)
}

func gogoAllTypesBase(w bhl.AllTypes) *gogo.AllTypes {
	out := &gogo.AllTypes{
		DoubleValue:   w.DoubleValue,
		FloatValue:    w.FloatValue,
		Int32Value:    w.Int32Value,
		Int64Value:    w.Int64Value,
		Uint32Value:   w.Uint32Value,
		Uint64Value:   w.Uint64Value,
		Sint32Value:   w.Sint32Value,
		Sint64Value:   w.Sint64Value,
		Fixed32Value:  w.Fixed32Value,
		Fixed64Value:  w.Fixed64Value,
		Sfixed32Value: w.Sfixed32Value,
		Sfixed64Value: w.Sfixed64Value,
		BoolValue:     w.BoolValue,
		StringValue:   w.StringValue,
		BytesValue:    w.BytesValue,
		Status:        gogo.Status(w.Status),
		Child:         &gogo.Child{ChildId: w.Child.ChildID, ChildName: w.Child.ChildName},
		Numbers:       w.Numbers,
		Tags:          w.Tags,
		Scores:        w.Scores,
		M1:            w.M1,
		M2:            w.M2,
		M3:            w.M3,
		M4:            w.M4,
		M5:            w.M5,
		M6:            w.M6,
		M7:            w.M7,
		M8:            w.M8,
		M9:            w.M9,
		M10:           w.M10,
		Values:        make(map[string]*gogo.ValueTypes, len(w.Values)),
		Children:      make(map[uint64]*gogo.AllTypes, len(w.Children)),
		M13:           w.M13,
		M14:           make(map[string]gogo.Status, len(w.M14)),
		BigTag:        w.BigTag,
	}
	for k, v := range w.Values {
		out.Values[k] = &gogo.ValueTypes{
			DoubleValue:   v.DoubleValue,
			FloatValue:    v.FloatValue,
			Int32Value:    v.Int32Value,
			Int64Value:    v.Int64Value,
			Uint32Value:   v.Uint32Value,
			Uint64Value:   v.Uint64Value,
			Sint32Value:   v.Sint32Value,
			Sint64Value:   v.Sint64Value,
			Fixed32Value:  v.Fixed32Value,
			Fixed64Value:  v.Fixed64Value,
			Sfixed32Value: v.Sfixed32Value,
			Sfixed64Value: v.Sfixed64Value,
			BoolValue:     v.BoolValue,
			Status:        gogo.Status(v.Status),
		}
	}
	for k, v := range w.M14 {
		out.M14[k] = gogo.Status(v)
	}
	if w.Next != nil {
		out.Next = gogoAllTypesBase(*w.Next)
	}
	for k, v := range w.Children {
		if v != nil {
			out.Children[k] = gogoAllTypesBase(*v)
		}
	}
	return out
}
