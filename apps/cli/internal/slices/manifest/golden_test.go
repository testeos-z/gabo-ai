package manifest_test

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild/adapters"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/manifest"
)

var update = flag.Bool("update", false, "rewrite testdata/reference.golden from the computed manifest")

// referenceConfig is a project with the four engines and all nine slots: the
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

func TestReferenceProjectNamesNoUnexplainedPreviousPath(t *testing.T) {
	// The previous release's list is fixture T33 and does not exist yet; this
	// test checks the comparison on the list the retired table itself implies.
	previous := []string{".gabo/skills/gabo-agent-templates/agents/pm.md"}
	if got := manifest.Unexplained(previous, referenceManifest(t), manifest.RetiredPieces); len(got) != 0 {
		t.Errorf("retired path reported as unexplained: %v", got)
	}
}
