package skills

import (
	"strings"
	"testing"
)

// I0048V18 (intent 0048 S15.1, plan T16): gabo-setup reads the project's own
// type check, lint, build and test commands and shows each one that
// review.checks does not run as new in its proposal. The proposal writes
// nothing before the owner accepts.
func TestI0048V18SetupReadsProjectCommands(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-setup/references/review-profiles.md")
	requireAll(t, doc, []string{
		"type check", "lint", "build", "test",
		"| command | kind | status |",
		"not in `review.checks`",
		"Read only, and run none.",
		"Never guess a command",
		"An accepted `new` command is written in the Write step",
		"lists its checks; it is never `full: true`",
		"the project's install check, first",
	})
	propose := strings.Index(doc, "## Propose")
	accept := strings.Index(doc, "## Accept")
	table := strings.Index(doc, "| command | kind | status |")
	if !(propose < table && table < accept) {
		t.Fatalf("the command table must sit in Propose, before Accept: Propose %d, table %d, Accept %d", propose, table, accept)
	}
	skill := readCatalog(t, "gabo-setup/SKILL.md")
	requireAll(t, skill, []string{"type check, lint, build and test commands", "review-profiles.md"})
}
