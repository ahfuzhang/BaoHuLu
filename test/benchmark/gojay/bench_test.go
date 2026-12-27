package gojaybench

// francoispqt/gojay benchmark. gojay has no reflection-based struct mapping;
// types implement gojay's (Un)MarshalerJSONObject interfaces, which for the
// benchmark schema live in internal/gojaycodec (the role gojay's own code
// generator would play).

import (
	"testing"

	bhl "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/baohulu"
	"github.com/ahfuzhang/BaoHuLu/test/benchmark/internal/benchdata"
	"github.com/ahfuzhang/BaoHuLu/test/benchmark/internal/benchutil"
	"github.com/ahfuzhang/BaoHuLu/test/benchmark/internal/gojaycodec"
)

var (
	benchSink    []byte
	benchSinkInt int
)

// Encode benchmarks reuse one gojay.Encoder: EncodeObject flushes its buffer
// to the writer and keeps the capacity for the next call (the same buffer
// reuse jx and easyjson get). The allocating gojay.MarshalJSONObject is in
// the appendix.

func BenchmarkAllTypes_JSONEncode(b *testing.B) {
	src := benchdata.NewAllTypes()
	var w gojaycodec.Writer
	enc := gojaycodec.NewEncoder(&w)
	if err := gojaycodec.EncodeAllTypes(enc, &src); err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(benchdata.AllTypesJSON())))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if err := gojaycodec.EncodeAllTypes(enc, &src); err != nil {
			b.Fatal(err)
		}
		benchSink = w.B
	}
}

func BenchmarkValueTypes_JSONEncode(b *testing.B) {
	src := benchdata.NewValueTypes()
	var w gojaycodec.Writer
	enc := gojaycodec.NewEncoder(&w)
	if err := gojaycodec.EncodeValueTypes(enc, &src); err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(benchdata.ValueTypesJSON())))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if err := gojaycodec.EncodeValueTypes(enc, &src); err != nil {
			b.Fatal(err)
		}
		benchSink = w.B
	}
}

// Decode benchmarks follow the other third-party libraries: the target is an
// ordinary bhl.AllTypes / bhl.ValueTypes reset to its zero value before every
// decode. gojay.UnmarshalJSONObject (the safe API) copies the input each call;
// the decoder itself comes from gojay's internal pool.

func BenchmarkAllTypes_JSONDecode(b *testing.B) {
	data := benchdata.AllTypesJSON()
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	var dst bhl.AllTypes
	for i := 0; i < b.N; i++ {
		dst = bhl.AllTypes{}
		if err := gojaycodec.DecodeAllTypes(data, &dst); err != nil {
			b.Fatal(err)
		}
	}
	benchSinkInt = int(dst.Int32Value)
}

func BenchmarkValueTypes_JSONDecode(b *testing.B) {
	data := benchdata.ValueTypesJSON()
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	var dst bhl.ValueTypes
	for i := 0; i < b.N; i++ {
		dst = bhl.ValueTypes{}
		if err := gojaycodec.DecodeValueTypes(data, &dst); err != nil {
			b.Fatal(err)
		}
	}
	benchSinkInt = int(dst.Int32Value)
}

// ── Appendix ─────────────────────────────────────────────────────────────────

func BenchmarkAllTypes_JSONEncodeAlloc(b *testing.B) {
	src := benchdata.NewAllTypes()
	b.SetBytes(int64(len(benchdata.AllTypesJSON())))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		out, err := gojaycodec.MarshalAllTypes(&src)
		if err != nil {
			b.Fatal(err)
		}
		benchSink = out
	}
}

func BenchmarkValueTypes_JSONEncodeAlloc(b *testing.B) {
	src := benchdata.NewValueTypes()
	b.SetBytes(int64(len(benchdata.ValueTypesJSON())))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		out, err := gojaycodec.MarshalValueTypes(&src)
		if err != nil {
			b.Fatal(err)
		}
		benchSink = out
	}
}

// gojay.Unsafe skips the input copy. gojay unescapes strings in place, so
// this is only safe here because ValueTypes has no string fields.
func BenchmarkValueTypes_JSONDecodeUnsafe(b *testing.B) {
	data := benchdata.ValueTypesJSON()
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	var dst bhl.ValueTypes
	for i := 0; i < b.N; i++ {
		dst = bhl.ValueTypes{}
		if err := gojaycodec.DecodeValueTypesUnsafe(data, &dst); err != nil {
			b.Fatal(err)
		}
	}
	benchSinkInt = int(dst.Int32Value)
}

// ── Verification ─────────────────────────────────────────────────────────────

func TestJSONRoundTrip(t *testing.T) {
	src := benchdata.NewAllTypes()
	out, err := gojaycodec.MarshalAllTypes(&src)
	if err != nil {
		t.Fatal(err)
	}
	if err := benchutil.EqualJSON(out, benchdata.AllTypesJSON()); err != nil {
		t.Fatalf("AllTypes encode differs from canonical JSON: %v", err)
	}
	var w gojaycodec.Writer
	enc := gojaycodec.NewEncoder(&w)
	for i := 0; i < 2; i++ { // the reused encoder must produce the same output twice
		if err := gojaycodec.EncodeAllTypes(enc, &src); err != nil {
			t.Fatal(err)
		}
		if err := benchutil.EqualJSON(w.B, benchdata.AllTypesJSON()); err != nil {
			t.Fatalf("AllTypes reused-encoder output differs (iteration %d): %v", i, err)
		}
	}

	var all bhl.AllTypes
	if err := gojaycodec.DecodeAllTypes(benchdata.AllTypesJSON(), &all); err != nil {
		t.Fatal(err)
	}
	if err := benchutil.EqualJSON(all.ToJSON(nil), benchdata.AllTypesJSON()); err != nil {
		t.Fatalf("AllTypes decode roundtrip differs: %v", err)
	}

	values := benchdata.NewValueTypes()
	if err := gojaycodec.EncodeValueTypes(enc, &values); err != nil {
		t.Fatal(err)
	}
	if err := benchutil.EqualJSON(w.B, benchdata.ValueTypesJSON()); err != nil {
		t.Fatalf("ValueTypes encode differs from canonical JSON: %v", err)
	}
	for _, decode := range []func([]byte, *bhl.ValueTypes) error{gojaycodec.DecodeValueTypes, gojaycodec.DecodeValueTypesUnsafe} {
		var decoded bhl.ValueTypes
		if err := decode(benchdata.ValueTypesJSON(), &decoded); err != nil {
			t.Fatal(err)
		}
		if err := benchutil.EqualJSON(decoded.ToJSON(nil), benchdata.ValueTypesJSON()); err != nil {
			t.Fatalf("ValueTypes decode roundtrip differs: %v", err)
		}
	}
}
