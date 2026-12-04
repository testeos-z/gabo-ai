package main

import (
	"os"
	"strings"
	"testing"
)

// showRows runs config show and returns its lines keyed by the first column.
func showRows(t *testing.T, args ...string) map[string][]string {
	t.Helper()
	stdout, _, err := runConfig(t, append([]string{"show"}, args...)...)
	if err != nil {
		t.Fatalf("config show: %v", err)
	}
	got := map[string][]string{}
	for _, l := range strings.Split(strings.TrimSuffix(stdout, "\n"), "\n") {
		f := strings.Split(l, "\t")
		got[f[0]] = f
	}
	return got
}

// S11, T15: one row per (engine, role) with a value: key, value, source layer
// and how the value is applied.
func TestConfigShowListsEngineRoleRowsWithSourceAndChannel(t *testing.T) {
	project := configEnv(t, "models:\n  codex:\n    coder: g1\n", "models:\n  claude:\n    coder: opus\n")
	appendFile(t, project+"/gabo.yaml", "models:\n  claude:\n    coder: sonnet\n    pm: sonnet\n  codex:\n    pm: m1\n")
	rows := showRows(t)
	for key, want := range map[string]string{
		"models.claude.coder": "opus\tlocal\tlaunch",
		"models.claude.pm":    "sonnet\tproject\tagent file",
		"models.codex.coder":  "g1\tuser\tlaunch",
		"models.codex.pm":     "m1\tproject\tagent file",
	} {
		f, ok := rows[key]
		if !ok || len(f) != 4 || strings.Join(f[1:], "\t") != want {
			t.Errorf("%s = %q, want %q", key, f, want)
		}
	}
	if _, ok := rows["models.claude.frontend"]; ok {
		t.Error("a (engine, role) with no value must have no row")
	}
}

func TestConfigShowReportsWhatIsNotApplied(t *testing.T) {
	project := configEnv(t, "", "")
	appendFile(t, project+"/gabo.yaml", `models:
  pi:
    coder: p1
  claude:
    reviewer: sonnet
    pm: sonnet
    coder: sonnet
  opencode:
    coder: anthropic/x
    pm: anthropic/x
    assistant: anthropic/x
effort:
  claude:
    coder: high
  codex:
    coder: high
  pi:
    coder: high
  opencode:
    pm: high
    coder: high
provider:
  claude:
    coder: anthropic
  opencode:
    pm: anthropic
`)
	local := "models:\n  claude:\n    coder: claude-opus-4-1\n  opencode:\n    coder: anthropic/y\n    assistant: anthropic/y\neffort:\n  opencode:\n    pm: low\n    assistant: low\n  claude:\n    pm: high\n"
	writeFile(t, project+"/gabo.local.yaml", local)
	rows := showRows(t)
	for key, want := range map[string]string{
		"models.pi.coder":           "not applied: set it in your Pi profile",
		"models.claude.reviewer":    "not applied: no reviewer agent",
		"models.claude.coder":       "not applied at launch: alias only",
		"models.claude.pm":          "agent file",
		"models.opencode.coder":     "not applied at launch: subagent-mode agent",
		"models.opencode.assistant": "launch",
		"models.opencode.pm":        "agent file",
		"effort.opencode.pm":        "not applied at launch: subagent-mode agent",
		"effort.opencode.assistant": "launch (#variant of the model value)",
		"effort.codex.coder":        "agent file",
		"effort.pi.coder":           "not applied: set it in your Pi profile",
		"effort.claude.coder":       "not applied: a team effort is not written to the Claude agent file",
		"effort.claude.pm":          "launch",
		"provider.claude.coder":     "not applied: provider is read only by opencode",
		"provider.opencode.pm":      "agent file",
	} {
		f := rows[key]
		if len(f) != 4 || f[3] != want {
			t.Errorf("%s channel = %q, want %q", key, f, want)
		}
	}
	if f := rows["effort.opencode.assistant"]; len(f) == 4 && (f[1] != "low" || f[2] != "local") {
		t.Errorf("effort.opencode.assistant = %q, want low from local", f)
	}
}

func TestConfigShowOfOneEngineRoleKeyPrintsOnlyThatRow(t *testing.T) {
	project := configEnv(t, "", "")
	appendFile(t, project+"/gabo.yaml", "models:\n  claude:\n    coder: sonnet\n")
	stdout, _, err := runConfig(t, "show", "models.claude.coder")
	if err != nil || stdout != "models.claude.coder\tsonnet\tproject\tagent file\n" {
		t.Errorf("got %q, %v", stdout, err)
	}
	stdout, _, err = runConfig(t, "show", "models.claude.frontend")
	if err != nil || stdout != "models.claude.frontend\t\tdefault\t\n" {
		t.Errorf("unset key: got %q, %v", stdout, err)
	}
}

func appendFile(t *testing.T, path, s string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, string(b)+s)
}

func writeFile(t *testing.T, path, s string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}
