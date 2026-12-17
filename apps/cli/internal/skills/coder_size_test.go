package skills

import (
	"strings"
	"testing"
)

// Intent 0040 S6 (plan T12, intent 0041): the catalog skill gabo-coder stays
// at most 20000 characters; its moved detail lives in references/ with a load
// rule in SKILL.md, and every moved heading is still served from there.
func TestCoderSkillUnder20000(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-coder/SKILL.md")
	if n := len(doc); n > 20000 {
		t.Errorf("gabo-coder/SKILL.md is %d characters; the limit is 20000", n)
	}
	requireIn(t, "gabo-coder/SKILL.md", doc, []string{
		"load `references/cleanup-gate.md`",
		"load `references/fresh-context-verifier.md`",
	})
	for _, ref := range []string{"gabo-coder/references/cleanup-gate.md", "gabo-coder/references/fresh-context-verifier.md"} {
		if _, err := Catalog().Open(ref); err != nil {
			t.Errorf("%s: %v", ref, err)
		}
	}
	cleanup := readCatalog(t, "gabo-coder/references/cleanup-gate.md")
	requireIn(t, "gabo-coder/references/cleanup-gate.md", cleanup, []string{"### Cleanup gate (intent 0033 S1", "Missing path record (S5)"})
	verifier := readCatalog(t, "gabo-coder/references/fresh-context-verifier.md")
	if !strings.Contains(verifier, "### Fresh-context verifier") {
		t.Error("gabo-coder/references/fresh-context-verifier.md: no Fresh-context verifier section")
	}
}
