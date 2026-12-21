package reviewermodel

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/execrunner"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewplan"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewplan/adapters/gitrepo"
)

const planPolicy = `version: 1
runtimes:
  coder: session
  reviewer: session
  assistant: [claude]
repo:
  name: testeos-z/gabo-ai
  integration_branch: dev
parallelism: 3
review:
  checks:
    - go test ./...
    - check:links
  human_only_paths: [gabo.yaml]
  profiles:
    - name: docs
      paths: ["docs/**"]
      checks: [check:links]
`

func planGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.test",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.test")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// planFixture: main has the policy; feat adds one docs file (a docs-only range).
func planFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	planGit(t, dir, "init", "-q", "-b", "main")
	planGit(t, dir, "config", "commit.gpgsign", "false")
	if err := os.WriteFile(filepath.Join(dir, "gabo.yaml"), []byte(planPolicy), 0o644); err != nil {
		t.Fatal(err)
	}
	planGit(t, dir, "add", "-A")
	planGit(t, dir, "commit", "-q", "-m", "base")
	planGit(t, dir, "switch", "-q", "-c", "feat")
	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs", "a.md"), []byte("# a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	planGit(t, dir, "add", "-A")
	planGit(t, dir, "commit", "-q", "-m", "docs")
	return dir
}

func runPlan(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := NewPlanCommand(reviewplan.Reader{Repo: gitrepo.Git{Runner: execrunner.New(), Dir: dir}})
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

// S10: the text output lists the plan of a docs-only range and exits 0.
func TestPlanTextListsTheDocsOnlyPlan(t *testing.T) {
	t.Parallel()
	out, err := runPlan(t, planFixture(t), "--base", "main", "--head", "feat")
	if err != nil {
		t.Fatalf("plan: %v\n%s", err, out)
	}
	for _, want := range []string{
		"profiles: docs\n",
		"full review: no\n",
		"checks to run:\n  check:links\n",
		"skipped:\n  go test ./... (no matched profile needs it)\n",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output lacks %q:\n%s", want, out)
		}
	}
}

// S10: --json prints one object with a version and the same plan.
func TestPlanJSONCarriesVersionAndTheSamePlan(t *testing.T) {
	t.Parallel()
	out, err := runPlan(t, planFixture(t), "--base", "main", "--head", "feat", "--json")
	if err != nil {
		t.Fatalf("plan --json: %v\n%s", err, out)
	}
	var got struct {
		Version  int      `json:"version"`
		Profiles []string `json:"profiles"`
		Full     bool     `json:"full"`
		Checks   []struct {
			Command string `json:"command"`
		} `json:"checks"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not one JSON object: %v\n%s", err, out)
	}
	if got.Version != 1 || got.Full || len(got.Profiles) != 1 || got.Profiles[0] != "docs" {
		t.Fatalf("plan = %+v, want version 1, profile docs, not full", got)
	}
	if len(got.Checks) != 1 || got.Checks[0].Command != "check:links" {
		t.Fatalf("checks = %+v, want check:links", got.Checks)
	}
}

// S10: an unknown ref is an error, and the command fails.
func TestPlanFailsOnAnUnknownRef(t *testing.T) {
	t.Parallel()
	out, err := runPlan(t, planFixture(t), "--base", "main", "--head", "nope")
	if err == nil || !strings.Contains(err.Error(), "nope") {
		t.Fatalf("plan error = %v, output %q; want an error that names nope", err, out)
	}
}
