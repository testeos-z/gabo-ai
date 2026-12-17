package skills

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// sweepRun runs script with args in dir (the test's own directory when empty)
// and returns its combined output and exit code.
func sweepRun(t *testing.T, dir string, env []string, script string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command("bash", append([]string{script}, args...)...)
	cmd.Dir = dir
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return string(out), exitErr.ExitCode()
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(out), 0
}

// sweepWith runs the helper on the local checkout with the PR records prs and an empty ledger.
func (r *sweepRepo) sweepWith(t *testing.T, env []string, prs []sweepPR) (string, int) {
	t.Helper()
	prsPath := filepath.Join(r.root, "case-prs.json")
	b, err := json.Marshal(prs)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(prsPath, b, 0o644); err != nil {
		t.Fatal(err)
	}
	ledger := filepath.Join(r.root, "case-ledger.txt")
	if err := os.WriteFile(ledger, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	return sweepRun(t, "", env, sweepScript, "--repo", r.local, "--integration", "dev", "--prs", prsPath, "--ledger", ledger)
}

// Intent 0040 S24(b), #1266 finding 1: a failed ls-remote is not an absent remote
// branch; the branch is kept with its reason and nothing is deleted.
func TestSessionSweepKeepsBranchesWhenLsRemoteFails(t *testing.T) {
	t.Parallel()
	r := newSweepRepo(t)
	r.commitOn(t, "task/20-remote-fail", "dev")
	r.merge(t, "task/20-remote-fail", "dev")
	r.addPR(20, "MERGED", "dev", "task/20-remote-fail", delbGit(t, r.env, r.seed, "rev-parse", "task/20-remote-fail"))
	r.localBranches(t, "task/20-remote-fail")

	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	shim := t.TempDir()
	script := "#!/bin/sh\nfor a in \"$@\"; do\n  if [ \"$a\" = ls-remote ]; then echo 'fake ls-remote failure' >&2; exit 128; fi\ndone\nexec " + realGit + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(shim, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	env := append(append([]string{}, r.env...), "PATH="+shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, code := r.sweepWith(t, env, r.prs)
	if code != 0 {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	if remote, local := sweepExists(t, r, "task/20-remote-fail"); !remote || !local {
		t.Errorf("deleted after a failed ls-remote (remote %v, local %v):\n%s", remote, local, out)
	}
	if !strings.Contains(out, "leftover: task/20-remote-fail kept, git ls-remote origin failed") {
		t.Errorf("no leftover line for the failed ls-remote in:\n%s", out)
	}
}

// Intent 0040 S24(b), #1266 finding 2: among the MERGED records of a branch, the one
// whose head is the branch head is used, not the oldest.
func TestSessionSweepUsesTheRecordWhoseHeadIsTheBranchHead(t *testing.T) {
	t.Parallel()
	r := newSweepRepo(t)
	oldHead := r.commitOn(t, "task/21-reused", "dev")
	r.merge(t, "task/21-reused", "dev")
	r.pushMore(t, "task/21-reused")
	newHead := delbGit(t, r.env, r.seed, "rev-parse", "task/21-reused")
	r.merge(t, "task/21-reused", "dev")
	r.localBranches(t, "task/21-reused")

	prs := []sweepPR{
		{Number: 21, State: "MERGED", BaseRefName: "dev", HeadRefName: "task/21-reused", HeadRefOid: newHead},
		{Number: 22, State: "MERGED", BaseRefName: "dev", HeadRefName: "task/21-reused", HeadRefOid: oldHead},
	}
	out, code := r.sweepWith(t, r.env, prs)
	if code != 0 {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	if remote, local := sweepExists(t, r, "task/21-reused"); remote || local {
		t.Errorf("kept although PR #21 merged the branch head (remote %v, local %v):\n%s", remote, local, out)
	}
}

// Intent 0040 S24(b), #1266 finding 3: a branch that cannot be deleted keeps its
// worktree; the worktree is not removed before the branch check.
func TestSessionSweepKeepsTheWorktreeWhenTheBranchCannotBeDeleted(t *testing.T) {
	t.Parallel()
	r := newSweepRepo(t)
	h := r.commitOn(t, "task/23-ahead", "dev")
	r.merge(t, "task/23-ahead", "dev")
	r.addPR(23, "MERGED", "dev", "task/23-ahead", h)
	r.localBranches(t, "task/23-ahead")
	wt := filepath.Join(r.root, "gabo-ai-worktrees", "I0041", "T23")
	delbGit(t, r.env, r.local, "worktree", "add", "-q", wt, "task/23-ahead")
	delbCommit(t, r.env, wt, "ahead.txt", "feat: unpushed work")

	out, code := r.sweepWith(t, r.env, r.prs)
	if code != 0 {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	if _, err := os.Stat(wt); err != nil {
		t.Errorf("worktree removed although its branch is kept: %v\n%s", err, out)
	}
	if remote, local := sweepExists(t, r, "task/23-ahead"); !remote || !local {
		t.Errorf("branch deleted with unpushed work (remote %v, local %v)", remote, local)
	}
	if strings.Contains(out, "removed: task/23-ahead") {
		t.Errorf("reported removed:\n%s", out)
	}
}

// Intent 0040 S24(b), #1266 finding 4: --prs must name a readable JSON array of
// PR records; otherwise the helper exits 2 and deletes nothing.
func TestSessionSweepRejectsAnInvalidPRsFile(t *testing.T) {
	t.Parallel()
	r := newSweepRepo(t)
	r.commitOn(t, "task/24-invalid", "dev")
	r.merge(t, "task/24-invalid", "dev")
	r.localBranches(t, "task/24-invalid")
	bad := filepath.Join(r.root, "bad-prs.json")
	if err := os.WriteFile(bad, []byte(`{"not":"an array"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, prs := range []string{bad, filepath.Join(r.root, "missing.json")} {
		out, code := sweepRun(t, "", r.env, sweepScript, "--repo", r.local, "--integration", "dev", "--prs", prs)
		if code != 2 {
			t.Errorf("--prs %s: exit %d, want 2:\n%s", prs, code, out)
		}
		if !strings.Contains(out, "--prs") {
			t.Errorf("--prs %s: no message naming --prs:\n%s", prs, out)
		}
	}
	if remote, local := sweepExists(t, r, "task/24-invalid"); !remote || !local {
		t.Errorf("deleted with an invalid --prs (remote %v, local %v)", remote, local)
	}
}

// Intent 0040 S24(b), #1266 finding 5: the Session Start command of gabo-assistant
// runs against a sweep repository and exits 0 (the wiring, not only the text).
func TestSessionSweepSessionStartCommandRuns(t *testing.T) {
	t.Parallel()
	r := newSweepRepo(t)
	h := r.commitOn(t, "task/25-wired", "dev")
	r.merge(t, "task/25-wired", "dev")
	r.addPR(25, "MERGED", "dev", "task/25-wired", h)
	r.localBranches(t, "task/25-wired")

	catalog := readCatalog(t, "gabo-assistant/SKILL.md")
	cmdRe := regexp.MustCompile("bash (\\.gabo/skills/gabo-assistant/scripts/session-sweep\\.sh --repo [^`]*)")
	m := cmdRe.FindStringSubmatch(catalog)
	if m == nil {
		t.Fatal("gabo-assistant/SKILL.md: no session-sweep command in Session Start")
	}
	prsPath := filepath.Join(r.root, "prs.json")
	b, err := json.Marshal(r.prs)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(prsPath, b, 0o644); err != nil {
		t.Fatal(err)
	}
	line := strings.NewReplacer("<main checkout>", r.local, "<repo.integration_branch>", "dev", "<dir>/prs.json", prsPath).Replace(m[1])
	fields := strings.Fields(line)
	out, code := sweepRun(t, repoRoot, r.env, fields[0], fields[1:]...)
	if code != 0 {
		t.Fatalf("Session Start command exit %d:\n%s", code, out)
	}
	if !strings.Contains(out, "removed: task/25-wired") || !strings.Contains(out, "sweep: removed") {
		t.Errorf("Session Start command did not sweep:\n%s", out)
	}
}

// Intent 0040 S24(b), #1266 finding 6: Session Start states that a failed remote check
// deletes nothing.
func TestSessionSweepDocumentsFailClosedRemoteCheck(t *testing.T) {
	t.Parallel()
	catalog := readCatalog(t, "gabo-assistant/SKILL.md")
	_, start, ok := strings.Cut(catalog, "## Session Start\n")
	if !ok {
		t.Fatal("gabo-assistant/SKILL.md: no ## Session Start section")
	}
	start, _, _ = strings.Cut(start, "\n## ")
	requireIn(t, "gabo-assistant Session Start", start, []string{
		"A failed fetch or ls-remote deletes nothing",
	})
}
