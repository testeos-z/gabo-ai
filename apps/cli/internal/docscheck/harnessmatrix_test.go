package docscheck

import (
	"strings"
	"testing"
)

// Owner request after intent 0038: the harness x function matrix is in the
// README, and the feature matrix no longer says Pi and OpenCode lack the
// post-write hook.
func TestREADMEHasTheHarnessFunctionMatrix(t *testing.T) {
	body := read(t, "README.md")
	i := strings.Index(body, "### Harness parity matrix")
	if i < 0 {
		t.Fatal("README.md: no \"### Harness parity matrix\" heading")
	}
	section := body[i:]
	if j := strings.Index(section[3:], "\n## "); j >= 0 {
		section = section[:j+3]
	}
	for _, want := range []string{
		"Claude Code", "Codex", "Pi", "OpenCode",
		"Plugin or package", "Subagents", "Pre-write hook", "Pre-command hook",
		"Post-write hook", "Credentials protection", "Turn cap", "Reviewer role", "Direct sessions",
		"docs/harness-parity-roadmap.md", "docs/compatibility.md",
	} {
		if !strings.Contains(section, want) {
			t.Errorf("README.md harness parity matrix: missing %q", want)
		}
	}
}

func TestFeatureMatrixCheckRowKnowsThePostWriteHooks(t *testing.T) {
	body := read(t, "docs/feature-matrix.md")
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "| `gabo check` |") {
			if strings.Contains(line, "no post-write hook") {
				t.Errorf("docs/feature-matrix.md: gabo check row still says there is no post-write hook: %s", line)
			}
			return
		}
	}
	t.Fatal("docs/feature-matrix.md: no gabo check row")
}
