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
	b, err := EncodeTOON(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestValidateAcceptsValid(t *testing.T) {
	b, err := fixtureTOON("testdata/valid.json")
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
		{"handed without pr or no_pr", func(m map[string]any) { m["pr"] = nil }, "no_pr"},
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

func TestValidateRejectsMalformedTOON(t *testing.T) {
	if err := Validate([]byte("checks[2]: only-one\n")); err == nil {
		t.Fatal("malformed TOON accepted")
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
	b, err := fixtureTOON("testdata/valid.json")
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

// 0041 S2: the minimum set is status, task and the seven trace fields.
func TestValidateAcceptsTheMinimumSet(t *testing.T) {
	b, err := fixtureTOON("testdata/minimal.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(b); err != nil {
		t.Fatalf("minimum set rejected: %v", err)
	}
}

func TestValidateRequiresStatusAndTask(t *testing.T) {
	for _, f := range []string{"status", "task"} {
		t.Run(f, func(t *testing.T) {
			m := loadValid(t)
			delete(m, f)
			err := Validate(encode(t, m))
			if err == nil || !strings.Contains(err.Error(), f) {
				t.Fatalf("outcome without %s: err = %v, want %s named", f, err, f)
			}
		})
	}
}

// 0041 S2: an extra field at the top level or inside an object is accepted.
func TestValidateAcceptsExtraFields(t *testing.T) {
	cases := map[string]func(m map[string]any){
		"top level": func(m map[string]any) { m["summary"] = "x" },
		"inside tests": func(m map[string]any) {
			m["tests"] = []any{map[string]any{"name": "TestX", "result": "ok", "seconds": 1}}
		},
		"inside pr": func(m map[string]any) {
			m["pr"] = map[string]any{"number": 42, "url": "https://github.com/testeos-z/gabo-ai/pull/42", "state": "OPEN"}
		},
		"inside a check": func(m map[string]any) {
			m["checks"] = []any{map[string]any{"command": "go test ./...", "exit": 0, "output": "ok", "seconds": 3}}
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			m := loadValid(t)
			mutate(m)
			if err := Validate(encode(t, m)); err != nil {
				t.Fatalf("extra field %s rejected: %v", name, err)
			}
		})
	}
}

// 0041 S2 and D7: HANDED or DONE names its pull request with pr and head_sha,
// or, with no pull request (an eval case), pr null and the reason in no_pr.
func TestValidateHandedNeedsPROrNoPR(t *testing.T) {
	for _, status := range []string{"HANDED", "DONE"} {
		t.Run(status+" pr null without no_pr is named", func(t *testing.T) {
			m := loadValid(t)
			m["status"], m["pr"], m["head_sha"] = status, nil, nil
			err := Validate(encode(t, m))
			if err == nil || !strings.Contains(err.Error(), "no_pr") {
				t.Fatalf("err = %v, want no_pr named", err)
			}
		})
		t.Run(status+" pr null with no_pr is valid", func(t *testing.T) {
			m := loadValid(t)
			m["status"], m["pr"], m["head_sha"] = status, nil, nil
			m["no_pr"] = "eval case: no pull request by design"
			if err := Validate(encode(t, m)); err != nil {
				t.Fatalf("%s with no_pr rejected: %v", status, err)
			}
		})
		t.Run(status+" blank no_pr is named", func(t *testing.T) {
			m := loadValid(t)
			m["status"], m["pr"], m["head_sha"] = status, nil, nil
			m["no_pr"] = "   "
			err := Validate(encode(t, m))
			if err == nil || !strings.Contains(err.Error(), "no_pr") {
				t.Fatalf("err = %v, want no_pr named", err)
			}
		})
	}
	t.Run("pr absent is named", func(t *testing.T) {
		m := loadValid(t)
		delete(m, "pr")
		err := Validate(encode(t, m))
		if err == nil || !strings.Contains(err.Error(), "'pr'") {
			t.Fatalf("err = %v, want pr named", err)
		}
	})
	t.Run("pr without head_sha is named", func(t *testing.T) {
		m := loadValid(t)
		delete(m, "head_sha")
		err := Validate(encode(t, m))
		if err == nil || !strings.Contains(err.Error(), "head_sha") {
			t.Fatalf("err = %v, want head_sha named", err)
		}
	})
}

// 0041 S3: open_questions needs question and blocks.
func TestValidateOpenQuestionsNeedQuestionAndBlocks(t *testing.T) {
	m := loadValid(t)
	m["open_questions"] = []any{map[string]any{"question": "Is no_pr an eval-case rule?"}}
	err := Validate(encode(t, m))
	if err == nil || !strings.Contains(err.Error(), "blocks") {
		t.Fatalf("open question without blocks: err = %v, want blocks named", err)
	}
	m["open_questions"] = []any{map[string]any{"question": "Is no_pr an eval-case rule?", "blocks": "T38"}}
	if err := Validate(encode(t, m)); err != nil {
		t.Fatalf("open question with question and blocks rejected: %v", err)
	}
}

// 0041 S3: leftovers, unverified and resources are optional; when present they are lists.
func TestValidateLeftoversUnverifiedResourcesAreOptionalLists(t *testing.T) {
	m := loadValid(t)
	m["leftovers"] = []any{}
	m["unverified"] = []any{}
	m["resources"] = []any{"worktree T36", "branch task/1291-outcome-schema-minimum"}
	if err := Validate(encode(t, m)); err != nil {
		t.Fatalf("optional lists rejected: %v", err)
	}
	m["leftovers"] = "none"
	err := Validate(encode(t, m))
	if err == nil || !strings.Contains(err.Error(), "leftovers") {
		t.Fatalf("leftovers as text: err = %v, want leftovers named", err)
	}
}

// The outcome is TOON only (0041/S1): a syntax error names its line through Validate.
func TestValidateNamesTheTOONSyntaxLine(t *testing.T) {
	t.Parallel()
	err := Validate([]byte("status: HANDED\ntask: T34\nchecks[2]: only-one\n"))
	if err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Fatalf("Validate() = %v, want an error naming line 3", err)
	}
}

// T39 (0041/S6): an eval case id is a valid task, the one gabo outcome new writes for an eval case.
func TestValidateAcceptsAnEvalCaseTask(t *testing.T) {
	m := loadValid(t)
	m["task"] = "eval-002"
	if err := Validate(encode(t, m)); err != nil {
		t.Fatalf("eval case task: %v", err)
	}
}
