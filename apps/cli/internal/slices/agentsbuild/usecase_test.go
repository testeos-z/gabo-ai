package agentsbuild_test

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agents"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild/agentsbuildtest"
)

const (
	specYAML = `agents:
  - id: gabo-worker-coder
    role: Codes one task.
    skills: [gabo-coder]
    tools: [read, shell]
    launched_by: main-session
    template: agents/gabo-worker-coder.md
  - id: gabo-coder
    role: Codes one task.
    skills: [gabo-coder]
    tools: [read, shell]
    launched_by: main-session
    alias_of: gabo-worker-coder
    template: agents/gabo-worker-coder.md
main_session:
  id: gabo-assistant
  role: Talks to the owner.
  skills: [gabo-cycle]
  template: agents/gabo-assistant.md
  block: agents/block.md
`
	coderCommon = "RULE common. Use `gabo-tasks` and `gabo-memory`.\n"
	piNotes     = "\n## Engine notes: pi\n\nRULE pi.\n"
	coderPrompt = coderCommon + "\n## Engine notes: claude\n\nRULE claude.\n" + piNotes
	pointer     = "You are gabo-worker-coder (Codes one task.). Engine: claude. Before any other step, read and follow " +
		".gabo/agents/gabo-worker-coder.md, including its \"Engine notes: claude\" section."
)

func gaboYAML(coder, assistant, extra string) string {
	return "runtimes:\n  coder: " + coder + "\n  reviewer: session\n  assistant: " + assistant + "\n" +
		"repo:\n  name: acme/app\n  integration_branch: dev\n" +
		"review:\n  checks: [\"true\"]\n  human_only_paths: [gabo.yaml]\ncoder:\n  login: bot\nparallelism: 1\n" +
		"slots:\n  tasks:\n    adapter: .gabo/skills/tasks/SKILL.md\n" + extra
}

func probeJSON(engine, canary string) string {
	return `{"engines":{"` + engine + `":{"version":"1","checks":{"symlinked_agent":"pass","no_model_inherits":"pass",` +
		`"launch_model_channel":"pass","pointer_canary":"` + canary + `"}}}}`
}

func project(files map[string]string) *agentsbuildtest.Project {
	all := map[string]string{
		"gabo.yaml": gaboYAML("claude", "pi", ""),
		".gabo/skills/gabo-agent-templates/agents.yaml":                 specYAML,
		".gabo/skills/gabo-agent-templates/agents/gabo-worker-coder.md": "x",
		".gabo/skills/gabo-agent-templates/agents/gabo-assistant.md":    "x",
		".gabo/skills/gabo-agent-templates/agents/block.md":             "x",
		".gabo/skills/gabo-coder/SKILL.md":                              "x",
		".gabo/skills/gabo-cycle/SKILL.md":                              "x",
		".gabo/agents/gabo-worker-coder.md":                             coderPrompt,
		".gabo/agents/gabo-assistant.md":                                "RULE assistant.\n",
	}
	maps.Copy(all, files)
	tree := fstest.MapFS{}
	for p, s := range all {
		tree[p] = &fstest.MapFile{Data: []byte(s), Mode: 0o644}
	}
	return &agentsbuildtest.Project{Tree: tree}
}

func fakes() []agentsbuild.Renderer {
	claude := agentsbuildtest.NewRenderer("claude")
	claude.Traits.SkillsInHeader, claude.Traits.MainSessionFile = true, true
	return []agentsbuild.Renderer{agentsbuildtest.NewRenderer("pi"), agentsbuildtest.NewRenderer("codex"), claude}
}

// build runs the use case and carries the lock into the tree, as on disk.
func build(t *testing.T, p *agentsbuildtest.Project, only string, renderers ...agentsbuild.Renderer) agentsbuild.Set {
	t.Helper()
	if renderers == nil {
		renderers = fakes()
	}
	lock := &kerneltest.AgentsLock{}
	set, err := agentsbuild.NewUseCase(p.Tree, p, lock, renderers, "0.23.0").Run(only)
	if err != nil {
		t.Fatalf("Run(%q) error = %v", only, err)
	}
	if lock.Saves > 0 {
		p.Tree[agentslock.Path] = &fstest.MapFile{Data: lock.Data, Mode: 0o644}
	}
	return set
}

