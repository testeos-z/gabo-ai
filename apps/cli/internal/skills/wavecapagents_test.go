package skills

import (
	"strings"
	"testing"
)

// Intent 0020 (plan T3): the optional turn limit reaches the built coder
// through a template slot (text only, no agents.yaml field), the Claude Code
// and OpenCode engine keys, and the coder's stop rule (PD7, PD11).
const turnSlot = "{{turn_limit_line}}"

func TestOnlyTheCoderTemplateCarriesTheTurnLimitSlot(t *testing.T) {
	t.Parallel()
	for path, body := range embeddedByPath(t) {
		if !strings.Contains(path, "/agents/") || !strings.HasSuffix(path, ".md") {
			continue
		}
		has := strings.Contains(body, turnSlot)
		if want := strings.HasSuffix(path, "/gabo-coder.md") || strings.HasSuffix(path, "/gabo-worker-coder.md"); has != want {
			t.Errorf("%s: carries %s = %v, want %v", path, turnSlot, has, want)
		}
		if has {
			own := false
			for _, l := range strings.Split(body, "\n") {
				if l == turnSlot {
					own = true
				}
			}
			if !own {
				t.Errorf("%s: %s is not on its own line", path, turnSlot)
			}
		}
	}
}

func TestAgentsSpecHasNoTurnLimitField(t *testing.T) {
	t.Parallel()
	spec := readCatalog(t, "gabo-agent-templates/agents.yaml")
	for _, s := range []string{"turn_limit", "max_coder_turns", "maxTurns", "steps"} {
		if strings.Contains(spec, s) {
			t.Errorf("agents.yaml: carries %q; the turn limit is a template slot, not a spec field (PD7)", s)
		}
	}
}

func TestCoderStopsAtItsTurnLimit(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-coder/SKILL.md", readCatalog(t, "gabo-coder/SKILL.md"), []string{
		"`turn limit: <n>`", "stops at it", "commits nothing new",
		"reports `STOPPED at turn limit` with its resources",
		"Max 4 fix rounds; then label the issue `needs-user`, report BLOCKED with the question.",
	})
}
