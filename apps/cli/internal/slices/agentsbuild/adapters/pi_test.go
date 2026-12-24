package adapters

import (
	"encoding/json"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"gopkg.in/yaml.v3"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
)

// piParts splits a rendered file into its parsed header and its body.
func piParts(t *testing.T, file string) (header map[string]any, body string) {
	t.Helper()
	head, body, ok := strings.Cut(strings.TrimPrefix(file, "---\n"), "\n---\n")
	if !ok || !strings.HasPrefix(file, "---\n") {
		t.Fatalf("no frontmatter in\n%s", file)
	}
	if err := yaml.Unmarshal([]byte(head), &header); err != nil {
		t.Fatalf("frontmatter: %v\n%s", err, head)
	}
	return header, body
}

// renderPi renders one agent and returns its tools line and notes.
func renderPi(t *testing.T, a agentsbuild.Agent) (tools []string, notes []string) {
	t.Helper()
	data, notes, err := Pi{}.Render(a)
	if err != nil {
		t.Fatal(err)
	}
	header, _ := piParts(t, string(data))
	for _, tool := range header["tools"].([]any) {
		tools = append(tools, tool.(string))
	}
	return tools, notes
}

func TestPiGoldenFiles(t *testing.T) {
	t.Parallel()
	files, set := compute(t, catalogProject(t, "pi", "", ""), Pi{})
	goldenFiles(t, "pi", files)
	want := []string{
		"pi cannot restrict git", "pi cannot restrict tracker",
		"pi cannot restrict repository-host", "pi cannot restrict skills",
	}
	if !slices.Equal(set.Notes, want) {
		t.Errorf("notes = %q, want %q", set.Notes, want)
	}
	// The shared main-session block (intent 0047 T14): pulled in by the
	// core step, identical to the Codex render of the embedded spec.
	block, ok := files["AGENTS.md"]
	if !ok {
		t.Fatal("no AGENTS.md rendered for the Pi main session")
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
	if i := slices.IndexFunc(set.Rows(), func(r agentslock.Row) bool { return r.Path == "AGENTS.md" }); i < 0 {
		t.Error("no lock row for AGENTS.md")
	} else if r := set.Rows()[i]; r.Agent != "gabo-assistant" || r.Engine != "pi" || r.SHA256 != agentslock.Hash([]byte(block)) {
		t.Errorf("AGENTS.md lock row = %+v", r)
	}
	for name, file := range files {
		if name == piSubagentsPath || name == "AGENTS.md" {
			continue
		}
		header, _ := piParts(t, file)
		for key := range header {
			if !slices.Contains([]string{"name", "description", "tools"}, key) {
				t.Errorf("%s: key %s is not in the minimal header", name, key)
			}
		}
		if _, ok := header["model"]; ok {
			t.Errorf("%s: carries a model key", name)
		}
	}
}

// The instructions-file order of the main-session block is the
// metadata.main_session.files order of gabo-runtime-pi (embedded catalog,
// SKILL.md frontmatter), mirrored exactly (intent 0047 T14).
func TestPiMainSessionFilesMirrorTheRuntimeSkill(t *testing.T) {
	t.Parallel()
	b, err := fs.ReadFile(skills.Catalog(), "gabo-runtime-pi/SKILL.md")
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
	if got := (Pi{}).Engine().MainSessionFiles; !slices.Equal(got, fm.Metadata.MainSession.Files) {
		t.Fatalf("MainSessionFiles = %v, want runtime skill order %v", got, fm.Metadata.MainSession.Files)
	}
}

// Pi takes its model from subagents.json, never from the agent file (S6,
// S9): a tier changes only subagents.json, however it is set.
func TestPiNeverWritesTheModelIntoAnAgentFile(t *testing.T) {
	t.Parallel()
	plain, _ := compute(t, catalogProject(t, "pi", "", ""), Pi{})
	for name, models := range map[string]string{
		"tiers":           "models:\n  agents:\n    gabo-worker-coder: fast\n    gabo-pm: deep\n  tiers:\n    pi:\n      fast: pi-fast\n      deep: pi-deep\n",
		"deprecated role": "models:\n  pi:\n    coder: old-coder\n    default: old-default\n",
	} {
		files, _ := compute(t, catalogProject(t, "pi", models, probeResults("pi", "fail", "pass")), Pi{})
		for file, data := range files {
			if file == piSubagentsPath {
				continue
			}
			if data != plain[file] {
				t.Errorf("%s: %s changed with %s:\n%s", name, file, models, data)
			}
		}
	}
}

func TestPiFailedCanaryKeepsTheHeaderAndInlinesThePrompt(t *testing.T) {
	t.Parallel()
	tree := catalogProject(t, "pi", "", "")
	pointer, _ := compute(t, tree, Pi{})
	inline, _ := compute(t, catalogProject(t, "pi", "", probeResults("pi", "pass", "fail")), Pi{})
	const file = ".pi/agents/gabo-worker-coder.md"
	head, _, _ := strings.Cut(pointer[file], "\n---\n")
	want := head + "\n---\n" + identityOf(pointer[file]) + agentsbuild.InlineBody(string(tree[agentspec.PromptsDir+"/gabo-worker-coder.md"].Data), "pi")
	if inline[file] != want {
		t.Fatalf("inline file =\n%s\nwant\n%s", inline[file], want)
	}
}

func TestPiTableCoversTheCapabilityVocabulary(t *testing.T) {
	t.Parallel()
	var got []string
	for _, c := range piTools {
		got = append(got, c.capability)
	}
	slices.Sort(got)
	if want := slices.Sorted(slices.Values(agentspec.Capabilities)); !slices.Equal(got, want) {
		t.Fatalf("table = %v, want %v", got, want)
	}
}

func TestPiToolsFollowTheCapabilities(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		capabilities []string
		tools        []string
		notes        []string
	}{
		"each capability": {[]string{"spawn", "skills", "web", "memory", "shell", "edit", "search", "read", "git", "tracker", "repository-host"},
			[]string{"read", "grep", "find", "ls", "edit", "write", "bash", "mem_search", "mem_save", "mem_update", "mem_get_observation", "web_search", "fetch_content"},
			[]string{"pi cannot grant spawn to a subagent"}},
		"no spawn": {[]string{"read"}, []string{"read"}, []string{"pi cannot restrict skills"}},
		"coder with spawn": {[]string{"read", "search", "edit", "shell", "git", "tracker", "repository-host", "skills", "spawn"},
			[]string{"read", "grep", "find", "ls", "edit", "write", "bash"},
			[]string{"pi cannot grant spawn to a subagent"}},
		"shell reaches git": {[]string{"shell"}, []string{"bash"},
			[]string{"pi cannot restrict git", "pi cannot restrict tracker", "pi cannot restrict repository-host"}},
		"git reaches the shell": {[]string{"git", "tracker", "repository-host"}, []string{"bash"},
			[]string{"pi cannot restrict shell"}},
		"skills grants read": {[]string{"skills"}, []string{"read"}, []string{"pi cannot restrict read"}},
	} {
		tools, notes := renderPi(t, agentsbuild.Agent{ID: "a", Role: "r", Tools: tc.capabilities})
		if !slices.Equal(tools, tc.tools) || !slices.Equal(notes, tc.notes) {
			t.Errorf("%s: tools = %v, notes = %q; want %v, %q", name, tools, notes, tc.tools, tc.notes)
		}
	}
}

