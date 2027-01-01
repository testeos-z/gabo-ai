package skills

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

const waveRecordPath = "gabo-wave-report/scripts/wave-record.sh"

// Intent 0024 S1, PD3: the script ships with the catalog and the Codex plugin
// carries a byte-identical copy.
func TestWaveRecordScriptShips(t *testing.T) {
	files, err := Files()
	if err != nil {
		t.Fatal(err)
	}
	var data []byte
	for _, f := range files {
		if f.Path == waveRecordPath {
			data = f.Data
		}
	}
	if data == nil {
		t.Fatalf("%s is not in Files(): add it to the //go:embed lines of skills.go", waveRecordPath)
	}
	cp, err := os.ReadFile(filepath.Join(repoRoot, "plugins/codex/skills", waveRecordPath))
	if err != nil {
		t.Fatalf("Codex plugin copy: %v", err)
	}
	if !bytes.Equal(cp, data) {
		t.Fatalf("plugins/codex/skills/%s differs from the catalog; refresh it with cp", waveRecordPath)
	}
}

func TestWaveRecordShellTests(t *testing.T) {
	if testing.Short() {
		t.Skip("shell tests skipped in -short mode")
	}
	for _, tool := range []string{"bash", "sh"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not found: %v", tool, err)
		}
	}
	out, err := runWaveRecordSuite()
	if err != nil {
		t.Fatalf("wave-record shell tests: %v\n%s", err, out)
	}
}

// Intent 0049 S15 (TRD 9.2): the wave report stamps the reviewer's check times before it measures them,
// so a wave closed by another session or resumed has them.
func TestWaveReportStampsReviewsBeforeMeasures(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot, "apps/cli/internal/skills/gabo-wave-report/SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	start := strings.Index(text, "9. **Measures**")
	if start < 0 {
		t.Fatal("wave report SKILL.md has no step 9 Measures")
	}
	step := text[start:]
	if end := strings.Index(step, "\n10. "); end > 0 {
		step = step[:end]
	}
	stamp := strings.Index(step, "stamp check-time")
	measures := strings.Index(step, "--wave <run id> measures")
	if stamp < 0 || measures < 0 || stamp > measures {
		t.Fatalf("step 9 must stamp the check times of the reviews before it runs measures:\n%s", step)
	}
	if !strings.Contains(step, "before running `measures`") || !strings.Contains(step, "no check-time stamp yet") {
		t.Fatalf("step 9 must stamp before running measures, and only the reviews with no check-time stamp yet:\n%s", step)
	}
}


// waveRecordSuite holds the one run of the wave-record shell suite in this test
// binary: TestWaveRecordShellTests and the I0048V19 test read the same output.
var waveRecordSuite struct {
	once sync.Once
	out  []byte
	err  error
}

func runWaveRecordSuite() ([]byte, error) {
	waveRecordSuite.once.Do(func() {
		waveRecordSuite.out, waveRecordSuite.err = exec.Command("bash", "gabo-wave-report/scripts/tests/wave-record.test.sh").CombinedOutput()
	})
	return waveRecordSuite.out, waveRecordSuite.err
}
