package skills

import (
	"io/fs"
	"testing"
	"unicode/utf8"
)

// Intent 0040 S6 (plan T52, intent 0041): the catalog skill gabo-runtime-pi
// stays at most 20000 characters; its moved detail lives in references/ with
// a load rule in SKILL.md, and every reference it names exists.
func TestRuntimePiSkillUnder20000(t *testing.T) {
	t.Parallel()
	b, err := fs.ReadFile(Catalog(), runtimePi)
	if err != nil {
		t.Fatal(err)
	}
	if n := utf8.RuneCount(b); n > 20000 {
		t.Errorf("gabo-runtime-pi/SKILL.md is %d characters; the limit is 20000", n)
	}
	requireIn(t, runtimePi, string(b), []string{"`references/sources.md`", "`references/main-session-entry.md`", "`references/grants.md`"})
	for _, ref := range []string{"sources.md", "main-session-entry.md", "grants.md"} {
		if _, err := fs.ReadFile(Catalog(), "gabo-runtime-pi/references/"+ref); err != nil {
			t.Errorf("gabo-runtime-pi/references/%s: %v", ref, err)
		}
	}
}
