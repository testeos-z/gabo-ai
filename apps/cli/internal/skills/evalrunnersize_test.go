package skills

import (
	"io/fs"
	"testing"
	"unicode/utf8"
)

// Intent 0040 S6 (plan T55, intent 0041): the catalog skill gabo-eval-runner
// stays at most 20000 characters; its moved detail lives in references/ with a
// load rule in SKILL.md, and every reference it names exists.
func TestEvalRunnerSkillUnder20000(t *testing.T) {
	t.Parallel()
	b, err := fs.ReadFile(Catalog(), evalRunnerSkill+"/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	if n := utf8.RuneCount(b); n > 20000 {
		t.Errorf("gabo-eval-runner/SKILL.md is %d characters; the limit is 20000", n)
	}
	requireIn(t, evalRunnerSkill+"/SKILL.md", string(b), []string{"load `references/notice.md`"})
	for _, ref := range []string{"notice.md"} {
		if _, err := fs.ReadFile(Catalog(), evalRunnerSkill+"/references/"+ref); err != nil {
			t.Errorf("gabo-eval-runner/references/%s: %v", ref, err)
		}
	}
}
