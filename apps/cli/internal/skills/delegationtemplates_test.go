package skills

import (
	"strings"
	"testing"
)

const oldBulletPhrase = "hand writing, exploring and long commands"

func TestAssistantRoleLineNoLongerDelegatesAllHeavyWork(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-agent-templates/agents.yaml")
	if strings.Contains(doc, "delegates all heavy work") {
		t.Error("agents.yaml: role line still says it delegates all heavy work")
	}
	requireIn(t, "agents.yaml", doc, []string{
		"single point of contact in the main session; hands work off only for a named reason.",
	})
}
