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

// C2 (issue #1514): without --, the first operand of git checkout is a revision
// when its folder cannot be read, and is not judged; the later operands, and
// every path after --, still block.
func TestGitCheckoutFirstOperandInAnUnreadableFolder(t *testing.T) {
	t.Parallel()
	allowed := []string{
		"git -C \"$WT\" checkout main",
		"cd \"$WT\" && git checkout main",
		"git -C \"$WT\" checkout -b f origin/dev",
	}
	for _, c := range allowed {
		if got := humanWrites(c, true); len(got) != 0 {
			t.Errorf("%q: judged %v, want none", c, got)
		}
	}
	blocked := []string{
		"git -C \"$WT\" checkout -- a.md",
		"git -C \"$WT\" checkout main a.md",
	}
	for _, c := range blocked {
		if got := humanWrites(c, true); len(got) == 0 {
			t.Errorf("%q: nothing judged, want a block", c)
		}
	}
}

// C3 (issue #1514): git reads a long option of a subcommand by a unique prefix.
// --wor is --worktree, --pathspec-from= is --pathspec-from-file, and --stag is
// not --staged for the exemption: an abbreviation blocks instead of exempting.
// A prefix of --source still takes its value.
func TestGitLongOptionPrefixesAreRead(t *testing.T) {
	t.Parallel()
	blocked := []string{
		"git restore --source HEAD --staged --wor .claude/agents/x.md",
		"git restore --pathspec-from=/tmp/l",
		"git restore --stag .github/ci.yml",
	}
	for _, c := range blocked {
		if got := humanWrites(c, true); len(got) == 0 {
			t.Errorf("%q: nothing judged, want a block", c)
		}
	}
	if got := humanWrites("git restore --sour .github/ci.yml src/a.md", true); len(got) != 0 {
		t.Errorf("--sour: judged %v, want its value taken and no block", got)
	}
}

// C3 (issue #1514): pathspec magic (:/, :(top), :!) names paths the guard cannot
// read, so restore, rm and checkout after -- block; checkout without -- blocks
// its first operand too, which may be a revision.
func TestGitPathspecMagicBlocks(t *testing.T) {
	t.Parallel()
	blocked := []string{
		"git restore ':/.claude/agents/x.md'",
		"git restore ':(top).claude/agents/x.md'",
		"git restore ':!x'",
		"git rm ':/.claude/agents/x.md'",
		"git checkout -- ':/.claude/agents/x.md'",
		"git checkout ':/.claude/agents/x.md'",
	}
	for _, c := range blocked {
		if got := humanWrites(c, true); len(got) == 0 {
			t.Errorf("%q: nothing judged, want a block", c)
		}
	}
}

// C3 (issue #1514): git takes --config-env name=envvar as two words, so the
// value is skipped and the subcommand is still read; the attached forms too.
func TestGitConfigEnvTakesItsValue(t *testing.T) {
	t.Parallel()
	blocked := []string{
		"git --config-env core.x=FOO restore .claude/agents/x.md",
		"git --config-env=core.x=FOO restore .claude/agents/x.md",
		"git --exec-path=/usr/lib/git-core restore .claude/agents/x.md",
		"git --super-prefix=sub/ restore .claude/agents/x.md",
	}
	for _, c := range blocked {
		if got := humanWrites(c, true); len(got) == 0 {
			t.Errorf("%q: nothing judged, want a block", c)
		}
	}
}
