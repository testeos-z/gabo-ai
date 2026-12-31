package skills

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agents"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
)

// promptsPrefix is the project path of a canonical prompt (intent 0047 S1,
// D11): the keys of canonicalPrompts carry it, so a test names the prompt
// where the project holds it.
const promptsPrefix = agentspec.PromptsDir + "/"

// mainTemplate is the canonical prompt of the main session.
const mainTemplate = promptsPrefix + "gabo-assistant.md"

// agentSlots are the slot names the retired agent templates carried (TRD
// 8.1, D24). The runtime skill tests still name them where they check that
// a skill no longer fills them (intent 0047 S17, plan T18).
var agentSlots = []string{
	"id", "role", "gabo_version", engineSlot, "methodology",
	"adapter:tasks", "adapter:repository_host", "adapter:memory",
	"reviewer_script", "turn_limit_line",
}

// engineSlot is the slot of the engine line of intent 0013 S6.
const engineSlot = "engine"

// engineSyntax are fragments that tie a body to one engine: frontmatter keys,
// engine tool names, engine directories and MCP tool ids.
var engineSyntax = []string{
	"tools:", "skills:", "model:", "mcp__", ".claude", ".pi/", "Claude", "subagent_type",
	"Bash", "WebFetch", "WebSearch", "Grep", "Glob", "$ARGUMENTS",
}

// canonicalPrompts is every embedded canonical prompt, keyed by promptsPrefix.
func canonicalPrompts(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	files, err := agents.Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		out[promptsPrefix+f.Path] = string(f.Data)
	}
	if len(out) == 0 {
		t.Fatal("no canonical prompt embedded")
	}
	return out
}

// Intent 0047 S1, D11 (plan T18): every spec row names one canonical prompt,
// and every canonical prompt is named by a spec row.
func TestEverySpecAgentHasACanonicalPromptAndEveryPromptASpecRow(t *testing.T) {
	t.Parallel()
	spec, err := agentspec.Load(Catalog())
	if err != nil {
		t.Fatal(err)
	}
	prompts := canonicalPrompts(t)
	used := map[string]bool{}
	for _, a := range spec.Agents {
		p := promptsPrefix + a.Prompt()
		if _, ok := prompts[p]; !ok {
			t.Errorf("agent %s: canonical prompt %s not embedded", a.ID, p)
		}
		used[p] = true
	}
	if m := spec.MainSession; m != nil {
		p := promptsPrefix + m.Prompt()
		if _, ok := prompts[p]; !ok {
			t.Errorf("main session %s: canonical prompt %s not embedded", m.ID, p)
		}
		used[p] = true
	}
	for p := range prompts {
		if !used[p] {
			t.Errorf("%s: canonical prompt has no spec row", p)
		}
	}
}

// Intent 0047 S1: a canonical prompt holds no slot; the engine-specific text
// sits only under "## Engine notes: <engine>" headings, so the common text is
// engine-neutral.
func TestCanonicalPromptsHoldNoSlotsAndNeutralCommonText(t *testing.T) {
	t.Parallel()
	for p, doc := range canonicalPrompts(t) {
		if strings.Contains(doc, "{{") || strings.Contains(doc, "}}") {
			t.Errorf("%s: holds a slot", p)
		}
		common, _ := agents.Split(doc)
		for _, s := range engineSyntax {
			if strings.Contains(common, s) {
				t.Errorf("%s: common text names engine-specific %q; put it under an engine notes heading", p, s)
			}
		}
	}
}

