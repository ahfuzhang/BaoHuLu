// Command gendata writes the canonical JSON and protobuf inputs used by the
// benchmark suite. Run it from test/benchmark with:
//
//	go run ./cmd/gendata
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"

	bhl "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/baohulu"
	pb "github.com/ahfuzhang/BaoHuLu/test/benchmark/gen/protobuf"
	"github.com/ahfuzhang/BaoHuLu/test/benchmark/internal/benchdata"
	"google.golang.org/protobuf/proto"
)

func main() {
	out := flag.String("out", "internal/benchdata/data", "directory for generated data files")
	flag.Parse()
	if err := run(*out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(outDir string) error {
	all := benchdata.NewAllTypes()
	values := benchdata.NewValueTypes()

	allJSON := all.ToJSON(nil)
	valuesJSON := values.ToJSON(nil)
	allPB := all.ToProtobuf(nil)
	valuesPB := values.ToProtobuf(nil)

	googleAll := benchdata.NewProtoAllTypes()
	googleValues := benchdata.NewProtoValueTypes()
	googleAllPB, err := proto.Marshal(googleAll)
	if err != nil {
		return fmt.Errorf("marshal google AllTypes: %w", err)
	}
	googleValuesPB, err := proto.Marshal(googleValues)
	if err != nil {
		return fmt.Errorf("marshal google ValueTypes: %w", err)
	}

	// The two protobuf encoders must describe the same message. Compare by
	// decoding BaoHuLu's bytes with the google runtime, which is the reference
	// implementation for wire semantics.
	var decodedAll pb.AllTypes
	if err := proto.Unmarshal(allPB, &decodedAll); err != nil {
		return fmt.Errorf("google runtime cannot decode BaoHuLu AllTypes protobuf: %w", err)
	}
	if !proto.Equal(&decodedAll, googleAll) {
		return fmt.Errorf("BaoHuLu and google AllTypes protobuf differ")
	}
	var decodedValues pb.ValueTypes
	if err := proto.Unmarshal(valuesPB, &decodedValues); err != nil {
		return fmt.Errorf("google runtime cannot decode BaoHuLu ValueTypes protobuf: %w", err)
	}
	if !proto.Equal(&decodedValues, googleValues) {
		return fmt.Errorf("BaoHuLu and google ValueTypes protobuf differ")
	}

	// The JSON files are generated from BaoHuLu; make sure BaoHuLu can read
	// them back and that the semantic JSON matches the source value.
	var readonlyAll bhl.ReadonlyAllTypes
	if err := readonlyAll.FromJSON(allJSON); err != nil {
		return fmt.Errorf("BaoHuLu cannot decode generated AllTypes JSON: %w", err)
	}
	if err := equalJSON(allJSON, readonlyAll.Clone(nil).ToJSON(nil)); err != nil {
		return fmt.Errorf("AllTypes JSON roundtrip: %w", err)
	}
	var readonlyValues bhl.ReadonlyValueTypes
	if err := readonlyValues.FromJSON(valuesJSON); err != nil {
		return fmt.Errorf("BaoHuLu cannot decode generated ValueTypes JSON: %w", err)
	}
	if err := equalJSON(valuesJSON, readonlyValues.Clone(nil).ToJSON(nil)); err != nil {
		return fmt.Errorf("ValueTypes JSON roundtrip: %w", err)
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	files := map[string][]byte{
		"AllTypes.json":   allJSON,
		"ValueTypes.json": valuesJSON,
		"AllTypes.pb":     googleAllPB,
		"ValueTypes.pb":   googleValuesPB,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(outDir, name), content, 0o644); err != nil {
			return err
		}
		fmt.Printf("%-16s %6d bytes\n", name, len(content))
	}
	// BaoHuLu's protobuf encoding should have the same payload size as the
	// reference implementation even though map iteration order is unspecified.
	if len(allPB) != len(googleAllPB) {
		return fmt.Errorf("AllTypes protobuf size mismatch: BaoHuLu=%d google=%d", len(allPB), len(googleAllPB))
	}
	if len(valuesPB) != len(googleValuesPB) {
		return fmt.Errorf("ValueTypes protobuf size mismatch: BaoHuLu=%d google=%d", len(valuesPB), len(googleValuesPB))
	}
	fmt.Printf("BaoHuLu AllTypes protobuf: %d bytes (matches google)\n", len(allPB))
	fmt.Printf("BaoHuLu ValueTypes protobuf: %d bytes (matches google)\n", len(valuesPB))
	return nil
}

func equalJSON(left, right []byte) error {
	decode := func(data []byte) (any, error) {
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.UseNumber()
		var value any
		err := decoder.Decode(&value)
		return value, err
	}
	a, err := decode(left)
	if err != nil {
		return err
	}
	b, err := decode(right)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(a, b) {
		return fmt.Errorf("JSON differs:\nleft:  %s\nright: %s", left, right)
	}
	return nil
}
