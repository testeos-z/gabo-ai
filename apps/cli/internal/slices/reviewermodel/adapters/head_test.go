package adapters

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewermodel"
)

const headTestSHA = "0123456789abcdef0123456789abcdef01234567"

func TestHeadScriptRunsTheUserLevelReviewerHead(t *testing.T) {
	t.Parallel()
	runner := &kerneltest.Runner{Result: kernel.Result{Stdout: []byte("VERDICT PR #12 head x verdict=clean merge=none\n")}}
	script := HeadScript{Runner: runner, Locate: func() (string, error) {
		return "/home/u/.local/share/gabo/skills/gabo-reviewer/scripts/reviewer.sh", nil
	}}

	out, err := script.RunHead(context.Background(), reviewermodel.HeadRequest{PR: 12, SHA: headTestSHA})
	if err != nil {
		t.Fatalf("RunHead() error = %v", err)
	}
	if len(runner.Calls) != 1 {
		t.Fatalf("runner calls = %d, want 1", len(runner.Calls))
	}
	cmd := runner.Calls[0].Command
	wantArgs := []string{"/home/u/.local/share/gabo/skills/gabo-reviewer/scripts/reviewer.sh", "head", "12", headTestSHA}
	if cmd.Name != "bash" || !reflect.DeepEqual(cmd.Args, wantArgs) {
		t.Fatalf("command = %s %q, want bash %q", cmd.Name, cmd.Args, wantArgs)
	}
	if cmd.CleanEnv {
		t.Fatal("the run must inherit the environment: REVIEWER_BASE_BRANCH comes from it")
	}
	if !strings.HasPrefix(out.Stdout, "VERDICT PR #12") {
		t.Fatalf("stdout = %q, want the script output", out.Stdout)
	}
}

func TestHeadScriptKeepsTheOutputOfARunThatDidNotFinish(t *testing.T) {
	t.Parallel()
	// execrunner returns the captured output with the error when the process
	// ends by signal: ExitCode is then not a status, so the run must read as failed.
	runner := &kerneltest.Runner{
		Result: kernel.Result{Stdout: []byte("partial review output\n"), Stderr: []byte("killed\n")},
		Err:    errors.New("run bash: signal: killed"),
	}
	script := HeadScript{Runner: runner, Locate: func() (string, error) { return "/r/reviewer.sh", nil }}
	out, err := script.RunHead(context.Background(), reviewermodel.HeadRequest{PR: 3, SHA: headTestSHA})
	if err == nil {
		t.Fatal("RunHead() error = nil for a run that did not finish")
	}
	if out.Stdout != "partial review output\n" || out.Stderr != "killed\n" {
		t.Fatalf("output dropped: %+v", out)
	}
	if out.ExitCode == 0 {
		t.Fatal("a run that did not finish must not read as exit 0")
	}
}

func TestHeadScriptPassesTheEngineArgument(t *testing.T) {
	t.Parallel()
	runner := &kerneltest.Runner{}
	script := HeadScript{Runner: runner, Locate: func() (string, error) { return "/r/reviewer.sh", nil }}
	if _, err := script.RunHead(context.Background(), reviewermodel.HeadRequest{PR: 7, SHA: headTestSHA, Engine: "opencode"}); err != nil {
		t.Fatalf("RunHead() error = %v", err)
	}
	want := []string{"/r/reviewer.sh", "head", "7", headTestSHA, "engine", "opencode"}
	if got := runner.Calls[0].Command.Args; !reflect.DeepEqual(got, want) {
		t.Fatalf("args = %q, want %q", got, want)
	}
}

func TestHeadScriptKeepsTheExitCodeAndStderr(t *testing.T) {
	t.Parallel()
	runner := &kerneltest.Runner{Result: kernel.Result{ExitCode: 2, Stderr: []byte("gh: not logged in\n")}}
	script := HeadScript{Runner: runner, Locate: func() (string, error) { return "/r/reviewer.sh", nil }}
	out, err := script.RunHead(context.Background(), reviewermodel.HeadRequest{PR: 1, SHA: headTestSHA})
	if err != nil {
		t.Fatalf("RunHead() error = %v", err)
	}
	if out.ExitCode != 2 || out.Stderr != "gh: not logged in\n" {
		t.Fatalf("out = %+v", out)
	}
}

func TestReviewerScriptPathPrefersTheEngineNeutralCopy(t *testing.T) {
	t.Parallel()
	env := map[string]string{"HOME": "/home/u", "XDG_DATA_HOME": "/data/u"}
	getenv := func(k string) string { return env[k] }
	xdg := "/data/u/gabo/skills/gabo-reviewer/scripts/reviewer.sh"
	claude := "/home/u/.claude/skills/gabo-reviewer/scripts/reviewer.sh"

	got, err := ReviewerScriptPath(getenv, func(p string) bool { return p == xdg || p == claude })
	if err != nil || got != xdg {
		t.Fatalf("ReviewerScriptPath() = %q, %v; want %q", got, err, xdg)
	}
	got, err = ReviewerScriptPath(getenv, func(p string) bool { return p == claude })
	if err != nil || got != claude {
		t.Fatalf("with only the Claude copy, ReviewerScriptPath() = %q, %v; want %q", got, err, claude)
	}
}

func TestReviewerScriptPathRefusesWhenNothingIsInstalled(t *testing.T) {
	t.Parallel()
	getenv := func(k string) string {
		if k == "HOME" {
			return "/home/u"
		}
		return ""
	}
	_, err := ReviewerScriptPath(getenv, func(string) bool { return false })
	if err == nil || !strings.Contains(err.Error(), "gabo init") {
		t.Fatalf("ReviewerScriptPath() error = %v, want a message to run gabo init", err)
	}
}
