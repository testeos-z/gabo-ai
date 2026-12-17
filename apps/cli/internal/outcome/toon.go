package outcome

import (
	"errors"
	"fmt"

	toon "github.com/toon-format/toon-go"
)

// DecodeTOON parses one worker outcome written as TOON (intent 0041 S1, D5) into the
// data model the schema is applied to: a map[string]any whose values are
// map[string]any, []any, string, float64, bool or nil, the same shape as decoded
// JSON. A syntax error names its line.
func DecodeTOON(b []byte) (map[string]any, error) {
	v, err := toon.Decode(b)
	if err != nil {
		return nil, fmt.Errorf("invalid TOON: %w", err)
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, errors.New("invalid TOON: the outcome must be one object")
	}
	return m, nil
}

// EncodeTOON writes the outcome data model as TOON. Keys are written in sorted order,
// so the same data always gives the same bytes.
func EncodeTOON(m map[string]any) ([]byte, error) {
	b, err := toon.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("encode TOON: %w", err)
	}
	return b, nil
}