func content(p *agentsbuildtest.Project, path string) string {
	f := p.Tree[path]
	if f == nil {
		return ""
	}
	return string(f.Data)
}

func rows(t *testing.T, p *agentsbuildtest.Project) map[string]agentslock.Row {
	t.Helper()
	list, err := agentslock.Parse([]byte(content(p, agentslock.Path)))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]agentslock.Row{}
	for _, r := range list {
		out[r.Path+"#"+r.Agent] = r
	}
	return out
}

func TestTwoBuildsGiveIdenticalFilesAndLock(t *testing.T) {
	t.Parallel()
	p := project(nil)
	build(t, p, "")
	first := maps.Clone(p.Tree)
	build(t, p, "")
	if len(first) != len(p.Tree) {
		t.Fatalf("second build changed the file set: %d then %d", len(first), len(p.Tree))
	}
	for path, f := range first {
		if content(p, path) != string(f.Data) {
			t.Errorf("%s differs between two builds", path)
		}
	}
	for key, r := range rows(t, p) {
		if r.SHA256 != agentslock.Hash([]byte(content(p, r.Path))) || r.GaboVersion != "0.23.0" {
			t.Errorf("lock row %s = %+v does not match the written file", key, r)
		}
	}
}

func TestOnlyTheEnginesOfRuntimesAreWritten(t *testing.T) {
	t.Parallel()
	p := project(nil)
	build(t, p, "")
	want := []string{
		".agents/skills/gabo-coder", ".agents/skills/gabo-cycle", ".agents/skills/gabo-tasks",
		".claude/agents/gabo-coder.md", ".claude/agents/gabo-worker-coder.md",
		".claude/skills/gabo-coder", ".claude/skills/gabo-tasks",
		".pi/agents/gabo-coder.md", ".pi/agents/gabo-worker-coder.md",
		"CLAUDE.md",
	}
	if !slices.Equal(p.Writes, want) {
		t.Fatalf("writes = %v, want %v", p.Writes, want)
	}
}

func TestEngineFlagLimitsToOneAndKeepsTheOtherRows(t *testing.T) {
	t.Parallel()
	p := project(nil)
	build(t, p, "")
	before := rows(t, p)
	p.Writes = nil
	p.Tree["gabo.yaml"].Data = []byte(gaboYAML("claude", "pi", "models:\n  agents:\n    gabo-coder: fast\n  tiers:\n    pi:\n      fast: m1\n"))
	build(t, p, "pi")
	if want := []string{".agents/skills/gabo-coder", ".agents/skills/gabo-cycle", ".agents/skills/gabo-tasks", ".pi/agents/gabo-coder.md", ".pi/agents/gabo-worker-coder.md"}; !slices.Equal(p.Writes, want) {
		t.Fatalf("writes = %v, want %v", p.Writes, want)
	}
	after := rows(t, p)
	if len(after) != len(before) || after[".claude/agents/gabo-coder.md#gabo-coder"] != before[".claude/agents/gabo-coder.md#gabo-coder"] {
		t.Fatalf("claude rows changed: %v", after)
	}
	if after[".pi/agents/gabo-coder.md#gabo-coder"] == before[".pi/agents/gabo-coder.md#gabo-coder"] {
		t.Fatal("the pi row was not updated")
	}
}

func TestEngineFlagRefusesAnEngineOutsideRuntimes(t *testing.T) {
	t.Parallel()
	p := project(nil)
	_, err := agentsbuild.NewUseCase(p.Tree, p, &kerneltest.AgentsLock{}, fakes(), "1").Run("codex")
	if err == nil || !strings.Contains(err.Error(), `engine "codex" is not in runtimes`) {
		t.Fatalf("Run(codex) error = %v", err)
	}
}

