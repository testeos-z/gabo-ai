package status

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

// fakeSource returns a fixed Input and counts the reads; the status port is
// read-only, so a run calls Read and nothing else.
type fakeSource struct {
	in    Input
	reads int
}

func (f *fakeSource) Read(context.Context) (Input, error) {
	f.reads++
	return f.in, nil
}

// run executes the command with args and returns its output and error.
func run(t *testing.T, src *fakeSource, args ...string) (string, error) {
	t.Helper()
	factory := func(context.Context) (*UseCase, error) { return NewUseCase(src), nil }
	cmd := NewCommand(factory)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.ExecuteContext(context.Background())
	return out.String(), err
}

// exitCode returns the exit code an error carries, 0 for nil.
func exitCode(err error) int {
	var coded interface{ ExitCode() int }
	if errors.As(err, &coded) {
		return coded.ExitCode()
	}
	if err != nil {
		return 1
	}
	return 0
}

// S20: an unknown argument exits 2 with a usage line.
func TestStatusUsageExitTwo(t *testing.T) {
	t.Parallel()
	src := &fakeSource{in: fixture(t)}
	_, err := run(t, src, "extra")
	if got := exitCode(err); got != ExitUsage {
		t.Fatalf("exit %d, want %d (err %v)", got, ExitUsage, err)
	}
	if src.reads != 0 {
		t.Fatalf("a usage error read the project %d times", src.reads)
	}
}

// S20: the output does not depend on GABO_ENGINE: every value, and none, gives
// the same bytes from the same project (a non-terminal buffer, as in a pipe).
func TestStatusEnvironmentEngineDoesNotChangeOutput(t *testing.T) {
	src := &fakeSource{in: fixture(t)}
	t.Setenv("GABO_ENGINE", "")
	want, _ := run(t, src)
	for _, engine := range []string{"claude", "codex", "opencode", "pi", "unknown-engine"} {
		t.Setenv("GABO_ENGINE", engine)
		got, _ := run(t, src)
		if got != want {
			t.Fatalf("GABO_ENGINE=%s changes the output:\n%s\n---\n%s", engine, want, got)
		}
	}
}

// S20: a run reads the project once through the read-only port and prints the
// report; a complete project exits 0.
func TestStatusWritesNothing(t *testing.T) {
	t.Parallel()
	src := &fakeSource{in: fixture(t)}
	out, err := run(t, src)
	if err != nil {
		t.Fatalf("complete project: %v\n%s", err, out)
	}
	if src.reads != 1 {
		t.Fatalf("read the project %d times, want 1", src.reads)
	}
	if !strings.Contains(out, "engine") || !strings.Contains(out, "opencode") {
		t.Fatalf("no table printed:\n%s", out)
	}
}

// S20: a failure exits 1 and prints its next step.
func TestStatusFailureExitOne(t *testing.T) {
	t.Parallel()
	in := without(t, ".claude/agents/gabo-pm.md")
	in.Findings = []Finding{{Engine: "claude", Piece: ".claude/agents/gabo-pm.md", Class: "missing", Result: "fail",
		Text: "✗ .claude/agents/gabo-pm.md: lock row for gabo-pm but no file", Next: "next: gabo agents build"}}
	out, err := run(t, &fakeSource{in: in})
	if got := exitCode(err); got != ExitFailed {
		t.Fatalf("exit %d, want %d\n%s", got, ExitFailed, out)
	}
	if !strings.Contains(out, "  next: gabo agents build") {
		t.Fatalf("no next line:\n%s", out)
	}
}

// S20: --json prints the same facts as one object with the schema number.
func TestStatusJSONFlag(t *testing.T) {
	t.Parallel()
	out, err := run(t, &fakeSource{in: fixture(t)}, "--json")
	if err != nil {
		t.Fatalf("json run: %v", err)
	}
	if !strings.HasPrefix(out, "{") || !strings.Contains(out, `"schema": 1`) {
		t.Fatalf("not the JSON object:\n%s", out)
	}
}
