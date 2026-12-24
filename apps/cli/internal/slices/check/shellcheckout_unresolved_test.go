package check

import "testing"

// Issue #1561: when the folder of git checkout cannot be read (a variable, or a
// cd into one), a first operand that is readable is not dropped as a revision.
// It is judged by its spelling, so a human-only path still blocks, in both the
// cd form and the git -C form.
func TestGitCheckoutUnresolvedFolderJudgesReadablePath(t *testing.T) {
	t.Parallel()
	blocked := []string{
		"cd \"$WT\" && git checkout .claude/agents/x.md",
		"git -C \"$WT\" checkout .claude/agents/x.md",
		"git -C \"$WT\" checkout .github/ci.yml",
		"cd \"$WT\" && git checkout AGENTS.md",
	}
	for _, c := range blocked {
		if got := humanWrites(c, true); len(got) == 0 {
			t.Errorf("%q: nothing judged, want a block", c)
		}
	}
}

// Issue #1561: the branch-name and revision cases of an unreadable folder keep
// passing: a readable branch name is not a human-only path, and an unreadable
// revision is still dropped.
func TestGitCheckoutUnresolvedBranchNamesPass(t *testing.T) {
	t.Parallel()
	allowed := []string{
		"git -C \"$WT\" checkout main",
		"git -C \"$WT\" checkout feat/1561-x",
		"cd \"$WT\" && git checkout feat/1561-x",
		"git -C \"$WT\" checkout $B",
		"git -C \"$WT\" checkout -b f origin/dev",
	}
	for _, c := range allowed {
		if got := humanWrites(c, true); len(got) != 0 {
			t.Errorf("%q: judged %v, want none", c, got)
		}
	}
}

// Issue #1561: git restore and git checkout -- <path> already block a
// human-only path in an unreadable folder; pinned so the first-operand fix does
// not change them.
func TestGitRestoreAndCheckoutDashDashUnresolvedFolderBlock(t *testing.T) {
	t.Parallel()
	blocked := []string{
		"cd \"$WT\" && git restore .claude/agents/x.md",
		"git -C \"$WT\" restore .claude/agents/x.md",
		"git -C \"$WT\" checkout -- .claude/agents/x.md",
		"cd \"$WT\" && git checkout -- AGENTS.md",
	}
	for _, c := range blocked {
		if got := humanWrites(c, true); len(got) == 0 {
			t.Errorf("%q: nothing judged, want a block", c)
		}
	}
}
