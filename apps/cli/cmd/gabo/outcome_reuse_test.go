package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/checkrecord"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/outcome"
)

// The final report reuses a passed check of the same commit: the second run starts no check,
// its entry keeps the output and exit code and shows reused; an uncommitted change runs it again.
func TestOutcomeNewReusesAProvenCheck(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	runs := filepath.Join(t.TempDir(), "runs.log")
	t.Setenv("RUNS_LOG", runs)
	dir := planRepo(t, planPolicyNoProfiles)
	planWrite(t, dir, "tools/code.sh", "echo run >> \"$RUNS_LOG\"\necho code ok\n", 0o644)
	planGit(t, dir, "add", "-A")
	planGit(t, dir, "commit", "-q", "-m", "feat: change")
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))

	first, err := runPlanOutcome(t, dir, "--task", "1617", "--base", "dev")
	if err != nil {
		t.Fatal(err)
	}
	if c := checkByCommand(t, decodeSkeleton(t, first.Bytes()), "sh tools/code.sh"); c["reused"] != nil {
		t.Fatalf("the first run reused a check: %v", c)
	}

	second, err := runPlanOutcome(t, dir, "--task", "1617", "--base", "dev")
	if err != nil {
		t.Fatal(err)
	}
	c := checkByCommand(t, decodeSkeleton(t, second.Bytes()), "sh tools/code.sh")
	reused, _ := c["reused"].(map[string]any)
	if reused == nil || reused["by"] != "coder" || reused["commit"] != head {
		t.Fatalf("the second run did not reuse the check of this commit: %v", c)
	}
	if c["exit"] != float64(0) || !strings.Contains(c["output"].(string), "code ok") {
		t.Errorf("the reused entry lost its exit or output: %v", c)
	}
	if n := runCount(t, runs); n != 1 {
		t.Fatalf("the check ran %d times, want 1", n)
	}

	planWrite(t, dir, "docs/note.md", "uncommitted\n", 0o644)
	third, err := runPlanOutcome(t, dir, "--task", "1617", "--base", "dev")
	if err != nil {
		t.Fatal(err)
	}
	if c := checkByCommand(t, decodeSkeleton(t, third.Bytes()), "sh tools/code.sh"); c["reused"] != nil {
		t.Errorf("an uncommitted change reused a check: %v", c)
	}
	if n := runCount(t, runs); n != 2 {
		t.Errorf("after an uncommitted change the check ran %d times in all, want 2", n)
	}
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return string(out)
}

// runCount counts the lines the check script wrote to runs.log, one per run.
func runCount(t *testing.T, path string) int {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	return strings.Count(string(b), "run\n")
}

// memProofs keeps the records a check run writes.
type memProofs struct{ puts []checkrecord.Record }

func (m *memProofs) Lookup(checkrecord.Identity) (checkrecord.Record, bool) {
	return checkrecord.Record{}, false
}

func (m *memProofs) Put(r checkrecord.Record) error {
	m.puts = append(m.puts, r)
	return nil
}

func stableSource() outcome.Source {
	return outcome.Source{
		Commit:  "1111111111111111111111111111111111111111",
		Tree:    "2222222222222222222222222222222222222222",
		Clean:   true,
		Version: "1.2.3",
		Machine: "box-1",
	}
}

// A check that edits a tracked file moves the state the next checks see: its result is not kept.
func TestCheckRunKeepsNothingWhenTheTreeMovedDuringTheCheck(t *testing.T) {
	p := &memProofs{}
	calls := 0
	src := func() outcome.Source {
		calls++
		s := stableSource()
		if calls > 1 {
			s.Clean = false
		}
		return s
	}
	runner := &kerneltest.Runner{Result: kernel.Result{Stdout: []byte("ok\n")}}
	g := checkRun{runner: runner, ctx: context.Background(), dir: t.TempDir(), proofs: p, source: src}
	ch, err := g.Run(outcome.Entry{Command: "sh tools/code.sh"})
	if err != nil || ch.Exit != 0 {
		t.Fatalf("Run = %+v, %v", ch, err)
	}
	if len(p.puts) != 0 {
		t.Errorf("kept %d records of a tree that moved during the check, want none", len(p.puts))
	}
}

// Control for the case above: when nothing moved, the run is kept.
func TestCheckRunKeepsAResultWhenNothingMoved(t *testing.T) {
	p := &memProofs{}
	runner := &kerneltest.Runner{Result: kernel.Result{Stdout: []byte("ok\n")}}
	g := checkRun{runner: runner, ctx: context.Background(), dir: t.TempDir(), proofs: p, source: func() outcome.Source { return stableSource() }}
	if _, err := g.Run(outcome.Entry{Command: "sh tools/code.sh"}); err != nil {
		t.Fatal(err)
	}
	if len(p.puts) != 1 {
		t.Errorf("kept %d records, want 1", len(p.puts))
	}
}

// A value that the output bound cuts in half is still removed: the output is redacted before it is bounded.
func TestCheckRunRedactsBeforeItBoundsTheOutput(t *testing.T) {
	const secret = "SECRET123"
	line := strings.Repeat("a", 48) + secret + strings.Repeat("b", 2100-48-len(secret))
	runner := &kerneltest.Runner{Result: kernel.Result{Stdout: []byte(line + "\n")}}
	src := func() outcome.Source {
		s := stableSource()
		s.Secrets = []string{secret}
		return s
	}
	g := checkRun{runner: runner, ctx: context.Background(), dir: t.TempDir(), source: src}
	ch, err := g.Run(outcome.Entry{Command: "sh tools/code.sh"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(ch.Output, "ET123") || strings.Contains(ch.Output, secret) {
		t.Errorf("the kept output shows part of the value: %q", ch.Output)
	}
}
