package skills

import "testing"

// assistantMovedRefs are the references/ files that hold rules moved out of
// gabo-assistant/SKILL.md (intent 0040 S6, plan T56).
var assistantMovedRefs = []string{
	"wave-start.md",
	"wave-close.md",
	"personalization.md",
	"intent-claims.md",
	"planning-record.md",
	"branch-worktree-cleanup.md",
}

// assistantDoc is gabo-assistant/SKILL.md with the references it loads: a rule
// moved to references/ is still served by the skill.
func assistantDoc(t *testing.T) string {
	t.Helper()
	doc := readCatalog(t, "gabo-assistant/SKILL.md")
	for _, f := range assistantMovedRefs {
		doc += "\n" + readCatalog(t, "gabo-assistant/references/"+f)
	}
	return doc
}

// assistantDocFor is assistantDoc for the SKILL.md path and the file itself otherwise.
func assistantDocFor(t *testing.T, p string) string {
	t.Helper()
	if p == "gabo-assistant/SKILL.md" {
		return assistantDoc(t)
	}
	return readCatalog(t, p)
}