// A file without a tools key gives the agent every tool, so only the main
// session may lack it.
func TestPiNeverWidensAnAgentsTools(t *testing.T) {
	t.Parallel()
	data, notes, err := (Pi{}).Render(agentsbuild.Agent{ID: "a", Role: "r", Main: true, Body: "body\n"})
	if err != nil {
		t.Fatal(err)
	}
	if header, _ := piParts(t, string(data)); header["tools"] != nil || notes != nil {
		t.Errorf("main session: tools = %v, notes = %q", header["tools"], notes)
	}
	for name, a := range map[string]agentsbuild.Agent{
		"no capability":      {ID: "a", Role: "r"},
		"unknown capability": {ID: "a", Role: "r", Tools: []string{"read", "fly"}},
		// spawn maps to no Pi tool: alone it would omit the tools key
		// and Pi would grant every tool.
		"spawn only": {ID: "a", Role: "r", Tools: []string{"spawn"}},
	} {
		if _, _, err := (Pi{}).Render(a); err == nil {
			t.Errorf("%s: rendered without an error", name)
		}
	}
}

// piFixture is a subagents.json with user content whose exact bytes the
// merge must keep: the foo entry and the user_key value keep their spaces.
const piFixture = `{
  "model_profiles": {
    "foo": {"model":  "user/model",  "extra": [1,  2]},
    "gabo-coder": {"model": "old-alias"},
    "gabo-pm": {
      "model": "old"
    },
    "gabo-worker-coder": {"model": "old-coder"}
  },
  "user_key": {"keep":  true}
}
`

