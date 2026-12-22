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

// Intent 0047 S8, D13: a Claude tier value that is not an alias fails, in the
// team file or in a user layer, even when a higher layer overrides it; the
// aliases and the other engines' free text pass.
func TestCheckClaudeTierAliases(t *testing.T) {
	t.Parallel()
	built := claudeBuilt(t, "1.2.3")
	const line = "✗ models.tiers.claude.fast: Claude launches take aliases only (haiku, sonnet, opus, inherit)"
	tiers := func(v string) string { return "models:\n  tiers:\n    claude:\n      fast: " + v + "\n" }
	for name, tc := range map[string]struct{ team, local string }{
		"team":            {tiers("claude-haiku-x"), ""},
		"user layer":      {"", tiers("claude-haiku-x")},
		"overridden team": {tiers("claude-haiku-x"), tiers("haiku")},
		"both layers":     {tiers("claude-haiku-x"), tiers("claude-haiku-y")},
	} {
		rep := runModels(t, built, goodUser(), validConfig+tc.team, tc.local)
		wantFailed(t, rep, line)
		if n := strings.Count(joined(rep), line); n != 1 {
			t.Errorf("%s: the alias failure is printed %d times, want 1:\n%s", name, n, joined(rep))
		}
	}
	for _, alias := range []string{"haiku", "sonnet", "opus", "inherit", "null"} {
		wantPassed(t, runModels(t, built, goodUser(), validConfig+tiers(alias), ""), PassedLine)
	}
	wantPassed(t, runModels(t, built, goodUser(), validConfig+"models:\n  tiers:\n    codex:\n      fast: gpt-x\n", ""), PassedLine)
}

// Intent 0047 S19: gabo check prints the deprecation of models.<engine>.<role>
// once and does not fail for it.
func TestCheckWarnsOnceOnDeprecatedRoleModels(t *testing.T) {
	t.Parallel()
	const extra = "models:\n  claude:\n    coder: haiku\n    pm: sonnet\n"
	const line = "! models.<engine>.<role> is deprecated; use models.agents and models.tiers"
	rep := runModels(t, claudeBuiltModels(t, "1.2.3", teamConfig(t, extra)), goodUser(), validConfig+extra, "models:\n  claude:\n    coder: opus\n")
	if rep.Failed {
		t.Errorf("report failed:\n%s", joined(rep))
	}
	if n := strings.Count(joined(rep), line); n != 1 {
		t.Errorf("deprecation printed %d times, want 1:\n%s", n, joined(rep))
	}
}
