package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/execrunner"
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
	if usage := newOutcomeNewCommand(nil, "").Flags().Lookup("base").Usage; !strings.Contains(usage, "intent branch") {
		t.Errorf("--base usage = %q, want the intent branch named as the default", usage)
	}
}

// planPolicy is the gabo.yaml of the plan tests: two review.checks commands, each owned by a
// profile, and a script check the docs profile runs too.
const planPolicy = `version: 1
runtimes:
  coder: session
  reviewer: session
  assistant: [claude]
repo:
  name: testeos-z/gabo-ai
  integration_branch: dev
parallelism: 1
review:
  checks:
    - sh tools/docs.sh
    - sh tools/code.sh
  human_only_paths: [gabo.yaml]
  profiles:
    - name: docs
      paths: ["docs/**"]
      checks:
        - sh tools/docs.sh
        - script: check-links
    - name: code
      paths: ["apps/**"]
      checks:
        - sh tools/code.sh
`

// planPolicyNoProfiles is planPolicy without review.profiles: the plan runs the full list.
const planPolicyNoProfiles = `version: 1
runtimes:
  coder: session
  reviewer: session
  assistant: [claude]
repo:
  name: testeos-z/gabo-ai
  integration_branch: dev
parallelism: 1
review:
  checks:
    - sh tools/docs.sh
    - sh tools/code.sh
  human_only_paths: [gabo.yaml]
`

// planRepo is a real repository for the plan tests: the base branch dev holds the policy,
// the check scripts and the check script of the docs profile; the test adds its change on task.
func planRepo(t *testing.T, policy string) string {
	t.Helper()
	dir := t.TempDir()
	planWrite(t, dir, "gabo.yaml", policy, 0o644)
	planWrite(t, dir, "tools/docs.sh", "echo docs ok\n", 0o644)
	planWrite(t, dir, "tools/code.sh", "echo code ok\n", 0o644)
	planWrite(t, dir, ".gabo/review/checks/check-links", "#!/bin/sh\necho base link ok\n", 0o755)
	planWrite(t, dir, ".gabo/review/checks/slow-check", "#!/bin/sh\nexec sleep 5\n", 0o755)
	planWrite(t, dir, ".gabo/review/checks/slow-child", "#!/bin/sh\nsleep 5\n", 0o755)
	planWrite(t, dir, ".gabo/review/checks/background", "#!/bin/sh\n(sleep 5) &\necho background ok\n", 0o755)
	planWrite(t, dir, ".gabo/review/checks/background-timed", "#!/bin/sh\n(sleep 5) &\necho background ok\n", 0o755)
	planGit(t, dir, "init", "-q", "-b", "dev")
	planGit(t, dir, "add", "-A")
	planGit(t, dir, "commit", "-q", "-m", "chore: base")
	planGit(t, dir, "checkout", "-q", "-b", "task")
	return dir
}

func planWrite(t *testing.T, dir, name, body string, mode os.FileMode) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, mode); err != nil {
		t.Fatal(err)
	}
}

func planGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-C", dir, "-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)
	if out, err := exec.Command("git", full...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// planRunner runs real commands, so a check's timeout context reaches the process; only gh is faked.
type planRunner struct{}

func (planRunner) Run(ctx context.Context, cmd kernel.Command) (kernel.Result, error) {
	if cmd.Name == "gh" {
		return kernel.Result{Stdout: []byte(`{"title":"I0049/T6: x","body":"Spec refs: S14."}`)}, nil
	}
	return execrunner.New().Run(ctx, cmd)
}

// runPlanOutcome runs gabo outcome new in dir with real git and real checks; only gh is faked.
func runPlanOutcome(t *testing.T, dir string, args ...string) (*bytes.Buffer, error) {
	t.Helper()
	t.Setenv("GABO_ENGINE", "claude")
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	if os.Getenv("XDG_STATE_HOME") == "" {
		t.Setenv("XDG_STATE_HOME", t.TempDir())
	}
	t.Chdir(dir)
	var out bytes.Buffer
	root := newRootCommand(deps{version: "1.2.3", runner: planRunner{}})
	root.SetOut(&out)
	root.SetErr(io.Discard)
	root.SetArgs(append([]string{"outcome", "new"}, args...))
	return &out, root.Execute()
}

// checkByCommand returns the checks entry of one command, failing the test when there is none.
func checkByCommand(t *testing.T, m map[string]any, command string) map[string]any {
	t.Helper()
	checks, _ := m["checks"].([]any)
	for _, c := range checks {
		if e := c.(map[string]any); e["command"] == command {
			return e
		}
	}
	t.Fatalf("no check %q in %v", command, checks)
	return nil
}

// S14: a docs-only change runs the checks of its profile; the other command reads not run with
// the plan's reason, and the profile's script check reports the output of its base copy.
func TestOutcomeNewPlanRunsOnlyTheChecksOfADocsChange(t *testing.T) {
	dir := planRepo(t, planPolicy)
	planWrite(t, dir, "docs/a.md", "# a\n", 0o644)
	planGit(t, dir, "add", "-A")
	planGit(t, dir, "commit", "-q", "-m", "docs: a")
	out, err := runPlanOutcome(t, dir, "--task", "1616", "--base", "dev")
	if err != nil {
		t.Fatalf("outcome new: %v", err)
	}
	m := decodeSkeleton(t, out.Bytes())
	if docs := checkByCommand(t, m, "sh tools/docs.sh"); docs["exit"] != float64(0) || docs["output"] != "docs ok\n" {
		t.Errorf("docs check = %v, want exit 0 and its output", docs)
	}
	code := checkByCommand(t, m, "sh tools/code.sh")
	if code["exit"] != float64(-1) || code["output"] != "not run: no matched profile needs it" {
		t.Errorf("code check = %v, want exit -1 and the plan's reason", code)
	}
	if link := checkByCommand(t, m, "script check-links"); link["exit"] != float64(0) || link["output"] != "base link ok\n" {
		t.Errorf("script check = %v, want exit 0 and the output of the base copy", link)
	}
}

// S14: no review.profiles runs the full list, as today.
func TestOutcomeNewPlanWithoutProfilesRunsTheFullList(t *testing.T) {
	dir := planRepo(t, planPolicyNoProfiles)
	planWrite(t, dir, "docs/a.md", "# a\n", 0o644)
	planGit(t, dir, "add", "-A")
	planGit(t, dir, "commit", "-q", "-m", "docs: a")
	out, err := runPlanOutcome(t, dir, "--task", "1616", "--base", "dev")
	if err != nil {
		t.Fatalf("outcome new: %v", err)
	}
	m := decodeSkeleton(t, out.Bytes())
	if code := checkByCommand(t, m, "sh tools/code.sh"); code["exit"] != float64(0) || code["output"] != "code ok\n" {
		t.Errorf("code check = %v, want it to run in the full list", code)
	}
}

// S14: a base the plan cannot read runs the full list, never a narrowed one.
func TestOutcomeNewPlanUnknownBaseRunsTheFullList(t *testing.T) {
	dir := planRepo(t, planPolicy)
	planWrite(t, dir, "docs/a.md", "# a\n", 0o644)
	planGit(t, dir, "add", "-A")
	planGit(t, dir, "commit", "-q", "-m", "docs: a")
	out, err := runPlanOutcome(t, dir, "--task", "1616", "--base", "origin/missing")
	if err != nil {
		t.Fatalf("outcome new: %v", err)
	}
	m := decodeSkeleton(t, out.Bytes())
	if code := checkByCommand(t, m, "sh tools/code.sh"); code["exit"] != float64(0) || code["output"] != "code ok\n" {
		t.Errorf("code check = %v, want it to run in the full list", code)
	}
}

// S14: an uncommitted change is never narrowed: the full list runs.
func TestOutcomeNewPlanUncommittedChangeRunsTheFullList(t *testing.T) {
	dir := planRepo(t, planPolicy)
	planWrite(t, dir, "docs/a.md", "# a\n", 0o644)
	planGit(t, dir, "add", "-A")
	planGit(t, dir, "commit", "-q", "-m", "docs: a")
	planWrite(t, dir, "apps/new.txt", "not committed\n", 0o644)
	out, err := runPlanOutcome(t, dir, "--task", "1616", "--base", "dev")
	if err != nil {
		t.Fatalf("outcome new: %v", err)
	}
	m := decodeSkeleton(t, out.Bytes())
	if code := checkByCommand(t, m, "sh tools/code.sh"); code["exit"] != float64(0) || code["output"] != "code ok\n" {
		t.Errorf("code check = %v, want it to run with an uncommitted change", code)
	}
	// The matched profile's own script check stays in the full list, not lost in the fallback.
	if link := checkByCommand(t, m, "script check-links"); link["exit"] != float64(0) || link["output"] != "base link ok\n" {
		t.Errorf("script check = %v, want the profile's check in the full list", link)
	}
}

// S14: a script check runs from the copy at the base commit, not the one in the head.
func TestOutcomeNewPlanScriptCheckRunsFromItsBaseCopy(t *testing.T) {
	dir := planRepo(t, planPolicy)
	planWrite(t, dir, ".gabo/review/checks/check-links", "#!/bin/sh\necho head link ok\n", 0o755)
	planWrite(t, dir, "docs/a.md", "# a\n", 0o644)
	planGit(t, dir, "add", "-A")
	planGit(t, dir, "commit", "-q", "-m", "chore: change the script and a doc")
	out, err := runPlanOutcome(t, dir, "--task", "1616", "--base", "dev")
	if err != nil {
		t.Fatalf("outcome new: %v", err)
	}
	m := decodeSkeleton(t, out.Bytes())
	if link := checkByCommand(t, m, "script check-links"); link["exit"] != float64(0) || link["output"] != "base link ok\n" {
		t.Errorf("script check = %v, want the output of the base copy", link)
	}
}

// planPolicyScripts is planPolicy with a docs profile whose script checks fail in two ways: one
// times out, and one is not on the base commit.
const planPolicyScripts = `version: 1
runtimes:
  coder: session
  reviewer: session
  assistant: [claude]
repo:
  name: testeos-z/gabo-ai
  integration_branch: dev
parallelism: 1
review:
  checks:
    - sh tools/docs.sh
  human_only_paths: [gabo.yaml]
  profiles:
    - name: docs
      paths: ["docs/**"]
      checks:
        - script: slow-check
          timeout: 1
        - script: slow-child
          timeout: 1
        - script: background
        - script: background-timed
          timeout: 1
        - script: no-such
`

// S14: a script check that times out reads its timeout, not a bare signal, and a script missing at
// the base commit reads not run with the reason, each with exit -1.
func TestOutcomeNewPlanScriptFailuresAreNamed(t *testing.T) {
	dir := planRepo(t, planPolicyScripts)
	planWrite(t, dir, "docs/a.md", "# a\n", 0o644)
	planGit(t, dir, "add", "-A")
	planGit(t, dir, "commit", "-q", "-m", "docs: a")
	start := time.Now()
	out, err := runPlanOutcome(t, dir, "--task", "1616", "--base", "dev")
	if err != nil {
		t.Fatalf("outcome new: %v", err)
	}
	m := decodeSkeleton(t, out.Bytes())
	if slow := checkByCommand(t, m, "script slow-check"); slow["exit"] != float64(-1) || slow["output"] != "timed out after 1s" {
		t.Errorf("slow script = %v, want exit -1 and timed out after 1s", slow)
	}
	if child := checkByCommand(t, m, "script slow-child"); child["exit"] != float64(-1) || child["output"] != "timed out after 1s" {
		t.Errorf("script with a child = %v, want exit -1 and timed out after 1s", child)
	}
	if bg := checkByCommand(t, m, "script background"); bg["exit"] != float64(0) || bg["output"] != "background ok\n" {
		t.Errorf("script that exits 0 with a child = %v, want exit 0 and its output", bg)
	}
	if bt := checkByCommand(t, m, "script background-timed"); bt["exit"] != float64(0) || bt["output"] != "background ok\n" {
		t.Errorf("script with a timeout that exits 0 with a child = %v, want exit 0 and its output", bt)
	}
	if elapsed := time.Since(start); elapsed > 7*time.Second {
		t.Errorf("outcome new took %v: a child that keeps the output open held it past the timeout", elapsed)
	}
	missing := checkByCommand(t, m, "script no-such")
	if missing["exit"] != float64(-1) || !strings.HasPrefix(missing["output"].(string), "not run: script no-such is not an executable file") {
		t.Errorf("missing script = %v, want exit -1 and the reason", missing)
	}
}

// S14 (intent 0046 S9 default): a script check with no timeout still has a limit, the reviewer's
// CHECK_TIMEOUT default of 1800 seconds, so gabo never waits on it forever.
func TestScriptLimitDefaultsToTheReviewerLimit(t *testing.T) {
	if got := scriptLimit(outcome.Entry{Command: "script x", Script: true}); got != 1800 {
		t.Errorf("scriptLimit without a timeout = %d, want 1800", got)
	}
	if got := scriptLimit(outcome.Entry{Command: "script x", Script: true, Timeout: 5}); got != 5 {
		t.Errorf("scriptLimit with timeout 5 = %d, want 5", got)
	}
}
