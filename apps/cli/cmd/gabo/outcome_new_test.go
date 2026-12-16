package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/outcome"
)

// newOutcomeFixture answers the reads of gabo outcome new: the task issue (gh),
// the commits of the branch (git log) and the checks (review.checks in gabo.yaml).
type newOutcomeFixture struct {
	issueErr bool
	issue    string
	log      string
	stderr   *bytes.Buffer     // receives the command's stderr when set
	engine   string            // GABO_ENGINE of the run
	files    map[string]string // written under the project root
	parent   string            // the gh api answer of the parent intent; "" makes that read fail
}

// intentParent answers the parent intent issue of a task, linking the intent folder slug.
func intentParent(slug string) string {
	return `{"number":1200,"title":"I0040: intent","body":"Intent folder: docs/product/intents/` + slug + `/"}`
}

const newOutcomeGaboYAML = `version: 1
mode: auto
parallelism: 1
repo:
  name: testeos-z/gabo-ai
  integration_branch: dev
runtimes:
  coder: session
  reviewer: session
  assistant: [claude]
review:
  checks:
    - go version
    - go env GOOS
  human_only_paths: [gabo.yaml]
`

// runNewOutcome runs gabo outcome new in a project with the fixture's answers and
// returns its stdout, the fake runner (every call it saw) and the command error.
func runNewOutcome(t *testing.T, f newOutcomeFixture, args ...string) (*bytes.Buffer, *kerneltest.Runner, error) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gabo.yaml"), []byte(newOutcomeGaboYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, content := range f.files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GABO_ENGINE", f.engine)
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Chdir(dir)
	runner := &kerneltest.Runner{Handle: func(cmd kernel.Command) (kernel.Result, error) {
		switch cmd.Name {
		case "git":
			if slices.Contains(cmd.Args, "--show-toplevel") {
				return kernel.Result{Stdout: []byte(dir + "\n")}, nil
			}
			if len(cmd.Args) > 0 && cmd.Args[0] == "log" {
				return kernel.Result{Stdout: []byte(f.log)}, nil
			}
		case "gh":
			if len(cmd.Args) > 0 && cmd.Args[0] == "api" {
				if f.parent == "" {
					return kernel.Result{ExitCode: 1, Stderr: []byte("HTTP 404: Not Found")}, nil
				}
				return kernel.Result{Stdout: []byte(f.parent)}, nil
			}
			if f.issueErr {
				return kernel.Result{ExitCode: 1, Stderr: []byte("Could not resolve to an issue")}, nil
			}
			return kernel.Result{Stdout: []byte(f.issue)}, nil
		case "go":
			return kernel.Result{Stdout: []byte("ok\n")}, nil
		}
		return kernel.Result{}, errors.New("unexpected command: " + cmd.Name)
	}}
	var out bytes.Buffer
	root := newRootCommand(deps{version: "1.2.3", runner: runner})
	root.SetOut(&out)
	if f.stderr != nil {
		root.SetErr(f.stderr)
	}
	root.SetArgs(append([]string{"outcome", "new"}, args...))
	err := root.Execute()
	return &out, runner, err
}

func decodeSkeleton(t *testing.T, b []byte) map[string]any {
	t.Helper()
	m, err := outcome.DecodeTOON(b)
	if err != nil {
		t.Fatalf("outcome new printed no TOON object: %v\n%s", err, b)
	}
	return m
}

