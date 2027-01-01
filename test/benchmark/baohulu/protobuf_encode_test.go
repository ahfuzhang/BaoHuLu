package baohulu

import (
	"math"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	bhl "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/baohulu"
	pb "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/protobuf"
	"github.com/ahfuzhang/BaoHuLu/test/benchmark/internal/benchdata"
)

// checkEncoding decodes BaoHuLu's protobuf encoding with google.golang.org/protobuf and compares it with want.
// len(got) == proto.Size(want) also proves that every tag and length is the minimal varint (a padded or wrong
// length prefix either fails to decode or makes the encoding longer).
func checkEncoding(t *testing.T, name string, got []byte, want *pb.AllTypes) {
	t.Helper()
	var decoded pb.AllTypes
	if err := proto.Unmarshal(got, &decoded); err != nil {
		t.Fatalf("%s: google protobuf cannot decode the BaoHuLu encoding: %v", name, err)
	}
	if !proto.Equal(&decoded, want) {
		t.Fatalf("%s: decoded message differs from the expected one", name)
	}
	if size := proto.Size(want); len(got) != size {
		t.Fatalf("%s: encoding is %d bytes, canonical size is %d", name, len(got), size)
	}
}

// TestAllTypesProtobufEncode checks the benchmark payload: maps, nested messages (Next, Children) and the
// map<string, ValueTypes> written in one pass with patched length prefixes.
func TestAllTypesProtobufEncode(t *testing.T) {
	src := benchdata.NewAllTypes()
	want := benchdata.NewProtoAllTypes()
	checkEncoding(t, "ToProtobuf(nil)", src.ToProtobuf(nil), want)
	// Appending after existing bytes, into a buffer that has to grow several times.
	prefix := []byte{1, 2, 3}
	out := src.ToProtobuf(append(make([]byte, 0, 4), prefix...))
	if string(out[:3]) != string(prefix) {
		t.Fatal("ToProtobuf overwrote the bytes already in dst")
	}
	checkEncoding(t, "ToProtobuf(prefix)", out[3:], want)
	checkEncoding(t, "ToProtobufVT", src.ToProtobufVT(nil), want)
}

// TestValuesMapProtobufEncode covers the edges of the single-pass map<string, ValueTypes> entry: an empty and a
// nil value (0-byte body), a value of maximum size (every varint 10 bytes, 112 bytes in total) and keys long
// enough that the entry length needs 2 and 3 bytes, which moves the entry body (utils.PatchLenDelim).
func TestValuesMapProtobufEncode(t *testing.T) {
	maxW := bhl.ValueTypes{
		DoubleValue: math.Inf(-1), FloatValue: -math.MaxFloat32, Int32Value: math.MinInt32, Int64Value: math.MinInt64,
		Uint32Value: math.MaxUint32, Uint64Value: math.MaxUint64, Sint32Value: math.MinInt32, Sint64Value: math.MinInt64,
		Fixed32Value: math.MaxUint32, Fixed64Value: math.MaxUint64, Sfixed32Value: -1, Sfixed64Value: -1,
		BoolValue: true, Status: bhl.Status(-1),
	}
	maxP := &pb.ValueTypes{
		DoubleValue: math.Inf(-1), FloatValue: -math.MaxFloat32, Int32Value: math.MinInt32, Int64Value: math.MinInt64,
		Uint32Value: math.MaxUint32, Uint64Value: math.MaxUint64, Sint32Value: math.MinInt32, Sint64Value: math.MinInt64,
		Fixed32Value: math.MaxUint32, Fixed64Value: math.MaxUint64, Sfixed32Value: -1, Sfixed64Value: -1,
		BoolValue: true, Status: pb.Status(-1),
	}
	if n := len(maxW.ToProtobuf(nil)); n != bhl.ValueTypesProtobufMaxSize {
		t.Fatalf("maximum ValueTypes encodes to %d bytes, ValueTypesProtobufMaxSize = %d", n, bhl.ValueTypesProtobufMaxSize)
	}
	small := benchdata.NewValueTypes()
	smallP := &pb.ValueTypes{}
	if err := proto.Unmarshal(small.ToProtobuf(nil), smallP); err != nil {
		t.Fatal(err)
	}

	type entry struct {
		key  string
		w    *bhl.ValueTypes
		p    *pb.ValueTypes
		name string
	}
	entries := []entry{
		{"", &bhl.ValueTypes{}, &pb.ValueTypes{}, "empty key, empty value"},
		{"nil", nil, &pb.ValueTypes{}, "nil value"}, // written as an empty value, decoded as an empty message
		{"max", &maxW, maxP, "maximum value"},
		{strings.Repeat("k", 10), &small, smallP, "short entry"},
		{strings.Repeat("k", 127-1-1-1-1-len(small.ToProtobuf(nil))), &small, smallP, "entry of 127 bytes"},
		{strings.Repeat("k", 128-1-1-1-1-len(small.ToProtobuf(nil))), &small, smallP, "entry of 128 bytes"},
		{strings.Repeat("m", 200), &maxW, maxP, "2-byte entry length, maximum value"},
		{strings.Repeat("x", 20000), &maxW, maxP, "3-byte entry length"},
	}
	for _, e := range entries {
		w := bhl.AllTypes{Values: map[string]*bhl.ValueTypes{e.key: e.w}}
		p := &pb.AllTypes{Values: map[string]*pb.ValueTypes{e.key: e.p}}
		checkEncoding(t, e.name, w.ToProtobuf(nil), p)
		checkEncoding(t, e.name+" (after prefix)", w.ToProtobuf(make([]byte, 7, 8))[7:], p)
	}
	// All entries in one map: each entry is patched independently while the buffer keeps growing.
	w := bhl.AllTypes{Values: map[string]*bhl.ValueTypes{}}
	p := &pb.AllTypes{Values: map[string]*pb.ValueTypes{}}
	for _, e := range entries {
		w.Values[e.key] = e.w
		p.Values[e.key] = e.p
	}
	checkEncoding(t, "all entries", w.ToProtobuf(nil), p)
}
