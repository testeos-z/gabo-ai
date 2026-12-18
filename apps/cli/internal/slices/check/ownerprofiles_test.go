package check

import (
	"strings"
	"testing"
)

// ownerRow is the agents.yaml row gabo worker add writes for profile illustrator,
// whose skill is not in the embedded catalog (#1431).
const ownerRow = "  - id: gabo-worker-illustrator\n" +
	"    role: Worker for one task, profile illustrator.\n" +
	"    skills: [gabo-profile-illustrator]\n" +
	"    tools: [read, search, shell, skills]\n" +
	"    launched_by: main-session\n" +
	"    profile: illustrator\n" +
	"    template: agents/gabo-worker-profile.md\n"

const staleAgentsLine = "! .gabo/skills/gabo-agent-templates differs from the embedded catalog; next: run gabo init"

// An owner profile row alone must not make agents.yaml read as stale, and check
// must not advise a refresh that would drop it.
func TestOwnerProfileRowDoesNotMakeAgentsYAMLStale(t *testing.T) {
	t.Parallel()
	owned := with(project(), map[string]string{".gabo/skills/gabo-agent-templates/agents.yaml": spec + ownerRow})
	r := run(t, owned, configFiles{projectFile: validConfig}, Settings{Catalog: embeddedCatalog(project())})
	if strings.Contains(joined(r), "embedded catalog") {
		t.Fatalf("an owner profile row made the copy stale:\n%s", joined(r))
	}
}

// An edited built-in row still reads as stale next to an owner row.
func TestEditedBuiltInRowStillWarnsNextToOwnerRow(t *testing.T) {
	t.Parallel()
	edited := strings.Replace(spec, "role: first", "role: edited", 1) + ownerRow
	owned := with(project(), map[string]string{".gabo/skills/gabo-agent-templates/agents.yaml": edited})
	r := run(t, owned, configFiles{projectFile: validConfig}, Settings{Catalog: embeddedCatalog(project())})
	if !strings.Contains(joined(r), staleAgentsLine) {
		t.Fatalf("an edited built-in row must still warn:\n%s", joined(r))
	}
}
