package agentsbuild_test

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild/agentsbuildtest"
)

const (
	buildNow     = "20261223T100000Z"
	buildPrelock = ".claude/agents/gabo-worker-coder.md"
	buildOld     = "---\nname: gabo-worker-coder\ngabo-version: 0.22.0\n---\nold body\n"
)

// buildOptions are the options of a build at a fixed time, so the backup folder is known.
func buildOptions(replace bool) agentsbuild.Options {
	return agentsbuild.Options{
		ReplacePrelock: replace,
		Now:            func() time.Time { return time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC) },
	}
}

// runWith is build with options: the same lock carrying, and the same Run as init's agent step.
func runWith(t *testing.T, p *agentsbuildtest.Project, opt agentsbuild.Options) (agentsbuild.Set, error) {
	t.Helper()
	lock := &kerneltest.AgentsLock{}
	set, err := agentsbuild.NewUseCase(p.Tree, p, lock, fakes(), "0.23.0").WithOptions(opt).Run("")
	if lock.Saves > 0 {
		p.Tree[agentslock.Path] = &fstest.MapFile{Data: lock.Data, Mode: 0o644}
	}
	return set, err
}

// The edited file of an earlier build stays, is named, and the exit is an error (D18 a).
func TestBuildKeepsEditedLockedFile(t *testing.T) {
	t.Parallel()
	const edited = ".pi/agents/gabo-coder.md"
	p := project(nil)
	if _, err := runWith(t, p, buildOptions(false)); err != nil {
		t.Fatal(err)
	}
	p.Tree[edited].Data = []byte("my own text")
	set, err := runWith(t, p, buildOptions(false))
	if err != nil {
		t.Fatalf("Run error = %v", err)
	}
	if got := content(p, edited); got != "my own text" {
		t.Fatalf("edited file was replaced: %q", got)
	}
	if !slices.Equal(set.Edited, []string{edited}) {
		t.Fatalf("edited = %v, want %s", set.Edited, edited)
	}
	if !slices.Contains(set.Notes, edited+" edited since the last build; left unchanged") {
		t.Fatalf("notes = %v, want the edited warning", set.Notes)
	}
	if !slices.Equal(set.Blocking, []string{edited}) {
		t.Fatalf("blocking = %v, want the edited file", set.Blocking)
	}
}

// A pre-lock file stays without --replace-prelock; with it, a copy goes to the
// backup folder first and the backup folder is gitignored (D18 b, S15).
func TestBuildReplacesPrelockOnlyWithFlag(t *testing.T) {
	t.Parallel()
	p := project(map[string]string{buildPrelock: buildOld})
	set, err := runWith(t, p, buildOptions(false))
	if err != nil {
		t.Fatal(err)
	}
	if got := content(p, buildPrelock); got != buildOld {
		t.Fatalf("pre-lock file changed without the flag: %q", got)
	}
	if !slices.ContainsFunc(set.Notes, func(n string) bool {
		return strings.HasPrefix(n, buildPrelock+" built before agents.lock")
	}) || !slices.Equal(set.Blocking, []string{buildPrelock}) {
		t.Fatalf("notes = %v, blocking = %v; want the pre-lock warning and the file blocking", set.Notes, set.Blocking)
	}
	var ignored []string
	opt := buildOptions(true)
	opt.Ignore = func(e string) error { ignored = append(ignored, e); return nil }
	if _, err := runWith(t, p, opt); err != nil {
		t.Fatal(err)
	}
	if got := content(p, buildPrelock); got == buildOld {
		t.Fatal("pre-lock file was not replaced with the flag")
	}
	backup := agentsbuild.BackupDir("20261223T100000Z") + "/" + buildPrelock
	if got := content(p, backup); got != buildOld {
		t.Fatalf("backup %s = %q, want the old bytes", backup, got)
	}
	if !slices.Equal(ignored, []string{agentsbuild.BackupIgnore}) {
		t.Fatalf("gitignore entries = %v, want %s", ignored, agentsbuild.BackupIgnore)
	}
}

// A file with no lock row and no stamp is kept with its warning and no error (D18 c).
func TestBuildKeepsUnlockedFileWithoutStamp(t *testing.T) {
	t.Parallel()
	const hand = "hand written, no stamp\n"
	p := project(map[string]string{buildPrelock: hand})
	set, err := runWith(t, p, buildOptions(true))
	if err != nil {
		t.Fatalf("Run error = %v; the warning must not change the exit code", err)
	}
	if got := content(p, buildPrelock); got != hand {
		t.Fatalf("unstamped file was replaced: %q", got)
	}
	if len(set.Blocking) != 0 {
		t.Fatalf("blocking = %v, want none", set.Blocking)
	}
	if !slices.ContainsFunc(set.Notes, func(n string) bool {
		return strings.HasPrefix(n, buildPrelock) && strings.Contains(n, "is not in agents.lock")
	}) {
		t.Fatalf("notes = %v, want the not-in-agents.lock warning", set.Notes)
	}
}

// A file whose bytes already equal the render gets its lock row and is not kept:
// a second run finishes a stopped one (D18, the lock is written last).
func TestBuildAdoptsFileThatMatchesTheRender(t *testing.T) {
	t.Parallel()
	const path = ".pi/agents/gabo-coder.md"
	p := project(nil)
	if _, err := runWith(t, p, buildOptions(false)); err != nil {
		t.Fatal(err)
	}
	delete(p.Tree, agentslock.Path)
	set, err := runWith(t, p, buildOptions(false))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := rows(t, p)[path+"#gabo-coder"]; !ok {
		t.Fatalf("no lock row for %s after the second run", path)
	}
	if slices.ContainsFunc(set.Notes, func(n string) bool { return strings.HasPrefix(n, path) }) {
		t.Fatalf("notes = %v, want no warning for a file that matches the render", set.Notes)
	}
}
