package initcmd

import (
	"context"
	"strings"
	"testing"
)

// ownerSkill is a profile skill the owner made with gabo worker add: its
// gabo-profile-<p> skill is not in the embedded catalog (intent 0041 S22).
const ownerSkill = root + "/.gabo/skills/gabo-profile-illustrator/SKILL.md"

const agentsCopy = root + "/.gabo/skills/gabo-agent-templates/agents.yaml"

// builtInAgents is the embedded agents.yaml: one built-in profile row, then main_session.
const builtInAgents = "agents:\n" +
	"  - id: gabo-worker-design\n" +
	"    skills: [gabo-profile-design]\n" +
	"    profile: design\n" +
	"main_session:\n" +
	"  id: gabo-main\n"

// ownerAgents is the copy an older init left for a project where the owner ran
// gabo worker add illustrator.
const ownerAgents = "agents:\n" +
	"  - id: gabo-worker-design\n" +
	"    skills: [gabo-profile-design]\n" +
	"    profile: design\n" +
	"  - id: gabo-worker-illustrator\n" +
	"    skills: [gabo-profile-illustrator]\n" +
	"    profile: illustrator\n" +
	"main_session:\n" +
	"  id: gabo-main\n"

func profileCatalog() []File {
	return []File{
		{Path: "gabo-coder/SKILL.md", Data: []byte("coder")},
		{Path: "gabo-profile-design/SKILL.md", Data: []byte("design")},
		{Path: "gabo-agent-templates/agents.yaml", Data: []byte(builtInAgents)},
	}
}

// TestOlderStampKeepsOwnerProfileSkillAndRow reproduces #1431: an init that
// refreshes an older copy must keep the owner profile skill and its row, and
// still drop stale non-profile skills.
func TestOlderStampKeepsOwnerProfileSkillAndRow(t *testing.T) {
	t.Parallel()
	s := newStore(map[string]string{
		stamp:      "0.16.0\n",
		ownerSkill: "illustrator profile",
		agentsCopy: ownerAgents,
		stale:      "old",
	})
	if _, err := NewUseCase(s, profileCatalog(), Settings{ProjectDir: root, Version: "0.18.0"}).Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := s.Files[ownerSkill]; got != "illustrator profile" {
		t.Fatalf("owner profile skill = %q, want it kept", got)
	}
	if _, ok := s.Files[stale]; ok {
		t.Fatal("stale non-profile skill kept")
	}
	rows := s.Files[agentsCopy]
	for _, want := range []string{
		"  - id: gabo-worker-design\n",
		"  - id: gabo-worker-illustrator\n",
		"    profile: illustrator\n",
		"main_session:\n",
	} {
		if !strings.Contains(rows, want) {
			t.Fatalf("agents.yaml lost %q:\n%s", want, rows)
		}
	}
	if !strings.Contains(rows, "  - id: gabo-worker-illustrator\n    skills: [gabo-profile-illustrator]\n    profile: illustrator\nmain_session:") {
		t.Fatalf("owner row not placed after the last profile row:\n%s", rows)
	}
	if got := s.Files[stamp]; got != "0.18.0\n" {
		t.Fatalf("stamp = %q", got)
	}
}
