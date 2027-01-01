package skills

import (
	"os/exec"
	"strings"
	"testing"
)

// I0048V10 (intent 0048 S7, D5): a clean pull request that edits an intent's
// proof.md waits for a person. The cases are the I0048V10 lines of
// merge-head.test.sh. This test runs that file and fails when one case fails,
// or when the number of I0048V10 cases differs from the one the plan names, so
// a case that goes missing cannot pass silently.
const i0048V10Cases = 10

func TestI0048V10ProofMergeHold(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("shell tests skipped in -short mode")
	}
	for _, tool := range []string{"bash", "jq"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not found: %v", tool, err)
		}
	}
	const script = "gabo-reviewer/scripts/tests/merge-head.test.sh"
	out, err := exec.Command("bash", script).CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v\n%s", script, err, out)
	}
	var ran, failed int
	for _, line := range strings.Split(string(out), "\n") {
		switch {
		case strings.HasPrefix(line, "ok    I0048V10"):
			ran++
		case strings.HasPrefix(line, "FAIL  I0048V10"):
			failed++
		}
	}
	if failed > 0 {
		t.Fatalf("%d I0048V10 case(s) failed:\n%s", failed, out)
	}
	if ran != i0048V10Cases {
		t.Fatalf("ran %d I0048V10 cases, want %d:\n%s", ran, i0048V10Cases, out)
	}
}
