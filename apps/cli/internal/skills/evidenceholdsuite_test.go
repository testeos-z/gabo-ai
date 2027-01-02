package skills

import (
	"os/exec"
	"testing"
)

// Intent 0049 S13 (plan T32, proof rows P28 and P29): the wave report holds back evidence
// with a credential or personal data, never copies one into Seen, and opens every reference.
// The shell suite of evidence-hold.sh checks each of these, one name per row.
func TestI0049P28EvidenceHoldShellSuite(t *testing.T) {
	if testing.Short() {
		t.Skip("shell tests skipped in -short mode")
	}
	out, err := exec.Command("bash", "gabo-wave-report/scripts/tests/evidence-hold.test.sh").CombinedOutput()
	if err != nil {
		t.Fatalf("evidence-hold shell tests: %v\n%s", err, out)
	}
}
