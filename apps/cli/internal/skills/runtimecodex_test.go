package skills

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const runtimeCodex = "gabo-runtime-codex/SKILL.md"

func runtimeCodexDoc(t *testing.T) string {
	t.Helper()
	b, err := content.ReadFile(runtimeCodex)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The Codex runtime skill ships in the catalog (intent 0002 S4).
func TestRuntimeCodexIsACatalogSkill(t *testing.T) {
	t.Parallel()
	if !slices.Contains(Names(), "gabo-runtime-codex") {
		t.Fatalf("Names() = %v, lacks gabo-runtime-codex", Names())
	}
}

// gabo check reads the agent directory, the skill link directory and the
// user-level reviewer link from the runtime skill's frontmatter (D2, S5).
func TestRuntimeCodexDeclaresItsDirs(t *testing.T) {
	t.Parallel()
	doc := runtimeCodexDoc(t)
	rest, _ := strings.CutPrefix(doc, "---\n")
	head, _, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		t.Fatalf("%s: no frontmatter", runtimeCodex)
	}
	var fm struct {
		Metadata struct {
			AgentDir     string `yaml:"agent_dir"`
			SkillDir     string `yaml:"skill_dir"`
			ReviewerLink string `yaml:"reviewer_link"`
		} `yaml:"metadata"`
	}
	if err := yaml.Unmarshal([]byte(head), &fm); err != nil {
		t.Fatal(err)
	}
	if fm.Metadata.AgentDir != ".codex/agents" {
		t.Errorf("metadata.agent_dir = %q, want .codex/agents", fm.Metadata.AgentDir)
	}
	if fm.Metadata.SkillDir != ".agents/skills" {
		t.Errorf("metadata.skill_dir = %q, want .agents/skills", fm.Metadata.SkillDir)
	}
	if want := "$HOME/.agents/skills/gabo-reviewer"; fm.Metadata.ReviewerLink != want {
		t.Errorf("metadata.reviewer_link = %q, want %q", fm.Metadata.ReviewerLink, want)
	}
}

var tomlFence = regexp.MustCompile("(?ms)^( *)```toml\n(.*?)\n *```$")

// tomlBlock returns the first ```toml code block of the skill without the
// indentation of its fence.
func tomlBlock(t *testing.T, doc string) string {
	t.Helper()
	m := tomlFence.FindStringSubmatch(doc)
	if m == nil {
		t.Fatalf("%s: no ```toml block", runtimeCodex)
	}
	lines := strings.Split(m[2], "\n")
	for i, l := range lines {
		lines[i] = strings.TrimPrefix(l, m[1])
	}
	return strings.Join(lines, "\n")
}

var tomlKey = regexp.MustCompile(`(?m)^\s*\[?([A-Za-z0-9_.-]+)\]?\s*(=|$)`)

