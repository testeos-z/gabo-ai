package outcome

import (
	"regexp"
	"strings"
	"testing"
)

// S27 point 1: the outcome carries the nine methodology fields of the S19
// report gate next to the seven trace fields of S19 and the checks of S7.
var methodologyFields = []string{"odd", "spec", "contract", "tests", "integration", "checks", "commits", "verifier", "rdd"}

// Malformed values, one per field. Each must fail naming that field.
var malformedMethodology = map[string]any{
	"odd":         "RED only",
	"spec":        "S27",
	"contract":    "done",
	"tests":       7.0,
	"integration": true,
	"checks":      "go test ./...",
	"commits":     "abc123",
	"verifier":    3.0,
	"rdd":         "granted",
}

func TestValidateRequiresMethodologyFields(t *testing.T) {
	for _, f := range methodologyFields {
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

func TestValidateNamesMalformedMethodologyField(t *testing.T) {
	for f, bad := range malformedMethodology {
		t.Run(f, func(t *testing.T) {
			m := loadValid(t)
			m[f] = bad
			err := Validate(encode(t, m))
			if err == nil {
				t.Fatalf("outcome with malformed %s accepted", f)
			}
			// The failing value is named as a path line: "  <field>: ..." or "  <field>/...".
			if !regexp.MustCompile(`\n  ` + f + `[:/]`).MatchString(err.Error()) {
				t.Fatalf("error does not name %s as the failing field: %v", f, err)
			}
		})
	}
}

func TestValidateAcceptsMethodologyAlternatives(t *testing.T) {
	cases := map[string]func(m map[string]any){
		"odd exception": func(m map[string]any) {
			m["odd"] = map[string]any{"exception": "no deterministic test for a docs change", "checks": "go vet ./..."}
		},
		"not run fields": func(m map[string]any) {
			m["tests"] = "not run: no deterministic test"
			m["integration"] = "not run: unavailable runner"
			m["commits"] = "not run: no commit"
			m["rdd"] = "not run: rdd off"
		},
		"spec not covered with reason": func(m map[string]any) {
			m["spec"] = []any{map[string]any{"id": "S2", "status": "not covered", "reason": "eval deferred by the owner"}}
		},
		"integration not applicable": func(m map[string]any) {
			m["integration"] = map[string]any{"not_applicable": "no boundary crossed"}
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			m := loadValid(t)
			mutate(m)
			if err := Validate(encode(t, m)); err != nil {
				t.Fatalf("valid alternative rejected: %v", err)
			}
		})
	}
}

func TestValidateRejectsSpecNotCoveredWithoutReason(t *testing.T) {
	m := loadValid(t)
	m["spec"] = []any{map[string]any{"id": "S2", "status": "not covered"}}
	err := Validate(encode(t, m))
	if err == nil || !strings.Contains(err.Error(), "spec") {
		t.Fatalf("not covered spec without reason: err = %v", err)
	}
}

// Blocker fix: a "not run:" value is a reason only when real text follows the
// prefix; whitespace alone is not a reason (S27 point 1, S7).
var notRunFields = []string{"odd", "tests", "integration", "commits", "rdd", "contract", "verifier"}

func TestNotRunNeedsARealReason(t *testing.T) {
	for _, f := range notRunFields {
		for _, v := range []string{"not run:", "not run: ", "not run:    "} {
			t.Run(f+"/"+v, func(t *testing.T) {
				m := loadValid(t)
				m[f] = v
				err := Validate(encode(t, m))
				if err == nil {
					t.Fatalf("%s = %q accepted", f, v)
				}
				expectNamed(t, err, f)
			})
		}
	}
}

func TestNotApplicableNeedsARealReason(t *testing.T) {
	for _, f := range []string{"integration", "verifier"} {
		t.Run(f, func(t *testing.T) {
			m := loadValid(t)
			m[f] = map[string]any{"not_applicable": "   "}
			err := Validate(encode(t, m))
			if err == nil {
				t.Fatalf("%s not_applicable with spaces accepted", f)
			}
			expectNamed(t, err, f)
		})
	}
}

func TestVerifierForms(t *testing.T) {
	cases := map[string]any{
		"not run with reason": "not run: launched by the assistant",
		"named result":        map[string]any{"name": "go -C apps/cli test ./internal/outcome/", "result": "ok"},
		"not applicable":      map[string]any{"not_applicable": "no behavior change"},
	}
	for name, v := range cases {
		t.Run(name, func(t *testing.T) {
			m := loadValid(t)
			m["verifier"] = v
			if err := Validate(encode(t, m)); err != nil {
				t.Fatalf("valid verifier rejected: %v", err)
			}
		})
	}
	for name, v := range map[string]any{"bare string": "x", "plain result text": "ran the probes, all ok"} {
		t.Run("rejected "+name, func(t *testing.T) {
			m := loadValid(t)
			m["verifier"] = v
			err := Validate(encode(t, m))
			if err == nil {
				t.Fatalf("verifier %q accepted", v)
			}
			expectNamed(t, err, "verifier")
		})
	}
}

// expectNamed fails unless the error names field as a failing path line.
func expectNamed(t *testing.T, err error, field string) {
	t.Helper()
	if !regexp.MustCompile(`\n  ` + field + `[:/]`).MatchString(err.Error()) {
		t.Fatalf("error does not name %s as the failing field: %v", field, err)
	}
}
