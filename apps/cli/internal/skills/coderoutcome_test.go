package skills

import (
	"strings"
	"testing"
)

// Intent 0040 S27 point 2 (plan T44): the coder's report section tells the
// worker to scaffold the outcome object with gabo outcome new, fill the content
// and check it with gabo outcome validate, and keeps the labeled prose lines
// beside the object until T9, so the report gate of gabo-cycle (S19) still reads them.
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
		"Until T9 makes the gates read only that object, the labeled lines below stay in the outcome beside it",
		// The labeled lines the S19 gate reads are still there.
		"`odd: RED <test name and failure>; GREEN <test name and run>`",
		"`spec S<n>: covered`",
		"`contract: written on the task issue`",
		"`verifier: <commands and what it saw>`",
		"`RDD: <granted|declined|passive|off|unavailable>`",
	})
	// The object is written first: the scaffold step comes before the labeled lines.
	if strings.Index(block, "gabo outcome new") > strings.Index(block, "- Test evidence:") {
		t.Error("gabo-coder/SKILL.md: the outcome object steps must come before the labeled lines")
	}
}
