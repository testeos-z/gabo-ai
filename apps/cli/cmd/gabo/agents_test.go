package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agents"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
)

// builtEngines are the engines with a renderer. A new renderer adds its row
// here; the test below then expects its files, and until then none.
var builtEngines = []struct {
	name, dir, ext string
	mainSession    bool   // the main session is an agent file of the engine
	shared         string // a shared file with user content, "" when none
}{
	{"claude", ".claude/agents", ".md", true, ""},
	{"codex", ".codex/agents", ".toml", false, ""},
	{"opencode", ".opencode/agents", ".md", true, ""},
	{"pi", ".pi/agents", ".md", false, ".pi/subagents.json"},
}

// agentsProject writes a project that lists all four engines, with the
// embedded catalog and canonical prompts, makes it the working directory and
// points HOME beside it. It returns the directory that holds both.
func agentsProject(t *testing.T) (sandbox, project string) {
	t.Helper()
	sandbox = t.TempDir()
	project = filepath.Join(sandbox, "project")
	put := func(name string, data []byte) {
		p := filepath.Join(project, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	catalog, err := skills.Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range catalog {
		put(".gabo/skills/"+f.Path, f.Data)
	}
	prompts, err := agents.Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range prompts {
		put(agentspec.PromptsDir+"/"+f.Path, f.Data)
	}
	put("gabo.yaml", []byte(`runtimes:
  coder: session
  reviewer: session
  assistant: [claude, codex, opencode, pi]
repo:
  name: acme/app
  integration_branch: dev
review:
  checks: ["true"]
  human_only_paths: [gabo.yaml]
coder:
  login: bot
parallelism: 1
slots:
  tasks:
    adapter: .gabo/skills/tasks/SKILL.md
`))
	home := filepath.Join(sandbox, "home")
	if err := os.Mkdir(home, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	for _, name := range []string{"XDG_DATA_HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME"} {
		t.Setenv(name, filepath.Join(home, name))
	}
	t.Chdir(project)
	return sandbox, project
}

// fileTree maps every entry under dir, by slash path, to its type and bytes.
func fileTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			target, err := os.Readlink(p)
			out[filepath.ToSlash(rel)] = "link " + target
			return err
		}
		data, err := os.ReadFile(p)
		out[filepath.ToSlash(rel)] = "file " + string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Intent 0047 S2, S12, S4, S13: the wired command writes the agent files of
// every engine with a renderer, the skill links and CLAUDE.md, and the
// lock, nothing else, and the same bytes twice.
func TestAgentsBuildWritesTheSameProjectTwice(t *testing.T) {
	sandbox, project := agentsProject(t)
	// One modeled Pi agent, so .pi/subagents.json has a gabo entry and a
	// lock row (S9). Appended here, not in agentsProject: another test
	// appends its own models block to the same project file.
	appendFile(t, filepath.Join(project, "gabo.yaml"), "models:\n  agents: {gabo-pm: fast}\n  tiers: {pi: {fast: pi-test-model}}\n")
	spec, err := agentspec.Load(skills.Catalog())
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, e := range builtEngines {
		ids := spec.IDs()
		if e.mainSession {
			ids = append(ids, spec.MainSession.ID)
		}
		for _, id := range ids {
			want = append(want, e.dir+"/"+id+e.ext)
		}
	}
	var specSkills []string
	for _, a := range spec.Agents {
		for _, name := range a.Skills {
			if !slices.Contains(specSkills, name) {
				specSkills = append(specSkills, name)
			}
		}
	}
	if spec.MainSession != nil {
		for _, name := range spec.MainSession.Skills {
			if !slices.Contains(specSkills, name) {
				specSkills = append(specSkills, name)
			}
		}
	}
	for _, name := range specSkills {
		want = append(want, ".claude/skills/"+name, ".agents/skills/"+name)
	}
	// The one configured slot (tasks) and OpenCode's reviewer-config link.
	want = append(want, ".claude/skills/gabo-tasks", ".agents/skills/gabo-tasks", ".agents/skills/gabo-reviewer-config", "CLAUDE.md")
	slices.Sort(want)

	before := fileTree(t, sandbox)
	build := func() (string, map[string]string) {
		var out bytes.Buffer
		root := newRootCommand(deps{version: "1.2.3"})
		root.SetOut(&out)
		root.SetErr(&out)
		root.SetArgs([]string{"agents", "build"})
		if err := root.Execute(); err != nil {
			t.Fatalf("agents build: %v\n%s", err, out.String())
		}
		return out.String(), fileTree(t, sandbox)
	}
	out, first := build()
	for _, name := range []string{"claude", "codex", "opencode", "pi"} {
		built := false
		for _, e := range builtEngines {
			built = built || e.name == name
		}
		if pending := strings.Contains(out, "! "+name+": renderer por conectar"); pending == built {
			t.Errorf("%s: has a renderer = %v, output:\n%s", name, built, out)
		}
	}

	var written []string
	for name, data := range first {
		if old, ok := before[name]; !ok || old != data {
			written = append(written, name)
		}
	}
	slices.Sort(written)
	expected := []string{"project/" + agentslock.Path}
	for _, p := range want {
		expected = append(expected, "project/"+p)
	}
	sharedEngines := map[string]string{} // shared path to its engine
	for _, e := range builtEngines {
		if e.shared != "" {
			sharedEngines[e.shared] = e.name
			expected = append(expected, "project/"+e.shared)
		}
	}
	slices.Sort(expected)
	if !slices.Equal(written, expected) || len(first) != len(before)+len(expected) {
		t.Fatalf("written = %v\nwant %v", written, expected)
	}

	lock, err := os.ReadFile(filepath.Join(project, filepath.FromSlash(agentslock.Path)))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := agentslock.Parse(lock)
	if err != nil {
		t.Fatal(err)
	}
	var locked []string
	for _, r := range rows {
		locked = append(locked, r.Path)
		entry := first["project/"+r.Path]
		data, isLink := strings.CutPrefix(entry, "link ")
		if !isLink {
			data = strings.TrimPrefix(entry, "file ")
		}
		if r.Agent == "-" { // a link row (S4, S13)
			if r.SHA256 != agentslock.Hash([]byte(data)) {
				t.Errorf("lock row of %s does not match its link target", r.Path)
			}
			// The slot link gabo-tasks points at its adapter folder
			// (.gabo/skills/tasks in this project), not at a skill of its
			// own name.
			targetOf := func(dir string) string {
				name := strings.TrimPrefix(r.Path, dir+"/")
				if name == "gabo-tasks" {
					name = "tasks"
				}
				return "../../.gabo/skills/" + name
			}
			ownedLink := r.Path == "CLAUDE.md" && r.Engine == "claude" && data == "AGENTS.md" ||
				strings.HasPrefix(r.Path, ".claude/skills/") && r.Engine == "claude" && data == targetOf(".claude/skills") ||
				strings.HasPrefix(r.Path, ".agents/skills/") && r.Engine == "shared" && data == targetOf(".agents/skills")
			if !ownedLink || r.GaboVersion != "1.2.3" || r.BodyMode != "" {
				t.Errorf("link lock row = %+v", r)
			}
			continue
		}
		if engine, shared := sharedEngines[r.Path]; shared {
			// A shared row hashes the agent's entry bytes in the file,
			// not the whole file (S9, S12).
			var doc struct {
				ModelProfiles map[string]json.RawMessage `json:"model_profiles"`
			}
			if r.Engine != engine || r.GaboVersion != "1.2.3" || r.BodyMode != "" || !slices.Contains(spec.IDs(), r.Agent) {
				t.Errorf("shared lock row = %+v", r)
			}
			if err := json.Unmarshal([]byte(data), &doc); err != nil {
				t.Fatalf("parse %s: %v", r.Path, err)
			}
			if entry, ok := doc.ModelProfiles[r.Agent]; !ok || r.SHA256 != agentslock.Hash(entry) {
				t.Errorf("shared lock row of %s does not match its entry bytes", r.Agent)
			}
			continue
		}
		if r.SHA256 != agentslock.Hash([]byte(data)) {
			t.Errorf("lock row of %s does not match its bytes", r.Path)
		}
		owned := false
		for _, e := range builtEngines {
			owned = owned || r.Engine == e.name && r.Path == e.dir+"/"+r.Agent+e.ext
		}
		if !owned || r.GaboVersion != "1.2.3" || r.BodyMode != agentslock.Pointer {
			t.Errorf("lock row = %+v", r)
		}
	}
	// The project models one Pi agent (gabo-pm, tiers.pi.fast), so the
	// shared file has exactly one lock row.
	lockedWant := slices.Clone(want)
	for _, e := range builtEngines {
		if e.shared != "" {
			lockedWant = append(lockedWant, e.shared)
		}
	}
	slices.Sort(locked)
	slices.Sort(lockedWant)
	if !slices.Equal(locked, lockedWant) {
		t.Errorf("locked = %v\nwant %v", locked, lockedWant)
	}

	again, second := build()
	if again != out || !maps.Equal(first, second) {
		t.Errorf("the second build changed the project or its output:\n%s", again)
	}
}
