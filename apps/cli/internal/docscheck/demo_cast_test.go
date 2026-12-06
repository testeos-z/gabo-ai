package docscheck

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// demoCastRel is the committed recording that README embeds (S2, plan T5).
const demoCastRel = "docs/assets/gabo-wave.cast"

// demoCastLimit is the size the plan sets for the recording (300 KB).
const demoCastLimit = 300 * 1024

// generateDemoCast runs the recording script with no terminal attached and
// returns the cast it wrote to out.
func generateDemoCast(t *testing.T, out string) []byte {
	t.Helper()
	cmd := exec.Command("bash", filepath.Join(repoRoot, "scripts/demo/record-wave.sh"), out)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir()}
	if msg, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("record-wave.sh failed: %v\n%s", err, msg)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read %s: %v", out, err)
	}
	return b
}

func TestDemoCastIsAsciicastV2WithWaveTranscript(t *testing.T) {
	b := generateDemoCast(t, filepath.Join(t.TempDir(), "wave.cast"))
	lines := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	if len(lines) < 10 {
		t.Fatalf("cast has %d lines, want a full wave transcript", len(lines))
	}
	var header struct {
		Version int `json:"version"`
		Width   int `json:"width"`
		Height  int `json:"height"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &header); err != nil {
		t.Fatalf("header is not JSON: %v", err)
	}
	if header.Version != 2 || header.Width <= 0 || header.Height <= 0 {
		t.Fatalf("header = %+v, want asciicast version 2 with a size", header)
	}
	var transcript strings.Builder
	last := -1.0
	for i, line := range lines[1:] {
		var ev []any
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			t.Fatalf("event line %d is not JSON: %v", i+2, err)
		}
		if len(ev) != 3 {
			t.Fatalf("event line %d has %d fields, want 3", i+2, len(ev))
		}
		ts, ok := ev[0].(float64)
		if !ok || ts < last {
			t.Fatalf("event line %d time %v is not a non-decreasing number", i+2, ev[0])
		}
		last = ts
		if kind, _ := ev[1].(string); kind != "o" {
			t.Fatalf("event line %d kind %v, want \"o\"", i+2, ev[1])
		}
		text, ok := ev[2].(string)
		if !ok {
			t.Fatalf("event line %d data is not a string", i+2)
		}
		transcript.WriteString(text)
	}
	for _, step := range []string{"intent", "plan", "T1", "coder", "review", "merge", "DONE"} {
		if !strings.Contains(transcript.String(), step) {
			t.Errorf("transcript lacks the %q step", step)
		}
	}
}

func TestDemoCastRerunIsByteIdentical(t *testing.T) {
	dir := t.TempDir()
	first := generateDemoCast(t, filepath.Join(dir, "a.cast"))
	second := generateDemoCast(t, filepath.Join(dir, "b.cast"))
	if !bytes.Equal(first, second) {
		t.Fatal("two runs of record-wave.sh differ; the transcript must be deterministic")
	}
}

func TestDemoCastIsCommittedUnderLimitAndCurrent(t *testing.T) {
	info, err := os.Stat(filepath.Join(repoRoot, demoCastRel))
	if err != nil {
		t.Fatalf("%s is missing: run scripts/demo/record-wave.sh: %v", demoCastRel, err)
	}
	if info.Size() > demoCastLimit {
		t.Fatalf("%s is %d bytes, over the %d limit", demoCastRel, info.Size(), demoCastLimit)
	}
	committed := read(t, demoCastRel)
	fresh := generateDemoCast(t, filepath.Join(t.TempDir(), "wave.cast"))
	if committed != string(fresh) {
		t.Fatalf("%s is stale: rerun scripts/demo/record-wave.sh", demoCastRel)
	}
}
