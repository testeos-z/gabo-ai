package skills

import (
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
)

// Intent 0036 S11 (plan T13): gabo-status is invocable in Claude Code and Pi.
// It joins main_session.skills, the assistant template and block name it, and
// the Claude Code and Pi runtime skills cite the T12 probe of the invocation
// form and the discovery directory. Codex and OpenCode get no entry here.
func TestGaboStatusHasRuntimeEntries(t *testing.T) {
	t.Parallel()
	files := embeddedByPath(t)
	spec := files[agentspec.Dir+"/agents.yaml"]
	if !strings.Contains(spec, "skills: [gabo-assistant, gabo-cycle, gabo-wave-report, gabo-status, gabo-status-wave, gabo-status-task, gabo-workers]") {
		t.Error("agents.yaml: main_session.skills does not list gabo-status")
	}
	for _, p := range []string{agentspec.Dir + "/agents/gabo-assistant.md", agentspec.Dir + "/agents/gabo-assistant-block.md"} {
		if !strings.Contains(files[p], "gabo-status") {
			t.Errorf("%s: does not name gabo-status", p)
		}
	}
	claude := files["gabo-runtime-claude/SKILL.md"]
	for _, s := range []string{"/gabo-status", ".claude/skills/gabo-status", "docs/product/intents/0036-learned-work-conventions/probes.md"} {
		if !strings.Contains(claude, s) {
			t.Errorf("gabo-runtime-claude/SKILL.md: missing %q", s)
		}
	}
	pi := files["gabo-runtime-pi/SKILL.md"] + files["gabo-runtime-pi/references/main-session-entry.md"]
	for _, s := range []string{"/skill:gabo-status", ".agents/skills/gabo-status", "project-trust", "docs/product/intents/0036-learned-work-conventions/probes.md"} {
		if !strings.Contains(pi, s) {
			t.Errorf("gabo-runtime-pi/SKILL.md: missing %q", s)
		}
	}
}
