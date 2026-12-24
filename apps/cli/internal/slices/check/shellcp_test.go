package check

import "testing"

// Issue #1514: cp reads its sources, so only what it writes is judged: the
// destination, and the name each source gets in it.
func TestCpJudgesOnlyWhatItWrites(t *testing.T) {
	t.Parallel()
	for _, c := range []string{
		"cp AGENTS.md /tmp/notes",
		"cp gabo.yaml docs/example.yaml",
		"cp -r .github /tmp/x/",
		"cp .github/a.yml .github/b.yml /tmp/x",
		"cp -t /tmp/x AGENTS.md",
		"cp --target-directory=/tmp/x AGENTS.md",
		"cp --target-directory /tmp/x AGENTS.md",
		"cp -rt/tmp/x AGENTS.md",
		"cp -- AGENTS.md /tmp/x",
		"cp $SRC/a.md /tmp/x/",
		"sudo cp AGENTS.md /tmp/x",
	} {
		if got := humanWrites(c, true); len(got) != 0 {
			t.Errorf("%q is blocked by %v; want allowed", c, got)
		}
	}
	for _, c := range []string{
		"cp /tmp/x AGENTS.md",
		"cp AGENTS.md .github/copy.md",
		"cp /tmp/AGENTS.md .",
		"cp -r /tmp/repo/. .",
		"cp /tmp/x $DEST",
		"cp $F docs",
		"cp /tmp/x /tmp/y .github",
		"cp /tmp/x -t .github",
		"cp --target=.github /tmp/x",
		// The words after these options are not what their place suggests.
		"cp -St a AGENTS.md",
		"cp a AGENTS.md -S .bak",
		"cp a AGENTS.md --suffix .bak",
		"cp a AGENTS.md --sparse always",
		"cp a AGENTS.md --no-preserve mode",
		// The last word is the file of a redirection, not the destination.
		"cp /tmp/x .github/y > /tmp/log",
		"cp /tmp/x AGENTS.md 2>/dev/null",
		"cp /tmp/x AGENTS.md < /tmp/in",
		"cp /tmp/x AGENTS.md &> /tmp/log",
		// A brace can expand into the source and the destination.
		"cp {/tmp/x,AGENTS.md}",
		"cp /tmp/x {docs,.github}/y",
		// A link to the file is a way to write it later.
		"cp -l AGENTS.md /tmp/x",
		"cp -as AGENTS.md /tmp/x",
		"cp --link AGENTS.md /tmp/x",
		"cp --sym AGENTS.md /tmp/x",
		// --parents keeps the folders of the source.
		"cp --parents .github/a.yml docs",
	} {
		if len(humanWrites(c, true)) == 0 {
			t.Errorf("%q is allowed; want blocked", c)
		}
	}
	// mv removes its source, so both ends stay judged.
	if len(humanWrites("mv AGENTS.md /tmp/x", true)) == 0 {
		t.Error("mv of a human-only path is allowed")
	}
}
