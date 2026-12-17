package main

import (
	"bytes"
	"crypto/sha256"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// workerCatalog writes a disposable project catalog: one design profile row,
// the docs profile skill with no row, and the non-profile gabo-pm row.
func workerCatalog(t *testing.T, dir string) {
	t.Helper()
	files := map[string]string{
		".gabo/skills/gabo-agent-templates/agents.yaml": "# catalog comment\n" +
			"agents:\n" +
			"  - id: gabo-pm\n    role: Directiva product manager.\n    skills: [gabo-pm]\n    tools: [read]\n    launched_by: main-session\n    template: agents/gabo-pm.md\n" +
			"  - id: gabo-worker-design\n    role: Design worker.\n    skills: [gabo-profile-design]\n    tools: [read]\n    launched_by: main-session\n    profile: design\n    template: agents/gabo-worker-profile.md\n",
		".gabo/skills/gabo-agent-templates/agents/gabo-pm.md":             "pm\n",
		".gabo/skills/gabo-agent-templates/agents/gabo-worker-profile.md": "You are {{id}}.\n",
		".gabo/skills/gabo-pm/SKILL.md":                                   "---\nname: gabo-pm\n---\n",
		".gabo/skills/gabo-profile-design/SKILL.md":                       "---\nname: gabo-profile-design\n---\n## Done contract\n\n- `go test ./...` exits 0\n",
		".gabo/skills/gabo-profile-docs/SKILL.md":                         "---\nname: gabo-profile-docs\n---\n## Done contract\n\n- the rubric passed\n",
	}
	for rel, data := range files {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// runGabo runs the root command with args in cwd and returns its output.
func runGabo(t *testing.T, args ...string) (string, error) {
	t.Helper()
	root := newRootCommand(deps{version: "test"})
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

// treeHash maps every file under dir to its SHA-256, so a test can see every write.
func treeHash(t *testing.T, dir string) map[string][32]byte {
	t.Helper()
	got := map[string][32]byte{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		got[rel] = sha256.Sum256(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func changedPaths(before, after map[string][32]byte) []string {
	var changed []string
	for p, h := range after {
		if old, ok := before[p]; !ok || old != h {
			changed = append(changed, p)
		}
	}
	for p := range before {
		if _, ok := after[p]; !ok {
			changed = append(changed, p)
		}
	}
	slices.Sort(changed)
	return changed
}

func TestWorkerCommandsEditOnlyTheCatalogAgentsFile(t *testing.T) {
	dir := t.TempDir()
	workerCatalog(t, dir)
	t.Chdir(dir)
	before := treeHash(t, dir)

	out, err := runGabo(t, "worker", "list")
	if err != nil {
		t.Fatalf("worker list: %v", err)
	}
	if !strings.Contains(out, "design\tgabo-worker-design\tgabo-profile-design") {
		t.Errorf("worker list misses the design row:\n%s", out)
	}

	out, err = runGabo(t, "worker", "add", "docs")
	if err != nil {
		t.Fatalf("worker add docs: %v", err)
	}
	if n := strings.Count(out, "next:"); n != 1 {
		t.Errorf("worker add prints %d next: lines, want 1:\n%s", n, out)
	}
	if _, err := runGabo(t, "worker", "add", "docs"); err == nil {
		t.Errorf("a second worker add of docs exits 0")
	}

	out, err = runGabo(t, "worker", "remove", "design")
	if err != nil {
		t.Fatalf("worker remove design: %v", err)
	}
	if n := strings.Count(out, "next:"); n != 1 {
		t.Errorf("worker remove prints %d next: lines, want 1:\n%s", n, out)
	}

	changed := changedPaths(before, treeHash(t, dir))
	if want := []string{".gabo/skills/gabo-agent-templates/agents.yaml"}; !slices.Equal(changed, want) {
		t.Errorf("changed files = %v, want only agents.yaml (no built agent folder)", changed)
	}
}

func TestExistingCommandPathsKeepTheirPlace(t *testing.T) {
	paths := cliCommandPaths(newRootCommand(deps{version: "test"}), "gabo")
	for _, want := range []string{
		"gabo check", "gabo config show", "gabo init", "gabo outcome new",
		"gabo outcome stop", "gabo outcome validate", "gabo prompt", "gabo version",
		"gabo worker add", "gabo worker list", "gabo worker remove",
	} {
		if !slices.Contains(paths, want) {
			t.Errorf("command tree misses %q; have %v", want, paths)
		}
	}
}
