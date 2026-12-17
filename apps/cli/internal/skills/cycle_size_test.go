package skills

import (
	"testing"
	"unicode/utf8"
)

// Intent 0040 S6 (plan T57, intent 0041): the catalog skill gabo-cycle stays
// at most 20000 characters; its moved detail lives in references/ with a load
// rule in SKILL.md, and every moved rule is still served from there.
func TestCycleSkillUnder20000(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-cycle/SKILL.md")
	if n := utf8.RuneCountInString(doc); n > 20000 {
		t.Errorf("gabo-cycle/SKILL.md is %d characters; the limit is 20000", n)
	}
	requireIn(t, "gabo-cycle/SKILL.md", doc, []string{
		"load `references/intent-claim.md`",
		"load `references/wave-start.md`",
		"load `references/resume.md`",
		"load `references/launch.md`",
		"load `references/outcomes.md`",
		"load `references/close-and-report.md`",
		"load `references/caps-and-trace.md`",
		"load `references/resource-ledger.md`",
		"load `references/eval-and-todo.md`",
	})
	for _, ref := range []string{
		"intent-claim.md", "wave-start.md", "resume.md", "launch.md", "outcomes.md", "close-and-report.md",
		"caps-and-trace.md", "resource-ledger.md", "eval-and-todo.md",
	} {
		if _, err := Catalog().Open("gabo-cycle/references/" + ref); err != nil {
			t.Errorf("gabo-cycle/references/%s: %v", ref, err)
		}
	}
}
