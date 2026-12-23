package check

import (
	"encoding/json"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agents"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
)

// piConfig runs every role on Pi and points two slots at catalog adapters.
const piConfig = `repo:
  name: o/r
  integration_branch: dev
runtimes:
  coder: pi
  reviewer: pi
  assistant: pi
parallelism: 3
review:
  checks: [go test ./...]
  human_only_paths: [.github/]
slots:
  reviewer_placement:
    adapter: .gabo/skills/gabo-reviewer-placement-local/SKILL.md
  agent_host:
    adapter: .gabo/skills/gabo-agent-host-local/SKILL.md
`

// piTools maps each spec capability to its Pi tools (gabo-runtime-pi, build
// step Agents, with gentle-pi as the subagent package, gentle-engram as the
// memory package and no web package; intent 0013 S17). subagents maps to no
// tool: every .pi/agents file runs as a gentle-pi subagent (S20).
var piTools = map[string][]string{
	"read": {"read"}, "skills": {"read"},
	"search": {"grep", "find", "ls"},
	"edit":   {"edit", "write"},
	"shell":  {"bash"}, "git": {"bash"}, "tracker": {"bash"}, "repository-host": {"bash"},
	"memory":    {"bash", "mem_search", "mem_save", "mem_update", "mem_get_observation"},
	"subagents": nil,
}

// agentSkillList is what a runtime skill lists for agent a from the real
// catalog: its spec skills only; the fixed-name links are added by withLinks
// once the slots are skill folders (intent 0047 S1).
func agentSkillList(t *testing.T, a agentspec.Agent) (list []string, rest string) {
	t.Helper()
	tmpl, err := fs.ReadFile(agents.FS(), a.Prompt())
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ = strings.Cut(string(tmpl), "\n")
	list = slices.Clone(a.Skills)
	// No fixed-name link: the default fixture has no skill-folder slot adapter (intent 0047 S1).
	return list, strings.TrimPrefix(rest, "\n")
}

// skillsLine is the Skills: body line the Pi and OpenCode runtime skills
// write: each listed skill is read at where, with <name> in it; "" for an
// empty list (the line is omitted).
func skillsLine(where string, list []string) string {
	if len(list) == 0 {
		return ""
	}
	return "Skills: before work read " + where + " for each of " + strings.Join(list, ", ") + ".\n"
}

// setSkillsLine replaces the Skills: line of an agent file with skillsLine,
// or drops it for an empty list.
func setSkillsLine(t *testing.T, proj fstest.MapFS, name, where string, list []string) {
	t.Helper()
	var out []string
	found := false
	for line := range strings.SplitAfterSeq(string(proj[name].Data), "\n") {
		if strings.HasPrefix(line, "Skills: ") {
			found = true
			line = skillsLine(where, list)
		}
		out = append(out, line)
	}
	if !found {
		t.Fatalf("%s: no Skills: line", name)
	}
	proj[name] = file(strings.Join(out, ""))
}

// piWhere is the path gabo-runtime-pi writes in the Skills: line: the shared
// .agents/skills (intent 0008 S3).
const piWhere = "`.agents/skills/<name>/SKILL.md`"

// piBuilt is a project with the real embedded catalog (gabo-runtime-pi
// included) and every spec agent built in the shape gabo-runtime-pi writes:
// .pi/agents/<id>.md with frontmatter name, description, gabo-version and
// tools, then the Skills: body line (omitted for an empty list) and the
// filled template body; each spec skill linked as .agents/skills/<name> ->
// ../../.gabo/skills/<name> and the fixed-name links of piConfig's skill
// adapters (intent 0008 S3); plus the .pi/settings.json gabo init writes.
func piBuilt(t *testing.T, version string) fstest.MapFS {
	t.Helper()
	return piBuiltModels(t, version, nil)
}

