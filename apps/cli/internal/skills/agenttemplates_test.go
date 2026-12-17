package skills

import (
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
)

// agentSlots are the named slots an agent template may carry (TRD 8.1, D24):
// identity, the version line, the engine line (intent 0013 S6), the
// methodology link and the adapter of each slot. A runtime skill fills
// exactly these and nothing else.
var agentSlots = []string{
	"id", "role", "gabo_version", engineSlot, "methodology",
	"adapter:tasks", "adapter:repository_host", "adapter:memory",
	"reviewer_script", "turn_limit_line",
}

const versionLine = "gabo-version: {{gabo_version}}"

// engineSlot is the slot of the engine line (intent 0013 S6); every runtime
// skill fills it (plan 0013 T6, T7), so it is one of agentSlots.
const engineSlot = "engine"

// engineLine names the engine a built agent was built for (intent 0013 S6,
// D3); it follows the version line in every template that carries one.
const engineLine = "gabo-engine: {{engine}}"

// engineSlotRow is the slot table's meaning of {{engine}} (intent 0013 S6).
const engineSlotRow = "| `{{engine}}` | the engine the agent is built for, as written in `gabo.yaml`"

var slotPattern = regexp.MustCompile(`\{\{([^{}]*)\}\}`)

// engineSyntax are fragments that tie a body to one engine: frontmatter keys,
// engine tool names, engine directories and MCP tool ids.
var engineSyntax = []string{
	"tools:", "skills:", "model:", "mcp__", ".claude", ".pi/", "Claude", "subagent_type",
	"Bash", "WebFetch", "WebSearch", "Grep", "Glob", "$ARGUMENTS",
}

const templatesPrefix = agentspec.Dir + "/agents/"

func agentTemplates(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for p, doc := range embeddedByPath(t) {
		if strings.HasPrefix(p, templatesPrefix) {
			out[p] = doc
		}
	}
	if len(out) == 0 {
		t.Fatal("no agent templates embedded")
	}
	return out
}

func TestEverySpecAgentHasATemplateAndEveryTemplateASpecEntry(t *testing.T) {
	t.Parallel()
	spec, err := agentspec.Load(Catalog())
	if err != nil {
		t.Fatal(err)
	}
	tpls := agentTemplates(t)
	used := map[string]bool{}
	for _, a := range spec.Agents {
		p := path.Join(agentspec.Dir, a.Template)
		want := "agents/" + a.ID + ".md"
		if a.AliasOf != "" {
			want = "agents/" + a.AliasOf + ".md"
		}
		if a.Profile != "" {
			want = "agents/" + sharedWorkerTemplate
		}
		if a.Template != want {
			t.Errorf("agent %s: template %q, want %q (named after the spec id, or the alias target's)", a.ID, a.Template, want)
		}
		if _, ok := tpls[p]; !ok {
			t.Errorf("agent %s: template %s not embedded", a.ID, p)
		}
		used[p] = true
	}
	if m := spec.MainSession; m != nil {
		for _, f := range []string{m.Template, m.Block} {
			p := path.Join(agentspec.Dir, f)
			if _, ok := tpls[p]; !ok {
				t.Errorf("main session %s: %s not embedded", m.ID, p)
			}
			used[p] = true
		}
	}
	for p := range tpls {
		if !used[p] {
			t.Errorf("%s: template has no spec entry", p)
		}
	}
}

func TestAgentTemplatesUseNamedSlotsOnly(t *testing.T) {
	t.Parallel()
	spec, err := agentspec.Load(Catalog())
	if err != nil {
		t.Fatal(err)
	}
	tpls := agentTemplates(t)
	for _, a := range spec.Agents {
		p := path.Join(agentspec.Dir, a.Template)
		doc := tpls[p]
		id := a.ID
		lines := strings.Split(doc, "\n")
		if lines[0] != versionLine {
			t.Errorf("%s: first line %q, want %q", p, lines[0], versionLine)
		}
		assertEngineLineNextToVersion(t, p, doc)
		if !strings.Contains(doc, "{{id}}") {
			t.Errorf("%s: missing the identity slot {{id}}", p)
		}
		if strings.Contains(doc, id) {
			t.Errorf("%s: hardcodes its id %q; use {{id}}", p, id)
		}
		for _, m := range slotPattern.FindAllStringSubmatch(doc, -1) {
			if !slices.Contains(agentSlots, m[1]) {
				t.Errorf("%s: unknown slot %q", p, m[0])
			}
		}
		rest := slotPattern.ReplaceAllString(doc, "")
		if strings.Contains(rest, "{{") || strings.Contains(rest, "}}") {
			t.Errorf("%s: malformed slot braces", p)
		}
		for _, s := range append(engineSyntax, "Placeholder") {
			if strings.Contains(doc, s) {
				t.Errorf("%s: engine-specific or placeholder text %q", p, s)
			}
		}
		if strings.HasPrefix(lines[2], "---") {
			t.Errorf("%s: frontmatter is the runtime skill's job", p)
		}
	}
}