const piFixtureKept = `{
  "model_profiles": {
    "foo": {"model":  "user/model",  "extra": [1,  2]}
  },
  "user_key": {"keep":  true}
}
`

func piCompute(t *testing.T, models, current string) (map[string]string, agentsbuild.Set) {
	t.Helper()
	tree := catalogProject(t, "pi", models, "")
	if current != "" {
		tree[piSubagentsPath] = &fstest.MapFile{Data: []byte(current), Mode: 0o644}
		tree[agentslock.Path] = &fstest.MapFile{Data: piGaboLock(t, current), Mode: 0o644}
	}
	return compute(t, tree, Pi{})
}

// piGaboLock is the lock of a build that wrote the gabo entries of current:
// one row per entry whose id starts with gabo-, hashing the entry's bytes. The
// other entries are the user's and have no row (intent 0047 S9, owner L8).
func piGaboLock(t *testing.T, current string) []byte {
	t.Helper()
	var top struct {
		ModelProfiles map[string]json.RawMessage `json:"model_profiles"`
	}
	if err := json.Unmarshal([]byte(current), &top); err != nil {
		t.Fatal(err)
	}
	var rows []agentslock.Row
	for id, raw := range top.ModelProfiles {
		if !strings.HasPrefix(id, "gabo-") {
			continue
		}
		rows = append(rows, agentslock.Row{Path: piSubagentsPath, Engine: "pi", Agent: id,
			GaboVersion: "0.23.0", RecipeHash: agentslock.Hash([]byte("recipe")), SHA256: agentslock.Hash(raw)})
	}
	data, err := agentslock.Encode(rows)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func piModelProfiles(t *testing.T, files map[string]string) string {
	t.Helper()
	return files[piSubagentsPath]
}

// S9: with every agent at session the gabo entries go (the alias included),
// the user key and every non-gabo entry keep their bytes, and the file is
// still written.
func TestPiSubagentsSessionLosesTheGaboEntries(t *testing.T) {
	t.Parallel()
	files, set := piCompute(t, "", piFixture)
	if got := piModelProfiles(t, files); got != piFixtureKept {
		t.Errorf("subagents.json =\n%s\nwant\n%s", got, piFixtureKept)
	}
	for _, r := range set.Rows() {
		if r.Path == piSubagentsPath {
			t.Errorf("lock row for a session entry: %+v", r)
		}
	}
}

// S9: a modeled agent gains an entry, a session agent loses his, the alias
// follows its target unless models.agents.gabo-coder is set, and each gabo
// entry has one lock row hashing its bytes in the file.
func TestPiSubagentsGainsAndLosesEntries(t *testing.T) {
	t.Parallel()
	const tiers = "  tiers:\n    pi:\n      fast: pi-fast\n"
	cases := map[string]struct {
		models string
		want   string
		rows   []string
	}{
		"modeled agents gain, explicit session alias loses": {
			models: "models:\n  agents:\n    gabo-pm: fast\n    gabo-worker-coder: fast\n    gabo-coder: session\n" + tiers,
			want: `{
  "model_profiles": {
    "foo": {"model":  "user/model",  "extra": [1,  2]},
    "gabo-pm": {
      "model": "pi-fast"
    },
    "gabo-worker-coder": {
      "model": "pi-fast"
    }
  },
  "user_key": {"keep":  true}
}
`,
			rows: []string{"gabo-pm", "gabo-worker-coder"},
		},
		"alias follows its target tier": {
			models: "models:\n  agents:\n    gabo-worker-coder: fast\n" + tiers,
			want: `{
  "model_profiles": {
    "foo": {"model":  "user/model",  "extra": [1,  2]},
    "gabo-coder": {
      "model": "pi-fast"
    },
    "gabo-worker-coder": {
      "model": "pi-fast"
    }
  },
  "user_key": {"keep":  true}
}
`,
			rows: []string{"gabo-worker-coder", "gabo-coder"},
		},
		"alias own tier wins over its target": {
			models: "models:\n  agents:\n    gabo-worker-coder: fast\n    gabo-coder: deep\n  tiers:\n    pi:\n      fast: pi-fast\n      deep: pi-deep\n",
			want: `{
  "model_profiles": {
    "foo": {"model":  "user/model",  "extra": [1,  2]},
    "gabo-coder": {
      "model": "pi-deep"
    },
    "gabo-worker-coder": {
      "model": "pi-fast"
    }
  },
  "user_key": {"keep":  true}
}
`,
			rows: []string{"gabo-worker-coder", "gabo-coder"},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			files, set := piCompute(t, tc.models, piFixture)
			if got := piModelProfiles(t, files); got != tc.want {
				t.Fatalf("subagents.json =\n%s\nwant\n%s", got, tc.want)
			}
			var rows []string
			for _, r := range set.Rows() {
				if r.Path != piSubagentsPath {
					continue
				}
				rows = append(rows, r.Agent)
				if r.Engine != "pi" || r.BodyMode != "" || r.GaboVersion != "0.23.0" {
					t.Errorf("lock row = %+v", r)
				}
				if want := agentslock.Hash(piEntryBytes(tc.want, r.Agent)); r.SHA256 != want {
					t.Errorf("lock row of %s hashes %s, want the entry bytes hashing %s", r.Agent, r.SHA256, want)
				}
			}
			if !slices.Equal(rows, tc.rows) {
				t.Errorf("lock rows = %v, want %v", rows, tc.rows)
			}
			// A second build over the written file gives the same bytes.
			again, _ := piCompute(t, tc.models, tc.want)
			if got := piModelProfiles(t, again); got != tc.want {
				t.Errorf("second build =\n%s\nwant\n%s", got, tc.want)
			}
		})
	}
}