// piBuiltModels is piBuilt with the team layer of gabo.yaml: res, when set,
// writes .pi/subagents.json with the resolved team model of each agent that has
// one (intent 0047 S9); no agent file carries a model.
func piBuiltModels(t *testing.T, version string, res *config.Resolution) fstest.MapFS {
	t.Helper()
	proj := fstest.MapFS{".gabo/VERSION": file(version + "\n"), ".pi/settings.json": file(piKeysJSON)}
	files, err := skills.Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		proj[path.Join(CatalogDir, f.Path)] = &fstest.MapFile{Data: f.Data}
	}
	addPrompts(t, proj)
	spec, err := agentspec.Load(skills.Catalog())
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range spec.Agents {
		list, rest := agentSkillList(t, a)
		var tools []string
		for _, c := range a.Tools {
			for _, tool := range piTools[c] {
				if !slices.Contains(tools, tool) {
					tools = append(tools, tool)
				}
			}
		}
		front := "---\nname: " + a.ID + "\n" +
			`description: "` + strings.ReplaceAll(a.Role, `"`, `\"`) + "\"\n" +
			"gabo-version: " + version + "\n" + engineModelLine(res, "pi", a.ID) + "tools:\n"
		for _, tool := range tools {
			front += "  - " + tool + "\n"
		}
		body := rest
		if line := skillsLine(piWhere, list); line != "" {
			body = line + "\n" + body
		}
		proj[".pi/agents/"+a.ID+".md"] = file(front + "---\n" + body)
		for _, name := range a.Skills {
			proj[".agents/skills/"+name] = symlink("../../.gabo/skills/" + name)
		}
	}
	proj[".agents/skills/gabo-reviewer-placement"] = symlink("../../.gabo/skills/gabo-reviewer-placement-local")
	proj[".agents/skills/gabo-agent-host"] = symlink("../../.gabo/skills/gabo-agent-host-local")
	// The main-session entry of spec 0009 S1, S3: link and scoped block.
	proj[".agents/skills/gabo-assistant"] = symlink("../../.gabo/skills/gabo-assistant")
	proj[".agents/skills/gabo-cycle"] = symlink("../../.gabo/skills/gabo-cycle")
	proj[".agents/skills/gabo-wave-report"] = symlink("../../.gabo/skills/gabo-wave-report")
	proj[".agents/skills/gabo-status"] = symlink("../../.gabo/skills/gabo-status")
	proj[".agents/skills/gabo-status-wave"] = symlink("../../.gabo/skills/gabo-status-wave")
	proj[".agents/skills/gabo-status-task"] = symlink("../../.gabo/skills/gabo-status-task")
	proj[".agents/skills/gabo-workers"] = symlink("../../.gabo/skills/gabo-workers")
	proj["AGENTS.md"] = file("# Project\n\n" + assistantBlock(t))
	if res != nil {
		// .pi/subagents.json holds the team model of each agent that resolves to
		// one, and nothing else of gabo's (intent 0047 S9).
		profiles := map[string]map[string]string{}
		for _, a := range spec.Agents {
			if m := res.ResolveTeamAgent(a.ID, "pi").Model; m != config.TierSession {
				profiles[a.ID] = map[string]string{"model": m}
			}
		}
		b, err := json.MarshalIndent(map[string]any{"model_profiles": profiles}, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		proj[".pi/subagents.json"] = file(string(b) + "\n")
	}
	return proj
}

func runPi(t *testing.T, proj fs.FS, s Settings) Report {
	t.Helper()
	return runPiCfg(t, proj, piConfig, s)
}

// runPiCfg is runPi with the project config cfg.
func runPiCfg(t *testing.T, proj fs.FS, cfg string, s Settings) Report {
	t.Helper()
	return run(t, proj, configFiles{projectFile: cfg}, s)
}