func TestPointerBodyWithoutAFailedCanary(t *testing.T) {
	t.Parallel()
	for name, files := range map[string]map[string]string{
		"no probe": nil,
		"pass":     {".gabo/engines.probe.json": probeJSON("claude", "pass")},
		"not run":  {".gabo/engines.probe.json": probeJSON("claude", "not run: not installed")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := project(files)
			set := build(t, p, "")
			const path = ".claude/agents/gabo-worker-coder.md"
			_, body, _ := strings.Cut(content(p, path), "\n---\n")
			if body != pointer+"\n" {
				t.Fatalf("body = %q\nwant %q", body, pointer+"\n")
			}
			if r := rows(t, p)[path+"#gabo-worker-coder"]; r.BodyMode != agentslock.Pointer {
				t.Fatalf("body mode = %q", r.BodyMode)
			}
			if len(set.Notes) != 0 {
				t.Fatalf("notes = %v", set.Notes)
			}
		})
	}
}

// An alias reads the prompt of its target (S1), and an engine with no skills
// header names the skills in the pointer line (D3).
func TestPointerNamesTheSharedPromptAndTheSkills(t *testing.T) {
	t.Parallel()
	p := project(nil)
	build(t, p, "")
	got := content(p, ".pi/agents/gabo-coder.md")
	want := "You are gabo-coder (Codes one task.). Engine: pi. Before any other step, read and follow " +
		".gabo/agents/gabo-worker-coder.md, including its \"Engine notes: pi\" section. Skills: gabo-coder, gabo-tasks.\n"
	if !strings.HasSuffix(got, "\n---\n"+want) {
		t.Fatalf("pi alias =\n%s\nwant body\n%s", got, want)
	}
}

// The prompt names gabo-tasks and gabo-memory; only tasks is a configured slot.
func TestSkillsHoldTheConfiguredSlotAdaptersOfThePrompt(t *testing.T) {
	t.Parallel()
	p := project(nil)
	build(t, p, "")
	if got := content(p, ".claude/agents/gabo-coder.md"); !strings.Contains(got, "\nskills: gabo-coder gabo-tasks\n") {
		t.Fatalf("claude file =\n%s", got)
	}
}

// Slot adapters follow the prompt's order, as in the files built before this
// intent, and an adapter that is no skill folder has no link to name.
func TestSlotSkillsFollowThePromptAndNeedASkillFolder(t *testing.T) {
	t.Parallel()
	p := project(map[string]string{
		"gabo.yaml":                         gaboYAML("claude", "pi", "  memory:\n    adapter: .gabo/skills/mem/SKILL.md\n  methodology:\n    adapter: docs/method.md\n"),
		".gabo/agents/gabo-worker-coder.md": "Use `gabo-memory`, `gabo-methodology` and `gabo-tasks`.\n",
	})
	build(t, p, "")
	if got := content(p, ".claude/agents/gabo-coder.md"); !strings.Contains(got, "\nskills: gabo-coder gabo-memory gabo-tasks\n") {
		t.Fatalf("claude file =\n%s", got)
	}
}