// assertEngineLineNextToVersion requires exactly one engine line, right after
// the version line (intent 0013 S6, D3).
func assertEngineLineNextToVersion(t *testing.T, p, doc string) {
	t.Helper()
	lines := strings.Split(doc, "\n")
	if len(lines) < 3 || lines[1] != engineLine {
		t.Errorf("%s: second line %q, want %q next to the version line", p, lines[min(1, len(lines)-1)], engineLine)
	}
	if n := strings.Count(doc, "gabo-engine:"); n != 1 {
		t.Errorf("%s: %d engine lines, want exactly one", p, n)
	}
}

// Intent 0013 S6, D3: every template under agents/ that carries the version
// line also carries one engine line next to it; the block, which has no
// version line and no slots, carries none.
func TestEveryAgentTemplateNamesItsEngine(t *testing.T) {
	t.Parallel()
	n := 0
	for p, doc := range agentTemplates(t) {
		if p == mainBlock {
			if strings.Contains(doc, "gabo-engine:") {
				t.Errorf("%s: the block is copied verbatim and has no slots; it carries no engine line", p)
			}
			continue
		}
		n++
		if !strings.HasPrefix(doc, versionLine+"\n") {
			t.Errorf("%s: does not start with %q", p, versionLine)
		}
		assertEngineLineNextToVersion(t, p, doc)
	}
	if n == 0 {
		t.Fatal("no agent template with a version line")
	}
}

// Intent 0015 S2, D3, D7 (plan T6): six spec agents, all launched by the main
// session and none with the launch capability; the cycle and relay templates
// are gone.
func TestCatalogHasSixAgentsLaunchedByTheMainSession(t *testing.T) {
	t.Parallel()
	for _, gone := range []string{"gabo-cycle.md", "gabo-reviewer.md"} {
		if _, ok := agentTemplates(t)[templatesPrefix+gone]; ok {
			t.Errorf("%s%s still embedded", templatesPrefix, gone)
		}
	}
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
		"the template that carries the slot is `gabo-worker-coder`",
	} {
		if !strings.Contains(skill, s) {
			t.Errorf("gabo-agent-templates/SKILL.md: missing %q", s)
		}
	}
	if strings.Contains(skill, "`subagents`") {
		t.Error("gabo-agent-templates/SKILL.md: still lists `subagents`")
	}
}

func TestAgentTemplatesSkillTellsToFillOnlyTheSlots(t *testing.T) {
	t.Parallel()
	skill := embeddedByPath(t)[agentspec.Dir+"/SKILL.md"]
	want := []string{
		"Fill only the named slots", "invent nothing", ".gabo/VERSION", versionLine,
		"named after its spec `id`", "## Slots", engineSlotRow, "`" + engineLine + "`",
		"built for <value>, not <engine>", "no engine line passes",
	}
	for _, s := range agentSlots {
		want = append(want, "`{{"+s+"}}`")
	}
	for _, s := range want {
		if !strings.Contains(skill, s) {
			t.Errorf("%s/SKILL.md: missing %q", agentspec.Dir, s)
		}
	}
}

const (
	mainTemplate = templatesPrefix + "gabo-assistant.md"
	mainBlock    = templatesPrefix + "gabo-assistant-block.md"
	blockStart   = "<!-- GABO_ASSISTANT_START -->"
	blockEnd     = "<!-- GABO_ASSISTANT_END -->"
)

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

// Spec 0009 S2, D4: the assistant agent template is engine-neutral, starts
// with the version line and tells the session it is the gabo assistant.
func TestMainSessionTemplateMakesTheSessionTheAssistant(t *testing.T) {
	t.Parallel()
	doc, ok := agentTemplates(t)[mainTemplate]
	if !ok {
		t.Fatalf("%s not embedded", mainTemplate)
	}
	lines := strings.Split(doc, "\n")
	if lines[0] != versionLine {
		t.Errorf("%s: first line %q, want %q", mainTemplate, lines[0], versionLine)
	}
	assertEngineLineNextToVersion(t, mainTemplate, doc)
	if strings.HasPrefix(lines[2], "---") {
		t.Errorf("%s: frontmatter is the runtime skill's job", mainTemplate)
	}
	for _, m := range slotPattern.FindAllStringSubmatch(doc, -1) {
		if m[1] != "gabo_version" && m[1] != engineSlot {
			t.Errorf("%s: slot %q; the main-session body is the same in the block, which has no slots", mainTemplate, m[0])
		}
	}
	for _, s := range mainSessionContent {
		if !containsFold(doc, s) {
			t.Errorf("%s: missing %q", mainTemplate, s)
		}
	}
	for _, s := range append(engineSyntax, "Placeholder") {
		if strings.Contains(doc, s) {
			t.Errorf("%s: engine-specific or placeholder text %q", mainTemplate, s)
		}
	}
}

