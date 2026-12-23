package vtproto

// github.com/planetscale/vtprotobuf benchmark. The protoc-gen-go-vtproto
// generated methods live alongside the google protobuf message in
// gen/protobuf.

import (
	"testing"

	pb "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/protobuf"
	"github.com/ahfuzhang/BaoHuLu/test/benchmark/internal/benchdata"
	"google.golang.org/protobuf/proto"
)

var (
	benchSink    []byte
	benchSinkInt int
)

func BenchmarkAllTypes_ProtobufEncode(b *testing.B) {
	msg := benchdata.NewProtoAllTypes()
	size := msg.SizeVT()
	buf := make([]byte, size)
	n, err := msg.MarshalToVT(buf)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(benchdata.AllTypesPB())))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		// MarshalToVT is the public reusable-buffer API: it computes SizeVT and
		// then backward-fills the buffer, mirroring BaoHuLu's ToProtobuf.
		n, err = msg.MarshalToVT(buf)
		if err != nil {
			b.Fatal(err)
		}
	}
	benchSink = buf[size-n:]
}

func BenchmarkValueTypes_ProtobufEncode(b *testing.B) {
	msg := benchdata.NewProtoValueTypes()
	size := msg.SizeVT()
	buf := make([]byte, size)
	n, err := msg.MarshalToVT(buf)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(benchdata.ValueTypesPB())))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		n, err = msg.MarshalToVT(buf)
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
	var msg pb.AllTypes
	for i := 0; i < b.N; i++ {
		msg = pb.AllTypes{}
		if err := msg.UnmarshalVT(data); err != nil {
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
	var msg pb.ValueTypes
	for i := 0; i < b.N; i++ {
		msg = pb.ValueTypes{}
		if err := msg.UnmarshalVT(data); err != nil {
			b.Fatal(err)
		}
	}
	benchSinkInt = int(msg.Int32Value)
}

func BenchmarkAllTypes_ProtobufEncodeAlloc(b *testing.B) {
	msg := benchdata.NewProtoAllTypes()
	out, err := msg.MarshalVT()
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(out)))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchSink, err = msg.MarshalVT()
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkValueTypes_ProtobufEncodeAlloc(b *testing.B) {
	msg := benchdata.NewProtoValueTypes()
	out, err := msg.MarshalVT()
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(out)))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchSink, err = msg.MarshalVT()
		if err != nil {
			b.Fatal(err)
		}
	}
}

func TestProtobufRoundTrip(t *testing.T) {
	expectedAll := benchdata.NewProtoAllTypes()
	size := expectedAll.SizeVT()
	buf := make([]byte, size)
	n, err := expectedAll.MarshalToVT(buf)
	if err != nil {
		t.Fatal(err)
	}
	outAll := buf[size-n:]
	if len(outAll) != len(benchdata.AllTypesPB()) {
		t.Fatalf("AllTypes protobuf length = %d, want %d", len(outAll), len(benchdata.AllTypesPB()))
	}
	var all pb.AllTypes
	if err := all.UnmarshalVT(benchdata.AllTypesPB()); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(&all, expectedAll) {
		t.Fatal("AllTypes protobuf decode differs")
	}

	expectedValues := benchdata.NewProtoValueTypes()
	size = expectedValues.SizeVT()
	buf = make([]byte, size)
	n, err = expectedValues.MarshalToVT(buf)
	if err != nil {
		t.Fatal(err)
	}
	outValues := buf[size-n:]
	if len(outValues) != len(benchdata.ValueTypesPB()) {
		t.Fatalf("ValueTypes protobuf length = %d, want %d", len(outValues), len(benchdata.ValueTypesPB()))
	}
	var values pb.ValueTypes
	if err := values.UnmarshalVT(benchdata.ValueTypesPB()); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(&values, expectedValues) {
		t.Fatal("ValueTypes protobuf decode differs")
	}
}
