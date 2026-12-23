package skills

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
)

const runtimeClaude = "gabo-runtime-claude/SKILL.md"

// runtimeClaudeDoc returns SKILL.md with its references/ files, so a rule
// that moved to a reference is still found by the same text check.
func runtimeClaudeDoc(t *testing.T) string {
	t.Helper()
	b, err := content.ReadFile(runtimeClaude)
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	for _, ref := range []string{"sources.md"} {
		rb, err := content.ReadFile("gabo-runtime-claude/references/" + ref)
		if err != nil {
			t.Fatal(err)
		}
		doc += "\n" + string(rb)
	}
	return doc
}

// gabo check reads the agent directory from the runtime skill's frontmatter
// (TRD 9.4, T047), so the Claude Code skill must declare it.
func TestRuntimeClaudeDeclaresItsAgentDir(t *testing.T) {
	t.Parallel()
	doc := runtimeClaudeDoc(t)
	rest, _ := strings.CutPrefix(doc, "---\n")
	head, _, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		t.Fatalf("%s: no frontmatter", runtimeClaude)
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
	if fm.Metadata.AgentDir != ".claude/agents" {
		t.Fatalf("metadata.agent_dir = %q, want .claude/agents", fm.Metadata.AgentDir)
	}
	// gabo check requires the skill links and the reviewer link there (#135).
	if fm.Metadata.SkillDir != ".claude/skills" {
		t.Fatalf("metadata.skill_dir = %q, want .claude/skills", fm.Metadata.SkillDir)
	}
	if want := "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/skills/gabo-reviewer"; fm.Metadata.ReviewerLink != want {
		t.Fatalf("metadata.reviewer_link = %q, want %q", fm.Metadata.ReviewerLink, want)
	}
}

var toolRow = regexp.MustCompile("(?m)^\\| `([a-z-]+)` \\| ([^|]+) \\|")

// Every engine-neutral capability, including every one the spec uses, maps
// to Claude Code tools, so no agent gets a capability the skill cannot write.
func TestRuntimeClaudeMapsEveryCapability(t *testing.T) {
	t.Parallel()
	doc := runtimeClaudeDoc(t)
	_, section, ok := strings.Cut(doc, "## Tool Map")
	if !ok {
		t.Fatalf("%s: no ## Tool Map section", runtimeClaude)
	}
	section, _, _ = strings.Cut(section, "\n## ")
	mapped := map[string]bool{}
	for _, m := range toolRow.FindAllStringSubmatch(section, -1) {
		if strings.TrimSpace(m[2]) == "" {
			t.Errorf("capability %s maps to no tool", m[1])
		}
		mapped[m[1]] = true
	}
	need := map[string]bool{}
	for _, c := range []string{"read", "search", "edit", "shell", "git", "tracker", "repository-host", "memory", "web", "skills"} {
		need[c] = true
	}
	spec, err := agentspec.Load(Catalog())
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range spec.Agents {
		for _, c := range a.Tools {
			need[c] = true
		}
	}
	for c := range need {
		if !mapped[c] {
			t.Errorf("capability %s has no row in ## Tool Map", c)
		}
	}
	// intent 0015 S6, D7: no capability maps to a launch tool, and no built
	// agent lists `Agent` in `tools`.
	if mapped["subagents"] {
		t.Errorf("%s: ## Tool Map still has a subagents row", runtimeClaude)
	}
	if strings.Contains(section, "| Agent") || strings.Contains(section, ", Agent") {
		t.Errorf("%s: ## Tool Map still maps a capability to the Agent tool", runtimeClaude)
	}
}

// The reviewer scripts never enter the project (D20): the skill only links
// the user-level copy and refuses to overwrite what it did not create.
func TestRuntimeClaudeKeepsTheReviewerOutOfTheProject(t *testing.T) {
	t.Parallel()
	doc := runtimeClaudeDoc(t)
	for _, s := range []string{
		"Never place `gabo-reviewer` in the project",
		"${XDG_DATA_HOME:-$HOME/.local/share}/gabo/skills/gabo-reviewer",
		"leave it and report the probe as not run",
		"`gabo check`",
	} {
		if !strings.Contains(doc, s) {
			t.Errorf("%s: missing %q", runtimeClaude, s)
		}
	}
}

// The probe checks every fixed-name link on every build, has a fallback when a
// link does not preload, always removes its file, and the verify step does not
// loop on agents the skill skipped (review of PR #127).
func TestRuntimeClaudeProbesEveryLink(t *testing.T) {
	t.Parallel()
	doc := runtimeClaudeDoc(t)
	for _, s := range []string{
		"Probe, on every build", "every fixed-name link the build made",
		"delete the file whatever the result", "the adapter's frontmatter `name` instead of the link name",
		"still failing, stop and report the link", "probe not run: restart Claude Code and rebuild",
		"Only a probe that ran in such a session can fail a link", "rebuild the affected agents, run `gabo check` and probe once more",
	} {
		if !strings.Contains(doc, s) {
			t.Errorf("%s: missing %q", runtimeClaude, s)
		}
	}
}

// runtimeAgentPlaces returns metadata.agent_skills and metadata.agent_name
// of a catalog runtime skill (intent 0008 D1), each "" when absent.
func runtimeAgentPlaces(t *testing.T, file string) (skills, name string) {
	t.Helper()
	b, err := content.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	rest, _ := strings.CutPrefix(string(b), "---\n")
	head, _, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		t.Fatalf("%s: no frontmatter", file)
	}
	var fm struct {
		Metadata struct {
			AgentSkills *string `yaml:"agent_skills"`
			AgentName   *string `yaml:"agent_name"`
		} `yaml:"metadata"`
	}
	if err := yaml.Unmarshal([]byte(head), &fm); err != nil {
		t.Fatal(err)
	}
	if fm.Metadata.AgentSkills != nil {
		skills = *fm.Metadata.AgentSkills
	}
	if fm.Metadata.AgentName != nil {
		name = *fm.Metadata.AgentName
	}
	return skills, name
}