func TestFailedCanaryRendersInlineUntilItPasses(t *testing.T) {
	t.Parallel()
	p := project(map[string]string{".gabo/engines.probe.json": probeJSON("pi", "fail")})
	set := build(t, p, "")
	const path = ".pi/agents/gabo-worker-coder.md"
	_, body, _ := strings.Cut(content(p, path), "\n---\n")
	if body != coderCommon+piNotes {
		t.Fatalf("inline body = %q\nwant %q", body, coderCommon+piNotes)
	}
	r := rows(t, p)
	if r[path+"#gabo-worker-coder"].BodyMode != agentslock.Inline {
		t.Fatalf("pi row = %+v", r[path+"#gabo-worker-coder"])
	}
	if r[".claude/agents/gabo-coder.md#gabo-coder"].BodyMode != agentslock.Pointer {
		t.Fatal("claude went inline on a pi failure")
	}
	if want := []string{"pi: canary failed; prompts rendered inline"}; !slices.Equal(set.Notes, want) {
		t.Fatalf("notes = %v, want %v", set.Notes, want)
	}

	p.Tree[".gabo/engines.probe.json"].Data = []byte(probeJSON("pi", "pass"))
	set = build(t, p, "")
	if got := content(p, path); strings.Contains(got, "RULE") || len(set.Notes) != 0 {
		t.Fatalf("a passing canary left notes %v and file\n%s", set.Notes, got)
	}
	if m := rows(t, p)[path+"#gabo-worker-coder"].BodyMode; m != agentslock.Pointer {
		t.Fatalf("body mode after pass = %q", m)
	}
}

// Every embedded prompt goes inline byte for byte: the common text is its
// prefix and the engine notes section is a verbatim part of it.
func TestInlineBodyIsVerbatimForTheEmbeddedPrompts(t *testing.T) {
	t.Parallel()
	files, err := agents.Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		prompt := string(f.Data)
		common, notes := agents.Split(prompt)
		for _, e := range []string{"claude", "codex", "opencode", "pi"} {
			section, ok := strings.CutPrefix(agentsbuild.InlineBody(prompt, e), common)
			if !ok || !strings.HasPrefix(prompt, common) || !strings.Contains(prompt, section) {
				t.Errorf("%s on %s is not verbatim", f.Path, e)
			}
			if (section != "") != (notes[e] != "") || strings.Count(section, agents.NotesHeading) > 1 {
				t.Errorf("%s on %s has the wrong notes: %q", f.Path, e, section)
			}
		}
	}
}

func TestMainSessionFileOnlyForAListedAssistantEngine(t *testing.T) {
	t.Parallel()
	const path = ".claude/agents/gabo-assistant.md"
	p := project(nil) // the assistant is pi, which has no main-session file
	build(t, p, "")
	if content(p, path) != "" || content(p, ".pi/agents/gabo-assistant.md") != "" {
		t.Fatal("main-session file written for an engine without one")
	}
	p = project(map[string]string{"gabo.yaml": gaboYAML("pi", "[claude, pi]", "")})
	build(t, p, "")
	if got := content(p, path); !strings.Contains(got, "follow .gabo/agents/gabo-assistant.md,") {
		t.Fatalf("assistant file = %q", got)
	}
}

func TestTierComesFromTheTeamLayerWithOneWarning(t *testing.T) {
	t.Parallel()
	tiers := "models:\n  agents:\n    gabo-worker-coder: fast\n    gabo-coder: fast\n  tiers:\n    claude:\n      fast: haiku\n"
	p := project(map[string]string{
		"gabo.yaml":       gaboYAML("claude", "pi", tiers),
		"gabo.local.yaml": "models:\n  agents:\n    gabo-coder: deep\n",
	})
	set := build(t, p, "")
	if got := content(p, ".claude/agents/gabo-coder.md"); !strings.Contains(got, "\nmodel: haiku\n") {
		t.Fatalf("claude file =\n%s", got)
	}
	if want := []string{"tier fast unmapped on pi"}; !slices.Equal(set.Notes, want) {
		t.Fatalf("notes = %v, want %v", set.Notes, want)
	}
}

// The deprecated models.<engine>.<role> of gabo.yaml still resolves, with its
// warning (S19).
func TestDeprecatedRoleModelStillResolves(t *testing.T) {
	t.Parallel()
	p := project(map[string]string{"gabo.yaml": gaboYAML("claude", "pi", "models:\n  claude:\n    coder: haiku\n")})
	set := build(t, p, "")
	if got := content(p, ".claude/agents/gabo-worker-coder.md"); !strings.Contains(got, "\nmodel: haiku\n") {
		t.Fatalf("claude file =\n%s", got)
	}
	if want := []string{"models.<engine>.<role> is deprecated; use models.agents and models.tiers"}; !slices.Equal(set.Notes, want) {
		t.Fatalf("notes = %v, want %v", set.Notes, want)
	}
}

