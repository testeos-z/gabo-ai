package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/checkrecord"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
)

const (
	recCommit = "1111111111111111111111111111111111111111"
	recTree   = "2222222222222222222222222222222222222222"
)

// recRunner answers git rev-parse with the tree of recCommit and refuses every other commit.
func recRunner() *kerneltest.Runner {
	return &kerneltest.Runner{Handle: func(cmd kernel.Command) (kernel.Result, error) {
		if cmd.Name == "git" && len(cmd.Args) == 4 && cmd.Args[3] == recCommit+"^{tree}" {
			return kernel.Result{Stdout: []byte(recTree + "\n")}, nil
		}
		return kernel.Result{ExitCode: 128}, nil
	}}
}

func runRecord(runner kernel.Runner, env map[string]string, args ...string) error {
	cmd := reviewerRecordCommand(runner, "v9.9.9", func(k string) string { return env[k] }, func() (string, error) { return "/repo", nil })
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SilenceUsage = true
	cmd.SetArgs(args)
	return cmd.Execute()
}

func loadRecords(t *testing.T, state string) []checkrecord.Record {
	t.Helper()
	recs, err := checkrecord.Store{Path: filepath.Join(state, "gabo", "checks.json")}.Load()
	if err != nil {
		t.Fatalf("load records: %v", err)
	}
	return recs
}

// Intent 0049 S14 (plan T8): a check that ran leaves its record with the commit tree, the command,
// this machine and version, the names set, its exit and seconds; the value of a check_env name
// is removed from the output, and the coder's identity finds the record.
func TestReviewerRecordKeepsTheCheckWithItsIdentityAndNoValue(t *testing.T) {
	t.Parallel()
	state := t.TempDir()
	env := map[string]string{"XDG_STATE_HOME": state, "CHECK_TOKEN": "tok-123456"}
	out := filepath.Join(t.TempDir(), "check.log")
	if err := os.WriteFile(out, []byte("ran with tok-123456\nok\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := runRecord(recRunner(), env, "--commit", recCommit, "--kind", "command", "--entry", "go  -C apps/cli  vet ./...",
		"--exit", "0", "--seconds", "3", "--output", out, "--env", "CHECK_TOKEN")
	if err != nil {
		t.Fatalf("record error = %v", err)
	}
	recs := loadRecords(t, state)
	if len(recs) != 1 {
		t.Fatalf("records = %d, want 1", len(recs))
	}
	r := recs[0]
	if r.By != "reviewer" || r.Commit != recCommit || r.Tree != recTree || r.Command != "go -C apps/cli vet ./..." ||
		r.Seconds != 3 || r.Exit != 0 || r.GaboVersion != "v9.9.9" {
		t.Fatalf("record = %+v", r)
	}
	if strings.Contains(r.Output, "tok-123456") || !strings.Contains(r.Output, "[redacted]") {
		t.Fatalf("output = %q, want the value removed", r.Output)
	}
	id := checkrecord.Identity{Tree: recTree, Command: "go -C apps/cli vet ./...", Machine: checkrecord.Machine(),
		GaboVersion: "v9.9.9", Env: []string{"CHECK_TOKEN"}}
	if _, ok := (checkrecord.Store{Path: filepath.Join(state, "gabo", "checks.json")}).Lookup(id); !ok {
		t.Fatal("the coder's identity of the same check finds no record")
	}
}

// Intent 0049 S14: a script check is keyed by the content of the script that ran.
func TestReviewerRecordScriptIsKeyedByItsContent(t *testing.T) {
	t.Parallel()
	state := t.TempDir()
	env := map[string]string{"XDG_STATE_HOME": state}
	script := filepath.Join(t.TempDir(), "check.sh")
	body := []byte("#!/bin/sh\ntrue\n")
	if err := os.WriteFile(script, body, 0o700); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "check.log")
	if err := os.WriteFile(out, []byte("ok\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := runRecord(recRunner(), env, "--commit", recCommit, "--kind", "script", "--entry", "scripts/check.sh  --all",
		"--script", script, "--exit", "0", "--output", out)
	if err != nil {
		t.Fatalf("record error = %v", err)
	}
	recs := loadRecords(t, state)
	if len(recs) != 1 || recs[0].Command != "script scripts/check.sh --all" || recs[0].ScriptHash != checkrecord.ContentHash(body) {
		t.Fatalf("records = %+v", recs)
	}
}

// Intent 0049 S14: an unreadable record is never replaced, and a bad commit writes nothing.
func TestReviewerRecordNeverReplacesAnUnreadableRecordOrKeepsABadCommit(t *testing.T) {
	t.Parallel()
	state := t.TempDir()
	env := map[string]string{"XDG_STATE_HOME": state}
	path := filepath.Join(state, "gabo", "checks.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "check.log")
	if err := os.WriteFile(out, []byte("ok\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"--kind", "command", "--entry", "go vet ./...", "--output", out}
	if err := runRecord(recRunner(), env, append([]string{"--commit", recCommit}, args...)...); err == nil {
		t.Fatal("want an error for an unreadable record")
	}
	if b, _ := os.ReadFile(path); string(b) != "{not json" {
		t.Fatalf("the unreadable record was replaced: %q", b)
	}
	if err := runRecord(recRunner(), map[string]string{"XDG_STATE_HOME": t.TempDir()}, append([]string{"--commit", "HEAD"}, args...)...); err == nil {
		t.Fatal("want an error for a commit that is not a full SHA")
	}
	if err := runRecord(recRunner(), map[string]string{"XDG_STATE_HOME": t.TempDir()}, append([]string{"--commit", strings.Repeat("3", 40)}, args...)...); err == nil {
		t.Fatal("want an error for a commit without a tree")
	}
}

// Intent 0049 S14: the output kept is bounded as a coder's check output is (gabo outcome), so a
// result the coder reuses from a record reads the same as one the coder kept itself.
func TestReviewerRecordBoundsItsOutputLikeACoderCheck(t *testing.T) {
	t.Parallel()
	state := t.TempDir()
	env := map[string]string{"XDG_STATE_HOME": state}
	var b strings.Builder
	for i := range 100 {
		fmt.Fprintf(&b, "line %d\n", i)
	}
	out := filepath.Join(t.TempDir(), "check.log")
	if err := os.WriteFile(out, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := runRecord(recRunner(), env, "--commit", recCommit, "--kind", "command", "--entry", "go vet ./...", "--output", out); err != nil {
		t.Fatalf("record error = %v", err)
	}
	recs := loadRecords(t, state)
	want := boundCheckOutput([]byte(b.String()))
	if len(recs) != 1 || recs[0].Output != want || !strings.HasSuffix(want, "line 99\n") || strings.Contains(want, "line 0\n") {
		t.Fatalf("records = %+v, want one with the bound of a coder check %q", recs, want)
	}
}
