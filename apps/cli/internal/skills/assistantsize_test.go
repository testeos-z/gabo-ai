package skills

import (
	"io/fs"
	"strings"
	"testing"
	"unicode/utf8"
)

// Intent 0040 S6 (plan T56, intent 0041): the catalog skill gabo-assistant
// stays at most 20000 characters; its moved detail lives in references/ with
// a load rule in SKILL.md, and every moved heading is still served from there.
func TestAssistantSkillUnder20000(t *testing.T) {
	t.Parallel()
	b, err := fs.ReadFile(Catalog(), "gabo-assistant/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	if n := utf8.RuneCount(b); n > 20000 {
		t.Errorf("gabo-assistant/SKILL.md is %d characters; the limit is 20000", n)
	}
	moved := []struct{ file, heading string }{
		{"wave-start.md", "## Wave Start (J3)"},
		{"wave-close.md", "## Wave Close"},
		{"personalization.md", "## Personalization (D22)"},
		{"intent-claims.md", "## Intent Claims (intent 0013 S8, S12)"},
		{"planning-record.md", "## Planning Record"},
		{"branch-worktree-cleanup.md", "## Branch and Worktree Cleanup (intent 0040 S24(a), D13)"},
	}
	for _, m := range moved {
		ref := "gabo-assistant/references/" + m.file
		rb, err := fs.ReadFile(Catalog(), ref)
		if err != nil {
			t.Errorf("%s: %v", ref, err)
			continue
		}
		if !strings.Contains(string(rb), m.heading) {
			t.Errorf("%s: no %q section", ref, m.heading)
		}
		if load := "`.gabo/skills/gabo-assistant/references/" + m.file + "`"; !strings.Contains(doc, load) {
			t.Errorf("gabo-assistant/SKILL.md: no load rule for %s", load)
		}
	}
}
