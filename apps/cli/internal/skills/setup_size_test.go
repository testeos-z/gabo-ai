package skills

import (
	"strings"
	"testing"
)

// Intent 0040 S6 (plan T50, intent 0041): the catalog skill gabo-setup stays
// at most 20000 characters; its moved detail lives in references/ with a load
// rule in SKILL.md, and every moved section is still served from there.
func TestSetupSkillUnder20000(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-setup/SKILL.md")
	if n := len(doc); n > 20000 {
		t.Errorf("gabo-setup/SKILL.md is %d characters; the limit is 20000", n)
	}
	refs := []string{
		"gabo-setup/references/sync-config.md",
		"gabo-setup/references/ask-details.md",
		"gabo-setup/references/branch-protection.md",
		"gabo-setup/references/product-model.md",
		"gabo-setup/references/review-profiles.md",
	}
	for _, ref := range refs {
		if !strings.Contains(doc, "references/"+strings.TrimPrefix(ref, "gabo-setup/references/")) {
			t.Errorf("gabo-setup/SKILL.md: no load rule for %s", ref)
		}
		if _, err := Catalog().Open(ref); err != nil {
			t.Errorf("%s: %v", ref, err)
		}
	}
}
