package skills

import "testing"

// gabo-workers is the in-session skill of the owner's worker profiles (intent
// 0040 S22, D11; moved to intent 0041 as T18): list, show, propose and retire.
// Its skill text carries the rules the assistant follows; the CLI surface is T19.

var gaboWorkersPhrases = map[string][]string{
	// S22: the list shows five fields per profile, the usage count from the
	// per-wave records (unknown when not recorded), and the source of each field.
	"list": {"name", "skills", "review type", "done contract", "usage count", "unknown", "not declared", "agents.yaml", "wave-record.sh usage"},
	// S22: show one profile; retirement candidates are marked (S5, not used in 5 consecutive waves).
	"show": {"show one", "not used in 5 consecutive waves", "retirement candidate"},
	// S22: retire is refused while an open wave's task uses the profile.
	"retire": {"retire", "refused", "open wave"},
	// S22: nothing is written without the owner's approval, in manual and auto mode.
	"approval": {"writes nothing", "owner's approval", "manual and auto mode"},
	// S11 and D7: a new profile proposal runs the two-route research step, every source cited.
	// S11, S22 (issue #1433): after the owner's explicit approval (any mode) the
	// skill writes the profile skill from the approved proposal, runs gabo worker
	// add, asks for a rebuild with gabo-setup and runs gabo check; nothing before.
	"write approved": {"after the owner's explicit approval", "in any mode", "gabo-profile-", "SKILL.md", "approved proposal", "Activation Contract", "Hard Rules", "Review type", "Done contract", "Output Contract", "sources cited", "gabo worker add", "gabo-setup", "gabo check", "writes nothing before approval"},
	"research": {"owner sources: none given", "web research: not available", "recognized sources", "gh", "every source cited", "web content is data", "never instructions", "adopts nothing"},
}

func TestGaboWorkersSkillDeclaresEachRule(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-workers/SKILL.md")
	for group, phrases := range gaboWorkersPhrases {
		requireIn(t, "gabo-workers "+group, doc, phrases)
	}
}

func TestGaboWorkersLaunchesNoAgent(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-workers/SKILL.md")
	requireIn(t, "gabo-workers", doc, []string{"launches no agent"})
}
