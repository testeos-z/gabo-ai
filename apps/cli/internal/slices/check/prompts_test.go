package check

import (
	"path"
	"testing"
	"testing/fstest"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agents"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
)

// TestCanonicalPromptFindings: gabo check fails a canonical prompt that still
// holds a slot or is missing (intent 0047 S1, S16).
func TestCanonicalPromptFindings(t *testing.T) {
	t.Parallel()
	cfg := configFiles{projectFile: validConfig}
	wantPassed(t, run(t, project(), cfg, Settings{}))

	slot := with(project(), map[string]string{".gabo/agents/alpha.md": "You are {{id}}.\n"})
	wantFailed(t, run(t, slot, cfg, Settings{}),
		"✗ .gabo/agents/alpha.md: slot left in canonical prompt", NextRestorePrompts)

	missing := with(project(), map[string]string{".gabo/agents/beta.md": ""})
	wantFailed(t, run(t, missing, cfg, Settings{}),
		"✗ .gabo/agents/beta.md: canonical prompt missing", NextRestorePrompts)
}

// addPrompts installs the embedded canonical prompts into proj, as gabo init
// does with the catalog copy.
func addPrompts(t *testing.T, proj fstest.MapFS) {
	t.Helper()
	files, err := agents.Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		proj[path.Join(agentspec.PromptsDir, f.Path)] = &fstest.MapFile{Data: f.Data}
	}
}
