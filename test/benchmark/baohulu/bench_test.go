package baohulu

import (
	"testing"

	bhl "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/baohulu"
	"github.com/ahfuzhang/BaoHuLu/test/benchmark/internal/benchdata"
	"github.com/ahfuzhang/BaoHuLu/test/benchmark/internal/benchutil"
)

var (
	benchSink    []byte
	benchSinkInt int
)

// ── JSON encode ──────────────────────────────────────────────────────────────

func BenchmarkAllTypes_JSONEncode(b *testing.B) {
	src := benchdata.NewAllTypes()
	out := src.ToJSON(nil)
	b.SetBytes(int64(len(out)))
	buf := make([]byte, 0, len(out))
	buf = src.ToJSON(buf[:0])
	buf = buf[:0]
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		buf = src.ToJSON(buf[:0])
	}
	benchSink = buf
}

func BenchmarkValueTypes_JSONEncode(b *testing.B) {
	src := benchdata.NewValueTypes()
	out := src.ToJSON(nil)
	b.SetBytes(int64(len(out)))
	buf := make([]byte, 0, len(out))
	buf = src.ToJSON(buf[:0])
	buf = buf[:0]
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		buf = src.ToJSON(buf[:0])
	}
	benchSink = buf
}

// ── JSON decode ──────────────────────────────────────────────────────────────

func BenchmarkAllTypes_JSONDecode(b *testing.B) {
	data := benchdata.AllTypesJSON()
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	var r bhl.ReadonlyAllTypes
	for i := 0; i < b.N; i++ {
		r.Reset()
		if err := r.FromJSON(data); err != nil {
			b.Fatal(err)
		}
	}
	benchSinkInt = int(r.Int32Value)
}

func BenchmarkValueTypes_JSONDecode(b *testing.B) {
	data := benchdata.ValueTypesJSON()
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	var r bhl.ReadonlyValueTypes
	for i := 0; i < b.N; i++ {
		r.Reset()
		if err := r.FromJSON(data); err != nil {
			b.Fatal(err)
		}
	}
	benchSinkInt = int(r.Int32Value)
}

// ── Protobuf encode ──────────────────────────────────────────────────────────

func BenchmarkAllTypes_ProtobufEncode(b *testing.B) {
	src := benchdata.NewAllTypes()
	out := src.ToProtobuf(nil)
	b.SetBytes(int64(len(out)))
	buf := make([]byte, 0, len(out))
	buf = src.ToProtobuf(buf[:0])
	buf = buf[:0]
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		buf = src.ToProtobuf(buf[:0])
	}
	benchSink = buf
}

func BenchmarkValueTypes_ProtobufEncode(b *testing.B) {
	src := benchdata.NewValueTypes()
	out := src.ToProtobuf(nil)
	b.SetBytes(int64(len(out)))
	buf := make([]byte, 0, len(out))
	buf = src.ToProtobuf(buf[:0])
	buf = buf[:0]
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		buf = src.ToProtobuf(buf[:0])
	}
	benchSink = buf
}

// ── Protobuf decode ──────────────────────────────────────────────────────────

func BenchmarkAllTypes_ProtobufDecode(b *testing.B) {
	data := benchdata.AllTypesPB()
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	var r bhl.ReadonlyAllTypes
	for i := 0; i < b.N; i++ {
		r.Reset()
		if err := r.FromProtobuf(data); err != nil {
			b.Fatal(err)
		}
	}
	benchSinkInt = int(r.Int32Value)
}

func BenchmarkValueTypes_ProtobufDecode(b *testing.B) {
	data := benchdata.ValueTypesPB()
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	var r bhl.ReadonlyValueTypes
	for i := 0; i < b.N; i++ {
		r.Reset()
		if err := r.FromProtobuf(data); err != nil {
			b.Fatal(err)
		}
	}
	benchSinkInt = int(r.Int32Value)
}

// ── Allocating encode variants (appendix) ────────────────────────────────────

func BenchmarkAllTypes_JSONEncodeAlloc(b *testing.B) {
	src := benchdata.NewAllTypes()
	out := src.ToJSON(nil)
	b.SetBytes(int64(len(out)))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchSink = src.ToJSON(nil)
	}
}

func BenchmarkValueTypes_JSONEncodeAlloc(b *testing.B) {
	src := benchdata.NewValueTypes()
	out := src.ToJSON(nil)
	b.SetBytes(int64(len(out)))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchSink = src.ToJSON(nil)
	}
}

