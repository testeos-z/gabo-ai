package adapters

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agents"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/osfs"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

// codexInputs is a build of the embedded catalog and prompts whose only engine
// is codex, with the slots a gabo project fills. models is appended to
// gabo.yaml.
func codexInputs(t *testing.T, models string) agentsbuild.Inputs {
	t.Helper()
	spec, err := agentspec.Load(skills.Catalog())
	if err != nil {
		t.Fatal(err)
	}
	files, err := agents.Files()
	if err != nil {
		t.Fatal(err)
	}
	in := agentsbuild.Inputs{Spec: spec, Prompts: map[string]string{}, Renderers: []agentsbuild.Renderer{Codex{}}, Version: "0.23.0"}
	for _, f := range files {
		in.Prompts[f.Path] = string(f.Data)
	}
	in.RecipeHash = agentslock.Hash(nil)
	conf := `runtimes: {coder: codex, reviewer: codex, assistant: codex}
repo: {name: acme/app, integration_branch: dev}
review: {checks: ["true"], human_only_paths: [gabo.yaml]}
coder: {login: bot}
parallelism: 1
slots:
  tasks: {adapter: .gabo/skills/tasks/SKILL.md}
  repository_host: {adapter: .gabo/skills/host/SKILL.md}
  memory: {adapter: .gabo/skills/memory/SKILL.md}
  methodology: {adapter: .gabo/skills/methodology/SKILL.md}
`
	file := filepath.Join(t.TempDir(), "gabo.yaml")
	if err := os.WriteFile(file, []byte(conf+models), 0o644); err != nil {
		t.Fatal(err)
	}
	if in.Team, err = config.LoadFile(osfs.FS{}, file); err != nil {
		t.Fatal(err)
	}
	return in
}

func buildCodex(t *testing.T, in agentsbuild.Inputs) (map[string]string, agentsbuild.Set) {
	t.Helper()
	set, err := agentsbuild.Compute(in, "")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, f := range set.Files {
		files[f.Path] = string(f.Data)
	}
	return files, set
}

// parseCodex returns the keys of a file, which must be exactly those of D3.
func parseCodex(t *testing.T, file string) map[string]any {
	t.Helper()
	var got map[string]any
	if err := toml.Unmarshal([]byte(file), &got); err != nil {
		t.Fatalf("%v in\n%s", err, file)
	}
	if keys := slices.Sorted(maps.Keys(got)); !slices.Equal(keys, []string{"description", "developer_instructions", "name"}) {
		t.Errorf("keys = %v in\n%s", keys, file)
	}
	return got
}

func TestCodexGoldenFiles(t *testing.T) {
	t.Parallel()
	in := codexInputs(t, "")
	files, set := buildCodex(t, in)
	dir := filepath.Join("testdata", "codex")
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != len(files) || len(files) != len(in.Spec.Agents) {
		t.Errorf("%d golden files, %d rendered files, %d agents, %v", len(entries), len(files), len(in.Spec.Agents), err)
	}
	for _, a := range in.Spec.Agents {
		file := files[".codex/agents/"+a.ID+".toml"]
		if want := readFile(t, filepath.Join(dir, a.ID+".toml")); file != want {
			t.Errorf("%s differs:\n--- got\n%s\n--- want\n%s", a.ID, file, want)
		}
		if got := parseCodex(t, file); got["name"] != a.ID || got["description"] != a.Role {
			t.Errorf("%s: name = %q, description = %q", a.ID, got["name"], got["description"])
		}
		if strings.HasPrefix(file, "#") {
			t.Errorf("%s starts with a comment:\n%s", a.ID, file)
		}
	}
	// read, search and shell are missing: every agent of the catalog has them.
	want := []string{"edit", "git", "memory", "repository-host", "skills", "spawn", "tracker", "web"}
	for i, c := range want {
		want[i] = "codex cannot restrict " + c
	}
	if got := slices.Sorted(slices.Values(set.Notes)); !slices.Equal(got, want) {
		t.Errorf("notes = %q, want %q", got, want)
	}
}