// Spec 0010 S5, 0009 D4: the main-session entry is one canonical prompt; the
// session runs the wave with the gabo-cycle skill and the table of the
// Main-Session Entry lives in the agent-templates skill.
func TestCatalogHasSixAgentsLaunchedByTheMainSession(t *testing.T) {
	t.Parallel()
	spec := embeddedByPath(t)[agentspec.Dir+"/agents.yaml"]
	if n := strings.Count(spec, "\n  - id: "); n != 10 {
		t.Errorf("agents.yaml: %d agents, want 10", n)
	}
	for _, s := range []string{"launched_by: main-session", "skills: [gabo-assistant, gabo-cycle, gabo-wave-report, gabo-status, gabo-status-wave, gabo-status-task, gabo-workers]"} {
		if !strings.Contains(spec, s) {
			t.Errorf("agents.yaml: missing %q", s)
		}
	}
	for _, s := range []string{"launched_by: gabo-", "subagents", "id: gabo-cycle", "id: gabo-reviewer"} {
		if strings.Contains(spec, s) {
			t.Errorf("agents.yaml: still has %q", s)
		}
	}
	if !strings.Contains(spec, "tracker, repository-host, memory, web, skills\n") {
		t.Error("agents.yaml header: the tools list is not the ten capabilities")
	}
	skill := embeddedByPath(t)[agentspec.Dir+"/SKILL.md"]
	for _, s := range []string{
		"`read`, `search`, `edit`, `shell`, `git`, `tracker`, `repository-host`, `memory`, `web`, `skills` |",
		"gets the link of every `main_session.skills` entry",
		"a shared `.agents/skills` link stays while any listed engine uses that directory",
		"The prompt that carries the reviewer command is `gabo-worker-coder`",
	} {
		if !strings.Contains(skill, s) {
			t.Errorf("gabo-agent-templates/SKILL.md: missing %q", s)
		}
	}
	if strings.Contains(skill, "`subagents`") {
		t.Error("gabo-agent-templates/SKILL.md: still lists `subagents`")
	}
	if !strings.Contains(skill, "gets the link of every `main_session.skills` entry:") ||
		regexp.MustCompile("`gabo-(assistant|cycle|wave-report)`, `gabo-(assistant|cycle|wave-report)`").MatchString(skill) {
		t.Error("gabo-agent-templates/SKILL.md: repeats the main_session.skills list; agents.yaml is the only list")
	}
}

// mainSessionContent is what spec 0009 S2 asks every main-session entry to
// tell the session.
var mainSessionContent = []string{
	"the gabo assistant", "load the `gabo-assistant` skill", "follow its Session Start", "before your first reply",
	"`.gabo/skills/gabo-assistant/SKILL.md`", "single point of contact", "never block on long work",
	"`gabo-pm`", "`gabo-dev-lead`", "`gabo-plan-reviewer`",
}

func containsFold(doc, s string) bool {
	return strings.Contains(strings.ToLower(doc), strings.ToLower(s))
}

// Spec 0009 S2, D4: the assistant canonical prompt is engine-neutral and tells
// the session it is the gabo assistant.
func TestMainSessionPromptMakesTheSessionTheAssistant(t *testing.T) {
	t.Parallel()
	doc, ok := canonicalPrompts(t)[mainTemplate]
	if !ok {
		t.Fatalf("%s not embedded", mainTemplate)
	}
	for _, s := range mainSessionContent {
		if !containsFold(doc, s) {
			t.Errorf("%s: missing %q", mainTemplate, s)
		}
	}
	common, _ := agents.Split(doc)
	for _, s := range engineSyntax {
		if strings.Contains(common, s) {
			t.Errorf("%s: common text names engine-specific %q", mainTemplate, s)
		}
	}
}

// Intent 0015 S1, S10 (plan T4): the main-session prompt no longer lists
// `gabo-cycle` among the agents; it says the session runs the wave with the
// `gabo-cycle` skill.
func TestMainSessionPromptRunsTheWaveWithTheCycleSkill(t *testing.T) {
	t.Parallel()
	doc := canonicalPrompts(t)[mainTemplate]
	for _, s := range []string{
		"Run the wave yourself with the `gabo-cycle` skill (`.gabo/skills/gabo-cycle/SKILL.md`)",
		"`gabo-pm`, `gabo-dev-lead`, `gabo-plan-reviewer`, the coders",
	} {
		if !strings.Contains(doc, s) {
			t.Errorf("%s: missing %q", mainTemplate, s)
		}
	}
	if strings.Contains(doc, "`gabo-dev-lead`, `gabo-cycle`") {
		t.Errorf("%s: still lists `gabo-cycle` among the agents", mainTemplate)
	}
}

