package adapters

import (
	"flag"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agents"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata/")

// catalogProject is a project with the embedded catalog and prompts whose only
// engine is engine, with the slots a gabo project fills. extra is appended to
// gabo.yaml; probe, when set, is the probe results file.
func catalogProject(t *testing.T, engine, extra, probe string) fstest.MapFS {
	t.Helper()
	tree := fstest.MapFS{}
	put := func(name string, data []byte) { tree[name] = &fstest.MapFile{Data: data, Mode: 0o644} }
	catalog, err := skills.Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range catalog {
		put(path.Join(".gabo/skills", f.Path), f.Data)
	}
	prompts, err := agents.Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range prompts {
		put(path.Join(agentspec.PromptsDir, f.Path), f.Data)
	}
	conf := "runtimes:\n  coder: " + engine + "\n  reviewer: session\n  assistant: " + engine + "\n" +
		"repo:\n  name: acme/app\n  integration_branch: dev\n" +
		"review:\n  checks: [\"true\"]\n  human_only_paths: [gabo.yaml]\ncoder:\n  login: bot\nparallelism: 1\nslots:\n"
	for _, slot := range []string{"tasks", "repository_host", "memory", "methodology"} {
		conf += "  " + slot + ":\n    adapter: .gabo/skills/" + slot + "/SKILL.md\n"
	}
	put("gabo.yaml", []byte(conf+extra))
	if probe != "" {
		put(".gabo/engines.probe.json", []byte(probe))
	}
	return tree
}

// compute renders tree with r alone and returns the files by path.
func compute(t *testing.T, tree fstest.MapFS, r agentsbuild.Renderer) (map[string]string, agentsbuild.Set) {
	t.Helper()
	in, err := agentsbuild.Load(tree, []agentsbuild.Renderer{r}, "0.23.0")
	if err != nil {
		t.Fatal(err)
	}
	set, err := agentsbuild.Compute(in, "")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, f := range set.Files {
		if f.Link != "" {
			// Link files carry no bytes to pin: Data is empty and the
			// target is in Link. These goldens pin rendered agent files
			// only, so skipping links here drops nothing they own; the
			// link files themselves are pinned by the agentsbuild links
			// tests and the wired cmd/gabo build test.
			continue
		}
		files[f.Path] = string(f.Data)
	}
	return files, set
}

// goldenFiles compares every rendered file with testdata/<dir>/<base name> and
// requires one golden file per rendered file, or rewrites them with -update.
func goldenFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	dir = filepath.Join("testdata", dir)
	if *update {
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, data := range files {
			if err := os.WriteFile(filepath.Join(dir, path.Base(name)), []byte(data), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read golden files (run with -update to write them): %v", err)
	}
	if len(entries) != len(files) {
		t.Errorf("%d golden files for %d rendered files", len(entries), len(files))
	}
	for name, got := range files {
		if want := readFile(t, filepath.Join(dir, path.Base(name))); got != want {
			t.Errorf("%s differs:\n--- got\n%s\n--- want\n%s", name, got, want)
		}
	}
}

// probeResults is a probe file for one engine with checks (c) and (d) as given.
func probeResults(engine, launch, canary string) string {
	return strings.NewReplacer("ENGINE", engine, "LAUNCH", launch, "CANARY", canary).Replace(
		`{"engines":{"ENGINE":{"version":"1","checks":{"symlinked_agent":"pass","no_model_inherits":"pass",` +
			`"launch_model_channel":"LAUNCH","pointer_canary":"CANARY"}}}}`)
}