// S27 point 2: the skeleton prefills the spec slots, the commits and the checks;
// the content the model writes stays empty.
func TestOutcomeNewPrefillsTheSkeleton(t *testing.T) {
	const sha = "1111111111111111111111111111111111111111"
	out, runner, err := runNewOutcome(t, newOutcomeFixture{
		issue:  `{"title":"I0040/T44: scaffold","body":"Links S3 and S4."}`,
		parent: intentParent("0040-agent-x"),
		log:    sha + "\x1ffeat(outcome): add new\n",
	}, "--task", "1247")
	if err != nil {
		t.Fatalf("outcome new: %v", err)
	}
	m := decodeSkeleton(t, out.Bytes())
	if m["task"] != "T44" {
		t.Errorf("task = %v, want T44", m["task"])
	}
	spec, _ := m["spec"].([]any)
	if len(spec) != 2 || spec[0].(map[string]any)["id"] != "S3" || spec[1].(map[string]any)["id"] != "S4" {
		t.Errorf("spec slots = %v, want one slot each for S3 and S4", spec)
	}
	commits, _ := m["commits"].([]any)
	if len(commits) != 1 || commits[0].(map[string]any)["sha"] != sha || commits[0].(map[string]any)["message"] != "feat(outcome): add new" {
		t.Errorf("commits = %v, want the git log commit", commits)
	}
	checks, _ := m["checks"].([]any)
	if len(checks) != 2 {
		t.Fatalf("checks = %v, want the two review.checks commands", checks)
	}
	first := checks[0].(map[string]any)
	if first["command"] != "go version" || first["output"] != "ok\n" || first["exit"] != float64(0) {
		t.Errorf("first check = %v, want its command, output and exit code", first)
	}
	if m["contract"] != "" {
		t.Errorf("contract = %v, want an empty slot for the model when the issue is reachable", m["contract"])
	}
	// The branch base defaults to the parent intent branch (0041/D9); git log reads base..HEAD.
	if !logCalled(runner, "origin/0040-agent-x..HEAD") {
		t.Errorf("git log did not read origin/0040-agent-x..HEAD: %v", runner.Calls)
	}
}

// S27 point 2: no reachable task issue reads `contract: not run: no task issue`.
func TestOutcomeNewNoTaskIssueSaysNotRun(t *testing.T) {
	var stderr bytes.Buffer
	out, _, err := runNewOutcome(t, newOutcomeFixture{issueErr: true, stderr: &stderr}, "--task", "9999", "--base", "origin/0040-x")
	if err != nil {
		t.Fatalf("outcome new: %v", err)
	}
	if got := decodeSkeleton(t, out.Bytes())["contract"]; got != "not run: no task issue" {
		t.Fatalf("contract = %v, want %q", got, "not run: no task issue")
	}
	// The reason goes to stderr, so the worker sees why the issue was not read.
	if !strings.Contains(stderr.String(), "task issue #9999 not read") || !strings.Contains(stderr.String(), "Could not resolve") {
		t.Errorf("stderr = %q, want the issue read failure", stderr.String())
	}
}

// The base flag moves the commit list to the branch's own base.
func TestOutcomeNewBaseFlagSetsTheCommitRange(t *testing.T) {
	_, runner, err := runNewOutcome(t, newOutcomeFixture{issue: `{"title":"I0040/T44: x","body":""}`},
		"--task", "1247", "--base", "origin/0040-intent")
	if err != nil {
		t.Fatalf("outcome new: %v", err)
	}
	if !logCalled(runner, "origin/0040-intent..HEAD") {
		t.Errorf("git log did not read origin/0040-intent..HEAD: %v", runner.Calls)
	}
}

func TestOutcomeNewNeedsTheTaskFlag(t *testing.T) {
	out, _, err := runNewOutcome(t, newOutcomeFixture{})
	if err == nil {
		t.Fatal("outcome new without --task succeeded")
	}
	if out.Len() != 0 {
		t.Fatalf("outcome new printed %q without a task", out.String())
	}
}

// A task value that gh would read as an option is refused before any read.
func TestOutcomeNewRefusesAnOptionLikeTask(t *testing.T) {
	_, runner, err := runNewOutcome(t, newOutcomeFixture{}, "--task", "-R")
	if err == nil || !strings.Contains(err.Error(), "issue number") {
		t.Fatalf("outcome new --task -R: err = %v, want an issue number refusal", err)
	}
	for _, c := range runner.Calls {
		if c.Command.Name == "gh" {
			t.Fatalf("gh ran for a refused task: %v", c.Command.Args)
		}
	}
}

