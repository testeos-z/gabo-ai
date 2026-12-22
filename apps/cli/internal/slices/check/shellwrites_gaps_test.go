package check

import "testing"

// A2 (issue #1514): shell writes the guard did not judge before. Each command
// writes a human-only path of humanList, so it must be judged.
func TestHumanOnlyShellWritesGapsAreJudged(t *testing.T) {
	t.Parallel()
	blocked := []string{
		"ln -s ../../other/AGENTS.md",
		"ln ../../other/CLAUDE.md",
		"link src/a.md AGENTS.md",
		"git restore --source=HEAD -- .github/ci.yml",
		"git restore --source HEAD .claude/settings.json",
		"git restore -sHEAD .github/ci.yml",
		"git restore .github/ci.yml",
		"git restore --staged --worktree .github/ci.yml",
		"git restore --pathspec-from-file=list.txt",
		"git -C .github restore ci.yml",
		"git -c core.x=1 -C .claude restore settings.json",
		"git --work-tree=/x restore src/a.md",
		"git checkout HEAD -- .github/ci.yml",
		"git checkout -- AGENTS.md",
		"git checkout .github/ci.yml",
		"git rm .github/ci.yml",
		"git rm -r .claude",
		"git mv src/a.md .github/ci.yml",
		"git -C src checkout -- ../AGENTS.md",
		"install -m 644 src/a.md .github/x.md",
		"install -d .claude",
		"touch .github/ci.yml",
		"touch -r src/a.md .github/x",
		"dd if=/dev/null of=.github/ci.yml",
	}
	for _, c := range blocked {
		if got := humanWrites(c, true); len(got) == 0 {
			t.Errorf("%q: no human-only write judged, want one", c)
		}
	}
}

// A2 neighbors: the same commands on ordinary paths, and the forms that write
// only the index or read a value that is not a path, stay allowed.
func TestHumanOnlyShellWritesGapNeighborsStayAllowed(t *testing.T) {
	t.Parallel()
	allowed := []string{
		"ln -s src/a.md",
		"ln -s src/a.md link.md",
		"git restore -s AGENTS.md src/a.md",
		"git restore --source HEAD src/a.md",
		"git restore src/a.md",
		"git restore --staged .github/ci.yml",
		"git -C src restore a.md",
		"git checkout main",
		"git checkout -- src/a.md",
		"git -C src checkout -- a.md",
		"git rm --cached .github/ci.yml",
		"git rm src/a.md",
		"git mv src/a.md src/b.md",
		"install -m 644 src/a.md src/b.md",
		"touch src/a.md",
		"dd if=src/a of=src/b",
	}
	for _, c := range allowed {
		if got := humanWrites(c, true); len(got) != 0 {
			t.Errorf("%q: judged %v, want none", c, got)
		}
	}
}
