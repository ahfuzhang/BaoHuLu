package fastpbbench

// github.com/cloudwego/fastpb benchmark. protoc-gen-fastpb emits FastRead and
// FastWrite methods on the google protobuf structs in gen/protobuf.

import (
	"testing"

	"github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/protobuf"
	"github.com/ahfuzhang/BaoHuLu/test/benchmark/internal/benchdata"
	"github.com/cloudwego/fastpb"
	"google.golang.org/protobuf/proto"
)

var (
	benchSink    []byte
	benchSinkInt int
)

func BenchmarkAllTypes_ProtobufEncode(b *testing.B) {
	msg := benchdata.NewProtoAllTypes()
	buf := make([]byte, msg.Size())
	n := msg.FastWrite(buf)
	b.SetBytes(int64(len(benchdata.AllTypesPB())))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		// FastWrite requires the caller to size the destination first. Include
		// Size() in the loop so the measured operation matches the other
		// libraries' safe reusable-buffer APIs.
		size := msg.Size()
		if cap(buf) < size {
			buf = make([]byte, size)
		}
		n = msg.FastWrite(buf[:size])
	}
	benchSink = buf[:n]
}

func BenchmarkValueTypes_ProtobufEncode(b *testing.B) {
	msg := benchdata.NewProtoValueTypes()
	buf := make([]byte, msg.Size())
	n := msg.FastWrite(buf)
	b.SetBytes(int64(len(benchdata.ValueTypesPB())))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		size := msg.Size()
		if cap(buf) < size {
			buf = make([]byte, size)
		}
		n = msg.FastWrite(buf[:size])
	}
	benchSink = buf[:n]
}

func BenchmarkAllTypes_ProtobufDecode(b *testing.B) {
	data := benchdata.AllTypesPB()
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	var msg protobuf.AllTypes
	for i := 0; i < b.N; i++ {
		msg = protobuf.AllTypes{}
		if _, err := fastpb.ReadMessage(data, fastpb.SkipTypeCheck, &msg); err != nil {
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
	var msg protobuf.ValueTypes
	for i := 0; i < b.N; i++ {
		msg = protobuf.ValueTypes{}
		if _, err := fastpb.ReadMessage(data, fastpb.SkipTypeCheck, &msg); err != nil {
			b.Fatal(err)
		}
	}
	benchSinkInt = int(msg.Int32Value)
}

func BenchmarkAllTypes_ProtobufEncodeAlloc(b *testing.B) {
	msg := benchdata.NewProtoAllTypes()
	b.SetBytes(int64(len(benchdata.AllTypesPB())))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		buf := make([]byte, msg.Size())
		n := msg.FastWrite(buf)
		benchSink = buf[:n]
	}
}

func BenchmarkValueTypes_ProtobufEncodeAlloc(b *testing.B) {
	msg := benchdata.NewProtoValueTypes()
	b.SetBytes(int64(len(benchdata.ValueTypesPB())))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		buf := make([]byte, msg.Size())
		n := msg.FastWrite(buf)
		benchSink = buf[:n]
	}
}

func TestProtobufRoundTrip(t *testing.T) {
	expectedAll := benchdata.NewProtoAllTypes()
	buf := make([]byte, expectedAll.Size())
	n := expectedAll.FastWrite(buf)
	if n != len(benchdata.AllTypesPB()) {
		t.Fatalf("AllTypes protobuf length = %d, want %d", n, len(benchdata.AllTypesPB()))
	}
	var all protobuf.AllTypes
	if _, err := fastpb.ReadMessage(benchdata.AllTypesPB(), fastpb.SkipTypeCheck, &all); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(&all, expectedAll) {
		t.Fatal("AllTypes protobuf decode differs")
	}

	expectedValues := benchdata.NewProtoValueTypes()
	buf = make([]byte, expectedValues.Size())
	n = expectedValues.FastWrite(buf)
	if n != len(benchdata.ValueTypesPB()) {
		t.Fatalf("ValueTypes protobuf length = %d, want %d", n, len(benchdata.ValueTypesPB()))
	}
	var values protobuf.ValueTypes
	if _, err := fastpb.ReadMessage(benchdata.ValueTypesPB(), fastpb.SkipTypeCheck, &values); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(&values, expectedValues) {
		t.Fatal("ValueTypes protobuf decode differs")
	}
}
