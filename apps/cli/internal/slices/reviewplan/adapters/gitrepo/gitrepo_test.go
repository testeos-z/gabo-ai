package gitrepo

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/execrunner"
)

// gitIn runs git in dir with a fixed identity and fails the test on error.
func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.test",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.test")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// fixture: main holds gabo.yaml, docs/old.md and apps/x.go at its base commit;
// feat renames docs/old.md, adds apps/y.go and deletes apps/x.go; main then
// adds main_only.md after the branch point.
func fixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, dir, "init", "-q", "-b", "main")
	gitIn(t, dir, "config", "commit.gpgsign", "false")
	write("gabo.yaml", "version: 1\n")
	write("docs/old.md", "# old\n")
	write("apps/x.go", "package x\n")
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	gitIn(t, dir, "switch", "-q", "-c", "feat")
	gitIn(t, dir, "mv", "docs/old.md", "docs/new.md")
	gitIn(t, dir, "rm", "-q", "apps/x.go")
	write("apps/y.go", "package y\n")
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "feat")
	gitIn(t, dir, "switch", "-q", "main")
	write("main_only.md", "main\n")
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "main moves")
	return dir
}

func TestCommitResolvesARefAndRejectsAnUnknownOne(t *testing.T) {
	t.Parallel()
	g := Git{Runner: execrunner.New(), Dir: fixture(t)}
	sha, err := g.Commit("feat")
	if err != nil || len(sha) != 40 {
		t.Fatalf("Commit(feat) = %q, %v; want a 40-character sha", sha, err)
	}
	if _, err := g.Commit("nope"); err == nil || !strings.Contains(err.Error(), "nope") {
		t.Fatalf("Commit(nope) error = %v, want one that names nope", err)
	}
}

func TestFileReadsThePathAtTheCommit(t *testing.T) {
	t.Parallel()
	g := Git{Runner: execrunner.New(), Dir: fixture(t)}
	main, _ := g.Commit("main")
	feat, _ := g.Commit("feat")
	body, err := g.File(main, "docs/old.md")
	if err != nil || string(body) != "# old\n" {
		t.Fatalf("File(main, docs/old.md) = %q, %v", body, err)
	}
	if _, err := g.File(feat, "docs/old.md"); err == nil {
		t.Fatal("File(feat, docs/old.md) succeeded, but the branch renamed it")
	}
}

// S5: the changes run from the merge base to the head, so main's later commit is not a change of the range.
func TestChangesAreFromTheMergeBaseToTheHead(t *testing.T) {
	t.Parallel()
	g := Git{Runner: execrunner.New(), Dir: fixture(t)}
	base, _ := g.Commit("main")
	head, _ := g.Commit("feat")
	changes, err := g.Changes(base, head)
	if err != nil {
		t.Fatalf("Changes: %v", err)
	}
	var got []string
	for _, c := range changes {
		got = append(got, strings.TrimSpace(fmt.Sprintf("%s %s %s", c.Kind, c.Path, c.OldPath)))
	}
	want := []string{"deleted apps/x.go", "added apps/y.go", "renamed docs/new.md docs/old.md"}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("Changes = %q, want %q", got, want)
	}
}