func TestRendererNotesPrintOnce(t *testing.T) {
	t.Parallel()
	pi := agentsbuildtest.NewRenderer("pi")
	pi.Notes = []string{"pi cannot restrict web"}
	if set := build(t, project(nil), "pi", pi); !slices.Equal(set.Notes, pi.Notes) {
		t.Fatalf("notes = %v, want %v", set.Notes, pi.Notes)
	}
}

func TestEngineWithoutARendererIsPorConectar(t *testing.T) {
	t.Parallel()
	p := project(nil)
	set := build(t, p, "", agentsbuildtest.NewRenderer("pi"))
	if want := []string{"claude: renderer por conectar; its files were not built"}; !slices.Equal(set.Notes, want) {
		t.Fatalf("notes = %v, want %v", set.Notes, want)
	}
	p = project(nil)
	build(t, p, "claude", agentsbuildtest.NewRenderer("pi"))
	if len(p.Writes) != 0 || content(p, agentslock.Path) != "" {
		t.Fatalf("nothing to build wrote %v", p.Writes)
	}
}

func TestComputeWritesNothing(t *testing.T) {
	t.Parallel()
	p := project(nil)
	before := maps.Clone(p.Tree)
	in, err := agentsbuild.Load(p.Tree, fakes(), "0.23.0")
	if err != nil {
		t.Fatal(err)
	}
	set, err := agentsbuild.Compute(in, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(set.Files) != 10 || len(p.Writes) != 0 || !maps.Equal(before, p.Tree) {
		t.Fatalf("Compute gave %d files and wrote %v", len(set.Files), p.Writes)
	}
	var f *agentsbuild.File
	for i := range set.Files {
		if set.Files[i].Path == ".claude/agents/gabo-coder.md" {
			f = &set.Files[i]
		}
	}
	if f == nil || f.Engine != "claude" || f.Agent != "gabo-coder" ||
		f.Mode != agentslock.Pointer || len(f.Data) == 0 {
		t.Fatalf("claude agent file = %+v", f)
	}
}

func TestLockIsSavedLast(t *testing.T) {
	t.Parallel()
	p := project(nil)
	p.FailOn = ".pi/agents/gabo-worker-coder.md"
	lock := &kerneltest.AgentsLock{}
	if _, err := agentsbuild.NewUseCase(p.Tree, p, lock, fakes(), "1").Run(""); err == nil {
		t.Fatal("Run ignored a failed write")
	}
	if len(p.Writes) != 8 || lock.Saves != 0 {
		t.Fatalf("writes = %v, lock saves = %d; want 8 writes and no save", p.Writes, lock.Saves)
	}
}

// A caller that drops a file from the set (the S15 migration keeps an edited
// one) keeps that file's previous row.
func TestDroppedFileKeepsItsPreviousRow(t *testing.T) {
	t.Parallel()
	const kept = ".claude/agents/gabo-coder.md"
	p := project(nil)
	build(t, p, "")
	old := rows(t, p)[kept+"#gabo-coder"]
	in, err := agentsbuild.Load(p.Tree, fakes(), "0.24.0")
	if err != nil {
		t.Fatal(err)
	}
	set, err := agentsbuild.Compute(in, "")
	if err != nil {
		t.Fatal(err)
	}
	set.Files = slices.DeleteFunc(set.Files, func(f agentsbuild.File) bool { return f.Path == kept })
	for _, r := range set.Rows() {
		if want := "0.24.0"; r.Path != kept && r.GaboVersion != want {
			t.Errorf("row %s has version %s, want %s", r.Path, r.GaboVersion, want)
		} else if r.Path == kept && r != old {
			t.Errorf("kept row = %+v, want %+v", r, old)
		}
	}
	if len(set.Rows()) != 10 {
		t.Fatalf("rows = %d, want 10", len(set.Rows()))
	}
}

// The set names the files whose bytes left their lock row. Replacing them is
// the behavior of today, an open decision of the owner (see Apply).
func TestEditedFilesAreNamedAndReplaced(t *testing.T) {
	t.Parallel()
	const edited = ".pi/agents/gabo-coder.md"
	p := project(nil)
	if set := build(t, p, ""); len(set.Edited) != 0 {
		t.Fatalf("first build: edited = %v", set.Edited)
	}
	built := content(p, edited)
	p.Tree[edited].Data = []byte("my own text")
	if set := build(t, p, ""); !slices.Equal(set.Edited, []string{edited}) {
		t.Fatalf("edited = %v, want %s", set.Edited, edited)
	}
	if got := content(p, edited); got != built {
		t.Fatalf("file after the build =\n%s", got)
	}
	if set := build(t, p, ""); len(set.Edited) != 0 {
		t.Fatalf("after the build: edited = %v", set.Edited)
	}
}

// The row of a file no build renders any more stays while the file exists, so
// gabo check can name the orphan, and goes with the file.
func TestRowOfAnUnrenderedFileGoesWithTheFile(t *testing.T) {
	t.Parallel()
	const orphan = ".claude/agents/gabo-old.md"
	p := project(map[string]string{orphan: "old"})
	h := agentslock.Hash([]byte("old"))
	data, err := agentslock.Encode([]agentslock.Row{{Path: orphan, Engine: "claude", Agent: "gabo-old", GaboVersion: "1", RecipeHash: h, SHA256: h}})
	if err != nil {
		t.Fatal(err)
	}
	p.Tree[agentslock.Path] = &fstest.MapFile{Data: data, Mode: 0o644}
	build(t, p, "")
	if _, ok := rows(t, p)[orphan+"#gabo-old"]; !ok {
		t.Fatal("the orphan row was dropped while its file exists")
	}
	delete(p.Tree, orphan)
	build(t, p, "pi")
	if _, ok := rows(t, p)[orphan+"#gabo-old"]; !ok {
		t.Fatal("--engine pi dropped a claude row")
	}
	build(t, p, "")
	if _, ok := rows(t, p)[orphan+"#gabo-old"]; ok {
		t.Fatal("the orphan row outlived its file")
	}
}

func TestBadInputsStopBeforeAnyWrite(t *testing.T) {
	t.Parallel()
	outside := agentsbuildtest.NewRenderer("pi")
	outside.Traits.AgentDir = "../elsewhere"
	broken := agentsbuildtest.NewRenderer("pi")
	broken.Err = errors.New("no header")
	same := agentsbuildtest.NewRenderer("claude")
	same.Traits.AgentDir = ".pi/agents"
	pi := agentsbuildtest.NewRenderer("pi")
	for name, tc := range map[string]struct {
		files     map[string]string
		renderers []agentsbuild.Renderer
		want      string
	}{
		"path outside the project": {nil, []agentsbuild.Renderer{outside}, "elsewhere"},
		"renderer error":           {nil, []agentsbuild.Renderer{broken}, "pi: gabo-worker-coder: no header"},
		"two owners of one path":   {nil, []agentsbuild.Renderer{same, pi}, "rendered twice"},
		"id with a slash": {map[string]string{
			".gabo/skills/gabo-agent-templates/agents.yaml": strings.ReplaceAll(specYAML, "id: gabo-coder", "id: ../gabo-coder"),
		}, []agentsbuild.Renderer{pi}, "is not a file name"},
		"slot left in a prompt": {map[string]string{".gabo/agents/gabo-assistant.md": "{{id}}"}, nil, "slot left in canonical prompt"},
		"malformed lock":        {map[string]string{agentslock.Path: "nope\n"}, nil, ".gabo/agents.lock: line 1"},
		"malformed probe":       {map[string]string{".gabo/engines.probe.json": "nope"}, nil, "engines.probe.json"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p, lock := project(tc.files), &kerneltest.AgentsLock{}
			if tc.renderers == nil {
				tc.renderers = fakes()
			}
			_, err := agentsbuild.NewUseCase(p.Tree, p, lock, tc.renderers, "1").Run("")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Run error = %v, want %q", err, tc.want)
			}
			if len(p.Writes) != 0 || lock.Saves != 0 {
				t.Fatalf("wrote %v and saved the lock %d times", p.Writes, lock.Saves)
			}
		})
	}
}

