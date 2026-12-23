package manifest

import (
	"reflect"
	"slices"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// fixtures for the unit tests: two agents, one profile worker sharing a prompt
// with none of them, and the four engines' layouts.
func testSpec() agentspec.Spec {
	return agentspec.Spec{
		Agents: []agentspec.Agent{
			{ID: "gabo-pm", Role: "pm", Skills: []string{"gabo-pm-skill"}, Template: "pm.md"},
			{ID: "gabo-coder", Role: "coder", Skills: []string{"gabo-coder-skill", "gabo-tasks"}, Template: "coder.md"},
		},
		MainSession: &agentspec.MainSessionEntry{ID: "gabo-assistant", Role: "main", Skills: []string{"gabo-assistant"}, Template: "assistant.md", Block: "block.md"},
	}
}

func testEngines() []Engine {
	return []Engine{
		{Name: "claude", AgentDir: ".claude/agents", Ext: ".md", MainSessionFile: true},
		{Name: "codex", AgentDir: ".codex/agents", Ext: ".toml", MainSessionFiles: []string{"AGENTS.override.md", "AGENTS.md"}},
		{Name: "opencode", AgentDir: ".opencode/agents", Ext: ".md", MainSessionFile: true},
		{Name: "pi", AgentDir: ".pi/agents", Ext: ".md", MainSessionFiles: []string{"AGENTS.override.md", "AGENTS.md", "CLAUDE.md"}, SharedFiles: []string{".pi/subagents.json"}},
	}
}

func testConfig(t *testing.T, coder, reviewer string, assistants []string) config.Config {
	t.Helper()
	list := ""
	for _, a := range assistants {
		list += "    - " + a + "\n"
	}
	src := "version: 1\nmode: auto\nparallelism: 1\nrepo:\n  name: o/r\n  integration_branch: dev\n" +
		"review:\n  checks:\n    - go -C apps/cli test ./...\n  human_only_paths: [.github/]\n" +
		"runtimes:\n  coder: " + coder + "\n  reviewer: " + reviewer + "\n  assistant:\n" + list
	cfg, err := config.Parse([]byte(src))
	if err != nil {
		t.Fatalf("parse fixture config: %v", err)
	}
	return cfg
}

func paths(m Manifest) []string {
	var out []string
	for _, p := range m.Pieces {
		out = append(out, p.Path)
	}
	return out
}

func has(m Manifest, path string) bool { return slices.Contains(paths(m), path) }

func TestEveryAgentGetsOneFilePerEngineInRuntimes(t *testing.T) {
	in := Input{
		Config:  testConfig(t, "claude", "claude", []string{"claude"}),
		Spec:    testSpec(),
		Engines: testEngines(),
	}
	m := Compute(in)
	for _, want := range []string{".claude/agents/gabo-pm.md", ".claude/agents/gabo-coder.md", ".claude/agents/gabo-assistant.md"} {
		if !has(m, want) {
			t.Errorf("manifest lacks %s; got %v", want, paths(m))
		}
	}
	for _, p := range m.Pieces {
		if p.Engine == "codex" || p.Engine == "pi" {
			t.Errorf("engine outside runtimes produced piece %+v", p)
		}
	}
}

func TestOwnerProfileRowAddsItsFilesToTheProject(t *testing.T) {
	spec := testSpec()
	spec.Agents = append(spec.Agents, agentspec.Agent{ID: "gabo-worker-acme", Role: "profile", Skills: []string{"gabo-profile-acme"}, Template: "worker-profile.md", Profile: "acme"})
	in := Input{Config: testConfig(t, "codex", "codex", []string{"codex"}), Spec: spec, Engines: testEngines()}
	m := Compute(in)
	if !has(m, ".codex/agents/gabo-worker-acme.toml") {
		t.Fatalf("owner profile file missing from manifest: %v", paths(m))
	}
	n := 0
	for _, p := range m.Pieces {
		if p.Kind == KindCanonicalPrompt && p.Path == agentspec.PromptsDir+"/worker-profile.md" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("shared canonical prompt listed %d times, want 1", n)
	}
}

func TestSharedSkillLinksAreListedOnce(t *testing.T) {
	in := Input{Config: testConfig(t, "codex", "codex", []string{"codex", "opencode", "pi"}), Spec: testSpec(), Engines: testEngines()}
	m := Compute(in)
	count := 0
	for _, p := range m.Pieces {
		if p.Path == ".agents/skills/gabo-tasks" {
			count++
			if p.Engine != "shared" || p.Kind != KindSkillLink {
				t.Errorf("shared link piece = %+v", p)
			}
		}
	}
	if count != 1 {
		t.Errorf(".agents/skills/gabo-tasks listed %d times, want 1", count)
	}
}

func TestSlotLinkOnlyForSlotsWithAdapterFolder(t *testing.T) {
	cfg := testConfig(t, "claude", "claude", []string{"claude"})
	cfg.Slots = map[string]config.Slot{
		config.SlotTasks:         {Adapter: ".claude/skills/gabo-tasks-github/SKILL.md"},
		config.SlotMethodology:   {Adapter: "gabo-methodology-gentle-ai"},
		config.SlotNotifications: {Adapter: "docs/notify.md"}, // not a SKILL.md: no folder, no link
	}
	m := Compute(Input{Config: cfg, Spec: testSpec(), Engines: testEngines()})
	if !has(m, ".claude/skills/gabo-tasks") || !has(m, ".claude/skills/gabo-methodology") {
		t.Errorf("slot links missing: %v", paths(m))
	}
	if has(m, ".claude/skills/gabo-notifications") {
		t.Errorf("slot without a SKILL.md folder got a link: %v", paths(m))
	}
}

func TestSlotWhoseFolderIsTheLinkPathNeedsNoLink(t *testing.T) {
	cfg := testConfig(t, "claude", "claude", []string{"claude"})
	cfg.Slots = map[string]config.Slot{
		config.SlotTasks: {Adapter: ".claude/skills/gabo-tasks/SKILL.md"},
	}
	m := Compute(Input{Config: cfg, Spec: testSpec(), Engines: testEngines()})
	if has(m, ".claude/skills/gabo-tasks") && !hasKind(m, ".claude/skills/gabo-tasks", KindSkillLink) {
		t.Errorf("a slot folder equal to its link path got a slot link: %v", paths(m))
	}
	for _, p := range m.Pieces {
		if p.Path == ".claude/skills/gabo-tasks" && p.Kind == KindSlotLink {
			t.Errorf("slot link written over its own folder: %+v", p)
		}
	}
}

func hasKind(m Manifest, path string, k Kind) bool {
	return slices.ContainsFunc(m.Pieces, func(p Piece) bool { return p.Path == path && p.Kind == k })
}

func TestSettingsAndGuardPiecesFollowTheEngine(t *testing.T) {
	m := Compute(Input{Config: testConfig(t, "opencode", "opencode", []string{"opencode"}), Spec: testSpec(), Engines: testEngines()})
	if !has(m, ".opencode/opencode.json") || !has(m, ".opencode/plugins/gabo-stage-gate.js") {
		t.Errorf("opencode settings or guard missing: %v", paths(m))
	}
	if has(m, ".claude/settings.json") {
		t.Errorf("settings of an engine outside runtimes listed")
	}
}

func TestBlockPieceUsesTheCommonOrderOfBlockEngines(t *testing.T) {
	m := Compute(Input{Config: testConfig(t, "codex", "codex", []string{"codex", "pi"}), Spec: testSpec(), Engines: testEngines()})
	var block *Piece
	for i := range m.Pieces {
		if m.Pieces[i].Kind == KindMainSessionBlock {
			block = &m.Pieces[i]
		}
	}
	if block == nil {
		t.Fatalf("no main-session block piece: %v", paths(m))
	}
	if block.Path != "AGENTS.md" || block.Engine != "shared" || !reflect.DeepEqual(block.Alternatives, []string{"AGENTS.override.md"}) {
		t.Errorf("block piece = %+v", block)
	}
}

func TestUnexplainedNamesAPathNoPieceAccountsFor(t *testing.T) {
	m := Compute(Input{Config: testConfig(t, "claude", "claude", []string{"claude"}), Spec: testSpec(), Engines: testEngines()})
	previous := []string{
		".claude/agents/gabo-pm.md",
		".claude/agents/gabo-cycle.md",
		".gabo/skills/gabo-agent-templates/agents/pm.md",
	}
	got := Unexplained(previous, m, RetiredPieces)
	if !reflect.DeepEqual(got, []string{".claude/agents/gabo-cycle.md"}) {
		t.Errorf("Unexplained = %v, want only the path with no piece and no retirement", got)
	}
}

func TestKindProblemsNamesAKindWithoutWriterOrJudge(t *testing.T) {
	m := Compute(Input{Config: testConfig(t, "claude", "claude", []string{"claude"}), Spec: testSpec(), Engines: testEngines()})
	if got := KindProblems(Kinds, m); len(got) != 0 {
		t.Fatalf("registry incomplete: %v", got)
	}
	broken := slices.Clone(Kinds)
	broken[0].Judge = ""
	got := KindProblems(broken, m)
	if len(got) != 1 || got[0] != "kind "+string(broken[0].Kind)+" has no judge" {
		t.Errorf("KindProblems = %v, want the kind named", got)
	}
	without := slices.DeleteFunc(slices.Clone(Kinds), func(k KindInfo) bool { return k.Kind == KindLock })
	if got := KindProblems(without, m); !slices.Contains(got, "kind lock is not in the registry") {
		t.Errorf("a used kind missing from the registry was not named: %v", got)
	}
}

func TestComputeIsDeterministic(t *testing.T) {
	in := Input{Config: testConfig(t, "codex", "claude", []string{"claude", "codex", "pi"}), Spec: testSpec(), Engines: testEngines()}
	if a, b := Compute(in), Compute(in); !reflect.DeepEqual(a, b) {
		t.Errorf("two runs differ")
	}
}
