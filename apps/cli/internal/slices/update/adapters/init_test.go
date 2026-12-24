package adapters

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/selfupdate"
)

type fakeBinary struct {
	exe   string
	execs [][]string
	err   error
}

func (b *fakeBinary) Executable() (string, error) { return b.exe, nil }
func (b *fakeBinary) Writable(string) error       { return nil }
func (b *fakeBinary) Replace(string, []byte) error {
	return errors.New("replace must not run in a restart test")
}
func (b *fakeBinary) Exec(path string, args, env []string) error {
	b.execs = append(b.execs, slices.Concat([]string{path}, args, []string{"|"}, env))
	return b.err
}

func inDir(dir string) func() (string, error) {
	return func() (string, error) { return dir, nil }
}

// gitTop is a runner that answers git rev-parse --show-toplevel with top.
func gitTop(top string) *kerneltest.Runner {
	return &kerneltest.Runner{Handle: func(cmd kernel.Command) (kernel.Result, error) {
		if cmd.Name == "git" {
			return kernel.Result{Stdout: []byte(top + "\n")}, nil
		}
		return kernel.Result{}, errors.New("unexpected command " + cmd.Name)
	}}
}

// notARepo is a runner for a directory outside any repository.
func notARepo() *kerneltest.Runner {
	return &kerneltest.Runner{Result: kernel.Result{ExitCode: 128}}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestInProjectNeedsVersionOrConfig(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	empty := t.TempDir()
	if (Init{Dir: inDir(empty), Runner: notARepo()}).InProject(ctx) {
		t.Fatal("an empty directory is a gabo project")
	}
	if (Init{Dir: func() (string, error) { return "", errors.New("no cwd") }, Runner: notARepo()}).InProject(ctx) {
		t.Fatal("a directory that cannot be read is a gabo project")
	}

	withVersion := t.TempDir()
	writeFile(t, filepath.Join(withVersion, ".gabo", "VERSION"), "0.20.0\n")
	if !(Init{Dir: inDir(withVersion), Runner: notARepo()}).InProject(ctx) {
		t.Fatal(".gabo/VERSION alone must count as a gabo project")
	}

	withConfig := t.TempDir()
	writeFile(t, filepath.Join(withConfig, "gabo.yaml"), "version: 1\n")
	if !(Init{Dir: inDir(withConfig), Runner: notARepo()}).InProject(ctx) {
		t.Fatal("the project config alone must count as a gabo project")
	}
}

// A subdirectory of a project is in the project: init runs from the git top
// level, so the update must find the same project (S26).
func TestInProjectFromSubdirectoryUsesGitTopLevel(t *testing.T) {
	t.Parallel()
	top := t.TempDir()
	writeFile(t, filepath.Join(top, "gabo.yaml"), "version: 1\n")
	sub := filepath.Join(top, "apps", "web")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if !(Init{Dir: inDir(sub), Runner: gitTop(top)}).InProject(context.Background()) {
		t.Fatal("a subdirectory of a gabo project must be in the project")
	}
}

// The project is the git top level only, as in init: a marker in the
// subdirectory alone is not a project.
func TestInProjectUsesGitTopLevelOnly(t *testing.T) {
	t.Parallel()
	top := t.TempDir()
	sub := filepath.Join(top, "pkg")
	writeFile(t, filepath.Join(sub, "gabo.yaml"), "version: 1\n")
	if (Init{Dir: inDir(sub), Runner: gitTop(top)}).InProject(context.Background()) {
		t.Fatal("a marker in a subdirectory of a repository without one at its top level is not a project")
	}
}

// A subdirectory of a repository that has no project at its top level runs no init.
func TestSubdirectoryOfRepoWithoutProjectIsNotAProject(t *testing.T) {
	t.Parallel()
	top := t.TempDir()
	sub := filepath.Join(top, "src")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if (Init{Dir: inDir(sub), Runner: gitTop(top)}).InProject(context.Background()) {
		t.Fatal("a repository without a project config is not a gabo project from a subdirectory")
	}
}

// Outside a repository init uses the working directory itself.
func TestNotARepositoryUsesTheDirectory(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	if (Init{Dir: inDir(dir), Runner: notARepo()}).InProject(ctx) {
		t.Fatal("an empty directory outside any repository is not a gabo project")
	}
	writeFile(t, filepath.Join(dir, ".gabo", "VERSION"), "0.20.0\n")
	if !(Init{Dir: inDir(dir), Runner: notARepo()}).InProject(ctx) {
		t.Fatal("a directory outside a repository with a project marker is a gabo project")
	}
}

// A git command that cannot run falls back to the directory, as init does.
func TestGitErrorUsesTheDirectory(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "gabo.yaml"), "version: 1\n")
	broken := &kerneltest.Runner{Err: errors.New("git not installed")}
	if !(Init{Dir: inDir(dir), Runner: broken}).InProject(context.Background()) {
		t.Fatal("when git cannot run, the directory's own project config counts")
	}
}

func TestInProjectNoFilesWrittenByCheck(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	_ = (Init{Dir: inDir(dir), Runner: notARepo()}).InProject(context.Background())
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("entries = %v, err = %v; the check must write nothing", entries, err)
	}
}

func TestRestartExecsNewBinaryWithInit(t *testing.T) {
	t.Parallel()
	bin := &fakeBinary{exe: "/home/u/bin/gabo"}
	if err := (Init{Binary: bin, Dir: inDir(t.TempDir())}).Restart(context.Background()); err != nil {
		t.Fatalf("Restart() = %v", err)
	}
	want := []string{"/home/u/bin/gabo", "gabo", "init", "|", selfupdate.OptOutEnv + "=1"}
	if len(bin.execs) != 1 || !slices.Equal(bin.execs[0], want) {
		t.Fatalf("execs = %q, want %q", bin.execs, want)
	}
}

func TestRestartFailureIsAnError(t *testing.T) {
	t.Parallel()
	bin := &fakeBinary{exe: "/home/u/bin/gabo", err: errors.New("exec refused")}
	if err := (Init{Binary: bin, Dir: inDir(t.TempDir())}).Restart(context.Background()); err == nil {
		t.Fatal("Restart() = nil, want the exec error")
	}
}

func TestRestartWithoutBinaryIsAnError(t *testing.T) {
	t.Parallel()
	if err := (Init{Dir: inDir(t.TempDir())}).Restart(context.Background()); err == nil {
		t.Fatal("Restart() = nil without a binary, want an error")
	}
}
