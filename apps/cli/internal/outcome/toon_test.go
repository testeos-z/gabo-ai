package outcome

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func readJSONObject(t *testing.T, path string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return m
}

// TestTOONRoundTripOnEvalFixtures decodes each of the 15 outcome fixtures of the
// 2026-12-16 eval round 2 (0041/S1), encodes it as TOON and decodes it back: the
// data must be the same.
func TestTOONRoundTripOnEvalFixtures(t *testing.T) {
	paths, err := filepath.Glob("testdata/eval-*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 15 {
		t.Fatalf("want 15 eval fixtures, got %d", len(paths))
	}
	for _, p := range paths {
		t.Run(filepath.Base(p), func(t *testing.T) {
			want := readJSONObject(t, p)
			enc, err := EncodeTOON(want)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			got, err := DecodeTOON(enc)
			if err != nil {
				t.Fatalf("decode: %v\n%s", err, enc)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("round trip changed the data\n%s", enc)
			}
		})
	}
}

// TestDecodeTOONReportsSyntaxErrorLine: a TOON syntax error names its line (0041/S1).
func TestDecodeTOONReportsSyntaxErrorLine(t *testing.T) {
	doc := "status: HANDED\ntask: T34\nchecks[2]: only-one\n"
	_, err := DecodeTOON([]byte(doc))
	if err == nil {
		t.Fatal("malformed TOON accepted")
	}
	if !strings.Contains(err.Error(), "line 3") {
		t.Fatalf("error does not name line 3: %v", err)
	}
}

// TestDecodeTOONRejectsNonObjectRoot: an outcome is one object, not a list.
func TestDecodeTOONRejectsNonObjectRoot(t *testing.T) {
	if _, err := DecodeTOON([]byte("- HANDED\n- T34\n")); err == nil {
		t.Fatal("array root accepted as an outcome")
	}
}