// secretPatterns match common credential shapes; none may ship in the skill.
var secretPatterns = regexp.MustCompile(
	`gh[pousr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|sk-[A-Za-z0-9_-]{20,}|` +
		`AKIA[0-9A-Z]{16}|xox[abposr]-[A-Za-z0-9-]{10,}|-----BEGIN [A-Z ]*PRIVATE KEY-----`)

func TestAgentTemplatesSkillHasNoSecrets(t *testing.T) {
	t.Parallel()
	if !secretPatterns.MatchString("ghp_" + strings.Repeat("a", 36)) {
		t.Fatal("secret pattern does not match a sample token")
	}
	for p, doc := range embeddedByPath(t) {
		if strings.HasPrefix(p, agentspec.Dir+"/") && secretPatterns.MatchString(doc) {
			t.Errorf("%s: matches a secret pattern", p)
		}
	}
}

// The plan reviewer and the directiva agents that open plan changes load the
// one plan-change reviewer skill (T032, D24).
func TestPlanChangeAgentsLoadThePlanReviewerSkill(t *testing.T) {
	t.Parallel()
	spec, err := agentspec.Load(Catalog())
	if err != nil {
		t.Fatal(err)
	}
	need := map[string]bool{"gabo-plan-reviewer": true, "gabo-pm": true, "gabo-dev-lead": true}
	for _, a := range spec.Agents {
		if need[a.ID] {
			delete(need, a.ID)
			if !slices.Contains(a.Skills, "gabo-plan-reviewer") {
				t.Errorf("agent %s: skills %v miss gabo-plan-reviewer", a.ID, a.Skills)
			}
		}
	}
	for id := range need {
		t.Errorf("agent %s: not in the spec", id)
	}
}

// Spec 0010 S5: the Main-Session Entry table names `gabo init` as the writer of
// `agent` and `default_agent`; the runtime skill builds the agent file and
// link, and writes no engine config key.
func TestAgentTemplatesMainSessionEntryNamesGaboInitAsKeyWriter(t *testing.T) {
	t.Parallel()
	skill := embeddedByPath(t)[agentspec.Dir+"/SKILL.md"]
	_, sec, ok := strings.Cut(skill, "## Main-Session Entry")
	if !ok {
		t.Fatalf("%s/SKILL.md: no ## Main-Session Entry section", agentspec.Dir)
	}
	sec, _, _ = strings.Cut(sec, "\n## ")
	for _, s := range []string{
		"`gabo init` writes the one key `agent: \"gabo-assistant\"`",
		"`gabo init` writes the one key `default_agent: \"gabo-assistant\"`",
		"the runtime skill of each listed engine builds the agent file and the link",
		"`gabo init` removes the key of each full-tier engine not listed in `runtimes.assistant`",
	} {
		if !strings.Contains(sec, s) {
			t.Errorf("%s/SKILL.md ## Main-Session Entry: missing %q", agentspec.Dir, s)
		}
	}
	for _, s := range []string{"merged into `.claude/settings.json`", "Merge only the one key", "writes and refreshes its row"} {
		if strings.Contains(sec, s) {
			t.Errorf("%s/SKILL.md ## Main-Session Entry: still says the runtime skill writes the key: %q", agentspec.Dir, s)
		}
	}
	assertKeyLinesNameGaboInit(t, agentspec.Dir+"/SKILL.md", sec)
}

// Intent 0013 S4: the Main-Session Entry rules build the entry for every
// listed assistant engine, remove another full-tier engine's entry only when
// that engine is not listed, and keep a shared link or block while any
// listed engine uses it.
func TestAgentTemplatesMainSessionEntryFollowsTheAssistantList(t *testing.T) {
	t.Parallel()
	skill := embeddedByPath(t)[agentspec.Dir+"/SKILL.md"]
	_, sec, ok := strings.Cut(skill, "## Main-Session Entry")
	if !ok {
		t.Fatalf("%s/SKILL.md: no ## Main-Session Entry section", agentspec.Dir)
	}
	sec, _, _ = strings.Cut(sec, "\n## ")
	for _, s := range []string{
		"Build the entry for every engine listed in `runtimes.assistant`",
		"each other full-tier engine not listed in `runtimes.assistant`",
		"A shared link or block stays while any listed engine uses it",
		"never removes the entry of another listed engine",
	} {
		if !strings.Contains(sec, s) {
			t.Errorf("%s/SKILL.md ## Main-Session Entry: missing %q", agentspec.Dir, s)
		}
	}
	for _, s := range []string{"only for `runtimes.assistant`", "is `runtimes.assistant`", "of each other engine"} {
		if strings.Contains(sec, s) {
			t.Errorf("%s/SKILL.md ## Main-Session Entry: still reads one assistant engine: %q", agentspec.Dir, s)
		}
	}
}

