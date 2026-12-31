package outcome

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

type failingCommits struct{}

func (failingCommits) Commits(string) ([]Commit, error) {
	return nil, errors.New("exit 128: bad revision")
}

type failingChecks struct{}

func (failingChecks) Run(Entry) (Check, error) {
	return Check{}, errors.New("exec: go: not found")
}

// A git log that cannot be read reads "not run" in commits, never an empty list.
func TestGatherUnreadableCommitsSaysNotRun(t *testing.T) {
	t.Parallel()
	b, err := Gather("1247", Ports{
		Issues:  fakeIssues{title: "I0040/T44: x", body: "Spec refs: S2."},
		Commits: failingCommits{},
		Checks:  &fakeChecks{},
	}, "origin/dev", nil)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := decodeMap(t, b)["commits"].(string)
	if !strings.HasPrefix(got, "not run: git log origin/dev..HEAD:") {
		t.Errorf("commits = %q, want a not run line naming the git log", got)
	}
}

// A check that cannot start keeps its command with exit -1 and a not run output.
func TestGatherUnrunnableCheckSaysNotRun(t *testing.T) {
	t.Parallel()
	b, err := Gather("1247", Ports{
		Issues:  fakeIssues{title: "I0040/T44: x", body: "Spec refs: S2."},
		Commits: &fakeCommits{},
		Checks:  failingChecks{},
	}, "origin/dev", []string{"go version"})
	if err != nil {
		t.Fatal(err)
	}
	checks, _ := decodeMap(t, b)["checks"].([]any)
	if len(checks) != 1 {
		t.Fatalf("checks = %v, want the one command", checks)
	}
	c := checks[0].(map[string]any)
	if c["command"] != "go version" || c["exit"] != float64(-1) || !strings.HasPrefix(c["output"].(string), "not run: ") {
		t.Errorf("check = %v, want command, exit -1 and a not run output", c)
	}
}

// A spec of the wrong shape is one schema failure; no linked S# is then judged missing.
func TestValidateSpecsMalformedSpecIsNotAlsoMissingEntries(t *testing.T) {
	t.Parallel()
	m := loadValid(t)
	m["spec"] = "S4"
	err := ValidateSpecs(encode(t, m), []string{"S4"})
	if err == nil {
		t.Fatal("a string spec validates")
	}
	if strings.Contains(err.Error(), "spec: S4 entry missing") {
		t.Errorf("a malformed spec also reads an entry as missing: %v", err)
	}
}

// S14: an entry the plan does not run is never started: it reads not run with the plan's reason
// and exit -1; a run entry is started once, and a script entry is marked as one.
func TestGatherPlannedRunsOnlyTheRunEntries(t *testing.T) {
	t.Parallel()
	checks := &fakeChecks{}
	b, err := GatherPlanned("1616", Ports{
		Issues:  fakeIssues{title: "I0049/T6: x", body: "Spec refs: S14."},
		Commits: &fakeCommits{},
		Checks:  checks,
	}, "dev", []Entry{
		{Command: "sh tools/docs.sh"},
		{Command: "sh tools/code.sh", NotRun: "no matched profile needs it"},
		{Command: "script check-links", Script: true},
	}, Run{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(checks.ran, []string{"sh tools/docs.sh", "script check-links"}) {
		t.Errorf("started %v, want only the run entries", checks.ran)
	}
	cs, _ := decodeMap(t, b)["checks"].([]any)
	if len(cs) != 3 {
		t.Fatalf("checks = %v, want three entries", cs)
	}
	code := cs[1].(map[string]any)
	if code["command"] != "sh tools/code.sh" || code["exit"] != float64(-1) || code["output"] != "not run: no matched profile needs it" {
		t.Errorf("not run entry = %v", code)
	}
}

// S14: a skeleton with a not run entry still validates once the model fills the content.
func TestGatherPlannedNotRunValidates(t *testing.T) {
	t.Parallel()
	b, err := GatherPlanned("1616", Ports{
		Issues:  fakeIssues{title: "I0049/T6: x", body: "Spec refs: S14."},
		Commits: &fakeCommits{},
		Checks:  &fakeChecks{},
	}, "dev", []Entry{
		{Command: "sh tools/docs.sh"},
		{Command: "sh tools/code.sh", NotRun: "no matched profile needs it"},
	}, Run{})
	if err != nil {
		t.Fatal(err)
	}
	valid := loadValid(t)
	m := decodeMap(t, b)
	for _, f := range []string{"status", "pr", "head_sha", "trace_id", "sources", "prompt_version", "model", "cost", "author", "review_status", "odd", "contract", "tests", "integration", "verifier", "rdd"} {
		m[f] = valid[f]
	}
	m["spec"] = []any{map[string]any{"id": "S14", "status": "covered"}}
	if err := Validate(encode(t, m)); err != nil {
		t.Fatalf("outcome with a not run check rejected: %v", err)
	}
}
