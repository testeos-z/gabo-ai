package check

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/catalog"
)

// embeddedCatalog is the catalog that project()'s copy under .gabo/skills was
// made from, as the binary embeds it.
func embeddedCatalog(proj fstest.MapFS) []catalog.File {
	var out []catalog.File
	for p, f := range proj {
		if rest, ok := strings.CutPrefix(p, CatalogDir+"/"); ok {
			out = append(out, catalog.File{Path: rest, Data: f.Data})
		}
	}
	return out
}

const staleLine = "! .gabo/skills/gabo-runtime-claude differs from the embedded catalog; next: run gabo init"

func TestStaleCatalogCopyWarnsNamingTheSkill(t *testing.T) {
	t.Parallel()
	stale := with(project(), map[string]string{".gabo/skills/gabo-runtime-claude/SKILL.md": claudeSkill + "edited\n"})
	r := run(t, stale, configFiles{projectFile: validConfig}, Settings{Catalog: embeddedCatalog(project())})
	if r.Failed {
		t.Fatalf("a stale copy must warn, not fail:\n%s", joined(r))
	}
	wantPassed(t, r, staleLine)
}

func TestMissingCatalogCopyWarnsNamingTheSkill(t *testing.T) {
	t.Parallel()
	catalogWithExtra := append(embeddedCatalog(project()), catalog.File{Path: "gabo-new-skill/SKILL.md", Data: []byte("new\n")})
	r := run(t, project(), configFiles{projectFile: validConfig}, Settings{Catalog: catalogWithExtra})
	wantPassed(t, r, "! .gabo/skills/gabo-new-skill differs from the embedded catalog; next: run gabo init")
}

func TestCurrentCatalogCopyPrintsNoLine(t *testing.T) {
	t.Parallel()
	r := run(t, project(), configFiles{projectFile: validConfig}, Settings{Catalog: embeddedCatalog(project())})
	wantPassed(t, r, PassedLine)
	if strings.Contains(joined(r), "embedded catalog") {
		t.Fatalf("a current copy printed a stale line:\n%s", joined(r))
	}
}

func TestOlderProjectCopyIsNotCompared(t *testing.T) {
	t.Parallel()
	older := with(project(), map[string]string{
		".gabo/VERSION": "1.0.0\n",
		".gabo/skills/gabo-runtime-claude/SKILL.md": claudeSkill + "edited\n",
	})
	r := run(t, older, configFiles{projectFile: validConfig}, Settings{Catalog: embeddedCatalog(project())})
	if strings.Contains(joined(r), "embedded catalog") {
		t.Fatalf("an older project is refreshed by gabo init, not compared:\n%s", joined(r))
	}
}

func TestNoEmbeddedCatalogSkipsTheCopyCheck(t *testing.T) {
	t.Parallel()
	stale := with(project(), map[string]string{".gabo/skills/gabo-runtime-claude/SKILL.md": claudeSkill + "edited\n"})
	r := run(t, stale, configFiles{projectFile: validConfig}, Settings{})
	wantPassed(t, r, PassedLine)
}
