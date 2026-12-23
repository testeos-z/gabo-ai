package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/execrunner"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/check"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/status"
)

// runStatus runs `gabo status` through the real composition (the real check,
// the real config loader) in dir with the given home. It returns the output
// and the exit code.
func runStatus(t *testing.T, dir, home string, homeErr error) (string, int) {
	t.Helper()
	getenv := func(k string) string {
		if k == "HOME" {
			return home
		}
		return ""
	}
	factory := statusFactory(execrunner.New(), "1.2.3", getenv,
		func() (string, error) { return dir, nil },
		func() (string, error) { return home, homeErr })
	cmd := status.NewCommand(factory)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(nil)
	err := cmd.ExecuteContext(context.Background())
	var coded interface{ ExitCode() int }
	if errors.As(err, &coded) {
		return out.String(), coded.ExitCode()
	}
	if err != nil {
		return out.String() + err.Error(), 1
	}
	return out.String(), 0
}

// S20: with no project config, status reads nothing it cannot judge: it stops
// with a read error (exit 2) and prints no engine table, so no cell reads ok.
func TestStatusWithoutProjectConfigExitsTwo(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	home := t.TempDir()
	out, code := runStatus(t, dir, home, nil)
	if code != 2 {
		t.Fatalf("exit %d, want 2:\n%s", code, out)
	}
	if strings.Contains(out, "engine ") {
		t.Fatalf("an engine table prints without a project config:\n%s", out)
	}
}

// S20: a broken project config is a read error (exit 2), and no table prints.
func TestStatusBrokenProjectConfigExitsTwo(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gabo.yaml"), []byte("version: [\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code := runStatus(t, dir, t.TempDir(), nil)
	if code != 2 {
		t.Fatalf("exit %d, want 2:\n%s", code, out)
	}
	if strings.Contains(out, "engine ") {
		t.Fatalf("an engine table prints for a broken config:\n%s", out)
	}
}

// S20: a home directory that cannot be read is a read error, not a silent
// empty version column.
func TestStatusHomeErrorIsReadError(t *testing.T) {
	t.Parallel()
	out, code := runStatus(t, t.TempDir(), "", errors.New("no home directory"))
	if code != 2 {
		t.Fatalf("exit %d, want 2:\n%s", code, out)
	}
	if !strings.Contains(out, "no home directory") {
		t.Fatalf("the home error is dropped:\n%s", out)
	}
}

// S20: every class check emits is one gabo status counts, so no failure of
// check is dropped from the cells.
func TestCheckClassesAreCountedByStatus(t *testing.T) {
	t.Parallel()
	for _, c := range check.Classes {
		if !slices.Contains(status.CountedClasses, c) {
			t.Fatalf("check emits class %q, which gabo status does not count", c)
		}
	}
}
