package skills

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestI0048V15_FailedCheckStopsModelRead runs the I0048V15 cases of the reviewer
// shell suite (intent 0048 S13, proof row V15): a failed planned check stops the
// model read and product QA. The suite runs only those cases, selected by
// GABO_REVIEWER_TEST_ONLY. The test fails when one of them fails or when none ran.
func TestI0048V15_FailedCheckStopsModelRead(t *testing.T) {
	t.Parallel()
	for _, tool := range []string{"bash", "git", "jq", "flock", "setsid"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not found: %v", tool, err)
		}
	}
	suite := filepath.Join("gabo-reviewer", "scripts", "tests", "review.test.sh")
	cmd := exec.Command("bash", suite)
	cmd.Env = append(os.Environ(), "GABO_REVIEWER_TEST_ONLY=I0048V15")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("bash %s: %v\n%s", suite, err, out)
	}
	ran := 0
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "FAIL") {
			t.Errorf("%s", line)
		}
		if strings.HasPrefix(line, "ok ") && strings.Contains(line, "I0048V15") {
			ran++
		}
	}
	if ran == 0 {
		t.Fatalf("no I0048V15 case ran in %s:\n%s", suite, out)
	}
}
