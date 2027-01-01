package skills

import (
	"strings"
	"testing"
)

// Intent 0049 S16 and D9 (plan T12): gabo asks the person in which languages
// they read and where, the two answers go to the global user file, and a tool
// opens a page through the one operation of the open page contract.

// The setup skill asks both questions at setup or at the first document, with
// the answers in the global user file and no value chosen in advance.
func TestSetupAsksTheReadingQuestions(t *testing.T) {
	t.Parallel()
	requireIn(t, setupSkill, setupDoc(t), []string{
		"reading.languages", "reading.place", "global user file",
		"with no value chosen in advance", "at the first document",
		"`browser`", "`link`", "`chat`", "open page",
	})
}

// The reading keys are personal: the config writer writes them to the global
// user file only, and names them with the other personal keys.
func TestConfigWriterKnowsTheReadingKeys(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-config-writer/SKILL.md", readCatalog(t, "gabo-config-writer/SKILL.md"), []string{
		"`alias`, `interaction_level`, `tone`, `language`, `reading.languages`, `reading.place`",
	})
}

// The contract names the one operation open page, says how a tool is used,
// keeps Orca as one example only, and says what happens with no adapter.
func TestOpenPageContractHasOneOperation(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-contract-open-page/SKILL.md")
	requireIn(t, "gabo-contract-open-page/SKILL.md", doc, []string{
		"name: gabo-contract-open-page", "## Operations", "### open page",
		"Orca is one example", "reading.place", "the link",
	})
	if n := strings.Count(doc, "\n### "); n != 1 {
		t.Errorf("gabo-contract-open-page/SKILL.md: %d operations, want exactly one (open page)", n)
	}
}
