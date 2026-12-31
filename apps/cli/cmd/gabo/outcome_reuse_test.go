package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The final report reuses a passed check of the same commit: the second run starts no check,
// its entry keeps the output and exit code and shows reused; an uncommitted change runs it again.
func TestOutcomeNewReusesAProvenCheck(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	runs := filepath.Join(t.TempDir(), "runs.log")
	t.Setenv("RUNS_LOG", runs)
	dir := planRepo(t, planPolicyNoProfiles)
	planWrite(t, dir, "tools/code.sh", "echo run >> \"$RUNS_LOG\"\necho code ok\n", 0o644)
	planGit(t, dir, "add", "-A")
	planGit(t, dir, "commit", "-q", "-m", "feat: change")
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))

	first, err := runPlanOutcome(t, dir, "--task", "1617", "--base", "dev")
	if err != nil {
		t.Fatal(err)
	}
	if c := checkByCommand(t, decodeSkeleton(t, first.Bytes()), "sh tools/code.sh"); c["reused"] != nil {
		t.Fatalf("the first run reused a check: %v", c)
	}

	second, err := runPlanOutcome(t, dir, "--task", "1617", "--base", "dev")
	if err != nil {
		t.Fatal(err)
	}
	c := checkByCommand(t, decodeSkeleton(t, second.Bytes()), "sh tools/code.sh")
	reused, _ := c["reused"].(map[string]any)
	if reused == nil || reused["by"] != "coder" || reused["commit"] != head {
		t.Fatalf("the second run did not reuse the check of this commit: %v", c)
	}
	if c["exit"] != float64(0) || !strings.Contains(c["output"].(string), "code ok") {
		t.Errorf("the reused entry lost its exit or output: %v", c)
	}
	if n := runCount(t, runs); n != 1 {
		t.Fatalf("the check ran %d times, want 1", n)
	}

	planWrite(t, dir, "docs/note.md", "uncommitted\n", 0o644)
	third, err := runPlanOutcome(t, dir, "--task", "1617", "--base", "dev")
	if err != nil {
		t.Fatal(err)
	}
	if c := checkByCommand(t, decodeSkeleton(t, third.Bytes()), "sh tools/code.sh"); c["reused"] != nil {
		t.Errorf("an uncommitted change reused a check: %v", c)
	}
	if n := runCount(t, runs); n != 2 {
		t.Errorf("after an uncommitted change the check ran %d times in all, want 2", n)
	}
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return string(out)
}

// runCount counts the lines the check script wrote to runs.log, one per run.
func runCount(t *testing.T, path string) int {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	return strings.Count(string(b), "run\n")
}
