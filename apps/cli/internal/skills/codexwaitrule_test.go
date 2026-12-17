package skills

import (
	"strings"
	"testing"
)

// Issue #935: on Codex an idle main session is never woken by a subagent
// outcome, so the Codex runtime skill states the wait rule and the shared
// skills no longer promise the wake without qualification.
func TestCodexRuntimeStatesTheWaitRule(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-runtime-codex/SKILL.md")
	requireIn(t, "gabo-runtime-codex/SKILL.md", doc, []string{
		"## Waiting for Subagents",
		"collaboration.wait_agent",
		"timeout_ms 3600000",
		"repeat it on a timeout",
		"list_agents before it ends a turn",
		"Claude Code and Pi behavior is unchanged",
	})
}

func TestWakeRuleIsEngineDependent(t *testing.T) {
	t.Parallel()
	want := map[string][]string{
		"gabo-cycle/SKILL.md": {
			"on Claude Code and Pi the runtime",
			"on Codex follow the Codex wait rule of `gabo-runtime-codex`",
		},
		// The assistant's Wave Start names no engine (assistant_test.go).
		"gabo-assistant/SKILL.md": {
			"The wake is engine-dependent",
			"follow the wait rule of the session engine's runtime skill (`gabo-runtime-<engine>`)",
		},
	}
	for name, phrases := range want {
		doc := assistantDocFor(t, name)
		requireIn(t, name, doc, phrases)
		if strings.Contains(doc, "the runtime delivers each finished coder's outcome to this session and wakes it, and each wake") {
			t.Fatalf("%s: still promises the wake without qualification", name)
		}
	}
}