// The agents gabo-runtime-pi builds pass gabo check, with no skill line.
func TestPiBuiltSetPassesCheck(t *testing.T) {
	t.Parallel()
	rep := runPi(t, piBuilt(t, "1.2.3"), Settings{})
	wantSkillLines(t, rep, ".pi/agents/gabo-pm.md", nil)
	wantPassed(t, rep, PassedLine)
	noLineWith(t, rep, "skill link")
	noLineWith(t, rep, "tools missing")
	noLineWith(t, rep, "never has")
	noLineWith(t, rep, "declares no name")
	for name, f := range piBuilt(t, "1.2.3") {
		if strings.HasPrefix(name, ".pi/agents/") && strings.Contains(string(f.Data), "  - subagent_") {
			t.Errorf("%s lists a subagent_* tool", name)
		}
	}
}

// Intent 0013 S20 (plan T22): a Pi agent built before T22, listing the
// gentle-pi subagent_* tools, fails the never-has rule of the real
// gabo-runtime-pi with one line in file order.
func TestPiBuiltAgentListingSubagentToolsFails(t *testing.T) {
	t.Parallel()
	proj := piBuilt(t, "1.2.3")
	name := ".pi/agents/gabo-coder.md"
	old := string(proj[name].Data)
	front, body, ok := strings.Cut(old, "\n---\n")
	if !ok {
		t.Fatalf("%s: no frontmatter:\n%s", name, old)
	}
	proj[name] = file(front + "\n  - subagent_run\n  - subagent_status\n---\n" + body)
	rep := runPi(t, proj, Settings{})
	wantFailed(t, rep, "✗ .pi/agents/gabo-coder.md: tools a subagent never has: subagent_run, subagent_status", NextRebuild)
	if n := strings.Count(joined(rep), "never has"); n != 1 {
		t.Fatalf("never-has lines = %d, want 1:\n%s", n, joined(rep))
	}
	noLineWith(t, rep, "tools missing")
}

// Intent 0013 S17: a Pi agent built before the memory tools were listed
// (memory as bash only) fails the tools rule of the real gabo-runtime-pi.
func TestPiBuiltAgentWithoutMemoryToolsFails(t *testing.T) {
	t.Parallel()
	proj := piBuilt(t, "1.2.3")
	name := ".pi/agents/gabo-pm.md"
	old := string(proj[name].Data)
	stripped := old
	for _, tool := range []string{"mem_search", "mem_save", "mem_update", "mem_get_observation"} {
		stripped = strings.Replace(stripped, "  - "+tool+"\n", "", 1)
	}
	if stripped == old {
		t.Fatalf("%s lists no memory tools:\n%s", name, old)
	}
	proj[name] = file(stripped)
	rep := runPi(t, proj, Settings{})
	wantFailed(t, rep, "✗ .pi/agents/gabo-pm.md: tools missing for its spec capabilities: mem_search, mem_save, mem_update, mem_get_observation", NextRebuild)
	if n := strings.Count(joined(rep), "tools missing"); n != 1 {
		t.Fatalf("tools lines = %d, want 1:\n%s", n, joined(rep))
	}
}

// Intent 0008 S3: the link rule now runs for Pi through its skill_dir, so a
// Pi build without .agents/skills/gabo-pm fails with the existing line.
func TestPiBuiltSetWithoutALinkFails(t *testing.T) {
	t.Parallel()
	proj := piBuilt(t, "1.2.3")
	delete(proj, ".agents/skills/gabo-pm")
	wantFailed(t, runPi(t, proj, Settings{}), "✗ skill link .agents/skills/gabo-pm missing")
}

// Intent 0008 S4: a link gabo-runtime-pi left in .pi/skills fails with the
// leftover line; a user's own entry there is not reported.
func TestPiBuiltLeftoverLinkFails(t *testing.T) {
	t.Parallel()
	proj := piBuilt(t, "1.2.3")
	proj[".pi/skills/my-skill"] = symlink("../../.gabo/skills/gabo-pm")
	wantPassed(t, runPi(t, proj, Settings{}), PassedLine)
	proj[".pi/skills/gabo-pm"] = symlink("../../.gabo/skills/gabo-pm")
	wantFailed(t, runPi(t, proj, Settings{}),
		"✗ .pi/skills/gabo-pm: gabo link left after the move to .agents/skills", NextRebuild)
}