func logCalled(r *kerneltest.Runner, rng string) bool {
	for _, c := range r.Calls {
		if c.Command.Name == "git" && len(c.Command.Args) > 0 && c.Command.Args[0] == "log" && slices.Contains(c.Command.Args, rng) {
			return true
		}
	}
	return false
}

// T39 (0041/S6): an eval case id is accepted as the task; no issue is read and the contract says so.
func TestOutcomeNewAcceptsAnEvalCaseId(t *testing.T) {
	out, runner, err := runNewOutcome(t, newOutcomeFixture{}, "--task", "eval-002", "--base", "origin/0041-x")
	if err != nil {
		t.Fatalf("outcome new --task eval-002: %v", err)
	}
	m := decodeSkeleton(t, out.Bytes())
	if m["task"] != "eval-002" {
		t.Errorf("task = %v, want eval-002", m["task"])
	}
	if m["contract"] != outcome.NoTaskIssue {
		t.Errorf("contract = %v, want %q", m["contract"], outcome.NoTaskIssue)
	}
	if !logCalled(runner, "origin/0041-x..HEAD") {
		t.Errorf("git log did not read origin/0041-x..HEAD: %v", runner.Calls)
	}
	for _, c := range runner.Calls {
		if c.Command.Name == "gh" {
			t.Errorf("gh ran for an eval case: %v", c.Command.Args)
		}
	}
}

// T39 (0041/D9): an eval case has no parent intent, so its base must be named; nothing falls back.
func TestOutcomeNewEvalCaseNeedsItsBase(t *testing.T) {
	_, runner, err := runNewOutcome(t, newOutcomeFixture{}, "--task", "eval-002")
	if err == nil || !strings.Contains(err.Error(), "--base") {
		t.Fatalf("outcome new --task eval-002 without --base: err = %v, want a --base refusal", err)
	}
	if logCalled(runner, "origin/dev..HEAD") {
		t.Errorf("git log read the integration branch: %v", runner.Calls)
	}
}

// T39 (0041/D9): when the parent intent cannot be read, the command fails with the reason and
// never falls back to the integration branch.
func TestOutcomeNewFailsWhenTheParentIntentIsUnreadable(t *testing.T) {
	_, runner, err := runNewOutcome(t, newOutcomeFixture{issue: `{"title":"I0041/T39: x","body":""}`}, "--task", "1294")
	if err == nil || !strings.Contains(err.Error(), "parent") {
		t.Fatalf("outcome new without a readable parent: err = %v, want the parent read named", err)
	}
	for _, c := range runner.Calls {
		if c.Command.Name == "git" && len(c.Command.Args) > 0 && c.Command.Args[0] == "log" {
			t.Errorf("git log ran without a parent intent branch: %v", c.Command.Args)
		}
	}
}

// T39 (0041/D9): a parent intent that links no intent folder names no branch and fails.
func TestOutcomeNewFailsWhenTheParentLinksNoIntentFolder(t *testing.T) {
	_, _, err := runNewOutcome(t, newOutcomeFixture{
		issue:  `{"title":"I0041/T39: x","body":""}`,
		parent: `{"number":1200,"title":"I0041: x","body":"no folder"}`,
	}, "--task", "1294")
	if err == nil || !strings.Contains(err.Error(), "docs/product/intents") {
		t.Fatalf("outcome new with no intent folder: err = %v, want the missing link named", err)
	}
}

// T39 (0041/S8): the --base default is documented as the intent branch, the same as the coder skill.
func TestOutcomeNewBaseDefaultMatchesTheCoderSkill(t *testing.T) {
	skill, err := os.ReadFile("../../internal/skills/gabo-coder/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(skill), "--base origin/<intent-branch>") {
		t.Errorf("gabo-coder skill does not name --base origin/<intent-branch>")
	}
	if usage := newOutcomeNewCommand(nil).Flags().Lookup("base").Usage; !strings.Contains(usage, "intent branch") {
		t.Errorf("--base usage = %q, want the intent branch named as the default", usage)
	}
}
