package skills

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// I0048V3 (intent 0048 S1, plan T3): the gabo-pm template of proof.md has the
// ten columns, the three questions and one example row of each kind.
func TestI0048V3ProofTemplateHasTheColumnsQuestionsAndExamples(t *testing.T) {
	t.Parallel()
	const tpl = "gabo-pm/templates/proof.md"
	doc := readCatalog(t, tpl)
	requireIn(t, tpl, doc, []string{
		"| id | requirement | kind | tool | services | steps | should see | who | when | check |",
		"| Q1 | Who uses this, and how? |",
		"| Q2 | What would be serious if it failed? |",
		"| Q3 | Which script can be reused? |",
		"`tool`: `terminal`, `browser`, or a name declared in `review.tools`",
		"`services`: names declared in `review.services`",
	})
	row := regexp.MustCompile(`(?m)^\| [A-Z][0-9]+ \|.*\| (command|screen|api|document|code) \|`)
	var kinds []string
	for _, m := range row.FindAllStringSubmatch(doc, -1) {
		kinds = append(kinds, m[1])
	}
	for _, want := range []string{"command", "screen", "api", "document", "code"} {
		if !slices.Contains(kinds, want) {
			t.Errorf("%s: no example row of kind %s; examples found: %q", tpl, want, kinds)
		}
	}
	if strings.Contains(doc, "| accepted by |") {
		t.Errorf("%s: the approval table belongs to the spec, not the proof", tpl)
	}
}
