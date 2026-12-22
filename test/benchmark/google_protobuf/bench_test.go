package googleproto

// google.golang.org/protobuf benchmark.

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
	opts := proto.MarshalOptions{}
	buf := make([]byte, 0, proto.Size(msg))
	var err error
	buf, err = opts.MarshalAppend(buf[:0], msg)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(benchdata.AllTypesPB())))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		buf, err = opts.MarshalAppend(buf[:0], msg)
		if err != nil {
			b.Fatal(err)
		}
	}
	benchSink = buf
}

func BenchmarkValueTypes_ProtobufEncode(b *testing.B) {
	msg := benchdata.NewProtoValueTypes()
	opts := proto.MarshalOptions{}
	buf := make([]byte, 0, proto.Size(msg))
	var err error
	buf, err = opts.MarshalAppend(buf[:0], msg)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(benchdata.ValueTypesPB())))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		buf, err = opts.MarshalAppend(buf[:0], msg)
		if err != nil {
			b.Fatal(err)
		}
	}
	benchSink = buf
}

func BenchmarkAllTypes_ProtobufDecode(b *testing.B) {
	data := benchdata.AllTypesPB()
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	var msg pb.AllTypes
	for i := 0; i < b.N; i++ {
		msg = pb.AllTypes{}
		if err := proto.Unmarshal(data, &msg); err != nil {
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
		if err := proto.Unmarshal(data, &msg); err != nil {
			b.Fatal(err)
		}
	}
	benchSinkInt = int(msg.Int32Value)
}

func BenchmarkAllTypes_ProtobufEncodeAlloc(b *testing.B) {
	msg := benchdata.NewProtoAllTypes()
	out, err := proto.Marshal(msg)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(out)))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchSink, err = proto.Marshal(msg)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkValueTypes_ProtobufEncodeAlloc(b *testing.B) {
	msg := benchdata.NewProtoValueTypes()
	out, err := proto.Marshal(msg)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(out)))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		benchSink, err = proto.Marshal(msg)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func TestProtobufRoundTrip(t *testing.T) {
	expectedAll := benchdata.NewProtoAllTypes()
	var all pb.AllTypes
	if err := proto.Unmarshal(benchdata.AllTypesPB(), &all); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(&all, expectedAll) {
		t.Fatal("AllTypes protobuf decode differs")
	}
	outAll, err := proto.Marshal(expectedAll)
	if err != nil {
		t.Fatal(err)
	}
	if len(outAll) != len(benchdata.AllTypesPB()) {
		t.Fatalf("AllTypes protobuf length = %d, want %d", len(outAll), len(benchdata.AllTypesPB()))
	}

	expectedValues := benchdata.NewProtoValueTypes()
	var values pb.ValueTypes
	if err := proto.Unmarshal(benchdata.ValueTypesPB(), &values); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(&values, expectedValues) {
		t.Fatal("ValueTypes protobuf decode differs")
	}
	outValues, err := proto.Marshal(expectedValues)
	if err != nil {
		t.Fatal(err)
	}
	if len(outValues) != len(benchdata.ValueTypesPB()) {
		t.Fatalf("ValueTypes protobuf length = %d, want %d", len(outValues), len(benchdata.ValueTypesPB()))
	}
}
