package jxbench

// go-faster/jx benchmark. jx does not provide reflection-based struct
// marshaling, so the schema-specific codec lives in internal/jxcodec.

import (
	"testing"

	bhl "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/baohulu"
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

// Decode benchmarks follow the same pattern as the other third-party
// libraries: the target is an ordinary bhl.AllTypes / bhl.ValueTypes that is
// reset to its zero value before every decode, so maps, nested messages,
// strings and bytes are allocated by each decode. Only the jx.Decoder itself
// is reused, which matches the internal decoder pooling the other libraries do.

func BenchmarkAllTypes_JSONDecode(b *testing.B) {
	data := benchdata.AllTypesJSON()
	d := jx.DecodeBytes(data)
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	var dst bhl.AllTypes
	for i := 0; i < b.N; i++ {
		dst = bhl.AllTypes{}
		d.ResetBytes(data)
		if err := jxcodec.DecodeAllTypes(d, &dst); err != nil {
			b.Fatal(err)
		}
	}
	benchSinkInt = int(dst.Int32Value)
}

func BenchmarkValueTypes_JSONDecode(b *testing.B) {
	data := benchdata.ValueTypesJSON()
	d := jx.DecodeBytes(data)
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	var dst bhl.ValueTypes
	for i := 0; i < b.N; i++ {
		dst = bhl.ValueTypes{}
		d.ResetBytes(data)
		if err := jxcodec.DecodeValueTypes(d, &dst); err != nil {
			b.Fatal(err)
		}
	}
	benchSinkInt = int(dst.Int32Value)
}

func TestJSONRoundTrip(t *testing.T) {
	var e jx.Encoder
	src := benchdata.NewAllTypes()
	jxcodec.EncodeAllTypes(&e, &src)
	if err := benchutil.EqualJSON(e.Bytes(), benchdata.AllTypesJSON()); err != nil {
		t.Fatalf("AllTypes encode differs from canonical JSON: %v", err)
	}

	var all bhl.AllTypes
	d := jx.DecodeBytes(benchdata.AllTypesJSON())
	if err := jxcodec.DecodeAllTypes(d, &all); err != nil {
		t.Fatal(err)
	}
	if err := benchutil.EqualJSON(all.ToJSON(nil), benchdata.AllTypesJSON()); err != nil {
		t.Fatalf("AllTypes decode roundtrip differs: %v", err)
	}

	e.Reset()
	values := benchdata.NewValueTypes()
	jxcodec.EncodeValueTypes(&e, &values)
	if err := benchutil.EqualJSON(e.Bytes(), benchdata.ValueTypesJSON()); err != nil {
		t.Fatalf("ValueTypes encode differs from canonical JSON: %v", err)
	}
	var decodedValues bhl.ValueTypes
	d.ResetBytes(benchdata.ValueTypesJSON())
	if err := jxcodec.DecodeValueTypes(d, &decodedValues); err != nil {
		t.Fatal(err)
	}
	if err := benchutil.EqualJSON(decodedValues.ToJSON(nil), benchdata.ValueTypesJSON()); err != nil {
		t.Fatalf("ValueTypes decode roundtrip differs: %v", err)
	}
}
