package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Intent 0040 S24 (plan T41, worker task): after its task PR merged into the
// intent branch, the coder's Task Close removes the worktree with
// `git worktree remove` (never --force) and deletes the local and remote task
// branch through the delete-branch block, which checks the merge against the
// accepted base. origin/dev does not hold the task, so the check must name the
// intent branch.
func TestCoderWorkerCleanupLeavesNothingAfterMerge(t *testing.T) {
	t.Parallel()
	const intent = "0040-intent"
	r := delbSetup(t, delbCase{merged: true, into: intent})
	wt := filepath.Join(filepath.Dir(r.local), "task-wt")
	delbGit(t, r.env, r.local, "worktree", "add", "-q", wt, r.branch)
	if st := delbGit(t, r.env, wt, "status", "--porcelain", "--ignored=matching"); st != "" {
		t.Fatalf("worktree holds more than committed work: %q", st)
	}
	delbGit(t, r.env, r.local, "worktree", "remove", wt)
	if _, err := os.Stat(wt); !os.IsNotExist(err) {
		t.Errorf("worktree still on disk after git worktree remove: %v", err)
	}
	out, err := delbRun(t, r, intent)
	if err != nil {
		t.Fatalf("delete-branch block refused a task merged into its intent branch: %v\n%s", err, out)
	}
	if strings.Contains(out, "leftover") {
		t.Errorf("delete-branch block reported a leftover:\n%s", out)
	}
	if got := delbLocalBranch(t, r); got != "" {
		t.Errorf("local task branch left behind: %q", got)
	}
	if got := delbRemoteBranch(t, r); got != "" {
		t.Errorf("remote task branch left behind: %q", got)
	}
	requireNoTemp(t, r)
}

// Intent 0040 S24 (plan T41, question 22): the coder's close report names the
// state of its worktree and branch, and the check names the accepted base.
func TestCoderTaskCloseReportMarksItsLedgerEntries(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-coder/SKILL.md")
	requireIn(t, "gabo-coder/SKILL.md", doc, []string{
		"`ledger: <worktree path> removed or leftover; <branch> removed or leftover`",
		"checked against the PR's accepted base (the intent branch for a task PR, `dev` for any other)",
	})
}

// Intent 0040 S24 (plan T41, question 22): the cycle marks the ledger entries of
// a DONE task removed from the coder's close report.
func TestCycleMarksDoneLedgerEntriesRemoved(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-cycle/SKILL.md")
	requireIn(t, "gabo-cycle/SKILL.md", doc, []string{
		"On DONE, the coder's `ledger:` line marks that task's worktree and branch entries `removed` (or `leftover` where the line names one)",
	})
}
