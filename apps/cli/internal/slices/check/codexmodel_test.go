package check

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
)

// codexModelLines is the model then effort line of build step 7 of
// gabo-runtime-codex for one agent, from the team layer only; "" when unset.
func codexModelLines(res *config.Resolution, id string) string {
	if res == nil {
		return ""
	}
	var b strings.Builder
	if key, value, ok := res.TeamModelSetting("codex", id); ok {
		b.WriteString(config.TOMLLine(key, value) + "\n")
	}
	if key, value, ok := res.TeamEffortSetting("codex", id); ok {
		b.WriteString(config.TOMLLine(key, value) + "\n")
	}
	return b.String()
}

// agentTOML parses the built TOML of an agent.
func agentTOML(t *testing.T, doc string) map[string]string {
	t.Helper()
	kv, err := parseTOML(doc)
	if err != nil {
		t.Fatalf("parseTOML: %v\n%s", err, doc)
	}
	return kv
}

// Intent 0035 S4, T10: with models.codex.coder and effort.codex.coder in
// gabo.yaml, gabo-coder.toml carries model and model_reasoning_effort right
// after description and parses as TOML with no sandbox_mode or features key;
// every other file is byte-identical to the build without the values.
func TestCodexBuildWritesTheTeamModelAndEffort(t *testing.T) {
	t.Parallel()
	base := codexBuilt(t, "1.2.3")
	got := codexBuiltModels(t, "1.2.3", teamConfig(t, "models:\n  codex:\n    coder: m\neffort:\n  codex:\n    coder: low\n"))
	doc := string(got[".codex/agents/gabo-coder.toml"].Data)
	kv := agentTOML(t, doc)
	var keys []string
	for k := range kv {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if want := []string{"description", "developer_instructions", "model", "model_reasoning_effort", "name"}; !slices.Equal(keys, want) || kv["model"] != "m" || kv["model_reasoning_effort"] != "low" {
		t.Errorf("gabo-coder keys = %v, values %v", keys, kv)
	}
	for _, banned := range []string{"sandbox_mode", "features"} {
		if _, ok := kv[banned]; ok {
			t.Errorf("gabo-coder carries %s", banned)
		}
	}
	lines := strings.Split(doc, "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, "description = ") && (i+2 >= len(lines) || lines[i+1] != `model = "m"` || lines[i+2] != `model_reasoning_effort = "low"`) {
			t.Errorf("model lines not right after description:\n%s", doc)
		}
	}
	for p, f := range base {
		if p != ".codex/agents/gabo-coder.toml" && p != ".codex/agents/gabo-worker-coder.toml" && string(got[p].Data) != string(f.Data) {
			t.Errorf("%s changed by a coder-only value", p)
		}
	}
	if rep := runModels(t, got, codexUser(), codexConfig+"models:\n  codex:\n    coder: m\neffort:\n  codex:\n    coder: low\n", ""); rep.Failed {
		t.Errorf("gabo check on the built set: %v", rep.Lines)
	}
}

// Unset keys write nothing: a model alone writes no effort line, an effort
// alone no model line, and unset or another engine's values leave every file
// byte-identical to the build without values (S4).
func TestCodexBuildUnsetAndOtherEngineWriteNothing(t *testing.T) {
	t.Parallel()
	base := codexBuilt(t, "1.2.3")
	for name, extra := range map[string]string{
		"unset":        "",
		"other engine": "models:\n  claude:\n    coder: m\n    default: d\neffort:\n  claude:\n    coder: high\n  pi:\n    coder: x\n",
	} {
		got := codexBuiltModels(t, "1.2.3", teamConfig(t, extra))
		for p, f := range base {
			if string(got[p].Data) != string(f.Data) {
				t.Errorf("%s: %s differs from the build without values", name, p)
			}
		}
	}
	onlyModel := agentTOML(t, string(codexBuiltModels(t, "1.2.3", teamConfig(t, "models:\n  codex:\n    default: light\n"))[".codex/agents/gabo-pm.toml"].Data))
	if _, has := onlyModel["model_reasoning_effort"]; onlyModel["model"] != "light" || has {
		t.Errorf("model alone: %v", onlyModel)
	}
	onlyEffort := agentTOML(t, string(codexBuiltModels(t, "1.2.3", teamConfig(t, "effort:\n  codex:\n    default: high\n"))[".codex/agents/gabo-pm.toml"].Data))
	if _, has := onlyEffort["model"]; onlyEffort["model_reasoning_effort"] != "high" || has {
		t.Errorf("effort alone: %v", onlyEffort)
	}
}

// Golden: the header of gabo-coder.toml with and without the team values,
// and with a value that needs escaping.
func TestCodexBuildModelGolden(t *testing.T) {
	t.Parallel()
	for name, res := range map[string]*config.Resolution{
		"unset":    nil,
		"model-m":  teamConfig(t, "models:\n  codex:\n    coder: m\neffort:\n  codex:\n    coder: low\n"),
		"quotable": teamConfig(t, "models:\n  codex:\n    coder: 'a\"b\\c'\n"),
	} {
		doc := string(codexBuiltModels(t, "1.2.3", res)[".codex/agents/gabo-coder.toml"].Data)
		head, _, _ := strings.Cut(doc, "developer_instructions")
		golden := filepath.Join("testdata", "golden", "codex-coder-header-"+name+".txt")
		if *update {
			if err := os.WriteFile(golden, []byte(head), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(golden)
		if err != nil {
			t.Fatalf("read golden (run with -update): %v", err)
		}
		if head != string(want) {
			t.Errorf("%s: header =\n%s\nwant\n%s", name, head, want)
		}
	}
}

// Intent 0035 S12, T10: the runtime skill writes the team model and effort,
// cites the T2 probe, says project agents load only in a trusted project and
// no longer forbids a model key.
func TestCodexRuntimeSkillDocumentsTheModelRule(t *testing.T) {
	t.Parallel()
	b, err := fs.ReadFile(skills.Catalog(), "gabo-runtime-codex/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	for _, want := range []string{
		"models.codex.<role>", "models.codex.default", "effort.codex.<role>", "effort.codex.default",
		"model_reasoning_effort", "probes.md", "intent 0035 S4", "never `gabo.local.yaml`",
		"trusted project", "codex exec -m", "the deprecated scalar `effort.<role>`",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("gabo-runtime-codex/SKILL.md lacks %q", want)
		}
	}
	if strings.Contains(doc, "No `model`, `sandbox_mode` or `features` key") || strings.Contains(doc, "no TOML key, skill, model or rule") {
		t.Error("the skill still forbids a model key")
	}
	if !strings.Contains(doc, "No `sandbox_mode` or `features` key") {
		t.Error("the skill must keep forbidding sandbox_mode and features")
	}
}
