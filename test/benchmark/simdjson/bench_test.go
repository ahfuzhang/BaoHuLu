package simdjsonbench

// github.com/minio/simdjson-go benchmark. simdjson-go is a validating JSON
// parser and does not decode into Go structs or provide a JSON encoder. The
// decode benchmark therefore measures Parse (with ParsedJson reuse) plus a
// full traversal of every value, which is the closest equivalent to decoding
// all fields.
//
// minio/simdjson-go only runs on amd64 CPUs with AVX2+CLMUL. On other
// architectures the benchmarks skip. The native C++ simdjson benchmark in
// native/ covers the arm64 host.

import (
	"testing"

	"github.com/ahfuzhang/BaoHuLu/test/benchmark/internal/benchdata"
	simdjson "github.com/minio/simdjson-go"
)

var benchSink uint64

func BenchmarkAllTypes_JSONDecode(b *testing.B) {
	if !simdjson.SupportedCPU() {
		b.Skip("simdjson-go requires an amd64 CPU with AVX2 and CLMUL")
	}
	data := benchdata.AllTypesJSON()
	var pj *simdjson.ParsedJson
	pj, err := simdjson.Parse(data, pj)
	if err != nil {
		b.Fatal(err)
	}
	var sum uint64
	var count int
	if err := walkParsed(pj, &sum, &count); err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		pj, err = simdjson.Parse(data, pj)
		if err != nil {
			b.Fatal(err)
		}
		sum = 0
		count = 0
		if err := walkParsed(pj, &sum, &count); err != nil {
			b.Fatal(err)
		}
	}
	benchSink = sum ^ uint64(count)
}

func BenchmarkValueTypes_JSONDecode(b *testing.B) {
	if !simdjson.SupportedCPU() {
		b.Skip("simdjson-go requires an amd64 CPU with AVX2 and CLMUL")
	}
	data := benchdata.ValueTypesJSON()
	var pj *simdjson.ParsedJson
	pj, err := simdjson.Parse(data, pj)
	if err != nil {
		b.Fatal(err)
	}
	var sum uint64
	var count int
	if err := walkParsed(pj, &sum, &count); err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		pj, err = simdjson.Parse(data, pj)
		if err != nil {
			b.Fatal(err)
		}
		sum = 0
		count = 0
		if err := walkParsed(pj, &sum, &count); err != nil {
			b.Fatal(err)
		}
	}
	benchSink = sum ^ uint64(count)
}

// walkParsed visits every root document in pj. A fresh Iter from pj.Iter() is
// positioned before the first tape entry, so it must be advanced before its
// Type() is meaningful.
func walkParsed(pj *simdjson.ParsedJson, sum *uint64, count *int) error {
	it := pj.Iter()
	for it.Advance() != simdjson.TypeNone {
		if err := walkIter(it, sum, count); err != nil {
			return err
		}
	}
	return nil
}

func walkIter(it simdjson.Iter, sum *uint64, count *int) error {
	switch it.Type() {
	case simdjson.TypeRoot:
		_, root, err := it.Root(nil)
		if err != nil {
			return err
		}
		return walkIter(*root, sum, count)
	case simdjson.TypeObject:
		obj, err := it.Object(nil)
		if err != nil {
			return err
		}
		var walkErr error
		if err := obj.ForEach(func(key []byte, child simdjson.Iter) {
			if walkErr != nil {
				return
			}
			*sum += uint64(len(key))
			walkErr = walkIter(child, sum, count)
		}, nil); err != nil {
			return err
		}
		return walkErr
	case simdjson.TypeArray:
		arr, err := it.Array(nil)
		if err != nil {
			return err
		}
		var walkErr error
		arr.ForEach(func(child simdjson.Iter) {
			if walkErr != nil {
				return
			}
			walkErr = walkIter(child, sum, count)
		})
		return walkErr
	case simdjson.TypeString:
		b, err := it.StringBytes()
		if err != nil {
			return err
		}
		*sum += uint64(len(b))
		*count++
	case simdjson.TypeInt:
		v, err := it.Int()
		if err != nil {
			return err
		}
		*sum += uint64(v)
		*count++
	case simdjson.TypeUint:
		v, err := it.Uint()
		if err != nil {
			return err
		}
		*sum += v
		*count++
	case simdjson.TypeFloat:
		v, err := it.Float()
		if err != nil {
			return err
		}
		*sum += uint64(v)
		*count++
	case simdjson.TypeBool:
		v, err := it.Bool()
		if err != nil {
			return err
		}
		if v {
			*sum++
		}
		*count++
	case simdjson.TypeNull:
		*count++
	case simdjson.TypeNone:
	}
	return nil
}

func TestSimdJSONGoParse(t *testing.T) {
	if !simdjson.SupportedCPU() {
		t.Skip("simdjson-go requires an amd64 CPU with AVX2 and CLMUL")
	}
	data := benchdata.AllTypesJSON()
	pj, err := simdjson.Parse(data, nil)
	if err != nil {
		t.Fatal(err)
	}
	var sum uint64
	var count int
	if err := walkParsed(pj, &sum, &count); err != nil {
		t.Fatal(err)
	}
	if sum == 0 || count == 0 {
		t.Fatalf("walk produced sum=%d count=%d", sum, count)
	}
	var elem simdjson.Element
	it := pj.Iter()
	if _, err := it.FindElement(&elem, "Int32Value"); err != nil {
		t.Fatal(err)
	}
	v, err := elem.Iter.Int()
	if err != nil {
		t.Fatal(err)
	}
	if v != 1 {
		t.Fatalf("Int32Value = %d, want 1", v)
	}
}