// The reviewer stays out of the project (D20) and the skill writes no
// user-level file but the reviewer link: nothing under ~/.codex.
func TestRuntimeCodexKeepsUserFilesAndTheReviewerOut(t *testing.T) {
	t.Parallel()
	// The probe text lives in references/build-probe.md (intent 0047 T18).
	probe, err := content.ReadFile("gabo-runtime-codex/references/build-probe.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := runtimeCodexDoc(t) + string(probe)
	for _, s := range []string{
		"Never place `gabo-reviewer` in the project",
		"no `.agents/skills/gabo-reviewer`",
		"${XDG_DATA_HOME:-$HOME/.local/share}/gabo/skills/gabo-reviewer",
		"$HOME/.agents/skills/gabo-reviewer/scripts/reviewer.sh",
		"Never write under `~/.codex` or `$CODEX_HOME`",
		"probe not run: run gabo-runtime-codex inside Codex",
		"leave it and report it",
		"`gabo check`",
	} {
		if !strings.Contains(doc, s) {
			t.Errorf("%s: missing %q", runtimeCodex, s)
		}
	}
}

// Every location cites the Codex docs and the version it was checked
// against, with the recheck command.
func TestRuntimeCodexCitesItsSources(t *testing.T) {
	t.Parallel()
	doc := runtimeCodexDoc(t)
	for _, s := range []string{
		"https://learn.chatgpt.com/docs/agent-configuration/subagents",
		"https://learn.chatgpt.com/docs/build-skills",
		"codex-cli 0.163.0", "`codex --version`",
		"a version with the same major as 0.163.0 and not older is compatible and needs no recheck",
	} {
		if !strings.Contains(doc, s) {
			t.Errorf("%s: missing %q", runtimeCodex, s)
		}
	}
}

// intent 0008 S2, D1.
func TestRuntimeCodexDeclaresAgentPlaces(t *testing.T) {
	t.Parallel()
	skills, name := runtimeAgentPlaces(t, runtimeCodex)
	// Intent 0047 S3 (amended, question 22): the one canonical Skills line, the
	// same prefix the renderer writes for every non-Claude engine.
	if skills != "line:Skills:" || name != "toml:name" {
		t.Fatalf("agent_skills, agent_name = %q, %q; want line:Skills:, toml:name", skills, name)
	}
}

// sharedRemovalRule is the text every runtime skill that makes links in the
// shared .agents/skills carries (intent 0008 S5; intent 0009 S1).
var sharedRemovalRule = []string{
	"`.agents/skills/` is shared by every engine that reads it (Codex, Pi and OpenCode)",
	"keep every link any engine declared in `runtimes.*` needs",
	"an engine uses `.agents/skills` when its runtime skill `.gabo/skills/gabo-runtime-<engine>/SKILL.md` declares `metadata.skill_dir: .agents/skills`",
	"keep `.agents/skills/gabo-assistant` while `runtimes.assistant` names an engine that uses `.agents/skills` (intent 0009 S1)",
}

func assertSharedRemovalRule(t *testing.T, name, doc string) {
	t.Helper()
	for _, s := range sharedRemovalRule {
		if !strings.Contains(doc, s) {
			t.Errorf("%s: missing %q", name, s)
		}
	}
}

// codexMainSession returns the main-session rules of the Codex runtime skill
// (intent 0009 T6). Intent 0041 T53 moved them to
// references/main-session-entry.md; the SKILL.md section only names that file.
func codexMainSession(t *testing.T) string {
	t.Helper()
	b, err := content.ReadFile("gabo-runtime-codex/references/main-session-entry.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// mustLackIn fails for each unwanted string found in doc.
func mustLackIn(t *testing.T, where, doc string, unwanted ...string) {
	t.Helper()
	for _, s := range unwanted {
		if strings.Contains(doc, s) {
			t.Errorf("%s: still carries %q", where, s)
		}
	}
}

// assertKeyLinesNameGaboInit checks intent 0010 S5: every line of a runtime
// skill that names `settings.json`, `default_agent` or `subagent_depth` says
// that `gabo init` writes the key, never that the skill writes it.
func assertKeyLinesNameGaboInit(t *testing.T, name, doc string) {
	t.Helper()
	key := regexp.MustCompile(`settings\.json|default_agent|subagent_depth`)
	for i, line := range strings.Split(doc, "\n") {
		if key.MatchString(line) && !strings.Contains(line, "`gabo init`") {
			t.Errorf("%s:%d names an engine config key without `gabo init`: %.120s", name, i+1, line)
		}
	}
}

// gabo check reads the main-session entry of Codex from its runtime skill
// (spec 0009 D5): the scoped block in AGENTS.override.md, else AGENTS.md.
func TestRuntimeCodexDeclaresMainSession(t *testing.T) {
	t.Parallel()
	wantMainSession(t, runtimeCodex, mainSessionMeta{Kind: "block", Files: []string{"AGENTS.override.md", "AGENTS.md"}})
}

func mustContainIn2(t *testing.T, name, doc string, want ...string) {
	t.Helper()
	for _, s := range want {
		if !strings.Contains(doc, s) {
			t.Errorf("%s: missing %q", name, s)
		}
	}
}
