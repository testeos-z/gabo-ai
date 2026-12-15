package outcome

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
)

type fakeIssues struct {
	title, body string
	err         error
}

func (f fakeIssues) Issue(string) (string, string, error) { return f.title, f.body, f.err }

type fakeCommits struct {
	commits []Commit
	base    string
}

func (f *fakeCommits) Commits(base string) ([]Commit, error) {
	f.base = base
	return f.commits, nil
}

type fakeChecks struct{ ran []string }

func (f *fakeChecks) Run(command string) (Check, error) {
	f.ran = append(f.ran, command)
	return Check{Command: command, Output: "ok\n", Exit: 0}, nil
}

// S27 point 1 lists these S7 fields; the skeleton carries every one of them.
var requiredFields = []string{
	"status", "task", "pr", "head_sha", "checks", "trace_id", "sources", "prompt_version", "model",
	"cost", "author", "review_status", "odd", "spec", "contract", "tests", "integration", "commits",
	"verifier", "rdd",
}

func decodeMap(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("skeleton is not JSON: %v\n%s", err, b)
	}
	return m
}

func TestSpecIDsReadsEachLinkedSpecOnce(t *testing.T) {
	t.Parallel()
	body := "Spec refs: S27, D16, S7, S2. The summary cites S27 points 2 and 3."
	if got, want := SpecIDs(body), []string{"S2", "S7", "S27"}; !slices.Equal(got, want) {
		t.Fatalf("SpecIDs() = %v, want %v", got, want)
	}
}

func TestSpecIDsTwoLinksGiveTwoSlots(t *testing.T) {
	t.Parallel()
	if got, want := SpecIDs("Links S3 and S4."), []string{"S3", "S4"}; !slices.Equal(got, want) {
		t.Fatalf("SpecIDs() = %v, want %v", got, want)
	}
}

// A body with a "Spec refs:" line links only the ids on that line; S# cited
// elsewhere in the body (a gate name, a neighbor requirement) are context.
func TestSpecIDsPrefersTheSpecRefsLine(t *testing.T) {
	t.Parallel()
	body := "### Context\n\nSpec refs: S27, D16, S7, S2. Parent intent #1164.\n\nKeeps the S19 gate working (S1)."
	if got, want := SpecIDs(body), []string{"S2", "S7", "S27"}; !slices.Equal(got, want) {
		t.Fatalf("SpecIDs() = %v, want %v", got, want)
	}
}

func TestTaskIDFromTitle(t *testing.T) {
	t.Parallel()
	if got := TaskID("I0040/T44: `gabo outcome new` scaffold"); got != "T44" {
		t.Fatalf("TaskID() = %q, want T44", got)
	}
	if got := TaskID("no task id here"); got != "" {
		t.Fatalf("TaskID() = %q, want empty", got)
	}
}

func TestGatherSkeletonHasEveryRequiredField(t *testing.T) {
	t.Parallel()
	b, err := Gather("1247", Ports{
		Issues:  fakeIssues{title: "I0040/T44: x", body: "Spec refs: S2."},
		Commits: &fakeCommits{},
		Checks:  &fakeChecks{},
	}, "origin/dev", nil)
	if err != nil {
		t.Fatal(err)
	}
	m := decodeMap(t, b)
	for _, f := range requiredFields {
		if _, ok := m[f]; !ok {
			t.Errorf("skeleton lacks required field %q", f)
		}
	}
}

func TestGatherPrefillsSpecsCommitsAndChecks(t *testing.T) {
	t.Parallel()
	commits := &fakeCommits{commits: []Commit{{SHA: strings.Repeat("a", 40), Message: "feat(x): one"}}}
	checks := &fakeChecks{}
	b, err := Gather("1247", Ports{
		Issues:  fakeIssues{title: "I0040/T44: x", body: "Links S3 and S4."},
		Commits: commits,
		Checks:  checks,
	}, "origin/0040", []string{"go version", "go env GOOS"})
	if err != nil {
		t.Fatal(err)
	}
	if commits.base != "origin/0040" {
		t.Errorf("commits read from %q, want origin/0040", commits.base)
	}
	if !slices.Equal(checks.ran, []string{"go version", "go env GOOS"}) {
		t.Errorf("checks ran %v", checks.ran)
	}
	m := decodeMap(t, b)
	if got := m["task"]; got != "T44" {
		t.Errorf("task = %v, want T44", got)
	}
	spec, _ := m["spec"].([]any)
	if len(spec) != 2 {
		t.Fatalf("spec has %d slots, want 2 (S3 and S4): %v", len(spec), spec)
	}
	if id := spec[0].(map[string]any)["id"]; id != "S3" {
		t.Errorf("first spec slot id = %v, want S3", id)
	}
	got, _ := m["commits"].([]any)
	if len(got) != 1 || got[0].(map[string]any)["sha"] != strings.Repeat("a", 40) {
		t.Errorf("commits = %v, want the one git log commit", got)
	}
	cs, _ := m["checks"].([]any)
	if len(cs) != 2 {
		t.Fatalf("checks = %v, want two", cs)
	}
	first := cs[0].(map[string]any)
	if first["command"] != "go version" || first["output"] != "ok\n" || first["exit"] != float64(0) {
		t.Errorf("first check = %v, want command, output and exit", first)
	}
}

func TestGatherNoTaskIssueSaysNotRun(t *testing.T) {
	t.Parallel()
	b, err := Gather("9999", Ports{
		Issues:  fakeIssues{err: errors.New("gh issue view exited 1")},
		Commits: &fakeCommits{},
		Checks:  &fakeChecks{},
	}, "origin/dev", nil)
	if err != nil {
		t.Fatal(err)
	}
	m := decodeMap(t, b)
	if got := m["contract"]; got != NoTaskIssue {
		t.Fatalf("contract = %v, want %q", got, NoTaskIssue)
	}
}

func TestSkeletonIsRejectedUntilFilled(t *testing.T) {
	t.Parallel()
	b, err := Gather("1247", Ports{
		Issues:  fakeIssues{title: "I0040/T44: x", body: "Spec refs: S2."},
		Commits: &fakeCommits{},
		Checks:  &fakeChecks{},
	}, "origin/dev", nil)
	if err != nil {
		t.Fatal(err)
	}
	verr := Validate(b)
	if verr == nil {
		t.Fatal("an unfilled skeleton validates; the model must fill the content first")
	}
	for _, f := range []string{"status", "odd"} {
		if !strings.Contains(verr.Error(), f) {
			t.Errorf("validate error does not name %s: %v", f, verr)
		}
	}
}

// The model fills only the content: a skeleton filled from the valid fixture validates.
func TestFilledSkeletonValidates(t *testing.T) {
	t.Parallel()
	b, err := Gather("1247", Ports{
		Issues:  fakeIssues{title: "I0040/T44: x", body: "Spec refs: S2."},
		Commits: &fakeCommits{},
		Checks:  &fakeChecks{},
	}, "origin/dev", nil)
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := os.ReadFile("testdata/valid.json")
	if err != nil {
		t.Fatal(err)
	}
	var valid, m map[string]any
	if err := json.Unmarshal(fixture, &valid); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"status", "pr", "head_sha", "trace_id", "sources", "prompt_version", "model", "cost", "author", "review_status", "odd", "contract", "tests", "integration", "verifier", "rdd"} {
		m[f] = valid[f]
	}
	m["spec"] = []any{map[string]any{"id": "S2", "status": "covered"}}
	filled, _ := json.Marshal(m)
	if err := Validate(filled); err != nil {
		t.Fatalf("filled skeleton rejected: %v", err)
	}
}
