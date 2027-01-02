package skills

import (
	"os/exec"
	"strings"
	"sync"
	"testing"
)

// reviewerSuites keeps the one run of each shell suite of the reviewer, so that the
// tests that read its cases do not start it again in the same test binary.
var reviewerSuites sync.Map

type suiteRun struct {
	once sync.Once
	out  []byte
	err  error
}

// runReviewerSuite runs one shell suite of the reviewer once and gives its output.
func runReviewerSuite(t *testing.T, script string) ([]byte, error) {
	t.Helper()
	if testing.Short() {
		t.Skip("shell tests skipped in -short mode")
	}
	for _, tool := range []string{"bash", "git", "jq", "flock", "setsid"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not found: %v", tool, err)
		}
	}
	v, _ := reviewerSuites.LoadOrStore(script, &suiteRun{})
	run := v.(*suiteRun)
	run.once.Do(func() { run.out, run.err = exec.Command("bash", script).CombinedOutput() })
	return run.out, run.err
}

// requireRowCases fails when a case of the proof row fails in the suite, when the
// suite fails, or when fewer cases than want ran, so a case that goes missing
// cannot pass silently.
func requireRowCases(t *testing.T, script, row string, want int) {
	t.Helper()
	out, err := runReviewerSuite(t, script)
	ran := 0
	for _, line := range strings.Split(string(out), "\n") {
		if !strings.Contains(line, row) {
			continue
		}
		switch {
		case strings.HasPrefix(line, "FAIL"):
			t.Errorf("%s: %s", script, line)
		case strings.HasPrefix(line, "ok "):
			ran++
		}
	}
	if err != nil {
		t.Errorf("bash %s: %v\n%s", script, err, out)
	}
	if ran < want {
		t.Errorf("%s: %d cases of %s ran, want %d or more", script, ran, row, want)
	}
}

const (
	reviewSuite = "gabo-reviewer/scripts/tests/review.test.sh"
	mergeSuite  = "gabo-reviewer/scripts/tests/merge-head.test.sh"
)

// Proof row V14 of intent 0048 (S11, S12): the reviewer runs the close scripts of an
// intent pull request, and a person merges it. The cases are in both suites.
func TestI0048V14_ReviewerCloseRows(t *testing.T) {
	t.Parallel()
	requireRowCases(t, reviewSuite, "I0048V14", 48)
	requireRowCases(t, mergeSuite, "I0048V14", 62)
}

// Proof row V17 of intent 0048 (S14): product QA with and without review.product_qa.
func TestI0048V17_ProductQA(t *testing.T) {
	t.Parallel()
	requireRowCases(t, reviewSuite, "I0048V17", 18)
}
