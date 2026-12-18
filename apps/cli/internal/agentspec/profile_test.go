package agentspec

import (
	"strings"
	"testing"
	"testing/fstest"
)

// profileCatalog is a minimal catalog: one worker row with a profile.
func profileCatalog(skillDoc, skills string) fstest.MapFS {
	spec := "agents:\n" +
		"  - id: gabo-worker-design\n" +
		"    role: Design worker.\n" +
		"    skills: [" + skills + "]\n" +
		"    tools: [read]\n" +
		"    launched_by: main-session\n" +
		"    profile: design\n" +
		"    template: agents/gabo-worker-profile.md\n"
	return fstest.MapFS{
		"gabo-agent-templates/agents.yaml":                   {Data: []byte(spec)},
		"gabo-agent-templates/agents/gabo-worker-profile.md": {Data: []byte("You are {{id}}.\n")},
		"gabo-profile-design/SKILL.md":                       {Data: []byte(skillDoc)},
	}
}

func TestProfileRowNeedsItsProfileSkillWithADoneContract(t *testing.T) {
	t.Parallel()
	const withContract = "---\nname: gabo-profile-design\n---\n## Done contract\n\n- `go test ./...` exits 0\n"
	const without = "---\nname: gabo-profile-design\n---\n## Hard Rules\n\n- rule\n"

	spec, err := Load(profileCatalog(withContract, "gabo-profile-design"))
	if err != nil {
		t.Fatalf("a profile with its done contract failed to load: %v", err)
	}
	if got := spec.Agents[0].Profile; got != "design" {
		t.Errorf("Profile = %q, want design", got)
	}
	if _, err := Load(profileCatalog(without, "gabo-profile-design")); err == nil || !strings.Contains(err.Error(), "Done contract") {
		t.Errorf("a profile without a done contract loaded: %v", err)
	}
	if _, err := Load(profileCatalog(withContract, "")); err == nil || !strings.Contains(err.Error(), "gabo-profile-design") {
		t.Errorf("a profile row without its profile skill loaded: %v", err)
	}
}