// Spec 0009 S3: the scoped block opens with the role-prompt and headless
// rule, then carries the template body byte for byte, between the markers,
// in at most 2 KiB.
func TestMainSessionBlockIsScopedAndSmall(t *testing.T) {
	t.Parallel()
	tpls := agentTemplates(t)
	doc, ok := tpls[mainBlock]
	if !ok {
		t.Fatalf("%s not embedded", mainBlock)
	}
	if n := len(doc); n > 2048 {
		t.Errorf("%s: %d bytes, want at most 2048", mainBlock, n)
	}
	if !strings.HasPrefix(doc, blockStart+"\n") || !strings.HasSuffix(doc, "\n"+blockEnd+"\n") {
		t.Fatalf("%s: not wrapped in %s ... %s", mainBlock, blockStart, blockEnd)
	}
	inner := strings.TrimSuffix(strings.TrimPrefix(doc, blockStart+"\n"), blockEnd+"\n")
	if strings.Count(doc, blockStart) != 1 || strings.Count(doc, blockEnd) != 1 {
		t.Errorf("%s: markers must appear once each", mainBlock)
	}
	rule, body, ok := strings.Cut(inner, "\n\n")
	if !ok {
		t.Fatalf("%s: no blank line after the scope rule", mainBlock)
	}
	for _, s := range []string{"role prompt", "headless", "`codex exec`", "`pi --print`", "ignores this block", "keeps its role"} {
		if !strings.Contains(rule, s) {
			t.Errorf("%s: scope rule misses %q", mainBlock, s)
		}
	}
	_, tplBody, _ := strings.Cut(tpls[mainTemplate], "\n\n")
	if body != tplBody {
		t.Errorf("%s: content after the scope rule differs from %s after its version line\nblock:\n%s\ntemplate:\n%s", mainBlock, mainTemplate, body, tplBody)
	}
	if strings.Contains(doc, "{{") || strings.Contains(doc, "}}") {
		t.Errorf("%s: the block is written verbatim; it has no slots", mainBlock)
	}
	for _, s := range mainSessionContent {
		if !containsFold(body, s) {
			t.Errorf("%s: missing %q", mainBlock, s)
		}
	}
}

// Intent 0013 S16, D8: the block, shared by Codex and Pi and copied as is,
// names the session engine of both in one fixed line of its scope paragraph,
// without a slot and without the `gabo-engine:` form of a built agent file.
const blockEngineLine = "Session engine: loaded by Codex, this session's engine is `codex`; loaded by Pi, it is `pi`."

func TestMainSessionBlockNamesTheCodexAndPiEngine(t *testing.T) {
	t.Parallel()
	doc := agentTemplates(t)[mainBlock]
	inner := strings.TrimSuffix(strings.TrimPrefix(doc, blockStart+"\n"), blockEnd+"\n")
	rule, _, ok := strings.Cut(inner, "\n\n")
	if !ok {
		t.Fatalf("%s: no blank line after the scope paragraph", mainBlock)
	}
	found := 0
	for _, l := range strings.Split(rule, "\n") {
		if l == blockEngineLine {
			found++
		}
	}
	if found != 1 {
		t.Errorf("%s: scope paragraph holds %d lines %q, want exactly one", mainBlock, found, blockEngineLine)
	}
	n := 0
	for _, l := range strings.Split(doc, "\n") {
		if strings.Contains(l, "`codex`") || strings.Contains(l, "`pi`") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%s: %d lines name `codex` or `pi`, want exactly one", mainBlock, n)
	}
	if strings.Contains(doc, "gabo-engine:") || strings.Contains(doc, "{{") || strings.Contains(doc, "}}") {
		t.Errorf("%s: the engine line is fixed text, with no slot and no `gabo-engine:` form", mainBlock)
	}
}