// A Codex launch takes the model, so no tier, deprecated role key or probe
// result reaches a file (S6, S8).
func TestCodexNeverWritesAModel(t *testing.T) {
	t.Parallel()
	plain, _ := buildCodex(t, codexInputs(t, ""))
	for name, models := range map[string]string{
		"tier":            "models: {agents: {gabo-worker-coder: fast}, tiers: {codex: {fast: gpt-x}}}\n",
		"deprecated role": "models: {codex: {coder: gpt-x}}\n",
	} {
		in := codexInputs(t, models)
		in.Probe = codexProbe(enginesprobe.Pass)
		if got := in.Team.ResolveAgent("gabo-worker-coder", "codex").Model; got != "gpt-x" {
			t.Fatalf("%s: the project resolves %q, so the test proves nothing", name, got)
		}
		if files, _ := buildCodex(t, in); !maps.Equal(files, plain) {
			t.Errorf("%s: a file changed", name)
		}
	}
}

func TestCodexFailedCanaryInlinesThePrompt(t *testing.T) {
	t.Parallel()
	in := codexInputs(t, "")
	in.Probe = codexProbe(enginesprobe.Fail)
	files, _ := buildCodex(t, in)
	for _, a := range in.Spec.Agents {
		got := parseCodex(t, files[".codex/agents/"+a.ID+".toml"])
		if want := agentsbuild.InlineBody(in.Prompts[a.Prompt()], "codex"); got["developer_instructions"] != want {
			t.Errorf("%s: instructions =\n%s\nwant\n%s", a.ID, got["developer_instructions"], want)
		}
	}
}

func TestCodexInstructionsParseBackByteForByte(t *testing.T) {
	t.Parallel()
	for _, s := range []string{
		"one line",
		"one \"line\" with a ' and a \\\n",
		"\n\nleading and trailing blank lines\n\n",
		"\"\"\"\nfenced\n\"\"\"\n",
		"four \"\"\"\" and six \"\"\"\"\"\" quotes\n",
		"ends in quotes\n\"\"",
		"'''literal'''\n",
		"\\\"\"\" \\n \\u0041 C:\\temp\\\n  after a line-ending backslash\n",
		"trailing spaces  \n\ttab\r\nCRLF\rCR\n",
		"control \x00\x01\b\f\x1b\x7f\n",
		"café — ✗ 🤖\u2028\n",
		"# not a comment\nmodel = \"x\"\n[table]\n",
	} {
		data, notes, err := Codex{}.Render(agentsbuild.Agent{ID: "a", Role: s, Tools: agentspec.Capabilities, Body: s})
		if err != nil {
			t.Fatalf("%q: %v", s, err)
		}
		got := parseCodex(t, string(data))
		if got["developer_instructions"] != s || got["description"] != s {
			t.Errorf("%q reads back as %q and %q", s, got["developer_instructions"], got["description"])
		}
		if len(notes) != 0 {
			t.Errorf("notes = %q for an agent with every capability", notes)
		}
	}
}

// TOML holds only UTF-8: other bytes could not be read back.
func TestCodexRefusesTextThatIsNotUTF8(t *testing.T) {
	t.Parallel()
	for _, a := range []agentsbuild.Agent{{ID: "a", Role: "r", Body: "\xff\n"}, {ID: "a", Role: "\xff", Body: "b\n"}} {
		if _, _, err := (Codex{}).Render(a); err == nil {
			t.Errorf("%+v rendered without an error", a)
		}
	}
}

func TestCodexTableCoversTheCapabilityVocabulary(t *testing.T) {
	t.Parallel()
	got := slices.Sorted(slices.Values(codexUnrestricted))
	if want := slices.Sorted(slices.Values(agentspec.Capabilities)); !slices.Equal(got, want) {
		t.Fatalf("table = %v, want %v", got, want)
	}
}

// codexProbe has a failed launch check (c) and canary as check (d).
func codexProbe(canary enginesprobe.Status) enginesprobe.Results {
	var r enginesprobe.EngineResult
	r.Checks.LaunchModelChannel, r.Checks.PointerCanary = enginesprobe.Fail, canary
	return enginesprobe.Results{Engines: map[string]enginesprobe.EngineResult{"codex": r}}
}
