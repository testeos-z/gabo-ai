package skills

import (
	"testing"
	"unicode/utf8"
)

// Intent 0040 S6 (plan T51, intent 0041): the catalog skill gabo-runtime-opencode
// stays at most 20000 characters; its moved detail lives in references/ with a
// load rule in SKILL.md, and every moved heading is still served from there.
func TestRuntimeOpenCodeSkillUnder20000(t *testing.T) {
	t.Parallel()
	b, err := content.ReadFile("gabo-runtime-opencode/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	if n := utf8.RuneCountInString(doc); n > 20000 {
		t.Errorf("gabo-runtime-opencode/SKILL.md is %d characters; the limit is 20000", n)
	}
	requireIn(t, "gabo-runtime-opencode/SKILL.md", doc, []string{
		"load `references/build-steps.md`",
		"load `references/sources.md`",
	})
	for _, ref := range []string{"gabo-runtime-opencode/references/build-steps.md", "gabo-runtime-opencode/references/sources.md"} {
		if _, err := Catalog().Open(ref); err != nil {
			t.Errorf("%s: %v", ref, err)
		}
	}
	requireIn(t, "gabo-runtime-opencode/references/build-steps.md", readCatalog(t, "gabo-runtime-opencode/references/build-steps.md"), []string{"## Build Steps"})
	requireIn(t, "gabo-runtime-opencode/references/sources.md", readCatalog(t, "gabo-runtime-opencode/references/sources.md"), []string{"## Sources"})
}
