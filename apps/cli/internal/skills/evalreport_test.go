package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Intent 0040 S27 point 3 (plan T44): the runner's report gate reads the
// coder's outcome object only through gabo outcome validate, the validator the
// cycle gates and the reviewer use; no other parser of the outcome remains in
// the script. The methodology fields the gate needs are in the S7 schema.
func TestEvalRunnerGateCallsOnlyTheOutcomeValidator(t *testing.T) {
	t.Parallel()
	script, err := os.ReadFile(filepath.Join(evalRunnerSkill, "scripts", "eval-run.sh"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(script)
	requireIn(t, "eval-run.sh", text, []string{
		`outcome validate ${specs[@]+"${specs[@]}"} "$f"`,
		"gabo-outcome.toon",
		`--spec "$s"`,
	})
	// The former prose parser and its field list are gone.
	for _, gone := range []string{"report_gap", "gate_fields", "line missing", `"odd:" "spec S"`, "start with its label"} {
		if strings.Contains(text, gone) {
			t.Errorf("eval-run.sh still parses the prose outcome: %q", gone)
		}
	}
}

// The skill documents the method-evidence rule and its refusal form (S5).
func TestEvalRunnerSkillStatesTheMethodEvidence(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile(filepath.Join(evalRunnerSkill, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	requireIn(t, "gabo-eval-runner/SKILL.md", string(b), []string{
		"## Method evidence",
		"`gabo outcome validate`",
		"`gabo-outcome.toon`",
		"`fail: outcome object missing (gabo-outcome.toon)`",
		"`fail: outcome invalid: <first failing field>`",
		"`fail: outcome validator not available (<gabo> outcome validate)`",
		"`--spec`",
		"`not run: <reason>`",
		"`fail: check <cmd> failed (exit <n>)`",
		"`GABO_EVAL_GABO`",
	})
}
