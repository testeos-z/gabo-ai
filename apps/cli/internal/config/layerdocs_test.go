package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readDoc(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot, rel))
	if err != nil {
		t.Fatalf("%s: %v", rel, err)
	}
	return string(b)
}

func requireAll(t *testing.T, name, doc string, want []string) {
	t.Helper()
	for _, s := range want {
		if !strings.Contains(doc, s) {
			t.Errorf("%s: missing %q", name, s)
		}
	}
}

// Intent 0034 S5, S11 (plan T9): the public README describes the three
// layers, the three key classes, gabo.local.yaml and gabo config show.
func TestLayerDocsDescribeThreeLayersAndClasses(t *testing.T) {
	t.Parallel()
	readme := readDoc(t, "README.md")
	requireAll(t, "README.md", readme, []string{
		"`gabo.local.yaml`",
		"~/.config/gabo/config.yaml",
		"lowest to highest",
		"team-locked",
		"team default, user-overridable",
		"personal",
		"`gabo.local.yaml`, else the global user file, else `gabo.yaml`",
		"`limits.allowed_engines`",
		"`limits.allowed_providers`",
		"`limits.max_parallelism`",
		"`gabo config show`",
		"`local`, `user`, `project` or `default`",
		"gitignored",
		"`gabo check` fails when the file is tracked",
	})
	if strings.Contains(readme, "The project file overrides the user file key by key") {
		t.Error("README.md: still states the old project-wins rule for every key")
	}
	if strings.Contains(readme, "The CLI has four commands") {
		t.Error("README.md: still says the CLI has four commands")
	}
}

// Intent 0034 D2 (plan T9): the release note states the precedence flip for
// the three keys whose winner changed.
func TestReleaseNoteStatesPrecedenceFlip(t *testing.T) {
	t.Parallel()
	note := readDoc(t, "docs/releases/v0.7.0.md")
	requireAll(t, "docs/releases/v0.7.0.md", note, []string{
		"`runtimes.assistant`",
		"`runtimes.coder`",
		"`parallelism`",
		"`gabo.local.yaml` > global user file > `gabo.yaml`",
		"before this release the project file won",
		"`gabo config show`",
		"`limits.max_parallelism`",
	})
}
