package adapters

import (
	"flag"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"gopkg.in/yaml.v3"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agents"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/catalog"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
)

var updateOpenCode = flag.Bool("update-opencode", false, "rewrite testdata/opencode")

// buildOpenCode renders the embedded catalog and prompts for OpenCode. models
// is appended to gabo.yaml; launch and canary are the recorded probe checks
// (c) and (d), and an empty launch means no probe.
func buildOpenCode(t *testing.T, models, launch, canary string) (map[string]string, agentsbuild.Set) {
	t.Helper()
	tree := fstest.MapFS{}
	put := func(name string, data []byte) { tree[name] = &fstest.MapFile{Data: data, Mode: 0o644} }
	catalogFiles, err := skills.Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range catalogFiles {
		put(path.Join(".gabo/skills", f.Path), f.Data)
	}
	prompts, err := agents.Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range prompts {
		put(path.Join(agentspec.PromptsDir, f.Path), f.Data)
	}
	conf := "runtimes:\n  coder: opencode\n  reviewer: session\n  assistant: opencode\n" +
		"repo:\n  name: acme/app\n  integration_branch: dev\n" +
		"review:\n  checks: [\"true\"]\n  human_only_paths: [gabo.yaml]\ncoder:\n  login: bot\nparallelism: 1\nslots:\n"
	for _, slot := range []string{"tasks", "repository_host", "memory", "methodology"} {
		conf += "  " + slot + ":\n    adapter: .gabo/skills/" + slot + "/SKILL.md\n"
	}
	put("gabo.yaml", []byte(conf+models))
	if launch != "" {
		put(".gabo/engines.probe.json", []byte(`{"engines":{"opencode":{"version":"1","checks":{"symlinked_agent":"pass",`+
			`"no_model_inherits":"pass","launch_model_channel":"`+launch+`","pointer_canary":"`+canary+`"}}}}`))
	}
	in, err := agentsbuild.Load(tree, []agentsbuild.Renderer{OpenCode{}}, "0.23.0")
	if err != nil {
		t.Fatal(err)
	}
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

type openCodeFile struct {
	keys        []string
	Description string
	Mode        string
	Model       string
	Permissions []struct{ Action, Resource, Effect string }
	body        string
}

// denied returns the rules as "action resource", and fails on any other effect.
func (f openCodeFile) denied(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, r := range f.Permissions {
		if r.Effect != "deny" {
			t.Errorf("rule %v is not a deny", r)
		}
		out = append(out, r.Action+" "+r.Resource)
	}
	return out
}

func parseOpenCode(t *testing.T, file string) openCodeFile {
	t.Helper()
	rest, opened := strings.CutPrefix(file, "---\n")
	head, body, closed := strings.Cut(rest, "\n---\n")
	if !opened || !closed {
		t.Fatalf("no frontmatter in\n%s", file)
	}
	var keys map[string]any
	out := openCodeFile{body: body}
	if err := yaml.Unmarshal([]byte(head), &keys); err != nil {
		t.Fatalf("frontmatter: %v\n%s", err, head)
	}
	if err := yaml.Unmarshal([]byte(head), &out); err != nil {
		t.Fatalf("frontmatter: %v\n%s", err, head)
	}
	for k := range keys {
		out.keys = append(out.keys, k)
	}
	slices.Sort(out.keys)
	return out
}

func renderOpenCode(t *testing.T, a agentsbuild.Agent) (openCodeFile, []string) {
	t.Helper()
	data, notes, err := OpenCode{}.Render(a)
	if err != nil {
		t.Fatal(err)
	}
	return parseOpenCode(t, string(data)), notes
}

func TestOpenCodeGoldenFiles(t *testing.T) {
	t.Parallel()
	files, set := buildOpenCode(t, "", "", "")
	dir := filepath.Join("testdata", "opencode")
	for name, got := range files {
		golden := filepath.Join(dir, path.Base(name))
		if *updateOpenCode {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if want := readFile(t, golden); got != want {
			t.Errorf("%s differs:\n--- got\n%s\n--- want\n%s", name, got, want)
		}
		f := parseOpenCode(t, got)
		if want := []string{"description", "mode", "permissions"}; !slices.Equal(f.keys, want) {
			t.Errorf("%s: keys = %v, want %v", name, f.keys, want)
		}
		mode := "subagent"
		if path.Base(name) == "gabo-assistant.md" {
			mode = "primary"
		}
		if f.Mode != mode {
			t.Errorf("%s: mode = %s, want %s", name, f.Mode, mode)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != len(files) {
		t.Errorf("%d golden files for %d rendered files, %v", len(entries), len(files), err)
	}
	want := []string{"opencode cannot restrict git", "opencode cannot restrict tracker", "opencode cannot restrict repository-host"}
	if !slices.Equal(set.Notes, want) {
		t.Errorf("notes = %q, want %q", set.Notes, want)
	}
}

const openCodeTiers = "models:\n  agents: {gabo-worker-coder: fast, gabo-pm: deep, gabo-assistant: fast}\n" +
	"  tiers:\n    opencode: {fast: \"acme/small#high\", deep: big}\n"

// The launch carries the model unless the probe recorded that it cannot (S8).
func TestOpenCodeInheritsTheModelUnlessTheLaunchChannelFailed(t *testing.T) {
	t.Parallel()
	plain, _ := buildOpenCode(t, "", "", "")
	for _, launch := range []string{"", "pass", "not run: por conectar"} {
		files, _ := buildOpenCode(t, openCodeTiers, launch, "pass")
		for name, data := range files {
			if data != plain[name] {
				t.Errorf("check (c) %q: %s changed with the tiers:\n%s", launch, name, data)
			}
		}
	}
}

func TestOpenCodeWritesTheTeamModelWhenTheLaunchChannelFailed(t *testing.T) {
	t.Parallel()
	files, set := buildOpenCode(t, openCodeTiers, "fail", "pass")
	for name, data := range files {
		want := ""
		if id := path.Base(name); id == "gabo-worker-coder.md" || id == "gabo-assistant.md" {
			want = "acme/small#high"
		}
		f := parseOpenCode(t, data)
		if f.Model != want || slices.Contains(f.keys, "model") != (want != "") {
			t.Errorf("%s: model = %q, want %q", name, f.Model, want)
		}
	}
	// OpenCode drops an agent whose model has no provider, so it is reported
	// and left out.
	if want := "opencode model big names no provider; not written"; !slices.Contains(set.Notes, want) {
		t.Errorf("notes = %q, want %q", set.Notes, want)
	}
	const coder = ".opencode/agents/gabo-worker-coder.md"
	i := slices.IndexFunc(set.Rows(), func(r agentslock.Row) bool { return r.Path == coder })
	if i < 0 {
		t.Fatalf("no lock row for %s", coder)
	}
	if r := set.Rows()[i]; r.Agent != "gabo-worker-coder" || r.Engine != "opencode" || r.SHA256 != agentslock.Hash([]byte(files[coder])) {
		t.Errorf("lock row = %+v does not record the file with its model", r)
	}
}

func TestOpenCodeFailedCanaryKeepsTheHeaderAndInlinesThePrompt(t *testing.T) {
	t.Parallel()
	pointer, _ := buildOpenCode(t, "", "", "")
	inline, _ := buildOpenCode(t, "", "pass", "fail")
	prompts, err := agents.Files()
	if err != nil {
		t.Fatal(err)
	}
	const file = "gabo-worker-coder.md"
	i := slices.IndexFunc(prompts, func(f catalog.File) bool { return f.Path == file })
	head, _, _ := strings.Cut(pointer[".opencode/agents/"+file], "\n---\n")
	want := head + "\n---\n" + agentsbuild.InlineBody(string(prompts[i].Data), "opencode")
	if got := inline[".opencode/agents/"+file]; got != want {
		t.Fatalf("inline file =\n%s\nwant\n%s", got, want)
	}
}

func TestOpenCodeTableCoversTheCapabilityVocabulary(t *testing.T) {
	t.Parallel()
	var got []string
	for _, row := range openCodeActions {
		got = append(got, row.capability)
	}
	slices.Sort(got)
	if want := slices.Sorted(slices.Values(agentspec.Capabilities)); !slices.Equal(got, want) {
		t.Fatalf("table = %v, want %v", got, want)
	}
}

func TestOpenCodeDeniesWhatAnAgentLacks(t *testing.T) {
	t.Parallel()
	const reviewer = "skill gabo-reviewer"
	for name, tc := range map[string]struct {
		agent agentsbuild.Agent
		rules []string
		notes []string
	}{
		"every capability": {agentsbuild.Agent{Tools: agentspec.Capabilities}, []string{reviewer}, nil},
		"no spawn": {agentsbuild.Agent{Tools: agentspec.Capabilities[:len(agentspec.Capabilities)-1]},
			[]string{"subagent *", reviewer}, nil},
		"read only": {agentsbuild.Agent{Tools: []string{"read"}},
			[]string{"grep *", "glob *", "edit *", "shell *", "engram_* *", "webfetch *", "websearch *", "skill *", "subagent *", reviewer}, nil},
		"tracker reaches the shell": {agentsbuild.Agent{Tools: []string{"read", "search", "edit", "tracker", "memory", "web", "skills", "spawn"}},
			[]string{reviewer}, []string{"opencode cannot restrict shell", "opencode cannot restrict git", "opencode cannot restrict repository-host"}},
		"main session": {agentsbuild.Agent{Main: true}, []string{reviewer}, nil},
	} {
		f, notes := renderOpenCode(t, tc.agent)
		if got := f.denied(t); !slices.Equal(got, tc.rules) || !slices.Equal(notes, tc.notes) {
			t.Errorf("%s: rules = %q, notes = %q; want %q, %q", name, got, notes, tc.rules, tc.notes)
		}
	}
}

func TestOpenCodeHeaderQuotesTheRole(t *testing.T) {
	t.Parallel()
	for _, role := range []string{"The owner's agent: one task", `"quoted" # not a comment`, "- [x] {y}", strings.Repeat("long role ", 30) + "end"} {
		if f, _ := renderOpenCode(t, agentsbuild.Agent{ID: "a", Role: role, Body: "body\n"}); f.Description != role || f.body != "body\n" {
			t.Errorf("role %q reads back as %q, body %q", role, f.Description, f.body)
		}
	}
}
