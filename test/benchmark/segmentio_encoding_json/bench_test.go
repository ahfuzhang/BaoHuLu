package segmentiojson

// segmentio/encoding/json benchmark. See test/benchmark/README.md for the methodology.

import (
	"testing"

	bhl "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/baohulu"
	"github.com/ahfuzhang/BaoHuLu/test/benchmark/internal/benchdata"
	"github.com/ahfuzhang/BaoHuLu/test/benchmark/internal/benchutil"
	segmentiojson "github.com/segmentio/encoding/json"
)

var (
	benchSink    []byte
	benchSinkInt int
)

func BenchmarkAllTypes_JSONEncode(b *testing.B) {
	src := benchdata.NewAllTypes()
	_, err := segmentiojson.Marshal(src)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(benchdata.AllTypesJSON())))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchSink, err = segmentiojson.Marshal(src)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkValueTypes_JSONEncode(b *testing.B) {
	src := benchdata.NewValueTypes()
	_, err := segmentiojson.Marshal(src)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(benchdata.ValueTypesJSON())))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchSink, err = segmentiojson.Marshal(src)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAllTypes_JSONDecode(b *testing.B) {
	data := benchdata.AllTypesJSON()
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	var dst bhl.AllTypes
	for i := 0; i < b.N; i++ {
		dst = bhl.AllTypes{}
		if err := segmentiojson.Unmarshal(data, &dst); err != nil {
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
		if err := segmentiojson.Unmarshal(data, &dst); err != nil {
			b.Fatal(err)
		}
	}
	benchSinkInt = int(dst.Int32Value)
}

func TestJSONRoundTrip(t *testing.T) {
	allJSON, err := segmentiojson.Marshal(benchdata.NewAllTypes())
	if err != nil {
		t.Fatal(err)
	}
	if err := benchutil.EqualJSON(allJSON, benchdata.AllTypesJSON()); err != nil {
		t.Fatalf("AllTypes encode differs from canonical JSON: %v", err)
	}
	var all bhl.AllTypes
	if err := segmentiojson.Unmarshal(benchdata.AllTypesJSON(), &all); err != nil {
		t.Fatal(err)
	}
	gotAll, err := segmentiojson.Marshal(&all)
	if err != nil {
		t.Fatal(err)
	}
	if err := benchutil.EqualJSON(gotAll, benchdata.AllTypesJSON()); err != nil {
		t.Fatalf("AllTypes decode roundtrip differs: %v", err)
	}

	valuesJSON, err := segmentiojson.Marshal(benchdata.NewValueTypes())
	if err != nil {
		t.Fatal(err)
	}
	if err := benchutil.EqualJSON(valuesJSON, benchdata.ValueTypesJSON()); err != nil {
		t.Fatalf("ValueTypes encode differs from canonical JSON: %v", err)
	}
	var values bhl.ValueTypes
	if err := segmentiojson.Unmarshal(benchdata.ValueTypesJSON(), &values); err != nil {
		t.Fatal(err)
	}
	gotValues, err := segmentiojson.Marshal(&values)
	if err != nil {
		t.Fatal(err)
	}
	if err := benchutil.EqualJSON(gotValues, benchdata.ValueTypesJSON()); err != nil {
		t.Fatalf("ValueTypes decode roundtrip differs: %v", err)
	}
}
