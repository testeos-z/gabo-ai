package docscheck

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// Intent 0040 S24 (c), T34: the read-only branch and worktree check passes its
// tests in a disposable repository with a bare remote: it reports merged
// branches, prunable worktrees and worktrees outside <repo>-worktrees, exits
// non-zero only with --strict, and deletes nothing.
func TestBranchWorktreeCheckScript(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	out, err := exec.Command("bash", filepath.Join(repoRoot, "scripts/gabo/tests/branch-worktree-check.test.sh")).CombinedOutput()
	if err != nil {
		t.Fatalf("branch-worktree-check.test.sh: %v\n%s", err, out)
	}
}