func BenchmarkAllTypes_ProtobufEncodeAlloc(b *testing.B) {
	src := benchdata.NewAllTypes()
	out := src.ToProtobuf(nil)
	b.SetBytes(int64(len(out)))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchSink = src.ToProtobuf(nil)
	}
}

func BenchmarkValueTypes_ProtobufEncodeAlloc(b *testing.B) {
	src := benchdata.NewValueTypes()
	out := src.ToProtobuf(nil)
	b.SetBytes(int64(len(out)))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchSink = src.ToProtobuf(nil)
	}
}

// Benchmarks below expose the two protobuf encoding strategies selected by
// ToProtobuf: backward-fill (ToProtobufVT) and forward append
// (ToProtobufByAppend). They are appendix data for explaining the dispatch.
func BenchmarkAllTypes_ProtobufEncodeVT(b *testing.B) {
	src := benchdata.NewAllTypes()
	out := src.ToProtobufVT(nil)
	b.SetBytes(int64(len(out)))
	buf := make([]byte, 0, len(out))
	buf = src.ToProtobufVT(buf[:0])
	buf = buf[:0]
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		buf = src.ToProtobufVT(buf[:0])
	}
	benchSink = buf
}

func BenchmarkValueTypes_ProtobufEncodeAppend(b *testing.B) {
	src := benchdata.NewValueTypes()
	out := src.ToProtobufByAppend(nil)
	b.SetBytes(int64(len(out)))
	buf := make([]byte, 0, len(out))
	buf = src.ToProtobufByAppend(buf[:0])
	buf = buf[:0]
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		buf = src.ToProtobufByAppend(buf[:0])
	}
	benchSink = buf
}

// ── Verification ─────────────────────────────────────────────────────────────

func TestJSONRoundTrip(t *testing.T) {
	srcAll := benchdata.NewAllTypes()
	allJSON := srcAll.ToJSON(nil)
	if err := benchutil.EqualJSON(allJSON, benchdata.AllTypesJSON()); err != nil {
		t.Fatalf("AllTypes encode differs from canonical JSON: %v", err)
	}
	var all bhl.ReadonlyAllTypes
	if err := all.FromJSON(benchdata.AllTypesJSON()); err != nil {
		t.Fatal(err)
	}
	if err := benchutil.EqualJSON(all.Clone(nil).ToJSON(nil), benchdata.AllTypesJSON()); err != nil {
		t.Fatalf("AllTypes decode roundtrip differs: %v", err)
	}

	srcValues := benchdata.NewValueTypes()
	valuesJSON := srcValues.ToJSON(nil)
	if err := benchutil.EqualJSON(valuesJSON, benchdata.ValueTypesJSON()); err != nil {
		t.Fatalf("ValueTypes encode differs from canonical JSON: %v", err)
	}
	var values bhl.ReadonlyValueTypes
	if err := values.FromJSON(benchdata.ValueTypesJSON()); err != nil {
		t.Fatal(err)
	}
	if err := benchutil.EqualJSON(values.Clone(nil).ToJSON(nil), benchdata.ValueTypesJSON()); err != nil {
		t.Fatalf("ValueTypes decode roundtrip differs: %v", err)
	}
}

func TestProtobufRoundTrip(t *testing.T) {
	srcAll := benchdata.NewAllTypes()
	allPB := srcAll.ToProtobuf(nil)
	if len(allPB) != len(benchdata.AllTypesPB()) {
		t.Fatalf("AllTypes protobuf length = %d, want %d", len(allPB), len(benchdata.AllTypesPB()))
	}
	var all bhl.ReadonlyAllTypes
	if err := all.FromProtobuf(allPB); err != nil {
		t.Fatal(err)
	}
	if err := benchutil.EqualJSON(all.Clone(nil).ToJSON(nil), benchdata.AllTypesJSON()); err != nil {
		t.Fatalf("AllTypes protobuf decode differs: %v", err)
	}

	srcValues := benchdata.NewValueTypes()
	valuesPB := srcValues.ToProtobuf(nil)
	if len(valuesPB) != len(benchdata.ValueTypesPB()) {
		t.Fatalf("ValueTypes protobuf length = %d, want %d", len(valuesPB), len(benchdata.ValueTypesPB()))
	}
	var values bhl.ReadonlyValueTypes
	if err := values.FromProtobuf(valuesPB); err != nil {
		t.Fatal(err)
	}
	if err := benchutil.EqualJSON(values.Clone(nil).ToJSON(nil), benchdata.ValueTypesJSON()); err != nil {
		t.Fatalf("ValueTypes protobuf decode differs: %v", err)
	}
}
