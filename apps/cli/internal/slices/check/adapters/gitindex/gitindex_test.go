package gitindex

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/execrunner"
)

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// Intent 0034 S6: a path is tracked when the index holds it.
func TestTracked(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	for _, name := range []string{"in.yaml", "out.yaml"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, dir, "add", "in.yaml")
	g := Git{Runner: execrunner.New(), Dir: dir}
	for rel, want := range map[string]bool{"in.yaml": true, "out.yaml": false, "missing.yaml": false} {
		if got, err := g.Tracked(rel); err != nil || got != want {
			t.Fatalf("Tracked(%s) = %v, %v; want %v, nil", rel, got, err, want)
		}
	}
}

// Outside a git repository the read fails; a leading dash is refused.
func TestTrackedErrors(t *testing.T) {
	g := Git{Runner: execrunner.New(), Dir: t.TempDir()}
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(g.Dir))
	if got, err := g.Tracked("a"); err == nil || got {
		t.Fatalf("Tracked outside a repository = %v, %v; want false and an error", got, err)
	}
	if got, err := g.Tracked("-a"); err == nil || got {
		t.Fatalf("Tracked(-a) = %v, %v; want false and an error", got, err)
	}
}
