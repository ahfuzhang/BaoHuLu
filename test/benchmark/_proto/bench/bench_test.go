package bench

import (
	"math"
	"strings"
	"testing"

	bhl "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/baohulu"
	"github.com/ahfuzhang/BaoHuLu/test/benchmark/internal/benchdata"
)

var sink int

func want(t *testing.T) bhl.ReadonlyValueTypes {
	var r bhl.ReadonlyValueTypes
	if err := r.FromJSON(benchdata.ValueTypesJSON()); err != nil {
		t.Fatal(err)
	}
	return r
}

func same(t *testing.T, w bhl.ReadonlyValueTypes, g *ReadonlyValueTypes) {
	t.Helper()
	ok := w.DoubleValue == g.DoubleValue && w.Int64Value == g.Int64Value && w.Uint64Value == g.Uint64Value &&
		w.Sint64Value == g.Sint64Value && w.Fixed64Value == g.Fixed64Value && w.Sfixed64Value == g.Sfixed64Value &&
		w.FloatValue == g.FloatValue && w.Int32Value == g.Int32Value && w.Uint32Value == g.Uint32Value &&
		w.Sint32Value == g.Sint32Value && w.Fixed32Value == g.Fixed32Value && w.Sfixed32Value == g.Sfixed32Value &&
		w.Status == g.Status && w.BoolValue == g.BoolValue
	if !ok {
		t.Fatalf("mismatch:\nwant %+v\ngot  %+v", w, *g)
	}
}

func TestSameAsFastjson(t *testing.T) {
	w := want(t)
	var g ReadonlyValueTypes
	if err := g.FromJSON(benchdata.ValueTypesJSON()); err != nil {
		t.Fatal(err)
	}
	same(t, w, &g)
	var g2 ReadonlyValueTypes
	if err := g2.FromJSONSwitch(benchdata.ValueTypesJSON()); err != nil {
		t.Fatal(err)
	}
	same(t, w, &g2)
}

func TestShuffledAndWhitespace(t *testing.T) {
	src := ` { "BoolValue" : true , "Status":1,"unknown":{"a":[1,2,{"b":"x\"y"}]},"Sfixed32Value":-3,
	 "DoubleValue": 1.5e0, "FloatValue":"1.5", "Int64Value":"2", "Uint64Value":4, "Sint64Value":-2,
	 "Fixed64Value":6,"Sfixed64Value":-4,"Int32Value":1,"Uint32Value":3,"Sint32Value":-1,"Fixed32Value":5, "x":null } `
	w := want(t)
	var g ReadonlyValueTypes
	if err := g.FromJSON([]byte(src)); err != nil {
		t.Fatal(err)
	}
	same(t, w, &g)
}

func TestValues(t *testing.T) {
	cases := []struct {
		src string
		chk func(r *ReadonlyValueTypes) bool
	}{
		{`{"Int64Value":-9223372036854775808}`, func(r *ReadonlyValueTypes) bool { return r.Int64Value == math.MinInt64 }},
		{`{"Int64Value":9223372036854775807}`, func(r *ReadonlyValueTypes) bool { return r.Int64Value == math.MaxInt64 }},
		{`{"Uint64Value":18446744073709551615}`, func(r *ReadonlyValueTypes) bool { return r.Uint64Value == math.MaxUint64 }},
		{`{"DoubleValue":0.1}`, func(r *ReadonlyValueTypes) bool { return r.DoubleValue == 0.1 }},
		{`{"DoubleValue":-123.456}`, func(r *ReadonlyValueTypes) bool { return r.DoubleValue == -123.456 }},
		{`{"DoubleValue":1e300}`, func(r *ReadonlyValueTypes) bool { return r.DoubleValue == 1e300 }},
		{`{"DoubleValue":3.141592653589793}`, func(r *ReadonlyValueTypes) bool { return r.DoubleValue == 3.141592653589793 }},
		{`{"DoubleValue":"NaN"}`, func(r *ReadonlyValueTypes) bool { return math.IsNaN(r.DoubleValue) }},
		{`{"DoubleValue":null,"BoolValue":null}`, func(r *ReadonlyValueTypes) bool { return r.DoubleValue == 0 && !r.BoolValue }},
		{`{"BoolValue":false}`, func(r *ReadonlyValueTypes) bool { return !r.BoolValue }},
		{`{}`, func(r *ReadonlyValueTypes) bool { return true }},
	}
	for _, c := range cases {
		var g ReadonlyValueTypes
		if err := g.FromJSON([]byte(c.src)); err != nil || !c.chk(&g) {
			t.Fatalf("%s: err=%v got=%+v", c.src, err, g)
		}
	}
	bad := []string{`{"Int32Value":2147483648}`, `{"Int64Value":1.5}`, `{"Int32Value":1,}`, `{"Int32Value":1 "Status":1}`,
		`{"Int32Value"1}`, `{"BoolValue":tru}`, `{"Int32Value":1`, `{"a":[1}`, `[1]`, `{"Uint32Value":-1}`, `{} x`}
	for _, s := range bad {
		var g ReadonlyValueTypes
		if err := g.FromJSON([]byte(s)); err == nil {
			t.Fatalf("%s: expected error, got %+v", s, g)
		}
	}
	_ = strings.Repeat
}

