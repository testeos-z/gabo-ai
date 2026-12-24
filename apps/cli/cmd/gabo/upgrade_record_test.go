package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Intent 0047 S27, question 20: a release runs only with one passing Part B row
// per engine for its version, read from the Part B section alone.
func TestUpgradeRecordGate(t *testing.T) {
	row := func(engine, version, result string) string {
		return "| " + engine + " | " + version + " | 2026-01-01 | owner | yes | yes | yes | yes | " + result + " |\n"
	}
	const heading = "## Part B: record\n\n"
	three := row("Claude Code", "0.30.0", "pass") + row("OpenCode", "0.30.0", "pass") + row("Pi", "0.30.0", "pass")
	all := three + row("Codex", "0.30.0", "pass")

	cases := []struct {
		name, record, version, want string
		exit                        int
	}{
		{"every engine passes", heading + all, "0.30.0", "", 0},
		{"older versions stay in the table", heading + row("Codex", "0.29.0", "fail") + all, "0.30.0", "", 0},
		{"one engine is missing", heading + three, "0.30.0", "missing: Codex 0.30.0", 1},
		{"one engine is blank", heading + three + "| Codex | | | | | | | | |\n", "0.30.0", "missing: Codex 0.30.0", 1},
		{"one engine fails", heading + three + row("Codex", "0.30.0", "fail"), "0.30.0", "not passing: Codex 0.30.0", 1},
		{"a fail is hidden by a second row", heading + all + row("Codex", "0.30.0", "fail"), "0.30.0", "repeated: Codex 0.30.0", 1},
		{"another version", heading + all, "0.31.0", "missing: Pi 0.31.0", 1},
		{"the dots are literal", heading + strings.ReplaceAll(all, "0.30.0", "0x30x0"), "0.30.0", "missing: Pi 0.30.0", 1},
		{"rows before Part B do not count", "## Probe\n\n" + all + heading, "0.30.0", "missing: Pi 0.30.0", 1},
		{"rows after Part B do not count", heading + "## Other\n\n" + all, "0.30.0", "missing: Pi 0.30.0", 1},
		{"a version that is not x.y.z", heading + all, ".*", "version must be x.y.z", 2},
	}
	script := absPath("../../../../scripts/release/check-upgrade-record.sh")
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "probes.md")
			if err := os.WriteFile(file, []byte(c.record), 0o644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", script, c.version, file)
			out, _ := cmd.CombinedOutput()
			if got := cmd.ProcessState.ExitCode(); got != c.exit {
				t.Fatalf("exit %d, want %d:\n%s", got, c.exit, out)
			}
			if !strings.Contains(string(out), c.want) {
				t.Errorf("output does not contain %q:\n%s", c.want, out)
			}
		})
	}
}