// sharedRenderer adds one gabo entry per agent to a file with user content,
// as the Pi renderer does with subagents.json (S9).
type sharedRenderer struct {
	agentsbuildtest.Renderer
	entries []string
}

func (s sharedRenderer) RenderShared(_ []agentsbuild.Agent, current map[string]agentsbuild.Node) ([]agentsbuild.SharedFile, []string, error) {
	f := agentsbuild.SharedFile{Path: s.Traits.SharedFiles[0], Data: slices.Clone(current[".pi/shared.json"].Data)}
	for _, id := range s.entries {
		f.Entries = append(f.Entries, agentsbuild.Entry{Agent: id, Data: []byte(id)})
		f.Data = append(f.Data, id...)
	}
	return []agentsbuild.SharedFile{f}, nil, nil
}

func TestSharedFileHasOneRowPerEntry(t *testing.T) {
	t.Parallel()
	const path = ".pi/shared.json"
	r := sharedRenderer{Renderer: agentsbuildtest.NewRenderer("pi"), entries: []string{"gabo-coder", "gabo-worker-coder"}}
	r.Traits.SharedFiles = []string{path}
	p := project(map[string]string{path: "user;"})
	build(t, p, "pi", r)
	if got := content(p, path); got != "user;gabo-codergabo-worker-coder" {
		t.Fatalf("shared file = %q", got)
	}
	row := rows(t, p)[path+"#gabo-coder"]
	if row.SHA256 != agentslock.Hash([]byte("gabo-coder")) || row.BodyMode != "" {
		t.Fatalf("shared row = %+v", row)
	}
	r.entries = nil
	build(t, p, "pi", r)
	if _, ok := rows(t, p)[path+"#gabo-coder"]; ok {
		t.Fatal("a removed entry kept its row")
	}
	_, err := agentsbuild.NewUseCase(p.Tree, p, &kerneltest.AgentsLock{}, []agentsbuild.Renderer{badShared{r}}, "1").Run("pi")
	if err == nil || !strings.Contains(err.Error(), "not declared") {
		t.Fatalf("undeclared shared file error = %v", err)
	}
}

// badShared writes a shared file it does not declare.
type badShared struct{ sharedRenderer }

func (badShared) RenderShared([]agentsbuild.Agent, map[string]agentsbuild.Node) ([]agentsbuild.SharedFile, []string, error) {
	return []agentsbuild.SharedFile{{Path: "README.md"}}, nil, nil
}

func TestApplyWritesALinkWithTheHashOfItsTarget(t *testing.T) {
	t.Parallel()
	p, lock := project(nil), &kerneltest.AgentsLock{}
	set := agentsbuild.Set{
		Files:   []agentsbuild.File{{Path: "CLAUDE.md", Engine: "claude", Agent: "gabo-assistant", Link: "AGENTS.md"}},
		Version: "1", RecipeHash: agentslock.Hash(nil),
	}
	if err := agentsbuild.Apply(p, lock, set); err != nil {
		t.Fatal(err)
	}
	if target, err := p.Tree.ReadLink("CLAUDE.md"); err != nil || target != "AGENTS.md" {
		t.Fatalf("link = %q, %v", target, err)
	}
	if got, _ := lock.Load(); len(got) != 1 || got[0].SHA256 != agentslock.Hash([]byte("AGENTS.md")) {
		t.Fatalf("rows = %+v", got)
	}
}
