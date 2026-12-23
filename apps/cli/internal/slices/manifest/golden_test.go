package manifest_test

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agents"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild/adapters"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/manifest"
)

var update = flag.Bool("update", false, "rewrite testdata/reference.golden from the computed manifest")

// referenceConfig is a project with the four engines and all eight slots: the
// coder and reviewer run on Codex and Claude, and the main session is on all
// four engines.
const referenceConfig = `version: 1
mode: auto
parallelism: 1
repo:
  name: example/reference
  integration_branch: dev
review:
  checks:
    - go -C apps/cli test ./...
  human_only_paths: [.github/]
runtimes:
  coder: codex
  reviewer: claude
  assistant: [claude, codex, opencode, pi]
slots:
  tasks:
    adapter: .gabo/skills/gabo-tasks-github/SKILL.md
  memory:
    adapter: .gabo/skills/gabo-memory-engram/SKILL.md
  notifications:
    adapter: .gabo/skills/gabo-notifications/SKILL.md
  direct_sessions:
    adapter: .gabo/skills/gabo-direct-sessions/SKILL.md
  methodology:
    adapter: gabo-methodology-gentle-ai
  repository_host:
    adapter: .gabo/skills/gabo-repository-host-github/SKILL.md
  reviewer_placement:
    adapter: .gabo/skills/gabo-reviewer-placement-local/SKILL.md
  agent_host:
    adapter: .gabo/skills/gabo-agent-host-local/SKILL.md
`

// catalogSkills lists the catalog skill directories a project copies; the
// user-level gabo-reviewer is not one of them.
func catalogSkills(t *testing.T) []string {
	t.Helper()
	entries, err := fs.ReadDir(skills.Catalog(), ".")
	if err != nil {
		t.Fatalf("read catalog: %v", err)
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() && e.Name() != "gabo-reviewer" {
			out = append(out, e.Name())
		}
	}
	slices.Sort(out)
	return out
}

// engines maps the registered renderers to the manifest's layout. The test
// reads the same renderer set the binary registers.
func engines() []manifest.Engine {
	var out []manifest.Engine
	for _, r := range adapters.Renderers() {
		e := r.Engine()
		out = append(out, manifest.Engine{
			Name:             e.Name,
			AgentDir:         e.AgentDir,
			Ext:              e.Ext,
			MainSessionFile:  e.MainSessionFile,
			MainSessionFiles: e.MainSessionFiles,
			SharedFiles:      e.SharedFiles,
		})
	}
	return out
}

func referenceManifest(t *testing.T) manifest.Manifest {
	t.Helper()
	cfg, err := config.Parse([]byte(referenceConfig))
	if err != nil {
		t.Fatalf("reference config: %v", err)
	}
	spec, err := agentspec.Load(skills.Catalog())
	if err != nil {
		t.Fatalf("catalog spec: %v", err)
	}
	return manifest.Compute(manifest.Input{Config: cfg, Spec: spec, Catalog: catalogSkills(t), Engines: engines()})
}

// render is the golden format: one line per piece, kind, path, engine, agent,
// then the alternatives when the piece has some.
func render(m manifest.Manifest) string {
	var b strings.Builder
	for _, p := range m.Pieces {
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s", p.Kind, p.Path, p.Engine, p.Agent)
		if len(p.Alternatives) > 0 {
			fmt.Fprintf(&b, "\talt=%s", strings.Join(p.Alternatives, ","))
		}
		b.WriteByte('\n')
	}
	return b.String()
}

const golden = "testdata/reference.golden"

func TestReferenceProjectMatchesGoldenList(t *testing.T) {
	got := render(referenceManifest(t))
	if *update {
		if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read %s (run with -update to create it): %v", golden, err)
	}
	if string(want) != got {
		t.Errorf("reference manifest changed; review the diff and rerun with -update\n--- want\n%s--- got\n%s", want, got)
	}
}

func TestReferenceProjectEveryKindHasWriterAndJudge(t *testing.T) {
	if got := manifest.KindProblems(manifest.Kinds, referenceManifest(t)); len(got) != 0 {
		t.Errorf("kinds without a writer or judge: %v", got)
	}
}

// referenceTree is the reference project as a file tree: the config, the
// catalog copy gabo init makes (without gabo-reviewer) and the canonical
// prompts. agentsbuild reads it exactly as it reads a real project.
func referenceTree(t *testing.T) fs.FS {
	t.Helper()
	tree := fstest.MapFS{"gabo.yaml": {Data: []byte(referenceConfig)}}
	err := fs.WalkDir(skills.Catalog(), ".", func(p string, d fs.DirEntry, err error) error {
		if p == "gabo-reviewer" || strings.HasPrefix(p, "gabo-reviewer/") {
			return fs.SkipDir
		}
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(skills.Catalog(), p)
		if err != nil {
			return err
		}
		tree[path.Join(".gabo/skills", p)] = &fstest.MapFile{Data: b}
		return nil
	})
	if err != nil {
		t.Fatalf("copy catalog: %v", err)
	}
	prompts, err := agents.Files()
	if err != nil {
		t.Fatalf("embedded prompts: %v", err)
	}
	for _, f := range prompts {
		tree[path.Join(agentspec.PromptsDir, f.Path)] = &fstest.MapFile{Data: f.Data}
	}
	return tree
}

