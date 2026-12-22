package check

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
)

// modelLine is the frontmatter line gabo-runtime-claude writes after
// description for an agent (intent 0035 S4): the model from the team value, or
// nothing.
func modelLine(res *config.Resolution, id string) string {
	return engineModelLine(res, "claude", id)
}

// engineModelLine is the model frontmatter line an agent file of engine carries
// in a build of intent 0047 (S6, S8): Claude always reads inherit, a tier
// reaching it at launch; OpenCode carries the resolved team model only where
// the probe recorded no launch channel (opencodeBuiltModels writes that probe);
// Codex and Pi carry no model key.
func engineModelLine(res *config.Resolution, engine, id string) string {
	switch engine {
	case "claude":
		return "model: inherit\n"
	case "opencode":
		if res == nil {
			return ""
		}
		if m := res.ResolveTeamAgent(id, engine); m.Model != config.TierSession && strings.Contains(m.Model, "/") {
			return config.FrontmatterLine("model", m.Model) + "\n"
		}
	}
	return ""
}

// teamConfig loads a gabo.yaml made of validConfig plus extra as the team layer.
func teamConfig(t *testing.T, extra string) *config.Resolution {
	t.Helper()
	res, err := config.LoadFile(fstest.MapFS{"gabo.yaml": file(validConfig + extra)}, "gabo.yaml")
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}
	return &res
}

// frontmatterOf returns the frontmatter lines of a built agent file.
func frontmatterOf(t *testing.T, proj fstest.MapFS, id string) []string {
	t.Helper()
	doc := string(proj[".claude/agents/"+id+".md"].Data)
	head, _, ok := strings.Cut(strings.TrimPrefix(doc, "---\n"), "\n---\n")
	if !ok {
		t.Fatalf("%s: no frontmatter", id)
	}
	return strings.Split(head, "\n")
}

// Intent 0047 S8: a team model never reaches a Claude file; every build reads
// model: inherit after description, and the built set passes gabo check.
func TestClaudeBuildNeverWritesTheTeamModel(t *testing.T) {
	t.Parallel()
	base := claudeBuilt(t, "1.2.3")
	got := claudeBuiltModels(t, "1.2.3", teamConfig(t, "models:\n  claude:\n    coder: m\n"))
	have := frontmatterOf(t, got, "gabo-coder")
	var expected []string
	for _, l := range frontmatterOf(t, base, "gabo-coder") {
		expected = append(expected, l)
	}
	if strings.Join(have, "\n") != strings.Join(expected, "\n") || !contains(have, "model: inherit") {
		t.Errorf("gabo-coder frontmatter =\n%s\nwant\n%s", strings.Join(have, "\n"), strings.Join(expected, "\n"))
	}
	for p, f := range base {
		if string(got[p].Data) != string(f.Data) {
			t.Errorf("%s differs from the build without the team model", p)
		}
	}
	if rep := runModels(t, got, goodUser(), validConfig+"models:\n  claude:\n    coder: m\n", ""); rep.Failed {
		t.Errorf("gabo check on the built set: %v", rep.Lines)
	}
}

// Unset values, and a value under another engine, leave every file
// byte-identical to the build without models (S4); engine default is the
// fallback of a role without its own value.
func TestClaudeBuildUnsetAndOtherEngineWriteNothing(t *testing.T) {
	t.Parallel()
	base := claudeBuilt(t, "1.2.3")
	for name, extra := range map[string]string{
		"unset":        "",
		"other engine": "models:\n  codex:\n    coder: m\n    default: d\n  pi:\n    coder: p\n",
	} {
		got := claudeBuiltModels(t, "1.2.3", teamConfig(t, extra))
		for p, f := range base {
			if string(got[p].Data) != string(f.Data) {
				t.Errorf("%s: %s differs from the build without models", name, p)
			}
		}
	}
	got := claudeBuiltModels(t, "1.2.3", teamConfig(t, "models:\n  claude:\n    default: light\n    coder: heavy\n"))
	for _, id := range []string{"gabo-pm", "gabo-coder"} {
		if l := frontmatterOf(t, got, id); !contains(l, "model: inherit") || contains(l, "model: heavy") || contains(l, "model: light") {
			t.Errorf("%s frontmatter %v should read model: inherit only", id, l)
		}
	}
}

func contains(lines []string, want string) bool {
	for _, l := range lines {
		if l == want {
			return true
		}
	}
	return false
}

// Golden: the frontmatter of gabo-coder with and without the team model.
func TestClaudeBuildModelGolden(t *testing.T) {
	t.Parallel()
	for name, res := range map[string]*config.Resolution{
		"unset":    nil,
		"model-m":  teamConfig(t, "models:\n  claude:\n    coder: m\n"),
		"quotable": teamConfig(t, "models:\n  claude:\n    coder: 'a: b'\n"),
	} {
		got := strings.Join(frontmatterOf(t, claudeBuiltModels(t, "1.2.3", res), "gabo-coder"), "\n") + "\n"
		golden := filepath.Join("testdata", "golden", "claude-coder-frontmatter-"+name+".txt")
		if *update {
			if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(golden)
		if err != nil {
			t.Fatalf("read golden (run with -update): %v", err)
		}
		if got != string(want) {
			t.Errorf("%s: frontmatter =\n%s\nwant\n%s", name, got, want)
		}
	}
}

// Intent 0035 S12, T9: the runtime skill writes the team model, cites the T1
// probe in its Sources table and no longer forbids a model key.
func TestClaudeRuntimeSkillDocumentsTheModelRule(t *testing.T) {
	t.Parallel()
	b, err := fs.ReadFile(skills.Catalog(), "gabo-runtime-claude/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	for _, want := range []string{
		"models.claude.<role>",
		"models.claude.default",
		"probes.md",
		"intent 0035 S4",
		"never `gabo.local.yaml`",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("gabo-runtime-claude/SKILL.md lacks %q", want)
		}
	}
	if strings.Contains(doc, "no frontmatter key, tool, skill, model or rule") {
		t.Error("the skill still forbids a model key")
	}
	_ = agentspec.Dir
}
