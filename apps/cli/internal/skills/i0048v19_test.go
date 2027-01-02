package skills

import (
	"strings"
	"testing"
)

// TestI0048V19_FinalRunAndReadsInWaveReport reads the I0048V19 cases of the wave
// record shell suite (intent 0048 S16, proof row V19): the wave report prints the
// rows, time and cost of the final run and the code reads, and unknown for what
// nobody recorded. It reads the output of the one suite run of this test binary
// (runWaveRecordSuite), so the suite does not run twice. It fails when one of those
// cases fails or when none ran.
func TestI0048V19_FinalRunAndReadsInWaveReport(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("shell tests skipped in -short mode")
	}
	out, err := runWaveRecordSuite()
	if err != nil {
		t.Fatalf("wave-record shell suite: %v\n%s", err, out)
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
		t.Fatalf("no I0048V19 case ran in the wave-record shell suite:\n%s", out)
	}
}
