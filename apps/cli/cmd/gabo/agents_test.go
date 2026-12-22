package main

import (
	"bytes"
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
	mainSession    bool // the main session is an agent file of the engine
}{
	{"claude", ".claude/agents", ".md", true},
	{"codex", ".codex/agents", ".toml", false},
	{"opencode", ".opencode/agents", ".md", true},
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
	for _, name := range specSkills {
		want = append(want, ".claude/skills/"+name, ".agents/skills/"+name)
	}
	want = append(want, "CLAUDE.md")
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
		if r.SHA256 != agentslock.Hash([]byte(data)) {
			t.Errorf("lock row of %s does not match its bytes or link target", r.Path)
		}
		if r.Agent == "-" { // a link row (S4, S13)
			ownedLink := r.Path == "CLAUDE.md" && r.Engine == "claude" && data == "AGENTS.md" ||
				strings.HasPrefix(r.Path, ".claude/skills/") && r.Engine == "claude" &&
					data == "../../.gabo/skills/"+strings.TrimPrefix(r.Path, ".claude/skills/") ||
				strings.HasPrefix(r.Path, ".agents/skills/") && r.Engine == "shared" &&
					data == "../../.gabo/skills/"+strings.TrimPrefix(r.Path, ".agents/skills/")
			if !ownedLink || r.GaboVersion != "1.2.3" || r.BodyMode != "" {
				t.Errorf("link lock row = %+v", r)
			}
			continue
		}
		owned := false
		for _, e := range builtEngines {
			owned = owned || r.Engine == e.name && r.Path == e.dir+"/"+r.Agent+e.ext
		}
		if !owned || r.GaboVersion != "1.2.3" || r.BodyMode != agentslock.Pointer {
			t.Errorf("lock row = %+v", r)
		}
	}
	slices.Sort(locked)
	if !slices.Equal(locked, want) {
		t.Errorf("locked = %v\nwant %v", locked, want)
	}

	again, second := build()
	if again != out || !maps.Equal(first, second) {
		t.Errorf("the second build changed the project or its output:\n%s", again)
	}
}
