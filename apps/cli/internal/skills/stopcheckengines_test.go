package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Intent 0041 S7 (plan T42): an engine whose coder stop gabo cannot check reads
// "not run: <engine> has no stop hook" in the cycle report, never a pass. Claude Code
// is the only engine with a SubagentStop hook (plugins/claude-code/hooks/hooks.json).
func TestCycleReportNamesEnginesWithoutStopHook(t *testing.T) {
	t.Parallel()
	catalog := readCatalog(t, "gabo-cycle/SKILL.md")
	if !strings.Contains(catalog, "SubagentStop") {
		t.Error("gabo-cycle does not name the Claude Code SubagentStop hook")
	}
	for _, engine := range []string{"codex", "opencode", "pi"} {
		want := "not run: " + engine + " has no stop hook"
		if !strings.Contains(catalog, want) {
			t.Errorf("gabo-cycle does not carry the line %q", want)
		}
	}
}

// Intent 0041 S7 (plan T42): the Codex plugin ships no Stop hook, so the cycle report's
// "not run: codex has no stop hook" line is true. A Stop event added here must move that
// line in the same change.
func TestCodexPluginShipsNoStopHook(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile(filepath.Join(repoRoot, "plugins/codex/hooks/hooks.codex.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "\"Stop\"") {
		t.Error("plugins/codex/hooks/hooks.codex.json ships a Stop hook: update the cycle report line for codex")
	}
}
