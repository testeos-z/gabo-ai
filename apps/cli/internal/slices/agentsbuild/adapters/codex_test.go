package adapters

import (
	"io/fs"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
	"gopkg.in/yaml.v3"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
)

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

// codexAgents returns the agents of the embedded catalog.
func codexAgents(t *testing.T) []agentspec.Agent {
	t.Helper()
	spec, err := agentspec.Load(skills.Catalog())
	if err != nil {
		t.Fatal(err)
	}
	return spec.Agents
}

func TestCodexGoldenFiles(t *testing.T) {
	t.Parallel()
	files, set := compute(t, catalogProject(t, "codex", "", ""), Codex{})
	goldenFiles(t, "codex", files)
	list := codexAgents(t)
	// The agent files plus the one shared instructions file of the
	// main session (intent 0047 T14): AGENTS.md, created by the build.
	if len(files) != len(list)+1 {
		t.Errorf("%d rendered files for %d agents and the main-session block", len(files), len(list))
	}
	block, ok := files["AGENTS.md"]
	if !ok {
		t.Fatal("no AGENTS.md rendered for the Codex main session")
	}
	for _, want := range []string{
		"<!-- GABO_ASSISTANT_START -->\n",
		"Scope: this block applies only to the owner's interactive main session.",
		"Session engine: loaded by Codex, this session's engine is `codex`; loaded by Pi, it is `pi`.",
		"read and follow .gabo/agents/gabo-assistant.md.",
		"<!-- GABO_ASSISTANT_END -->\n",
	} {
		if !strings.Contains(block, want) {
			t.Errorf("AGENTS.md block misses %q:\n%s", want, block)
		}
	}
	if len(block) > 2048 || strings.Count(block, "GABO_ASSISTANT_START") != 1 {
		t.Errorf("AGENTS.md block = %d bytes, markers %d", len(block), strings.Count(block, "GABO_ASSISTANT_START"))
	}
	// The skill and CLAUDE.md links (intent 0047 T13) have their own lock
	// rows; this test counts the agent and main-session rows only.
	linked := map[string]bool{}
	for _, f := range set.Files {
		if f.Link != "" {
			linked[f.Path] = true
		}
	}
	var rows []agentslock.Row
	for _, r := range set.Rows() {
		if !linked[r.Path] {
			rows = append(rows, r)
		}
	}
	if len(rows) != len(list)+1 {
		t.Errorf("%d lock rows, want %d", len(rows), len(list)+1)
	} else if i := slices.IndexFunc(rows, func(r agentslock.Row) bool { return r.Path == "AGENTS.md" }); i < 0 {
		t.Error("no lock row for AGENTS.md")
	} else if r := rows[i]; r.Agent != "gabo-assistant" || r.Engine != "codex" || r.SHA256 != agentslock.Hash([]byte(block)) {
		t.Errorf("AGENTS.md lock row = %+v", r)
	}
	for _, a := range list {
		file := files[".codex/agents/"+a.ID+".toml"]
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
	plain, _ := compute(t, catalogProject(t, "codex", "", ""), Codex{})
	for name, models := range map[string]string{
		"tier":            "models: {agents: {gabo-worker-coder: fast}, tiers: {codex: {fast: gpt-x}}}\n",
		"deprecated role": "models: {codex: {coder: gpt-x}}\n",
	} {
		tree := catalogProject(t, "codex", models, probeResults("codex", "fail", "pass"))
		in, err := agentsbuild.Load(tree, nil, "")
		if err != nil {
			t.Fatal(err)
		}
		if got := in.Team.ResolveAgent("gabo-worker-coder", "codex").Model; got != "gpt-x" {
			t.Fatalf("%s: the project resolves %q, so the test proves nothing", name, got)
		}
		if files, _ := compute(t, tree, Codex{}); !maps.Equal(files, plain) {
			t.Errorf("%s: a file changed", name)
		}
	}
}

func TestCodexFailedCanaryInlinesThePrompt(t *testing.T) {
	t.Parallel()
	tree := catalogProject(t, "codex", "", probeResults("codex", "pass", "fail"))
	files, _ := compute(t, tree, Codex{})
	pointers, _ := compute(t, catalogProject(t, "codex", "", ""), Codex{})
	for _, a := range codexAgents(t) {
		got := parseCodex(t, files[".codex/agents/"+a.ID+".toml"])
		pointer, _ := parseCodex(t, pointers[".codex/agents/"+a.ID+".toml"])["developer_instructions"].(string)
		want := identityOf(pointer) + agentsbuild.InlineBody(string(tree[agentspec.PromptsDir+"/"+a.Prompt()].Data), "codex")
		if got["developer_instructions"] != want {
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

// The instructions-file order of the main-session block is the
// metadata.main_session.files order of gabo-runtime-codex (embedded
// catalog, SKILL.md frontmatter), mirrored exactly.
func TestCodexMainSessionFilesMirrorTheRuntimeSkill(t *testing.T) {
	t.Parallel()
	b, err := fs.ReadFile(skills.Catalog(), "gabo-runtime-codex/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	head, _, _ := strings.Cut(strings.TrimPrefix(string(b), "---\n"), "\n---\n")
	var fm struct {
		Metadata struct {
			MainSession struct {
				Kind  string   `yaml:"kind"`
				Files []string `yaml:"files"`
			} `yaml:"main_session"`
		} `yaml:"metadata"`
	}
	if err := yaml.Unmarshal([]byte(head), &fm); err != nil {
		t.Fatal(err)
	}
	if fm.Metadata.MainSession.Kind != "block" {
		t.Fatalf("runtime skill kind = %q", fm.Metadata.MainSession.Kind)
	}
	if got := (Codex{}).Engine().MainSessionFiles; !slices.Equal(got, fm.Metadata.MainSession.Files) {
		t.Fatalf("MainSessionFiles = %v, want runtime skill order %v", got, fm.Metadata.MainSession.Files)
	}
}

func TestCodexTableCoversTheCapabilityVocabulary(t *testing.T) {
	t.Parallel()
	got := slices.Sorted(slices.Values(codexUnrestricted))
	if want := slices.Sorted(slices.Values(agentspec.Capabilities)); !slices.Equal(got, want) {
		t.Fatalf("table = %v, want %v", got, want)
	}
}
