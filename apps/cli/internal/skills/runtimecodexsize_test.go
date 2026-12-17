package skills

import (
	"testing"
	"unicode/utf8"
)

// Intent 0040 S6 (plan T53, intent 0041): the catalog skill gabo-runtime-codex
// stays at most 20000 characters; its moved detail lives in references/ with a
// load rule in SKILL.md, and every moved section is still served from there.
func TestRuntimeCodexSkillUnder20000(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-runtime-codex/SKILL.md")
	if n := utf8.RuneCountInString(doc); n > 20000 {
		t.Errorf("gabo-runtime-codex/SKILL.md is %d characters; the limit is 20000", n)
	}
	refs := []string{"sources.md", "build-probe.md", "main-session-entry.md", "build-checks.md"}
	for _, ref := range refs {
		requireIn(t, "gabo-runtime-codex/SKILL.md", doc, []string{"`references/" + ref + "`"})
		if _, err := Catalog().Open("gabo-runtime-codex/references/" + ref); err != nil {
			t.Errorf("gabo-runtime-codex/references/%s: %v", ref, err)
		}
	}
}