func BenchmarkFastjsonCurrent(b *testing.B) {
	data := benchdata.ValueTypesJSON()
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	var r bhl.ReadonlyValueTypes
	for i := 0; i < b.N; i++ {
		if err := r.FromJSON(data); err != nil {
			b.Fatal(err)
		}
		sink = int(r.Int32Value)
		r.Reset()
	}
}

func BenchmarkScanPredicted(b *testing.B) {
	data := benchdata.ValueTypesJSON()
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	var r ReadonlyValueTypes
	for i := 0; i < b.N; i++ {
		if err := r.FromJSON(data); err != nil {
			b.Fatal(err)
		}
		sink = int(r.Int32Value)
		r.Reset()
	}
}

func BenchmarkScanSwitch(b *testing.B) {
	data := benchdata.ValueTypesJSON()
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	var r ReadonlyValueTypes
	for i := 0; i < b.N; i++ {
		if err := r.FromJSONSwitch(data); err != nil {
			b.Fatal(err)
		}
		sink = int(r.Int32Value)
		r.Reset()
	}
}

// Same 14 members, reverse order: every prediction misses (worst case for variant P).
func BenchmarkScanPredictedReversed(b *testing.B) {
	data := []byte(`{"BoolValue":true,"Status":1,"Sfixed32Value":-3,"Fixed32Value":5,"Sint32Value":-1,"Uint32Value":3,"Int32Value":1,"FloatValue":1.5,"Sfixed64Value":-4,"Fixed64Value":6,"Sint64Value":-2,"Uint64Value":4,"Int64Value":2,"DoubleValue":1.5}`)
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	var r ReadonlyValueTypes
	for i := 0; i < b.N; i++ {
		if err := r.FromJSON(data); err != nil {
			b.Fatal(err)
		}
		sink = int(r.Int32Value)
		r.Reset()
	}
}

var variants = map[string]string{
	// field-number order (what protojson / other proto3 encoders emit)
	"FieldNumOrder": `{"DoubleValue":1.5,"FloatValue":1.5,"Int32Value":1,"Int64Value":2,"Uint32Value":3,"Uint64Value":4,"Sint32Value":-1,"Sint64Value":-2,"Fixed32Value":5,"Fixed64Value":6,"Sfixed32Value":-3,"Sfixed64Value":-4,"BoolValue":true,"Status":1}`,
	// every other field omitted (omitempty / zero values)
	"HalfMissing": `{"DoubleValue":1.5,"Uint64Value":4,"Fixed64Value":6,"FloatValue":1.5,"Uint32Value":3,"Fixed32Value":5,"Status":1}`,
	// pretty-printed
	"Pretty": "{\n  \"DoubleValue\": 1.5,\n  \"Int64Value\": 2,\n  \"Uint64Value\": 4,\n  \"Sint64Value\": -2,\n  \"Fixed64Value\": 6,\n  \"Sfixed64Value\": -4,\n  \"FloatValue\": 1.5,\n  \"Int32Value\": 1,\n  \"Uint32Value\": 3,\n  \"Sint32Value\": -1,\n  \"Fixed32Value\": 5,\n  \"Sfixed32Value\": -3,\n  \"Status\": 1,\n  \"BoolValue\": true\n}",
	// realistic magnitudes
	"BigNumbers": `{"DoubleValue":12345.6789,"Int64Value":1234567890123,"Uint64Value":9876543210987,"Sint64Value":-1234567890123,"Fixed64Value":1234567890123456789,"Sfixed64Value":-123456789012345678,"FloatValue":3.25,"Int32Value":123456789,"Uint32Value":4000000000,"Sint32Value":-123456789,"Fixed32Value":3000000000,"Sfixed32Value":-2000000000,"Status":2,"BoolValue":true}`,
}

func BenchmarkVariants(b *testing.B) {
	for _, name := range []string{"FieldNumOrder", "HalfMissing", "Pretty", "BigNumbers"} {
		data := []byte(variants[name])
		b.Run(name+"/fastjson", func(b *testing.B) {
			b.SetBytes(int64(len(data)))
			var r bhl.ReadonlyValueTypes
			for i := 0; i < b.N; i++ {
				if err := r.FromJSON(data); err != nil {
					b.Fatal(err)
				}
				r.Reset()
			}
		})
		b.Run(name+"/predicted", func(b *testing.B) {
			b.SetBytes(int64(len(data)))
			var r ReadonlyValueTypes
			for i := 0; i < b.N; i++ {
				if err := r.FromJSON(data); err != nil {
					b.Fatal(err)
				}
				r.Reset()
			}
		})
		b.Run(name+"/switch", func(b *testing.B) {
			b.SetBytes(int64(len(data)))
			var r ReadonlyValueTypes
			for i := 0; i < b.N; i++ {
				if err := r.FromJSONSwitch(data); err != nil {
					b.Fatal(err)
				}
				r.Reset()
			}
		})
	}
}

func TestVariantsAgree(t *testing.T) {
	for name, src := range variants {
		var w bhl.ReadonlyValueTypes
		if err := w.FromJSON([]byte(src)); err != nil {
			t.Fatal(name, err)
		}
		var g, g2 ReadonlyValueTypes
		if err := g.FromJSON([]byte(src)); err != nil {
			t.Fatal(name, err)
		}
		if err := g2.FromJSONSwitch([]byte(src)); err != nil {
			t.Fatal(name, err)
		}
		same(t, w, &g)
		same(t, w, &g2)
	}
}
