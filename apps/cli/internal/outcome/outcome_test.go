package outcome

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func loadValid(t *testing.T) map[string]any {
	t.Helper()
	b, err := os.ReadFile("testdata/valid.json")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func encode(t *testing.T, m map[string]any) []byte {
	t.Helper()
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestValidateAcceptsValid(t *testing.T) {
	b, err := os.ReadFile("testdata/valid.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(b); err != nil {
		t.Fatalf("valid outcome rejected: %v", err)
	}
}

func TestValidateAcceptsUnknownCostAndBlockedWithoutPR(t *testing.T) {
	m := loadValid(t)
	m["cost"] = "unknown"
	m["status"] = "BLOCKED"
	m["pr"] = nil
	m["head_sha"] = nil
	if err := Validate(encode(t, m)); err != nil {
		t.Fatalf("blocked outcome without PR rejected: %v", err)
	}
}

// S19: every worker output carries these seven fields.
var traceFields = []string{"trace_id", "sources", "prompt_version", "model", "cost", "author", "review_status"}

func TestValidateRequiresTraceFields(t *testing.T) {
	for _, f := range traceFields {
		t.Run(f, func(t *testing.T) {
			m := loadValid(t)
			delete(m, f)
			err := Validate(encode(t, m))
			if err == nil {
				t.Fatalf("outcome without %s accepted", f)
			}
			if !strings.Contains(err.Error(), f) {
				t.Fatalf("error does not name %s: %v", f, err)
			}
		})
	}
}

// S7: a malformed or schema-invalid object is rejected and the error names the failing field.
func TestValidateNamesFailingField(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(m map[string]any)
		field  string
	}{
		{"unknown status", func(m map[string]any) { m["status"] = "WIP" }, "status"},
		{"task without T", func(m map[string]any) { m["task"] = "8" }, "task"},
		{"short head sha", func(m map[string]any) { m["head_sha"] = "abc123" }, "head_sha"},
		{"handed without pr", func(m map[string]any) { m["pr"] = nil }, "pr"},
		{"pr number zero", func(m map[string]any) {
			m["pr"] = map[string]any{"number": 0, "url": "https://github.com/testeos-z/gabo-ai/pull/1"}
		}, "pr"},
		{"check without exit", func(m map[string]any) {
			m["checks"] = []any{map[string]any{"command": "go test ./...", "output": "ok"}}
		}, "checks"},
		{"check exit as text", func(m map[string]any) {
			m["checks"] = []any{map[string]any{"command": "go test ./...", "exit": "zero", "output": "ok"}}
		}, "exit"},
		{"negative cost", func(m map[string]any) { m["cost"] = -1.0 }, "cost"},
		{"cost as text", func(m map[string]any) { m["cost"] = "free" }, "cost"},
		{"no sources", func(m map[string]any) { m["sources"] = []any{} }, "sources"},
		{"unknown review status", func(m map[string]any) { m["review_status"] = "maybe" }, "review_status"},
		{"trace id as number", func(m map[string]any) { m["trace_id"] = 7.0 }, "trace_id"},
		{"unknown field", func(m map[string]any) { m["summary"] = "x" }, "summary"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := loadValid(t)
			c.mutate(m)
			err := Validate(encode(t, m))
			if err == nil {
				t.Fatalf("invalid outcome accepted")
			}
			if !strings.Contains(err.Error(), c.field) {
				t.Fatalf("error does not name %s: %v", c.field, err)
			}
		})
	}
}

func TestValidateRejectsMalformedJSON(t *testing.T) {
	if err := Validate([]byte("{")); err == nil {
		t.Fatal("malformed JSON accepted")
	}
}

// D6: the embedded copy must match the one schema source under schemas/.
func TestEmbeddedSchemaMatchesSource(t *testing.T) {
	src, err := os.ReadFile("../../../../schemas/worker-outcome.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("schema/worker-outcome.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(src) != string(got) {
		t.Fatal("embedded copy differs from schemas/worker-outcome.schema.json; run go generate ./internal/outcome")
	}
}

// The eval gate passes the task's linked S#: each needs its own spec entry.
func TestValidateSpecsNamesAMissingSpecEntry(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("testdata/valid.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateSpecs(b, []string{"S7", "S27"}); err != nil {
		t.Fatalf("ValidateSpecs() with covered ids = %v", err)
	}
	err = ValidateSpecs(b, []string{"S7", "S5"})
	if err == nil || !strings.Contains(err.Error(), "spec: S5 entry missing") {
		t.Fatalf("ValidateSpecs() = %v, want spec: S5 entry missing", err)
	}
	if strings.Contains(err.Error(), "S7 entry missing") {
		t.Fatalf("ValidateSpecs() names a covered id: %v", err)
	}
}
