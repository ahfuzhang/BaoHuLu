package gogoproto

// github.com/gogo/protobuf benchmark. The benchmark uses the legacy gogo
// generated MarshalToSizedBuffer/Unmarshal methods. gogo is deprecated, but it
// remains one of the most-starred protobuf code generators in Go, so it is
// included as a reference point.

import (
	"testing"

	gogo "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/gogo"
	pb "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/protobuf"
	"github.com/ahfuzhang/BaoHuLu/test/benchmark/internal/benchdata"
	"google.golang.org/protobuf/proto"
)

var (
	benchSink    []byte
	benchSinkInt int
)

func BenchmarkAllTypes_ProtobufEncode(b *testing.B) {
	msg := benchdata.NewGogoAllTypes()
	size := msg.Size()
	buf := make([]byte, size)
	n, err := msg.MarshalTo(buf)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(benchdata.AllTypesPB())))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		// MarshalTo is the public reusable-buffer API: it computes Size and then
		// backward-fills the buffer, mirroring BaoHuLu's ToProtobuf.
		n, err = msg.MarshalTo(buf)
		if err != nil {
			b.Fatal(err)
		}
	}
	benchSink = buf[size-n:]
}

func BenchmarkValueTypes_ProtobufEncode(b *testing.B) {
	msg := benchdata.NewGogoValueTypes()
	size := msg.Size()
	buf := make([]byte, size)
	n, err := msg.MarshalTo(buf)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(benchdata.ValueTypesPB())))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		n, err = msg.MarshalTo(buf)
		if err != nil {
			b.Fatal(err)
		}
	}
	benchSink = buf[size-n:]
}

func BenchmarkAllTypes_ProtobufDecode(b *testing.B) {
	data := benchdata.AllTypesPB()
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	var msg gogo.AllTypes
	for i := 0; i < b.N; i++ {
		msg = gogo.AllTypes{}
		if err := msg.Unmarshal(data); err != nil {
			b.Fatal(err)
		}
	}
	benchSinkInt = int(msg.Int32Value)
}

func BenchmarkValueTypes_ProtobufDecode(b *testing.B) {
	data := benchdata.ValueTypesPB()
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	var msg gogo.ValueTypes
	for i := 0; i < b.N; i++ {
		msg = gogo.ValueTypes{}
		if err := msg.Unmarshal(data); err != nil {
			b.Fatal(err)
		}
	}
	benchSinkInt = int(msg.Int32Value)
}

func BenchmarkAllTypes_ProtobufEncodeAlloc(b *testing.B) {
	msg := benchdata.NewGogoAllTypes()
	out, err := msg.Marshal()
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(out)))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchSink, err = msg.Marshal()
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkValueTypes_ProtobufEncodeAlloc(b *testing.B) {
	msg := benchdata.NewGogoValueTypes()
	out, err := msg.Marshal()
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(out)))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchSink, err = msg.Marshal()
		if err != nil {
			b.Fatal(err)
		}
	}
}

func TestProtobufRoundTrip(t *testing.T) {
	expectedAll := benchdata.NewGogoAllTypes()
	size := expectedAll.Size()
	buf := make([]byte, size)
	n, err := expectedAll.MarshalTo(buf)
	if err != nil {
		t.Fatal(err)
	}
	if n != len(benchdata.AllTypesPB()) {
		t.Fatalf("AllTypes protobuf length = %d, want %d", n, len(benchdata.AllTypesPB()))
	}
	var decoded gogo.AllTypes
	if err := decoded.Unmarshal(benchdata.AllTypesPB()); err != nil {
		t.Fatal(err)
	}
	reencoded, err := decoded.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	var googleDecoded pb.AllTypes
	if err := proto.Unmarshal(reencoded, &googleDecoded); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(&googleDecoded, benchdata.NewProtoAllTypes()) {
		t.Fatal("AllTypes protobuf decode differs")
	}

	expectedValues := benchdata.NewGogoValueTypes()
	size = expectedValues.Size()
	buf = make([]byte, size)
	n, err = expectedValues.MarshalTo(buf)
	if err != nil {
		t.Fatal(err)
	}
	if n != len(benchdata.ValueTypesPB()) {
		t.Fatalf("ValueTypes protobuf length = %d, want %d", n, len(benchdata.ValueTypesPB()))
	}
	var decodedValues gogo.ValueTypes
	if err := decodedValues.Unmarshal(benchdata.ValueTypesPB()); err != nil {
		t.Fatal(err)
	}
	reencodedValues, err := decodedValues.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	var googleDecodedValues pb.ValueTypes
	if err := proto.Unmarshal(reencodedValues, &googleDecodedValues); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(&googleDecodedValues, benchdata.NewProtoValueTypes()) {
		t.Fatal("ValueTypes protobuf decode differs")
	}
}
