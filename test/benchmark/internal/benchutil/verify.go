// Package benchutil contains small helpers shared by benchmark verification
// tests. It intentionally uses the standard library so it does not bias any
// library under test.
package benchutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
)

// EqualJSON reports whether two JSON documents are semantically equal.
// Object member order and insignificant whitespace are ignored. Numbers are
// compared as json.Number values so large 64-bit integers do not lose
// precision.
func EqualJSON(left, right []byte) error {
	decode := func(data []byte) (any, error) {
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.UseNumber()
		var value any
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
		var extra any
		if err := decoder.Decode(&extra); err != io.EOF {
			if err == nil {
				return nil, fmt.Errorf("unexpected trailing JSON value")
			}
			return nil, err
		}
		return value, nil
	}
	a, err := decode(left)
	if err != nil {
		return fmt.Errorf("decode left JSON: %w", err)
	}
	b, err := decode(right)
	if err != nil {
		return fmt.Errorf("decode right JSON: %w", err)
	}
	if !reflect.DeepEqual(a, b) {
		return fmt.Errorf("JSON documents differ")
	}
	return nil
}
