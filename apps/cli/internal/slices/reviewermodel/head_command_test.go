package reviewermodel

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func runHead(t *testing.T, runner *fakeHeadRunner, args ...string) (string, string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	cmd := NewHeadCommand(NewHeadUseCase(runner))
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), errOut.String(), err
}

func TestHeadCommandPrintsTheVerdictLine(t *testing.T) {
	t.Parallel()
	verdict := "VERDICT PR #12 head " + headSHA + " verdict=clean merge=needs-human-merge"
	runner := &fakeHeadRunner{out: HeadOutput{Stdout: "checks ok\n" + verdict + "\n"}}
	out, _, err := runHead(t, runner, "12", headSHA)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !strings.HasSuffix(out, verdict+"\n") {
		t.Fatalf("stdout = %q, want it to end with the VERDICT line", out)
	}
	if len(runner.calls) != 1 || runner.calls[0] != (HeadRequest{PR: 12, SHA: headSHA}) {
		t.Fatalf("runner calls = %+v", runner.calls)
	}
}

func TestHeadCommandPassesTheEngineForm(t *testing.T) {
	t.Parallel()
	runner := &fakeHeadRunner{}
	if _, _, err := runHead(t, runner, "12", headSHA, "engine", "pi"); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(runner.calls) != 1 || runner.calls[0].Engine != "pi" {
		t.Fatalf("runner calls = %+v, want engine pi", runner.calls)
	}
}

func TestHeadCommandReportsAFailedRunAndKeepsItsOutput(t *testing.T) {
	t.Parallel()
	runner := &fakeHeadRunner{out: HeadOutput{ExitCode: 2, Stdout: "PREFLIGHT-FAILED no gh login\n", Stderr: "boom\n"}}
	out, errOut, err := runHead(t, runner, "12", headSHA)
	if err == nil || !strings.Contains(err.Error(), "status 2") {
		t.Fatalf("Execute() error = %v, want the exit status", err)
	}
	if !strings.Contains(out, "PREFLIGHT-FAILED") {
		t.Fatalf("stdout = %q, want the script output kept", out)
	}
	if !strings.Contains(errOut, "boom") {
		t.Fatalf("stderr = %q, want the script stderr kept", errOut)
	}
}

func TestHeadCommandKeepsOutputWhenTheRunDidNotFinish(t *testing.T) {
	t.Parallel()
	runner := &fakeHeadRunner{
		out: HeadOutput{ExitCode: -1, Stdout: "partial review output\n", Stderr: "killed\n"},
		err: errors.New("run bash: signal: killed"),
	}
	out, errOut, err := runHead(t, runner, "12", headSHA)
	if err == nil || !strings.Contains(err.Error(), "signal: killed") {
		t.Fatalf("Execute() error = %v, want the run error", err)
	}
	if !strings.Contains(out, "partial review output") || !strings.Contains(errOut, "killed") {
		t.Fatalf("output dropped: stdout=%q stderr=%q", out, errOut)
	}
}

func TestHeadCommandRefusesMalformedArgumentsWithoutRunning(t *testing.T) {
	t.Parallel()
	runner := &fakeHeadRunner{}
	for _, args := range [][]string{
		{},
		{"12"},
		{"12", "nothex"},
		{"12", headSHA, "engine"},
		{"12", headSHA, "engine", "emacs"},
	} {
		if _, _, err := runHead(t, runner, args...); err == nil {
			t.Errorf("Execute(%q) accepted malformed arguments", args)
		}
	}
	if len(runner.calls) != 0 {
		t.Fatalf("runner ran for malformed arguments: %+v", runner.calls)
	}
}
