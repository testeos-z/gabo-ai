package skills

import (
	"os/exec"
	"strings"
	"testing"
)

// TestI0048V19_FinalRunAndReadsInWaveReport runs the I0048V19 cases of the wave
// record shell suite (intent 0048 S16, proof row V19): the wave report prints the
// rows, time and cost of the final run and the code reads, and unknown for what
// nobody recorded. The test fails when one of those cases fails or when none ran.
func TestI0048V19_FinalRunAndReadsInWaveReport(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("shell tests skipped in -short mode")
	}
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skipf("bash not found: %v", err)
	}
	suite := "gabo-wave-report/scripts/tests/wave-record.test.sh"
	out, err := exec.Command("bash", suite).CombinedOutput()
	if err != nil {
		t.Fatalf("bash %s: %v\n%s", suite, err, out)
	}
	ran := 0
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "FAIL") {
			t.Errorf("%s", line)
		}
		if strings.HasPrefix(line, "ok ") && strings.Contains(line, "I0048V19") {
			ran++
		}
	}
	if ran == 0 {
		t.Fatalf("no I0048V19 case ran in %s:\n%s", suite, out)
	}
}