// codexPiConfig declares codex and pi: both read the shared .agents/skills.
var codexPiConfig = strings.Replace(codexConfig, "  assistant: codex\n", "  assistant: pi\n", 1)

// Intent 0008 S5: with runtimes naming codex and pi, one set of links in
// .agents/skills serves both and gabo check passes.
func TestCodexAndPiShareOneSetOfLinks(t *testing.T) {
	t.Parallel()
	if codexPiConfig == codexConfig {
		t.Fatal("codexConfig has no assistant: codex line to replace")
	}
	proj := codexBuilt(t, "1.2.3")
	for name, f := range piBuilt(t, "1.2.3") {
		if prev, ok := proj[name]; ok && strings.HasPrefix(name, ".agents/skills/") && string(prev.Data) != string(f.Data) {
			t.Fatalf("%s: codex links %q, pi links %q", name, prev.Data, f.Data)
		}
		proj[name] = f
	}
	run := func(p fstest.MapFS) Report {
		rep, err := NewUseCase(p, configFiles{projectFile: codexPiConfig}, codexUser(),
			Settings{Version: "1.2.3", Layers: layers(), Getenv: env("HOME", home), ReviewerDir: reviewerDir}).Run()
		if err != nil {
			t.Fatal(err)
		}
		return rep
	}
	rep := run(proj)
	wantPassed(t, rep, PassedLine)
	noLineWith(t, rep, "skill link")
	delete(proj, ".agents/skills/gabo-pm")
	rep = run(proj)
	wantFailed(t, rep, "✗ skill link .agents/skills/gabo-pm missing")
	if n := strings.Count(strings.Join(rep.Lines, "\n"), "✗ skill link .agents/skills/gabo-pm missing"); n != 1 {
		t.Errorf("the shared link is reported %d times, want once:\n%s", n, strings.Join(rep.Lines, "\n"))
	}
}

// Intent 0008 S1 on the agents gabo-runtime-pi builds: the Skills: line
// holds exactly the spec skills plus the template's fixed-name links, each
// once; gabo-dev-lead keeps gabo-plan-reviewer throughout.
func TestPiBuiltAgentSkills(t *testing.T) {
	t.Parallel()
	for _, tt := range agentSkillsCases("pi") {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			proj := piBuilt(t, "1.2.3")
			cfg := withSlots(piConfig, skillSlots(t, proj, ".agents/skills"))
			withLinks(t, func(id string, l []string) { setSkillsLine(t, proj, ".pi/agents/"+id+".md", piWhere, l) })
			setSkillsLine(t, proj, ".pi/agents/gabo-pm.md", piWhere, tt.list)
			wantSkillLines(t, runPiCfg(t, proj, cfg, Settings{}), ".pi/agents/gabo-pm.md", tt.want)
		})
	}
}

// The directory the Skills: line names does not change the result.
func TestPiBuiltAgentSkillsIgnoreTheDirectory(t *testing.T) {
	t.Parallel()
	missing := slices.DeleteFunc(slices.Clone(pmSkills), func(s string) bool { return s == "gabo-plan-reviewer" })
	for _, where := range []string{"`.pi/skills/<name>/SKILL.md`", ".opencode/skills/<name>/SKILL.md", "`.agents/skills/<name>/SKILL.md`"} {
		t.Run(where, func(t *testing.T) {
			t.Parallel()
			proj := piBuilt(t, "1.2.3")
			cfg := withSlots(piConfig, skillSlots(t, proj, ".agents/skills"))
			withLinks(t, func(id string, l []string) { setSkillsLine(t, proj, ".pi/agents/"+id+".md", piWhere, l) })
			setSkillsLine(t, proj, ".pi/agents/gabo-pm.md", where, pmSkills)
			wantSkillLines(t, runPiCfg(t, proj, cfg, Settings{}), ".pi/agents/gabo-pm.md", nil)
			setSkillsLine(t, proj, ".pi/agents/gabo-pm.md", where, missing)
			wantSkillLines(t, runPiCfg(t, proj, cfg, Settings{}), ".pi/agents/gabo-pm.md",
				[]string{"✗ agent gabo-pm (pi): skill gabo-plan-reviewer missing"})
		})
	}
}

