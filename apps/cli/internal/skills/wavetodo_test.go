package skills

import (
	"strings"
	"testing"
)

// Intent 0040 S16, D8 (plan T27): during a wave the main session keeps the wave's
// todo list in the engine's native todo tool where the T26 probe verified one
// (Claude Code only) and as a printed checklist elsewhere; one global status item
// is kept, the list is updated at each state change, and the wave report says
// when the checklist fallback was used.
func gaboCycleWaveTodoText(t *testing.T) string {
	t.Helper()
	b, err := content.ReadFile("gabo-cycle/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestWaveTodoListUsesTheNativeToolOnClaudeCode(t *testing.T) {
	t.Parallel()
	text := gaboCycleWaveTodoText(t)
	for _, s := range []string{"Wave todo list", "Claude Code", "TaskCreate", "TaskUpdate", "TaskList"} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-cycle/SKILL.md: missing %q", s)
		}
	}
}

func TestWaveTodoListFallsBackToThePrintedChecklistElsewhere(t *testing.T) {
	t.Parallel()
	text := gaboCycleWaveTodoText(t)
	for _, s := range []string{"printed checklist", "Codex, OpenCode and Pi", "checklist fallback"} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-cycle/SKILL.md: missing %q", s)
		}
	}
}

func TestWaveTodoListKeepsOneGlobalStatusItemUpdatedAtEachStateChange(t *testing.T) {
	t.Parallel()
	text := gaboCycleWaveTodoText(t)
	for _, s := range []string{"one global status item", "at each state change"} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-cycle/SKILL.md: missing %q", s)
		}
	}
}

func TestWaveTodoOpenCodeMovesToItsNativeToolOnlyAfterALiveProbe(t *testing.T) {
	t.Parallel()
	text := gaboCycleWaveTodoText(t)
	for _, s := range []string{"todowrite", "live probe", "recorded on the task issue"} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-cycle/SKILL.md: missing %q", s)
		}
	}
}

func TestWaveTodoReportSaysWhenTheChecklistFallbackWasUsed(t *testing.T) {
	t.Parallel()
	text := gaboCycleWaveTodoText(t)
	for _, s := range []string{"todo list: native", "todo list: checklist fallback"} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-cycle/SKILL.md: report step missing %q", s)
		}
	}
}
