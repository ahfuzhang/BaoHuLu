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

// Encode benchmarks pass a caller-owned buffer and reuse it with buf[:0] so
// the timed loop measures serialization without per-iteration buffer growth.
// Decode benchmarks reuse one Readonly* object and call Reset() after each
// decode so the object is ready for the next iteration.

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
		if err := r.FromJSON(data); err != nil {
			b.Fatal(err)
		}
		benchSinkInt = int(r.Int32Value)
		r.Reset()
	}
}

func BenchmarkValueTypes_JSONDecode(b *testing.B) {
	data := benchdata.ValueTypesJSON()
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	var r bhl.ReadonlyValueTypes
	for i := 0; i < b.N; i++ {
		if err := r.FromJSON(data); err != nil {
			b.Fatal(err)
		}
		benchSinkInt = int(r.Int32Value)
		r.Reset()
	}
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
		if err := r.FromProtobuf(data); err != nil {
			b.Fatal(err)
		}
		benchSinkInt = int(r.Int32Value)
		r.Reset()
	}
}

func BenchmarkValueTypes_ProtobufDecode(b *testing.B) {
	data := benchdata.ValueTypesPB()
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	var r bhl.ReadonlyValueTypes
	for i := 0; i < b.N; i++ {
		if err := r.FromProtobuf(data); err != nil {
			b.Fatal(err)
		}
		benchSinkInt = int(r.Int32Value)
		r.Reset()
	}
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

// TestReuseReadonly verifies the exact reuse pattern used by the decode
// benchmarks: decode repeatedly with the same Readonly object and Reset()
// after each use.
func TestReuseReadonly(t *testing.T) {
	allJSON := benchdata.AllTypesJSON()
	allPB := benchdata.AllTypesPB()
	valuesJSON := benchdata.ValueTypesJSON()
	valuesPB := benchdata.ValueTypesPB()

	var all bhl.ReadonlyAllTypes
	for i := 0; i < 3; i++ {
		if err := all.FromJSON(allJSON); err != nil {
			t.Fatalf("AllTypes JSON decode #%d: %v", i, err)
		}
		if err := benchutil.EqualJSON(all.Clone(nil).ToJSON(nil), allJSON); err != nil {
			t.Fatalf("AllTypes JSON decode #%d differs: %v", i, err)
		}
		all.Reset()

		if err := all.FromProtobuf(allPB); err != nil {
			t.Fatalf("AllTypes protobuf decode #%d: %v", i, err)
		}
		if err := benchutil.EqualJSON(all.Clone(nil).ToJSON(nil), allJSON); err != nil {
			t.Fatalf("AllTypes protobuf decode #%d differs: %v", i, err)
		}
		all.Reset()
	}

	var values bhl.ReadonlyValueTypes
	for i := 0; i < 3; i++ {
		if err := values.FromJSON(valuesJSON); err != nil {
			t.Fatalf("ValueTypes JSON decode #%d: %v", i, err)
		}
		if err := benchutil.EqualJSON(values.Clone(nil).ToJSON(nil), valuesJSON); err != nil {
			t.Fatalf("ValueTypes JSON decode #%d differs: %v", i, err)
		}
		values.Reset()

		if err := values.FromProtobuf(valuesPB); err != nil {
			t.Fatalf("ValueTypes protobuf decode #%d: %v", i, err)
		}
		if err := benchutil.EqualJSON(values.Clone(nil).ToJSON(nil), valuesJSON); err != nil {
			t.Fatalf("ValueTypes protobuf decode #%d differs: %v", i, err)
		}
		values.Reset()
	}
}

// TestEncodeReusesBuffer verifies that passing a caller-owned buffer back via
// buf[:0] does not reallocate when the capacity is already sufficient.
func TestEncodeReusesBuffer(t *testing.T) {
	all := benchdata.NewAllTypes()
	allJSON := all.ToJSON(nil)
	buf := make([]byte, 0, len(allJSON))
	buf = all.ToJSON(buf[:0])
	if err := benchutil.EqualJSON(buf, allJSON); err != nil {
		t.Fatalf("AllTypes JSON encode with reused buffer differs: %v", err)
	}
	initialCap := cap(buf)
	buf = all.ToJSON(buf[:0])
	if cap(buf) != initialCap {
		t.Fatalf("AllTypes JSON reused buffer grew from %d to %d", initialCap, cap(buf))
	}

	allPB := all.ToProtobuf(nil)
	pbBuf := make([]byte, 0, len(allPB))
	pbBuf = all.ToProtobuf(pbBuf[:0])
	initialPBCap := cap(pbBuf)
	pbBuf = all.ToProtobuf(pbBuf[:0])
	if cap(pbBuf) != initialPBCap {
		t.Fatalf("AllTypes protobuf reused buffer grew from %d to %d", initialPBCap, cap(pbBuf))
	}

	values := benchdata.NewValueTypes()
	valuesJSON := values.ToJSON(nil)
	vBuf := make([]byte, 0, len(valuesJSON))
	vBuf = values.ToJSON(vBuf[:0])
	initialVCap := cap(vBuf)
	vBuf = values.ToJSON(vBuf[:0])
	if cap(vBuf) != initialVCap {
		t.Fatalf("ValueTypes JSON reused buffer grew from %d to %d", initialVCap, cap(vBuf))
	}
}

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