// agentsBuildLinks is every link path the agents build's links step computes
// for the reference project: the symlinks of its Set.
func agentsBuildLinks(t *testing.T) []string {
	t.Helper()
	in, err := agentsbuild.Load(referenceTree(t), adapters.Renderers(), "test")
	if err != nil {
		t.Fatalf("agentsbuild load: %v", err)
	}
	set, err := agentsbuild.Compute(in, "")
	if err != nil {
		t.Fatalf("agentsbuild compute: %v", err)
	}
	var out []string
	for _, f := range set.Files {
		if f.Link != "" {
			out = append(out, f.Path)
		}
	}
	slices.Sort(out)
	return out
}

// manifestLinks is the link paths of the manifest's link kinds.
func manifestLinks(m manifest.Manifest) []string {
	var out []string
	for _, p := range m.Pieces {
		switch p.Kind {
		case manifest.KindSkillLink, manifest.KindSlotLink, manifest.KindInstructionsLink:
			out = append(out, p.Path)
		}
	}
	slices.Sort(out)
	return out
}

// TestLinkPiecesMatchTheAgentsBuildLinksStep guards against a link the build
// writes and the manifest forgets (the reviewer-configuration link once was).
// It compares both ways, so a link the manifest adds that the build never
// writes fails too.
func TestLinkPiecesMatchTheAgentsBuildLinksStep(t *testing.T) {
	want := agentsBuildLinks(t)
	got := manifestLinks(referenceManifest(t))
	if missing := difference(want, got); len(missing) > 0 {
		t.Errorf("the agents build links these but the manifest lacks them: %v", missing)
	}
	if extra := difference(got, want); len(extra) > 0 {
		t.Errorf("the manifest lists these links the agents build never writes: %v", extra)
	}
}

func difference(a, b []string) []string {
	var out []string
	for _, x := range a {
		if !slices.Contains(b, x) {
			out = append(out, x)
		}
	}
	return out
}

// upgradeFixture is the 0.22.2 project committed as test data (intent 0047 S27).
const upgradeFixture = "../../../testdata/upgrade/v0.22.2"

// fixtureSuffix marks a fixture file stored under a name the reviewer treats as
// human-only; the test reads it under its real name.
const fixtureSuffix = ".fixture"

// fixtureConfig is the project config of the previous release's fixture, read
// with this binary's parser. The fixture stores it under the suffixed name.
func fixtureConfig(t *testing.T) config.Config {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(upgradeFixture, "gabo.yaml"+fixtureSuffix))
	if err != nil {
		t.Fatalf("fixture config: %v", err)
	}
	cfg, err := config.Parse(b)
	if err != nil {
		t.Fatalf("fixture config does not parse with this binary: %v", err)
	}
	return cfg
}

// fixturePaths lists the files and links of the previous release's project,
// sorted by path, that gabo owns. Two kinds are left out. The project config
// is the owner's file and no piece (S22). A slot's adapter folder, named by
// the config, holds the owner's adapter (gabo check judges its link), so it is
// not a piece of the release either.
func fixturePaths(t *testing.T) []string {
	t.Helper()
	cfg := fixtureConfig(t)
	var owned []string
	for _, slot := range cfg.Slots {
		if slot.Adapter != "" {
			owned = append(owned, path.Dir(slot.Adapter))
		}
	}
	var out []string
	err := fs.WalkDir(os.DirFS(upgradeFixture), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		name := strings.TrimSuffix(p, fixtureSuffix)
		if name == "gabo.yaml" {
			return nil
		}
		if slices.ContainsFunc(owned, func(dir string) bool { return within(name, dir) }) {
			return nil
		}
		out = append(out, name)
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", upgradeFixture, err)
	}
	return out
}

// within reports whether p is dir itself or lies under it.
func within(p, dir string) bool {
	return p == dir || strings.HasPrefix(p, dir+"/")
}

// fixtureManifest is the manifest of the fixture's own project config, read
// with the same catalog and renderers the binary registers.
func fixtureManifest(t *testing.T) manifest.Manifest {
	t.Helper()
	cfg := fixtureConfig(t)
	spec, err := agentspec.Load(skills.Catalog())
	if err != nil {
		t.Fatalf("catalog spec: %v", err)
	}
	return manifest.Compute(manifest.Input{Config: cfg, Spec: spec, Catalog: catalogSkills(t), Engines: engines()})
}

// Intent 0047 S21: a path of the previous release's project that this release
// neither expects nor retires fails by name. The comparison runs on the 0.22.2
// fixture, not on a hand-kept list.
func TestUpgradeFixturePathsAreAccountedFor(t *testing.T) {
	if got := manifest.Unexplained(fixturePaths(t), fixtureManifest(t), manifest.RetiredPieces); len(got) != 0 {
		t.Errorf("paths of the 0.22.2 project that neither the manifest nor the retired list accounts for:\n%s", strings.Join(got, "\n"))
	}
}

// The retired list itself still names its one dropped directory.
func TestRetiredPathIsNotReportedAsUnexplained(t *testing.T) {
	previous := []string{".gabo/skills/gabo-agent-templates/agents/pm.md"}
	if got := manifest.Unexplained(previous, referenceManifest(t), manifest.RetiredPieces); len(got) != 0 {
		t.Errorf("retired path reported as unexplained: %v", got)
	}
}
