package adapters

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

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

func TestInProjectNeedsVersionOrConfig(t *testing.T) {
	t.Parallel()
	empty := t.TempDir()
	if (Init{Dir: inDir(empty)}).InProject() {
		t.Fatal("an empty directory is a gabo project")
	}
	if (Init{Dir: func() (string, error) { return "", errors.New("no cwd") }}).InProject() {
		t.Fatal("a directory that cannot be read is a gabo project")
	}

	withVersion := t.TempDir()
	if err := os.MkdirAll(filepath.Join(withVersion, ".gabo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(withVersion, ".gabo", "VERSION"), []byte("0.20.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !(Init{Dir: inDir(withVersion)}).InProject() {
		t.Fatal(".gabo/VERSION alone must count as a gabo project")
	}

	withConfig := t.TempDir()
	if err := os.WriteFile(filepath.Join(withConfig, "gabo.yaml"), []byte("version: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !(Init{Dir: inDir(withConfig)}).InProject() {
		t.Fatal("the project config alone must count as a gabo project")
	}
}

func TestInProjectNoFilesWrittenByCheck(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	_ = (Init{Dir: inDir(dir)}).InProject()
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
