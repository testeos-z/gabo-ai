package outcome

import (
	"errors"
	"strings"
	"testing"
)

type failingCommits struct{}

func (failingCommits) Commits(string) ([]Commit, error) {
	return nil, errors.New("exit 128: bad revision")
}

type failingChecks struct{}

func (failingChecks) Run(string) (Check, error) {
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
