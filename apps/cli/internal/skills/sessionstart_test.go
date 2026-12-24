package skills

import (
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Intent 0047 S31: both plugins wire the session-start notice, once per start
// or resume.
func TestPluginsWireTheSessionStartNotice(t *testing.T) {
	t.Parallel()
	requireCodexHook(t, "SessionStart", "startup|resume", "gabo-session-start.sh")
	hooks, _ := readJSON(t, pluginDir+"/hooks/hooks.json")["hooks"].(map[string]any)
	groups, _ := hooks["SessionStart"].([]any)
	if len(groups) != 1 {
		t.Fatalf("hooks.json SessionStart %v, want one group", hooks["SessionStart"])
	}
	group, _ := groups[0].(map[string]any)
	cmds, _ := group["hooks"].([]any)
	if group["matcher"] != "startup|resume" || len(cmds) != 1 {
		t.Fatalf("SessionStart group %v", group)
	}
	cmd, _ := cmds[0].(map[string]any)
	if want := `bash "${CLAUDE_PLUGIN_ROOT}/scripts/gabo-session-start.sh"`; cmd["type"] != "command" || cmd["command"] != want {
		t.Fatalf("SessionStart hook %v, want command %s", cmd, want)
	}
}

func TestSessionStartHookScripts(t *testing.T) {
	if testing.Short() {
		t.Skip("shell tests skipped in -short mode")
	}
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skipf("bash not found: %v", err)
	}
	for _, dir := range []string{pluginDir, codexPluginDir} {
		test := filepath.Join(repoRoot, dir, "scripts", "tests", "gabo-session-start.test.sh")
		if out, err := exec.Command("bash", test).CombinedOutput(); err != nil {
			t.Errorf("%s: %v\n%s", test, err, out)
		}
	}
}

// OpenCode has no session-start channel for the guard plugin, so the first step
// of gabo-assistant shows the notice there, and nobody shows it twice.
func TestAssistantShowsTheVersionNoticeFirst(t *testing.T) {
	t.Parallel()
	b, err := fs.ReadFile(Catalog(), "gabo-assistant/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(b), "## Session Start\n")
	first, _, _ := strings.Cut(rest, "\n1. ")
	for _, want := range []string{"`gabo check --session-start`", "`gabo notice:`", "On Pi the gabo extension shows it", "never blocks"} {
		if !strings.Contains(first, want) {
			t.Errorf("the first step of Session Start does not say %q", want)
		}
	}
}