// Intent 0015 S3, S4, D5 (plan T5): the coder prompt launches no agent and
// reports the reviewer verdict rules the coder must follow.
func TestCoderPromptRunsTheReviewerVerdictRules(t *testing.T) {
	t.Parallel()
	doc := canonicalPrompts(t)[promptsPrefix+"gabo-worker-coder.md"]
	for _, s := range []string{
		"You launch no agent",
		"report `REJECTED: expected \"PR #<n> head <40-hex sha>\"` and run nothing",
		"the last line of its output that starts with `VERDICT `",
		"If it carries `verdict=retry`, run the same command exactly once more",
		"never rerun for any other reason",
		"`NO VERDICT: <exit code or \"timeout\"> <last stderr line>`",
	} {
		if !strings.Contains(doc, s) {
			t.Errorf("gabo-worker-coder prompt: missing %q", s)
		}
	}
	for _, s := range []string{"gabo-cycle", "launch it with", "The only agent you launch", "subagent_"} {
		if strings.Contains(doc, s) {
			t.Errorf("gabo-worker-coder prompt: still says %q", s)
		}
	}
}

// Intent 0015 S3, S5, PD10 (plan T15): the coder does not end HANDED on a
// clean verdict whose merge was skipped by a CONFLICTING PR.
func TestCoderPromptMergesDevOnAConflictingCleanPR(t *testing.T) {
	t.Parallel()
	doc := canonicalPrompts(t)[promptsPrefix+"gabo-worker-coder.md"]
	for _, s := range []string{
		"After a clean review that is not yet merged, end HANDED and stay resumable; never poll.",
		"except `verdict=clean merge=skipped` with the PR `CONFLICTING`",
		"merge `origin/<intent-branch>` (the handoff names it; re-derive it through the parent intent task and stop on a mismatch) into the task branch (never a rebase, never a force-push), resolve the conflict, run the task's checks, push and request a new review for the new head, as one fix round",
		"a conflict you cannot resolve ends BLOCKED with the question, never HANDED",
	} {
		if !strings.Contains(doc, s) {
			t.Errorf("gabo-worker-coder prompt: missing %q", s)
		}
	}
}

// The plan reviewer prompt runs every step of the skill's Review instead of
// restating a subset of the checks.
func TestPlanReviewerPromptRunsEverySkillReviewStep(t *testing.T) {
	t.Parallel()
	doc := canonicalPrompts(t)[promptsPrefix+"gabo-plan-reviewer.md"]
	for _, s := range []string{
		"your role is the one your agent file states",
		"Run every step of the `## Review` of the `gabo-plan-reviewer` skill",
		"You start with no context from the session that wrote the proposal",
		"You are read-only: never edit files, push, comment, label or merge",
		"Input: `PLAN-REVIEW PR #<n>` and the plan-change proposal",
		"`AGREE` followed by at most 5 lines of evidence (file:line)",
		"`COUNTER-PROPOSAL` followed by the different improvement, why, and the evidence",
		"You never apply anything. A rejected proposal goes to the owner.",
	} {
		if !strings.Contains(doc, s) {
			t.Errorf("gabo-plan-reviewer prompt: missing %q", s)
		}
	}
	for _, s := range []string{
		"1. Index the repository yourself",
		"2. Check:",
		"3. Decide. Agree only if",
	} {
		if strings.Contains(doc, s) {
			t.Errorf("gabo-plan-reviewer prompt: still restates the Review step %q", s)
		}
	}
}
