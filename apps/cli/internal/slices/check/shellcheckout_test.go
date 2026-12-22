package check

import "testing"

// Issue #1514 (D2): with --, only the words after it are paths. Without it, an
// unreadable first operand is a revision (HEAD~1, $B) and is not judged; every
// other operand is judged, and an unreadable later operand is a path.
func TestGitCheckoutRevisionsAreNotJudged(t *testing.T) {
	t.Parallel()
	allowed := []string{
		"git checkout HEAD~1",
		"git checkout HEAD~1 -- README.md",
		"git checkout $B",
	}
	for _, c := range allowed {
		if got := humanWrites(c, true); len(got) != 0 {
			t.Errorf("%q: judged %v, want none", c, got)
		}
	}
}

// Issue #1514 (D2): the paths of git checkout still block; the root holds
// human-only paths, so git restore . and git checkout -- . block too.
func TestGitCheckoutPathsStillBlock(t *testing.T) {
	t.Parallel()
	blocked := []string{
		"git checkout HEAD~1 -- .claude/agents/x.md",
		"git checkout main .claude/agents/x.md",
		"git checkout .claude/agents/x.md",
		"git checkout main $F",
		"git checkout -- .",
		"git restore .",
	}
	for _, c := range blocked {
		if got := humanWrites(c, true); len(got) == 0 {
			t.Errorf("%q: no human-only write judged, want one", c)
		}
	}
}
