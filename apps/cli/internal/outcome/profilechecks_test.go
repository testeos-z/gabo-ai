package outcome

import (
	"strings"
	"testing"
)

// T16 acceptance (intent 0041 S8): the outcome schema accepts the checks of
// each worker profile's done contract, each with its command, output and an
// integer exit; a profile check without its exit is refused.
func TestValidateAcceptsTheChecksOfEachProfile(t *testing.T) {
	t.Parallel()
	checks := map[string]string{
		"code":   "go -C apps/cli test ./...",
		"design": "DESIGN.md rule checked on the changed screen",
		"math":   "rubric item scored with the scratch script",
		"docs":   "gabo check on the changed documents",
	}
	for profile, command := range checks {
		m := loadValid(t)
		m["checks"] = []any{map[string]any{"command": command, "exit": 0.0, "output": "pass"}}
		if err := Validate(encode(t, m)); err != nil {
			t.Errorf("%s: outcome with its done contract checks rejected: %v", profile, err)
		}
	}
}

func TestValidateRefusesAProfileCheckWithoutItsExit(t *testing.T) {
	t.Parallel()
	m := loadValid(t)
	m["checks"] = []any{map[string]any{"command": "gabo check on the changed documents", "output": "pass"}}
	if err := Validate(encode(t, m)); err == nil || !strings.Contains(err.Error(), "exit") {
		t.Errorf("a profile check without its exit: err = %v", err)
	}
}
