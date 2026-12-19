package skills

import (
	"strings"
	"testing"
)

// Issue #1443 S4: when the reviewer preflight or the isolation test fails for the
// model, the assistant shows the error in plain words, asks the owner which model
// to use from `gabo reviewer model --list`, and runs `gabo reviewer model <choice>`.
func TestGaboAssistantReviewerModel(t *testing.T) {
	t.Parallel()
	b, err := content.ReadFile("gabo-assistant/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	for _, want := range []string{
		"## Reviewer Model",
		"gabo reviewer model --list",
		"gabo reviewer model <",
		"plain words",
		"never ask the owner to edit files by hand",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("gabo-assistant/SKILL.md: missing %q", want)
		}
	}
}
