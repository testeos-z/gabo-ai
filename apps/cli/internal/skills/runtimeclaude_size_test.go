package skills

import (
	"io/fs"
	"testing"
	"unicode/utf8"
)

// Intent 0040 S6 (plan T54, intent 0041): the catalog skill gabo-runtime-claude
// stays at most 20000 characters; its moved detail lives in references/ with
// a load rule in SKILL.md, and every reference it names exists.
func TestRuntimeClaudeSkillUnder20000(t *testing.T) {
	t.Parallel()
	b, err := fs.ReadFile(Catalog(), runtimeClaude)
	if err != nil {
		t.Fatal(err)
	}
	if n := utf8.RuneCount(b); n > 20000 {
		t.Errorf("gabo-runtime-claude/SKILL.md is %d characters; the limit is 20000", n)
	}
	requireIn(t, runtimeClaude, string(b), []string{"`references/sources.md`"})
	if _, err := fs.ReadFile(Catalog(), "gabo-runtime-claude/references/sources.md"); err != nil {
		t.Errorf("gabo-runtime-claude/references/sources.md: %v", err)
	}
}