// piTeamConfig loads piConfig plus extra as the team layer.
func piTeamConfig(t *testing.T, extra string) *config.Resolution {
	t.Helper()
	res, err := config.LoadFile(fstest.MapFS{"gabo.yaml": file(piConfig + extra)}, "gabo.yaml")
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}
	return &res
}

// Intent 0047 S6, S9: the team model of Pi reaches .pi/subagents.json only; no
// agent file carries a model or effort key, every other file is byte-identical
// to the build without models, and the built set passes gabo check.
func TestPiBuildWritesTheModelToSubagentsOnly(t *testing.T) {
	t.Parallel()
	const extra = "models:\n  pi:\n    coder: m\n    default: d\neffort:\n  pi:\n    coder: high\nprovider:\n  pi:\n    coder: p\n"
	base := piBuilt(t, "1.2.3")
	got := piBuiltModels(t, "1.2.3", piTeamConfig(t, extra))
	for p, f := range got {
		if p == ".pi/subagents.json" {
			continue
		}
		b, ok := base[p]
		if !ok {
			t.Errorf("%s written only when models.pi is set", p)
			continue
		}
		if string(b.Data) != string(f.Data) {
			t.Errorf("%s differs from the build without models", p)
		}
		if strings.HasPrefix(p, ".pi/agents/") && regexp.MustCompile("(?m)^(model|thinking|effort|thinking_level):").Match(f.Data) {
			t.Errorf("%s carries a model or effort key", p)
		}
	}
	if len(got) != len(base)+1 {
		t.Errorf("%d files written, want %d", len(got), len(base)+1)
	}
	if !strings.Contains(string(got[".pi/subagents.json"].Data), `"model": "m"`) {
		t.Errorf(".pi/subagents.json lacks the team model:\n%s", got[".pi/subagents.json"].Data)
	}
	wantPassed(t, runPiTeam(t, got, extra, ""), PassedLine)
}

// Intent 0047 S9, D6 (superseding 0035 S6): the Pi runtime skill says the
// build writes the gabo entries of model_profiles and that it writes no Pi
// model by hand. The behavior itself is held by TestPiBuildWritesTheModelToSubagentsOnly.
func TestPiRuntimeSkillDocumentsTheNoModelRule(t *testing.T) {
	t.Parallel()
	b, err := fs.ReadFile(skills.Catalog(), "gabo-runtime-pi/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	for _, want := range []string{
		"intent 0047 S9", "D6", "model_profiles", "never writes a Pi model by hand",
		"carry no `model` key", "probes.md",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("gabo-runtime-pi/SKILL.md lacks %q", want)
		}
	}
}

// Intent 0035 S6, T12: gabo setup says where a Pi model is set.
func TestSetupSkillNamesThePiProfile(t *testing.T) {
	t.Parallel()
	// The Pi rule sits in the models question, which lives in a reference.
	text := ""
	for _, p := range []string{"gabo-setup/SKILL.md", "gabo-setup/references/ask-details.md"} {
		b, err := fs.ReadFile(skills.Catalog(), p)
		if err != nil {
			t.Fatal(err)
		}
		text += string(b)
	}
	if !strings.Contains(text, "set the model in your Pi profile") {
		t.Error("gabo-setup does not say where to set a Pi model")
	}
}
