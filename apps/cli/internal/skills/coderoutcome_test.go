package skills

import (
	"strings"
	"testing"
)

// Intent 0040 S27 point 2, intent 0041 S1 (plan T9): the coder report scaffolds
// the outcome object with gabo outcome new, fills it, checks it with gabo outcome
// validate and holds it as one fenced toon block. No labeled prose line stays beside it.
func TestCoderReportScaffoldsAndValidatesTheOutcome(t *testing.T) {
	t.Parallel()
	text := readCatalog(t, "gabo-coder/SKILL.md")
	start := strings.Index(text, "### Methodology report block")
	end := strings.Index(text, "DONE carries")
	if start < 0 || end < start {
		t.Fatal("gabo-coder/SKILL.md: no methodology report block")
	}
	block := text[start:end]
	requireIn(t, "gabo-coder/SKILL.md (report block)", block, []string{
		"`gabo outcome new --task <issue> --base origin/<intent-branch> > <dir>/outcome.toon`",
		"Fill every empty slot with the content",
		"`gabo outcome validate <dir>/outcome.toon`",
		"until it exits 0",
		"one fenced `toon` block",
	})
	for _, old := range []string{"Until T9", "labeled lines", "one fenced `json` block", "`odd: RED", "`spec S<n>: covered`"} {
		if strings.Contains(block, old) {
			t.Errorf("gabo-coder/SKILL.md: the report block still holds the prose form %q", old)
		}
	}
}
