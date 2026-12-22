package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agents"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

// Intent 0047 S7, S8: an OpenCode agent file has a model exactly when
// `gabo models resolve` says the file carries it, and a user-layer tier
// changes no file.
func TestOpenCodeFileAgreesWithModelsResolve(t *testing.T) {
	project := configEnv(t, "", "")
	put := func(name string, data []byte) {
		p := filepath.Join(project, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	catalog, err := skills.Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range catalog {
		put(".gabo/skills/"+f.Path, f.Data)
	}
	prompts, err := agents.Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range prompts {
		put(agentspec.PromptsDir+"/"+f.Path, f.Data)
	}
	put("gabo.yaml", []byte(`runtimes: {coder: opencode, reviewer: session, assistant: opencode}
repo: {name: acme/app, integration_branch: dev}
review: {checks: ["true"], human_only_paths: [gabo.yaml]}
parallelism: 1
models:
  agents: {gabo-worker-coder: fast, gabo-assistant: fast, gabo-pm: standard, gabo-frontend: deep}
  tiers:
    opencode: {fast: "acme/small#high", standard: noprovider}
`))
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
	for launch, wantModels := range map[string]int{"": 0, "pass": 0, "not run: por conectar": 0, "fail": 2} {
		if launch == "" {
			_ = os.Remove(filepath.Join(project, enginesprobe.ResultsPath))
		} else {
			put(enginesprobe.ResultsPath, []byte(`{"engines":{"opencode":{"version":"1","checks":{"launch_model_channel":"`+launch+`"}}}}`))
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
		put("gabo.local.yaml", []byte("models:\n  agents: {gabo-worker-docs: fast}\n  tiers: {opencode: {fast: mine/own}}\n"))
		for id, data := range build() {
			if data != files[id] {
				t.Errorf("check (c) %q: gabo.local.yaml changed the file of %s:\n%s", launch, id, data)
			}
		}
	}
}
