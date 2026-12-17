package check

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
)

// opencodeTeamConfig loads the OpenCode testdata gabo.yaml plus extra as the
// team layer.
func opencodeTeamConfig(t *testing.T, extra string) *config.Resolution {
	t.Helper()
	res, err := config.LoadFile(fstest.MapFS{"gabo.yaml": file(readTestdata(t, "gabo.yaml") + extra)}, "gabo.yaml")
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}
	return &res
}

// opencodeFrontmatterOf returns the frontmatter lines of a built agent file.
func opencodeFrontmatterOf(t *testing.T, proj fstest.MapFS, id string) []string {
	t.Helper()
	doc := string(proj[".opencode/agents/"+id+".md"].Data)
	head, _, ok := strings.Cut(strings.TrimPrefix(doc, "---\n"), "\n---\n")
	if !ok {
		t.Fatalf("%s: no frontmatter", id)
	}
	return strings.Split(head, "\n")
}

// Intent 0035 S4, T11: with models.opencode.coder p/m in gabo.yaml,
// gabo-coder.md carries model: p/m, no other frontmatter key changes and no
// other file differs; the built set still passes gabo check.
func TestOpencodeBuildWritesTheTeamModel(t *testing.T) {
	t.Parallel()
	base := opencodeBuilt(t, "1.2.3")
	got := opencodeBuiltModels(t, "1.2.3", opencodeTeamConfig(t, "models:\n  opencode:\n    coder: p/m\n"))
	var expected []string
	for _, l := range opencodeFrontmatterOf(t, base, "gabo-coder") {
		expected = append(expected, l)
		if l == "mode: subagent" {
			expected = append(expected, "model: p/m")
		}
	}
	have := opencodeFrontmatterOf(t, got, "gabo-coder")
	if strings.Join(have, "\n") != strings.Join(expected, "\n") {
		t.Errorf("gabo-coder frontmatter =\n%s\nwant\n%s", strings.Join(have, "\n"), strings.Join(expected, "\n"))
	}
	for p, f := range base {
		if p == ".opencode/agents/gabo-coder.md" || p == ".opencode/agents/gabo-worker-coder.md" {
			continue
		}
		if string(got[p].Data) != string(f.Data) {
			t.Errorf("%s changed by a coder-only model", p)
		}
	}
	wantPassed(t, runModels(t, got, goodUser(), readTestdata(t, "gabo.yaml")+"models:\n  opencode:\n    coder: p/m\n", ""), PassedLine)
}

// Unset values, a value under another engine and a model with no provider
// leave every file byte-identical to the build without models (S4); the
// provider joins a bare model and effort rides as the #variant suffix.
func TestOpencodeBuildUnsetAndOtherEngineWriteNothing(t *testing.T) {
	t.Parallel()
	base := opencodeBuilt(t, "1.2.3")
	for name, extra := range map[string]string{
		"unset":        "",
		"other engine": "models:\n  claude:\n    coder: m\n  codex:\n    default: d\n  pi:\n    coder: p\n",
		"no provider":  "models:\n  opencode:\n    coder: bare\neffort:\n  opencode:\n    coder: high\n",
		"effort only":  "effort:\n  opencode:\n    coder: high\n",
	} {
		got := opencodeBuiltModels(t, "1.2.3", opencodeTeamConfig(t, extra))
		for p, f := range base {
			if string(got[p].Data) != string(f.Data) {
				t.Errorf("%s: %s differs from the build without models", name, p)
			}
		}
	}
	got := opencodeBuiltModels(t, "1.2.3", opencodeTeamConfig(t,
		"models:\n  opencode:\n    default: light\n    coder: heavy\nprovider:\n  opencode:\n    default: p\neffort:\n  opencode:\n    coder: high\n"))
	if l := opencodeFrontmatterOf(t, got, "gabo-pm"); !contains(l, "model: p/light") {
		t.Errorf("gabo-pm frontmatter %v lacks the joined default model", l)
	}
	if l := opencodeFrontmatterOf(t, got, "gabo-coder"); !contains(l, "model: p/heavy#high") {
		t.Errorf("gabo-coder frontmatter %v lacks the model with its variant", l)
	}
}

// Golden: the frontmatter of gabo-coder with and without the team model; no
// key other than model is new (S4).
func TestOpencodeBuildModelGolden(t *testing.T) {
	t.Parallel()
	for name, res := range map[string]*config.Resolution{
		"unset":   nil,
		"model-p": opencodeTeamConfig(t, "models:\n  opencode:\n    coder: p/m\n"),
		"joined":  opencodeTeamConfig(t, "models:\n  opencode:\n    coder: m\nprovider:\n  opencode:\n    coder: p\neffort:\n  opencode:\n    coder: high\n"),
	} {
		got := strings.Join(opencodeFrontmatterOf(t, opencodeBuiltModels(t, "1.2.3", res), "gabo-coder"), "\n") + "\n"
		golden := filepath.Join("testdata", "golden", "opencode-coder-frontmatter-"+name+".txt")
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

// Intent 0035 S12, T11: the runtime skill writes the team model, cites the T3
// probe and amends the frontmatter-key rule.
func TestOpencodeRuntimeSkillDocumentsTheModelRule(t *testing.T) {
	t.Parallel()
	b, err := fs.ReadFile(skills.Catalog(), "gabo-runtime-opencode/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	for _, ref := range []string{"gabo-runtime-opencode/references/build-steps.md", "gabo-runtime-opencode/references/sources.md"} {
		r, err := fs.ReadFile(skills.Catalog(), ref)
		if err != nil {
			t.Fatal(err)
		}
		doc += "\n" + string(r)
	}
	for _, want := range []string{
		"models.opencode.<role>",
		"provider.opencode.<role>",
		"effort.opencode.<role>",
		"probes.md",
		"intent 0035 S4",
		"never `gabo.local.yaml`",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("gabo-runtime-opencode/SKILL.md lacks %q", want)
		}
	}
	if strings.Contains(doc, "no frontmatter key, permission, skill, model or rule") {
		t.Error("the skill still forbids a model key")
	}
}
