package jxbench

// go-faster/jx benchmark. jx does not provide reflection-based struct
// marshaling, so the schema-specific codec lives in internal/jxcodec.

import (
	"testing"

	"github.com/ahfuzhang/BaoHuLu/test/benchmark/internal/benchdata"
	"github.com/ahfuzhang/BaoHuLu/test/benchmark/internal/benchutil"
	"github.com/ahfuzhang/BaoHuLu/test/benchmark/internal/jxcodec"
	"github.com/go-faster/jx"
)

var (
	benchSink    []byte
	benchSinkInt int
)

func BenchmarkAllTypes_JSONEncode(b *testing.B) {
	src := benchdata.NewAllTypes()
	var e jx.Encoder
	e.Reset()
	jxcodec.EncodeAllTypes(&e, &src)
	b.SetBytes(int64(len(benchdata.AllTypesJSON())))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		e.Reset()
		jxcodec.EncodeAllTypes(&e, &src)
		benchSink = e.Bytes()
	}
}

func BenchmarkValueTypes_JSONEncode(b *testing.B) {
	src := benchdata.NewValueTypes()
	var e jx.Encoder
	e.Reset()
	jxcodec.EncodeValueTypes(&e, &src)
	b.SetBytes(int64(len(benchdata.ValueTypesJSON())))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		e.Reset()
		jxcodec.EncodeValueTypes(&e, &src)
		benchSink = e.Bytes()
	}
}

func BenchmarkAllTypes_JSONDecode(b *testing.B) {
	data := benchdata.AllTypesJSON()
	state := jxcodec.NewAllTypes()
	d := jx.DecodeBytes(data)
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		d.ResetBytes(data)
		if err := state.Decode(d); err != nil {
			b.Fatal(err)
		}
	}
	benchSinkInt = int(state.V.Int32Value)
}

func BenchmarkValueTypes_JSONDecode(b *testing.B) {
	data := benchdata.ValueTypesJSON()
	state := jxcodec.NewValueTypes()
	d := jx.DecodeBytes(data)
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		d.ResetBytes(data)
		if err := state.Decode(d); err != nil {
			b.Fatal(err)
		}
	}
	benchSinkInt = int(state.V.Int32Value)
}

func TestJSONRoundTrip(t *testing.T) {
	var e jx.Encoder
	src := benchdata.NewAllTypes()
	jxcodec.EncodeAllTypes(&e, &src)
	if err := benchutil.EqualJSON(e.Bytes(), benchdata.AllTypesJSON()); err != nil {
		t.Fatalf("AllTypes encode differs from canonical JSON: %v", err)
	}

	state := jxcodec.NewAllTypes()
	d := jx.DecodeBytes(benchdata.AllTypesJSON())
	if err := state.Decode(d); err != nil {
		t.Fatal(err)
	}
	if err := benchutil.EqualJSON(state.V.ToJSON(nil), benchdata.AllTypesJSON()); err != nil {
		t.Fatalf("AllTypes decode roundtrip differs: %v", err)
	}

	e.Reset()
	values := benchdata.NewValueTypes()
	jxcodec.EncodeValueTypes(&e, &values)
	if err := benchutil.EqualJSON(e.Bytes(), benchdata.ValueTypesJSON()); err != nil {
		t.Fatalf("ValueTypes encode differs from canonical JSON: %v", err)
	}
	valuesState := jxcodec.NewValueTypes()
	d.ResetBytes(benchdata.ValueTypesJSON())
	if err := valuesState.Decode(d); err != nil {
		t.Fatal(err)
	}
	if err := benchutil.EqualJSON(valuesState.V.ToJSON(nil), benchdata.ValueTypesJSON()); err != nil {
		t.Fatalf("ValueTypes decode roundtrip differs: %v", err)
	}
}