// piEntryBytes returns the exact bytes of one entry value in a rendered
// subagents.json: the lock hashes them as written.
func piEntryBytes(file, id string) []byte {
	// The tests above pin the whole file; the entry sits between its key
	// line and the closing brace of the value.
	start := strings.Index(file, "\n    \""+id+"\": ")
	if start < 0 {
		return nil
	}
	start += len("\n    \"" + id + "\": ")
	end := strings.Index(file[start:], "\n    }")
	if end < 0 {
		return nil
	}
	return []byte(file[start : start+end+len("\n    }")])
}

func TestPiSubagentsWithoutACurrentFile(t *testing.T) {
	t.Parallel()
	files, _ := piCompute(t, "", "")
	if got := piModelProfiles(t, files); got != "{}\n" {
		t.Errorf("subagents.json without gabo entries = %q, want %q", got, "{}\n")
	}
	files, _ = piCompute(t, "models:\n  agents: {gabo-pm: fast}\n  tiers: {pi: {fast: pi-fast}}\n", "")
	want := `{
  "model_profiles": {
    "gabo-pm": {
      "model": "pi-fast"
    }
  }
}
`
	if got := piModelProfiles(t, files); got != want {
		t.Errorf("subagents.json =\n%s\nwant\n%s", got, want)
	}
}

// A current file gabo cannot merge stops the build instead of rewriting it.
func TestPiSubagentsRejectsWhatItCannotMerge(t *testing.T) {
	t.Parallel()
	agent := agentsbuild.Agent{ID: "gabo-pm", Model: config.TierResolution{Model: config.TierSession, Tier: config.TierSession}}
	for name, node := range map[string]agentsbuild.Node{
		"invalid JSON":           {Data: []byte("nope")},
		"top level not object":   {Data: []byte("[]\n")},
		"profiles not object":    {Data: []byte("{\"model_profiles\": []}\n")},
		"a symlink to elsewhere": {Link: "elsewhere.json"},
	} {
		if _, _, err := (Pi{}).RenderShared([]agentsbuild.Agent{agent}, map[string]agentsbuild.Node{piSubagentsPath: node}, nil); err == nil {
			t.Errorf("%s: merged without an error", name)
		}
	}
	// An empty file is an empty object.
	files, notes, err := (Pi{}).RenderShared([]agentsbuild.Agent{agent}, map[string]agentsbuild.Node{piSubagentsPath: {Data: []byte(" \n")}}, nil)
	if err != nil || notes != nil || len(files) != 1 || string(files[0].Data) != "{}\n" {
		t.Errorf("empty file: files = %+v, notes = %q, err = %v", files, notes, err)
	}
}

// piComputeLock builds with the lock of lock (nil for none) over the current
// subagents.json, so a test chooses which entries the lock vouches for.
func piComputeLock(t *testing.T, models, current string, lock []byte) (map[string]string, agentsbuild.Set) {
	t.Helper()
	tree := catalogProject(t, "pi", models, "")
	tree[piSubagentsPath] = &fstest.MapFile{Data: []byte(current), Mode: 0o644}
	if lock != nil {
		tree[agentslock.Path] = &fstest.MapFile{Data: lock, Mode: 0o644}
	}
	return compute(t, tree, Pi{})
}

