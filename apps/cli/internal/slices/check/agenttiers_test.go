package check

import (
	"strings"
	"testing"
)

// Intent 0047 S5 (plan T1): a models.agents id that is not in agents.yaml
// fails gabo check naming the key; an id of agents.yaml, the main session
// included, passes.
func TestCheckRefusesUnknownModelAgent(t *testing.T) {
	t.Parallel()
	built := claudeBuilt(t, "1.2.3")
	bad := validConfig + "models:\n  agents:\n    gabo-worker-coder: fast\n    gabo-nobody: deep\n"
	rep := runModels(t, built, goodUser(), bad, "")
	wantFailed(t, rep, "✗ models.agents.gabo-nobody: unknown agent; name an id of agents.yaml")
	if strings.Contains(joined(rep), "models.agents.gabo-worker-coder") {
		t.Errorf("a known agent id is reported:\n%s", joined(rep))
	}

	good := validConfig + "models:\n  agents:\n    gabo-worker-coder: fast\n    gabo-assistant: session\n  tiers:\n    claude:\n      fast: haiku\n"
	wantPassed(t, runModels(t, built, goodUser(), good, ""), PassedLine)
}
