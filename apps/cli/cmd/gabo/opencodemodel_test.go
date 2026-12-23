package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

// Intent 0047 S7, S8: an OpenCode agent file has a model exactly when
// `gabo models resolve` says the file carries it, and a user-layer tier
// changes no file.
func TestOpenCodeFileAgreesWithModelsResolve(t *testing.T) {
	_, project := agentsProject(t)
	appendFile(t, filepath.Join(project, "gabo.yaml"), `models:
  agents: {gabo-worker-coder: fast, gabo-assistant: fast, gabo-pm: standard, gabo-frontend: deep}
  tiers:
    opencode: {fast: "acme/small#high", standard: noprovider}
`)
	run := func(args ...string) string {
		t.Helper()
		var out bytes.Buffer
		root := newRootCommand(deps{version: "1.2.3"})
		root.SetOut(&out)
		root.SetErr(&bytes.Buffer{})
		root.SetArgs(args)
		if err := root.Execute(); err != nil {
			t.Fatalf("gabo %s: %v", strings.Join(args, " "), err)
		}
		return out.String()
	}
	spec, err := agentspec.Load(skills.Catalog())
	if err != nil {
		t.Fatal(err)
	}
	ids := append(spec.IDs(), spec.MainSession.ID)
	build := func() map[string]string {
		t.Helper()
		run("agents", "build", "--engine", "opencode")
		files := map[string]string{}
		for _, id := range ids {
			b, err := os.ReadFile(filepath.Join(project, ".opencode", "agents", id+".md"))
			if err != nil {
				t.Fatal(err)
			}
			files[id] = string(b)
		}
		return files
	}
	// fail carries the model in the files of gabo-worker-coder, its alias
	// gabo-coder (which follows the target's tier, intent 0047 T12) and
	// gabo-assistant.
	for launch, wantModels := range map[string]int{"": 0, "pass": 0, "not run: por conectar": 0, "fail": 3} {
		if launch == "" {
			_ = os.Remove(filepath.Join(project, enginesprobe.ResultsPath))
		} else {
			writeFile(t, filepath.Join(project, enginesprobe.ResultsPath), `{"engines":{"opencode":{"version":"1","checks":{"launch_model_channel":"`+launch+`"}}}}`)
		}
		_ = os.Remove(filepath.Join(project, "gabo.local.yaml"))
		files, models := build(), 0
		for _, id := range ids {
			head, _, _ := strings.Cut(strings.TrimPrefix(files[id], "---\n"), "\n---\n")
			inFile := ""
			for _, line := range strings.Split(head, "\n") {
				if m, ok := strings.CutPrefix(line, "model: "); ok {
					inFile, models = m, models+1
				}
			}
			printed := strings.TrimSpace(run("models", "resolve", id, "--engine", "opencode"))
			resolved, isFile := strings.CutSuffix(printed, " file")
			if isFile != (inFile != "") || (isFile && resolved != inFile) {
				t.Errorf("check (c) %q, %s: the file has model %q, models resolve prints %q", launch, id, inFile, printed)
			}
		}
		if models != wantModels {
			t.Errorf("check (c) %q: %d files carry a model, want %d", launch, models, wantModels)
		}
		writeFile(t, filepath.Join(project, "gabo.local.yaml"), "models:\n  agents: {gabo-worker-docs: fast}\n  tiers: {opencode: {fast: mine/own}}\n")
		for id, data := range build() {
			if data != files[id] {
				t.Errorf("check (c) %q: gabo.local.yaml changed the file of %s:\n%s", launch, id, data)
			}
		}
	}
}
