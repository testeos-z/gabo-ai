package skills

import (
	"strings"
	"testing"
)

// Intent 0049 S16 to S19 (plan T19): the assistant opens a planning document in
// the chosen place, translates it from the open version, and writes an approval
// only on an explicit yes while the document is open. Rules live in
// gabo-assistant/references/reading.md, loaded by gabo-assistant/SKILL.md.

const readingRef = "gabo-assistant/references/reading.md"

func readingDoc(t *testing.T) string {
	t.Helper()
	return readCatalog(t, readingRef)
}

// S16: both questions are asked, once, with no value chosen in advance, and the
// answers go to the global user file.
func TestReadingRuleAsksTheTwoQuestions(t *testing.T) {
	t.Parallel()
	requireIn(t, readingRef, readingDoc(t), []string{
		"reading.languages", "reading.place", "global user file",
		"at setup, or at the first document", "with no value chosen in advance",
		"When both answers are saved, no question is asked",
	})
}

// S16 and S19: the places are the browser, a tool through an open page adapter,
// the link only, or the chat; gabo opens the page itself only in the browser.
func TestReadingRuleOpensWithTheChosenPlace(t *testing.T) {
	t.Parallel()
	requireIn(t, readingRef, readingDoc(t), []string{
		"gabo read <document>", "`browser`", "`link`", "`chat`",
		"`gabo-contract-open-page`", "open page", "the address that `gabo read` printed, and the title from the document's first heading",
		"`gabo read <document> --chat`", "`gabo read <document> --close`",
		"Never call a tool", "in the background", "the `link:` line", "until it is closed", "has no `link:` line", "do not open the document again",
		"intent.md", "spec.md", "plan.md", "proof.md",
	})
}

// S17: translations come from the open version, stay outside the repository,
// keep ids, code, numbers and quotes, and are deleted when the page closes.
func TestReadingRuleTranslationsAreTemporary(t *testing.T) {
	t.Parallel()
	requireIn(t, readingRef, readingDoc(t), []string{
		"`--translation <language>=<file>`", "from the open version",
		"`mktemp -d`", "never in the repository", "outside the repository",
		"deleted when the page closes",
		"delete the `mktemp -d` directory of your translations",
		"Ids, code, numbers and quotes are not translated",
		"The chat place takes no translation",
		"keep the number, level and order of headings and rows",
		"the original decides",
	})
}

// S18: an approval is written only on an explicit yes while the document is
// open; every other answer writes nothing, and no agent approves for a person.
func TestReadingRuleApprovalNeedsAnExplicitYes(t *testing.T) {
	t.Parallel()
	requireIn(t, readingRef, readingDoc(t), []string{
		"`gabo read <document> --approve`", "only after an explicit yes",
		"while the document is open", "asks again", "is not an approval",
		"a question, silence", "a yes to something else",
		"An agent never approves for the person",
		"nothing is written", "commits, pushes and merges nothing",
		"the file changed", "`Draft (partly accepted",
	})
}

// S19: a failed place gives the reason and the link; a person who cannot reach
// the link gets the document in the chat, and no other tool is tried.
func TestReadingRuleFallsBackToTheLinkAndChat(t *testing.T) {
	t.Parallel()
	requireIn(t, readingRef, readingDoc(t), []string{
		"give the person the reason and the link",
		"cannot reach the link", "remote or cloud session",
		"does not try another tool by itself",
		"never opened to the network",
	})
}

// S19: with the owner absent nothing opens, the document waits, and an unanswered
// page closes after twelve hours with nothing approved.
func TestReadingRuleOwnerAbsentOpensNothing(t *testing.T) {
	t.Parallel()
	requireIn(t, readingRef, readingDoc(t), []string{
		"owner is absent", "open nothing", "the document waits",
		"after 12 hours", "nothing is approved",
	})
}

// The assistant loads the reference from its own SKILL.md, and the skill stays
// under its character limit.
func TestAssistantLoadsTheReadingReference(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-assistant/SKILL.md")
	requireIn(t, "gabo-assistant/SKILL.md", doc, []string{
		"`.gabo/skills/gabo-assistant/references/reading.md`",
		"a planning document is ready",
	})
	if n := len([]rune(doc)); n > 20000 {
		t.Errorf("gabo-assistant/SKILL.md is %d characters; the limit is 20000", n)
	}
}

// S18 for the other planning roles: the page or an explicit yes in the chat is
// the only approval, and a plan waits for its proof document too.
func TestDevLeadPlanApprovalChannels(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-dev-lead/SKILL.md", readCatalog(t, "gabo-dev-lead/SKILL.md"), []string{
		"the reading page or by an explicit yes in the chat",
		"a plan is approved together with its proof document",
	})
	requireIn(t, "gabo-pm/SKILL.md", readCatalog(t, "gabo-pm/SKILL.md"), []string{
		"the reading page or by an explicit yes in the chat",
	})
}

// PR #1670 nit: the config writer's description names the reading keys, so the
// skill loads when the person sets them.
func TestConfigWriterDescriptionNamesReadingKeys(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-config-writer/SKILL.md")
	var desc string
	for _, line := range strings.Split(doc, "\n") {
		if strings.HasPrefix(line, "description:") {
			desc = line
			break
		}
	}
	requireIn(t, "gabo-config-writer/SKILL.md description", desc, []string{
		"reading languages", "reading place",
	})
}

// PR #1670 nit: the places are named the same way as in TRD 9.3.
func TestAskDetailsNamesThePlaces(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-setup/references/ask-details.md", readCatalog(t, "gabo-setup/references/ask-details.md"), []string{
		"`browser`", "`link`", "`chat`", "the skill name of an `open page` adapter",
	})
}