// gabo check reads each agent's skill list and declared name where the
// runtime skill says (intent 0008 S2, D1).
func TestRuntimeClaudeDeclaresAgentPlaces(t *testing.T) {
	t.Parallel()
	skills, name := runtimeAgentPlaces(t, runtimeClaude)
	if skills != "frontmatter:skills" || name != "frontmatter:name" {
		t.Fatalf("agent_skills, agent_name = %q, %q; want frontmatter:skills, frontmatter:name", skills, name)
	}
}

// mainSessionMeta is metadata.main_session of a runtime skill (spec 0009 D5).
type mainSessionMeta struct {
	Kind   string   `yaml:"kind"`
	Config []string `yaml:"config"`
	Key    string   `yaml:"key"`
	Files  []string `yaml:"files"`
}

// runtimeMainSession returns metadata.main_session of a catalog runtime
// skill, nil when absent.
func runtimeMainSession(t *testing.T, file string) *mainSessionMeta {
	t.Helper()
	b, err := content.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	rest, _ := strings.CutPrefix(string(b), "---\n")
	head, _, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		t.Fatalf("%s: no frontmatter", file)
	}
	var fm struct {
		Metadata struct {
			MainSession *mainSessionMeta `yaml:"main_session"`
		} `yaml:"metadata"`
	}
	if err := yaml.Unmarshal([]byte(head), &fm); err != nil {
		t.Fatal(err)
	}
	return fm.Metadata.MainSession
}

// wantMainSession fails unless the runtime skill declares exactly want.
func wantMainSession(t *testing.T, file string, want mainSessionMeta) {
	t.Helper()
	got := runtimeMainSession(t, file)
	if got == nil {
		t.Fatalf("%s: no metadata.main_session", file)
	}
	if got.Kind != want.Kind || got.Key != want.Key || !slices.Equal(got.Config, want.Config) || !slices.Equal(got.Files, want.Files) {
		t.Fatalf("%s: metadata.main_session = %+v, want %+v", file, *got, want)
	}
}

// gabo check reads the main-session entry of Claude Code from its runtime
// skill (spec 0009 D5): the agent key in .claude/settings.json.
func TestRuntimeClaudeDeclaresMainSession(t *testing.T) {
	t.Parallel()
	wantMainSession(t, runtimeClaude, mainSessionMeta{Kind: "agent", Config: []string{".claude/settings.json"}, Key: "agent"})
}

// mainSessionSection returns the ## Main-Session Entry section of the Claude
// Code skill.
func mainSessionSection(t *testing.T) string {
	t.Helper()
	_, section, ok := strings.Cut(runtimeClaudeDoc(t), "\n## Main-Session Entry\n")
	if !ok {
		t.Fatalf("%s: no ## Main-Session Entry section", runtimeClaude)
	}
	section, _, _ = strings.Cut(section, "\n## ")
	return section
}

// skillBody returns a skill without its YAML frontmatter, whose
// metadata.main_session names the key gabo check reads (spec 0009 D5).
func skillBody(t *testing.T, doc string) string {
	t.Helper()
	rest, ok := strings.CutPrefix(doc, "---\n")
	if !ok {
		t.Fatal("no frontmatter")
	}
	_, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		t.Fatal("unterminated frontmatter")
	}
	return body
}

// The probe of build step 5 gains the main-session check (spec 0009 D2, S2):
// a fresh session runs as the assistant, a role session keeps its role.
func TestRuntimeClaudeProbesTheMainSession(t *testing.T) {
	t.Parallel()
	doc := runtimeClaudeDoc(t)
	_, step8, ok := strings.Cut(doc, "\n5. Probe, on every build.")
	if !ok {
		t.Fatalf("%s: no build step 5", runtimeClaude)
	}
	step8, _, _ = strings.Cut(step8, "\n## ")
	for _, s := range []string{
		"Main-session check", "`claude --print` with no `--agent`",
		"`claude --print --agent gabo-worker-coder`", "runs as `gabo-worker-coder`",
		"main-session probe failed",
	} {
		if !strings.Contains(step8, s) {
			t.Errorf("%s step 5: missing %q", runtimeClaude, s)
		}
	}
}

// assertRemovalRulesSayNotListed fails each line of a runtime skill that
// names `runtimes.assistant` in a removal rule without saying "not listed in
// `runtimes.assistant`" (intent 0013 S4: grep -n 'runtimes.assistant').
func assertRemovalRulesSayNotListed(t *testing.T, name, body string) {
	t.Helper()
	for _, l := range strings.Split(body, "\n") {
		if strings.Contains(l, "`runtimes.assistant`") && strings.Contains(strings.ToLower(l), "remove") &&
			!strings.Contains(l, "not listed in `runtimes.assistant`") {
			t.Errorf("%s: removal rule does not say \"not listed in `runtimes.assistant`\": %.100s", name, l)
		}
	}
}

// intent 0015 S6: the probe launches a spec agent from the main session and
// expects no agent to launch another.
func TestRuntimeClaudeProbeLaunchesFromTheMainSession(t *testing.T) {
	t.Parallel()
	doc := runtimeClaudeDoc(t)
	mustContainIn(t, runtimeClaude, doc,
		"Launch it once from the main session",
		"no agent launches another",
	)
}
