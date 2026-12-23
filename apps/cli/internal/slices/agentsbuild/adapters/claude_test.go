package adapters

import (
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
)

// claudeParts splits a rendered file into its parsed header and its body.
func claudeParts(t *testing.T, file string) (header map[string]any, body string) {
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

// renderClaude renders one agent and returns its tools line and notes.
func renderClaude(t *testing.T, a agentsbuild.Agent) (tools any, notes []string) {
	t.Helper()
	data, notes, err := Claude{}.Render(a)
	if err != nil {
		t.Fatal(err)
	}
	header, _ := claudeParts(t, string(data))
	return header["tools"], notes
}

func TestClaudeGoldenFiles(t *testing.T) {
	t.Parallel()
	files, set := compute(t, catalogProject(t, "claude", "", ""), Claude{})
	goldenFiles(t, "claude", files)
	want := []string{"claude cannot restrict git", "claude cannot restrict tracker", "claude cannot restrict repository-host"}
	if !slices.Equal(set.Notes, want) {
		t.Errorf("notes = %q, want %q", set.Notes, want)
	}
	for name, file := range files {
		header, _ := claudeParts(t, file)
		for key := range header {
			if !slices.Contains([]string{"name", "description", "model", "tools", "skills"}, key) {
				t.Errorf("%s: key %s is not in the minimal header", name, key)
			}
		}
	}
}

// Claude launches take the model, so no tier, deprecated role key or probe
// result reaches a file (S6, S8).
func TestClaudeAlwaysInheritsTheModel(t *testing.T) {
	t.Parallel()
	plain, _ := compute(t, catalogProject(t, "claude", "", ""), Claude{})
	for name, models := range map[string]string{
		"tier":            "models:\n  agents:\n    gabo-worker-coder: fast\n    gabo-assistant: fast\n  tiers:\n    claude:\n      fast: haiku\n",
		"deprecated role": "models:\n  claude:\n    coder: haiku\n    default: sonnet\n",
	} {
		files, _ := compute(t, catalogProject(t, "claude", models, probeResults("claude", "fail", "pass")), Claude{})
		if len(files) != len(plain) {
			t.Fatalf("%s: %d files, want %d", name, len(files), len(plain))
		}
		for file, data := range files {
			if data != plain[file] || !strings.Contains(data, "\nmodel: inherit\n") {
				t.Errorf("%s: %s carries a model:\n%s", name, file, data)
			}
		}
	}
}

func TestClaudeFailedCanaryKeepsTheHeaderAndInlinesThePrompt(t *testing.T) {
	t.Parallel()
	tree := catalogProject(t, "claude", "", "")
	pointer, _ := compute(t, tree, Claude{})
	inline, _ := compute(t, catalogProject(t, "claude", "", probeResults("claude", "pass", "fail")), Claude{})
	const file = ".claude/agents/gabo-worker-coder.md"
	head, _, _ := strings.Cut(pointer[file], "\n---\n")
	want := head + "\n---\n" + identityOf(pointer[file]) + agentsbuild.InlineBody(string(tree[agentspec.PromptsDir+"/gabo-worker-coder.md"].Data), "claude")
	if inline[file] != want {
		t.Fatalf("inline file =\n%s\nwant\n%s", inline[file], want)
	}
}

func TestClaudeTableCoversTheCapabilityVocabulary(t *testing.T) {
	t.Parallel()
	var got []string
	for _, c := range claudeTools {
		got = append(got, c.capability)
	}
	slices.Sort(got)
	if want := slices.Sorted(slices.Values(agentspec.Capabilities)); !slices.Equal(got, want) {
		t.Fatalf("table = %v, want %v", got, want)
	}
}

func TestClaudeToolsFollowTheCapabilities(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		capabilities []string
		tools        string
		notes        []string
	}{
		"each capability": {[]string{"spawn", "skills", "web", "memory", "shell", "edit", "search", "read", "git", "tracker", "repository-host"},
			"Read, Grep, Glob, Edit, Write, Bash, mcp__engram__*, WebFetch, WebSearch, Skill, Agent", nil},
		"no spawn": {[]string{"read"}, "Read", nil},
		"coder with spawn": {[]string{"read", "search", "edit", "shell", "git", "tracker", "repository-host", "skills", "spawn"},
			"Read, Grep, Glob, Edit, Write, Bash, Skill, Agent", nil},
		"shell reaches git": {[]string{"shell"}, "Bash",
			[]string{"claude cannot restrict git", "claude cannot restrict tracker", "claude cannot restrict repository-host"}},
		"git reaches the shell": {[]string{"git", "tracker", "repository-host"}, "Bash", []string{"claude cannot restrict shell"}},
	} {
		tools, notes := renderClaude(t, agentsbuild.Agent{ID: "a", Role: "r", Tools: tc.capabilities})
		if tools != tc.tools || !slices.Equal(notes, tc.notes) {
			t.Errorf("%s: tools = %v, notes = %q; want %s, %q", name, tools, notes, tc.tools, tc.notes)
		}
	}
}

// A file without a tools key gives the agent every tool, so only the main
// session may lack it.
func TestClaudeNeverWidensAnAgentsTools(t *testing.T) {
	t.Parallel()
	if tools, notes := renderClaude(t, agentsbuild.Agent{ID: "a", Role: "r", Main: true}); tools != nil || notes != nil {
		t.Errorf("main session: tools = %v, notes = %q", tools, notes)
	}
	for name, a := range map[string]agentsbuild.Agent{
		"no capability":      {ID: "a", Role: "r"},
		"unknown capability": {ID: "a", Role: "r", Tools: []string{"read", "fly"}},
	} {
		if _, _, err := (Claude{}).Render(a); err == nil {
			t.Errorf("%s: rendered without an error", name)
		}
	}
}

func TestClaudeHeaderQuotesTheRole(t *testing.T) {
	t.Parallel()
	for _, role := range []string{"The owner's agent: one task", `"quoted" # not a comment`, "- [x] {y}", strings.Repeat("long role ", 30) + "end"} {
		data, _, err := Claude{}.Render(agentsbuild.Agent{ID: "a", Role: role, Main: true, Body: "body\n"})
		if err != nil {
			t.Fatal(err)
		}
		if header, body := claudeParts(t, string(data)); header["description"] != role || body != "body\n" {
			t.Errorf("role %q reads back as %q, body %q", role, header["description"], body)
		}
	}
}