// Intent 0047 S9, owner answer L8: an entry that the lock does not vouch for is
// local. The team model never replaces it, a session agent never loses it, and
// the team model only fills an agent with no entry.
func TestPiSubagentsLocalEntriesAreKept(t *testing.T) {
	t.Parallel()
	const local = `{
  "model_profiles": {
    "gabo-pm": {"model": "my/local"},
    "gabo-worker-coder": {"model": "my/coder"}
  }
}
`
	const teamFast = "models:\n  agents:\n    gabo-pm: fast\n    gabo-worker-coder: fast\n    gabo-coder: fast\n  tiers:\n    pi:\n      fast: pi-fast\n"
	const teamSession = "models:\n  agents:\n    gabo-pm: session\n    gabo-worker-coder: session\n"
	const filled = `{
  "model_profiles": {
    "gabo-coder": {
      "model": "pi-fast"
    },
    "gabo-pm": {"model": "my/local"},
    "gabo-worker-coder": {"model": "my/coder"}
  }
}
`
	for name, models := range map[string]string{"team model": teamFast, "session": teamSession, "no config": ""} {
		files, set := piComputeLock(t, models, local, nil)
		want := local
		if models == teamFast {
			// Only the agent with no entry takes the team model.
			want = filled
		}
		if got := piModelProfiles(t, files); got != want {
			t.Errorf("%s: subagents.json =\n%s\nwant\n%s", name, got, want)
		}
		for _, r := range set.Rows() {
			if r.Path == piSubagentsPath && r.Agent != "gabo-coder" {
				t.Errorf("%s: lock row for a local entry: %+v", name, r)
			}
		}
	}
}

// Intent 0047 S9, owner answer L8: a gabo entry the user changed by hand no
// longer holds the bytes the lock vouches for, so it is local and kept.
func TestPiSubagentsEditedGaboEntryIsLocal(t *testing.T) {
	t.Parallel()
	const written = "{\n  \"model_profiles\": {\n    \"gabo-pm\": {\"model\": \"pi-fast\"}\n  }\n}\n"
	const edited = "{\n  \"model_profiles\": {\n    \"gabo-pm\": {\"model\": \"my/local\"}\n  }\n}\n"
	const teamSession = "models:\n  agents:\n    gabo-pm: session\n"
	files, _ := piComputeLock(t, teamSession, edited, piGaboLock(t, written))
	if got := piModelProfiles(t, files); got != edited {
		t.Errorf("subagents.json =\n%s\nwant the local value kept:\n%s", got, edited)
	}
}

// Intent 0047 S9: a pre-lock subagents.json with gabo entries and no lock is
// all local: nothing is vouched for, so nothing is changed or removed.
func TestPiSubagentsPreLockEntriesAreKept(t *testing.T) {
	t.Parallel()
	files, set := piComputeLock(t, "", piFixture, nil)
	if got := piModelProfiles(t, files); got != piFixture {
		t.Errorf("pre-lock subagents.json changed:\n%s", got)
	}
	for _, r := range set.Rows() {
		if r.Path == piSubagentsPath {
			t.Errorf("lock row for a kept entry: %+v", r)
		}
	}
}

// A rewrite of an agent file keeps its local frontmatter lines and the lock
// hashes the rendered bytes without them (intent 0047 S9).
func TestPiAgentFileLocalLinesSurviveTheMigration(t *testing.T) {
	t.Parallel()
	tree := catalogProject(t, "pi", "", "")
	const file = ".pi/agents/gabo-pm.md"
	plain, _ := compute(t, tree, Pi{})
	local := strings.Replace(plain[file], "\n---\n", "\nmodel: my/local\nthinking: high\n---\n", 1)
	if local == plain[file] {
		t.Fatalf("no frontmatter to edit in\n%s", plain[file])
	}
	canon, locals := agentslock.Canonical("pi", []byte(local))
	if string(canon) != plain[file] || string(locals) != "model: my/local\nthinking: high\n" {
		t.Fatalf("Canonical = %q, %q", canon, locals)
	}
	if got := string(agentslock.RestoreLocal(canon, locals)); got != local {
		t.Fatalf("RestoreLocal =\n%s\nwant\n%s", got, local)
	}
}
