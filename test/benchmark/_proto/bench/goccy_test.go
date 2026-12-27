package bench

import (
	"testing"

	goccyjson "github.com/goccy/go-json"
	bhl "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/baohulu"
	"github.com/ahfuzhang/BaoHuLu/test/benchmark/internal/benchdata"
)

const reversedJSON = `{"BoolValue":true,"Status":1,"Sfixed32Value":-3,"Fixed32Value":5,"Sint32Value":-1,"Uint32Value":3,"Int32Value":1,"FloatValue":1.5,"Sfixed64Value":-4,"Fixed64Value":6,"Sint64Value":-2,"Uint64Value":4,"Int64Value":2,"DoubleValue":1.5}`

// Head-to-head in one binary: goccy/go-json vs fastjson (current runtime) vs jsonscan prototype.
func BenchmarkHeadToHead(b *testing.B) {
	inputs := []struct{ name, src string }{
		{"Canonical", string(benchdata.ValueTypesJSON())},
		{"FieldNumOrder", variants["FieldNumOrder"]},
		{"HalfMissing", variants["HalfMissing"]},
		{"Pretty", variants["Pretty"]},
		{"BigNumbers", variants["BigNumbers"]},
		{"Reversed", reversedJSON},
	}
	for _, in := range inputs {
		data := []byte(in.src)
		b.Run(in.name+"/goccy", func(b *testing.B) {
			b.SetBytes(int64(len(data)))
			b.ReportAllocs()
			var dst bhl.ValueTypes
			for i := 0; i < b.N; i++ {
				dst = bhl.ValueTypes{}
				if err := goccyjson.Unmarshal(data, &dst); err != nil {
					b.Fatal(err)
				}
			}
			sink = int(dst.Int32Value)
		})
		b.Run(in.name+"/fastjson", func(b *testing.B) {
			b.SetBytes(int64(len(data)))
			b.ReportAllocs()
			var r bhl.ReadonlyValueTypes
			for i := 0; i < b.N; i++ {
				if err := r.FromJSON(data); err != nil {
					b.Fatal(err)
				}
				r.Reset()
			}
		})
		b.Run(in.name+"/jsonscan", func(b *testing.B) {
			b.SetBytes(int64(len(data)))
			b.ReportAllocs()
			var r ReadonlyValueTypes
			for i := 0; i < b.N; i++ {
				if err := r.FromJSON(data); err != nil {
					b.Fatal(err)
				}
				r.Reset()
			}
		})
	}
}

// goccy must decode every input to the same values as the prototype.
func TestGoccyAgrees(t *testing.T) {
	for name, src := range map[string]string{"canon": string(benchdata.ValueTypesJSON()), "rev": reversedJSON, "fn": variants["FieldNumOrder"], "big": variants["BigNumbers"], "pretty": variants["Pretty"]} {
		var w bhl.ValueTypes
		if err := goccyjson.Unmarshal([]byte(src), &w); err != nil {
			t.Fatal(name, err)
		}
		var g ReadonlyValueTypes
		if err := g.FromJSON([]byte(src)); err != nil {
			t.Fatal(name, err)
		}
		if w.DoubleValue != g.DoubleValue || w.Int64Value != g.Int64Value || w.Uint64Value != g.Uint64Value || w.Sint64Value != g.Sint64Value ||
			w.Fixed64Value != g.Fixed64Value || w.Sfixed64Value != g.Sfixed64Value || w.FloatValue != g.FloatValue || w.Int32Value != g.Int32Value ||
			w.Uint32Value != g.Uint32Value || w.Sint32Value != g.Sint32Value || w.Fixed32Value != g.Fixed32Value || w.Sfixed32Value != g.Sfixed32Value ||
			w.Status != g.Status || w.BoolValue != g.BoolValue {
			t.Fatalf("%s: goccy %+v vs jsonscan %+v", name, w, g)
		}
	}
}
