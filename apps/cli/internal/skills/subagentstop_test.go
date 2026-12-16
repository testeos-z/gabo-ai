package skills

import (
	"os"
	"strings"
	"testing"
)

// S27 point 4: the Claude Code plugin blocks a gabo coder's stop through gabo
// outcome stop; the hook file names the script that runs it.
func TestClaudePluginBlocksCoderStopWithTheOutcomeCheck(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("../../../../plugins/claude-code/hooks/hooks.json")
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	if !strings.Contains(text, `"SubagentStop"`) || !strings.Contains(text, "gabo-outcome-stop.sh") {
		t.Fatalf("hooks.json has no SubagentStop hook running gabo-outcome-stop.sh")
	}
}

// S27 point 4: the coder skill tells the worker that its final report carries the
// validated object, checked by the session-end hook where the engine has one.
func TestCoderSkillNamesTheSessionEndOutcomeCheck(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("gabo-coder/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	for _, want := range []string{"SubagentStop", "gabo outcome validate", "fenced"} {
		if !strings.Contains(text, want) {
			t.Fatalf("gabo-coder SKILL.md does not name %q", want)
		}
	}
}
