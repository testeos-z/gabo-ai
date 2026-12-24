package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

// Intent 0047 S7: the wired command reads the project's config layers, its
// agents.yaml and its committed probe results.
func TestModelsResolveReadsTheProject(t *testing.T) {
	project := configEnv(t, "", "models:\n  agents: {gabo-pm: deep}\n")
	appendFile(t, filepath.Join(project, "gabo.yaml"),
		"models:\n  agents: {gabo-pm: fast, gabo-frontend: fast}\n  tiers:\n    codex: {fast: small, deep: gpt-x}\n    opencode: {fast: p/small}\n")
	catalog, err := skills.Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range catalog {
		p := filepath.Join(project, ".gabo", "skills", f.Path)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, f.Data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	probe := `{"engines":{"opencode":{"version":"1","checks":{"launch_model_channel":"fail"}}}}`
	if err := os.WriteFile(filepath.Join(project, enginesprobe.ResultsPath), []byte(probe), 0o644); err != nil {
		t.Fatal(err)
	}
	resolve := func(args ...string) (string, error) {
		var out bytes.Buffer
		root := newRootCommand(deps{version: "1.2.3"})
		root.SetOut(&out)
		root.SetErr(&bytes.Buffer{})
		root.SetArgs(append([]string{"models", "resolve"}, args...))
		err := root.Execute()
		return out.String(), err
	}
	for args, want := range map[string]string{
		"gabo-pm --engine codex":                "gpt-x launch\n",
		"gabo-pm --engine codex --tier fast":    "small launch\n",
		"gabo-assistant --engine claude":        "session\n",
		"gabo-frontend --engine opencode":       "p/small file\n",
		"gabo-frontend --engine pi --tier deep": "not applied: pi has no per-launch model channel\n",
	} {
		got, err := resolve(strings.Fields(args)...)
		if err != nil || got != want {
			t.Errorf("models resolve %s = %q, %v; want %q", args, got, err, want)
		}
	}
	if _, err := resolve("gabo-nobody", "--engine", "codex"); err == nil || !strings.Contains(err.Error(), "gabo-nobody") {
		t.Errorf("unknown agent error = %v, want one naming it", err)
	}
}
