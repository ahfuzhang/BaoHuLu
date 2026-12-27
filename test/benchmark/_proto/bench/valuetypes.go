// Package bench holds hand-written code in the exact shape the Go template would generate
// on top of the jsonscan prototype (one generic helper call per field, no per-type functions).
package bench

import (
	"unsafe"

	"github.com/ahfuzhang/BaoHuLu/test/benchmark/_proto/jsonscan"
	bhl "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/baohulu"
)

type ReadonlyValueTypes struct {
	rawBufferLen  int
	DoubleValue   float64
	Int64Value    int64
	Uint64Value   uint64
	Sint64Value   int64
	Fixed64Value  uint64
	Sfixed64Value int64
	FloatValue    float32
	Int32Value    int32
	Uint32Value   uint32
	Sint32Value   int32
	Fixed32Value  uint32
	Sfixed32Value int32
	Status        bhl.Status
	BoolValue     bool
}

func (r *ReadonlyValueTypes) Reset() { *r = ReadonlyValueTypes{} }

// ---- variant P: predicted key order (per-message name table) + int switch ----

var valueTypesKeys = jsonscan.NewKeys(
	bhl.NameOfValueTypesDoubleValue,
	bhl.NameOfValueTypesInt64Value,
	bhl.NameOfValueTypesUint64Value,
	bhl.NameOfValueTypesSint64Value,
	bhl.NameOfValueTypesFixed64Value,
	bhl.NameOfValueTypesSfixed64Value,
	bhl.NameOfValueTypesFloatValue,
	bhl.NameOfValueTypesInt32Value,
	bhl.NameOfValueTypesUint32Value,
	bhl.NameOfValueTypesSint32Value,
	bhl.NameOfValueTypesFixed32Value,
	bhl.NameOfValueTypesSfixed32Value,
	bhl.NameOfValueTypesStatus,
	bhl.NameOfValueTypesBoolValue,
)

func (r *ReadonlyValueTypes) fromJSON(d *jsonscan.Decoder) {
	var o jsonscan.Obj
	if !d.ObjStart(&o, valueTypesKeys) {
		return
	}
	for {
		switch d.Next(&o) {
		case -1:
			return
		case 0:
			jsonscan.FloatField(d, &r.DoubleValue)
		case 1:
			jsonscan.Int(d, &r.Int64Value)
		case 2:
			jsonscan.Uint(d, &r.Uint64Value)
		case 3:
			jsonscan.Int(d, &r.Sint64Value)
		case 4:
			jsonscan.Uint(d, &r.Fixed64Value)
		case 5:
			jsonscan.Int(d, &r.Sfixed64Value)
		case 6:
			jsonscan.FloatField(d, &r.FloatValue)
		case 7:
			jsonscan.Int(d, &r.Int32Value)
		case 8:
			jsonscan.Uint(d, &r.Uint32Value)
		case 9:
			jsonscan.Int(d, &r.Sint32Value)
		case 10:
			jsonscan.Uint(d, &r.Fixed32Value)
		case 11:
			jsonscan.Int(d, &r.Sfixed32Value)
		case 12:
			jsonscan.Int(d, &r.Status)
		case 13:
			jsonscan.Bool(d, &r.BoolValue)
		}
	}
}

func (r *ReadonlyValueTypes) FromJSON(src []byte) error {
	r.rawBufferLen = len(src)
	var d jsonscan.Decoder
	d.Reset(src)
	r.fromJSON(&d)
	return d.Done()
}

// ---- variant S: raw key + Go string switch (no name table) ----

func (r *ReadonlyValueTypes) fromJSONSwitch(d *jsonscan.Decoder) {
	var o jsonscan.Obj
	if !d.ObjStart(&o, nil) {
		return
	}
	for {
		k, ok := d.NextKey(&o)
		if !ok {
			return
		}
		switch unsafe.String(unsafe.SliceData(k), len(k)) {
		case bhl.NameOfValueTypesDoubleValue:
			jsonscan.FloatField(d, &r.DoubleValue)
		case bhl.NameOfValueTypesInt64Value:
			jsonscan.Int(d, &r.Int64Value)
		case bhl.NameOfValueTypesUint64Value:
			jsonscan.Uint(d, &r.Uint64Value)
		case bhl.NameOfValueTypesSint64Value:
			jsonscan.Int(d, &r.Sint64Value)
		case bhl.NameOfValueTypesFixed64Value:
			jsonscan.Uint(d, &r.Fixed64Value)
		case bhl.NameOfValueTypesSfixed64Value:
			jsonscan.Int(d, &r.Sfixed64Value)
		case bhl.NameOfValueTypesFloatValue:
			jsonscan.FloatField(d, &r.FloatValue)
		case bhl.NameOfValueTypesInt32Value:
			jsonscan.Int(d, &r.Int32Value)
		case bhl.NameOfValueTypesUint32Value:
			jsonscan.Uint(d, &r.Uint32Value)
		case bhl.NameOfValueTypesSint32Value:
			jsonscan.Int(d, &r.Sint32Value)
		case bhl.NameOfValueTypesFixed32Value:
			jsonscan.Uint(d, &r.Fixed32Value)
		case bhl.NameOfValueTypesSfixed32Value:
			jsonscan.Int(d, &r.Sfixed32Value)
		case bhl.NameOfValueTypesStatus:
			jsonscan.Int(d, &r.Status)
		case bhl.NameOfValueTypesBoolValue:
			jsonscan.Bool(d, &r.BoolValue)
		default:
			d.Skip()
		}
	}
}

func (r *ReadonlyValueTypes) FromJSONSwitch(src []byte) error {
	r.rawBufferLen = len(src)
	var d jsonscan.Decoder
	d.Reset(src)
	r.fromJSONSwitch(&d)
	return d.Done()
}
