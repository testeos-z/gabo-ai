package agentspec

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agents"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
)

// The agent templates of the catalog are retired (intent 0047 S17, plan T18):
// the canonical prompts of internal/agents are the only bodies, and each
// agents.yaml row names one of them by file name.

// TestEmbeddedCatalogShipsNoAgentTemplates requires the catalog to hold no
// agent template: the folder gabo-agent-templates/agents/ is gone.
func TestEmbeddedCatalogShipsNoAgentTemplates(t *testing.T) {
	t.Parallel()
	files, err := skills.Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasPrefix(f.Path, Dir+"/agents/") {
			t.Errorf("catalog still ships %s", f.Path)
		}
	}
}

// TestEmbeddedSpecNamesCanonicalPrompts requires every agent and the main
// session to name a canonical prompt file, bare, that the embedded prompts
// hold, and the spec to have no block file (the block is built from text).
func TestEmbeddedSpecNamesCanonicalPrompts(t *testing.T) {
	t.Parallel()
	spec, err := Load(skills.Catalog())
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, a := range spec.Agents {
		names = append(names, a.Template)
	}
	if m := spec.MainSession; m != nil {
		names = append(names, m.Template)
	}
	for _, n := range names {
		if strings.Contains(n, "/") {
			t.Errorf("template %q names a path; want a canonical prompt file name", n)
		}
		if _, err := fs.Stat(agents.FS(), n); err != nil {
			t.Errorf("template %q is not a canonical prompt: %v", n, err)
		}
	}
	if raw, _ := fs.ReadFile(skills.Catalog(), File); strings.Contains(string(raw), "block:") {
		t.Error("agents.yaml still names a main_session block file; the block is built from text")
	}
}