// Spec 0009 S1 to S4, D4: the one table of each engine's main-session entry
// lives in gabo-agent-templates and is built for every engine listed in
// runtimes.assistant (intent 0013 S4).
func TestAgentTemplatesSkillHoldsTheMainSessionEntryTable(t *testing.T) {
	t.Parallel()
	skill := embeddedByPath(t)[agentspec.Dir+"/SKILL.md"]
	for _, s := range []string{
		"## Main-Session Entry", "for every engine listed in `runtimes.assistant`", "`main_session`",
		"`.claude/skills/gabo-assistant`", "`.agents/skills/gabo-assistant`", "`.gabo/skills/gabo-assistant/SKILL.md`",
		"`.claude/agents/gabo-assistant.md`", "`.claude/settings.json`", "`agent: \"gabo-assistant\"`",
		"`.opencode/agents/gabo-assistant.md`", "`mode: primary`", "`default_agent: \"gabo-assistant\"`",
		"`AGENTS.override.md`", "`AGENTS.md`", "`CLAUDE.md`", "`" + blockStart + "`", "`" + blockEnd + "`",
		"2048 bytes", "| Claude Code |", "| OpenCode |", "| Codex |", "| Pi |",
		// intent 0013 S16, D8.
		"names the Codex and Pi session engine in one fixed line",
	} {
		if !strings.Contains(skill, s) {
			t.Errorf("%s/SKILL.md: missing %q", agentspec.Dir, s)
		}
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

// Intent 0015 S1, S10 (plan T4): the main-session entries no longer list
// `gabo-cycle` among the agents; they say the session runs the wave with the
// `gabo-cycle` skill.
func TestMainSessionEntriesRunTheWaveWithTheCycleSkill(t *testing.T) {
	t.Parallel()
	for _, name := range []string{mainTemplate, mainBlock} {
		doc := agentTemplates(t)[name]
		for _, s := range []string{
			"Run the wave yourself with the `gabo-cycle` skill (`.gabo/skills/gabo-cycle/SKILL.md`)",
			"`gabo-pm`, `gabo-dev-lead`, `gabo-plan-reviewer`, the coders",
		} {
			if !strings.Contains(doc, s) {
				t.Errorf("%s: missing %q", name, s)
			}
		}
		if strings.Contains(doc, "`gabo-dev-lead`, `gabo-cycle`") {
			t.Errorf("%s: still lists `gabo-cycle` among the agents", name)
		}
	}
}

// Intent 0015 S3, S4, D5 (plan T5): one review step for every engine, the Pi
// bullet of 0.2.10 without its Pi wording; the coder launches no agent.
func TestCoderTemplateRunsTheReviewerScript(t *testing.T) {
	t.Parallel()
	doc := agentTemplates(t)[templatesPrefix+"gabo-worker-coder.md"]
	for _, s := range []string{
		"an agent of the gabo assistant", "You launch no agent",
		"report `REJECTED: expected \"PR #<n> head <40-hex sha>\"` and run nothing",
		"allowing it up to 10 minutes, with exactly one environment export and no extra arguments",
		"`REVIEWER_BASE_BRANCH=<the intent branch the handoff names> bash \"{{reviewer_script}}\" head <n> <sha>`",
		"`REVIEWER_BASE_BRANCH=<the intent branch the handoff names> bash \"{{reviewer_script}}\" head <n> <sha> engine <engine>`",
		"the last line of its output that starts with `VERDICT `",
		"If it carries `verdict=retry`, run the same command exactly once more",
		"never rerun for any other reason",
		"`NO VERDICT: <exit code or \"timeout\"> <last stderr line>`",
	} {
		if !strings.Contains(doc, s) {
			t.Errorf("gabo-coder template: missing %q", s)
		}
	}
	for _, s := range []string{"gabo-cycle", "launch it with", "The only agent you launch", "subagent_", "Pi"} {
		if strings.Contains(doc, s) {
			t.Errorf("gabo-coder template: still says %q", s)
		}
	}
	for _, p := range reviewerPatterns(t) {
		if !strings.Contains(doc, "`"+p+"`") {
			t.Errorf("gabo-coder template: missing the reviewer pattern %q", p)
		}
	}
}

// Intent 0015 S3, S5, PD10 (plan T15): the built coder does not end HANDED on a
// clean verdict whose merge was skipped by a CONFLICTING PR.
func TestCoderTemplateMergesDevOnAConflictingCleanPR(t *testing.T) {
	t.Parallel()
	doc := agentTemplates(t)[templatesPrefix+"gabo-worker-coder.md"]
	for _, s := range []string{
		"After a clean review that is not yet merged, end HANDED and stay resumable; never poll.",
		"except `verdict=clean merge=skipped` with the PR `CONFLICTING`",
		"merge `origin/<intent-branch>` (the handoff names it; re-derive it through the parent intent task and stop on a mismatch) into the task branch (never a rebase, never a force-push), resolve the conflict, run the task's checks, push and request a new review for the new head, as one fix round",
		"a conflict you cannot resolve ends BLOCKED with the question, never HANDED",
	} {
		if !strings.Contains(doc, s) {
			t.Errorf("gabo-coder template: missing %q", s)
		}
	}
}
