package workers

import (
	"context"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
)

const (
	testAgentsFile = "gabo-agent-templates/agents.yaml"
	testHeader     = "# catalog comment kept by the worker commands\n"
)

const testAgentsYAML = testHeader +
	"agents:\n" +
	"  - id: gabo-pm\n" +
	"    role: Directiva product manager.\n" +
	"    skills: [gabo-pm]\n" +
	"    tools: [read]\n" +
	"    launched_by: main-session\n" +
	"    template: agents/gabo-pm.md\n" +
	"  - id: gabo-worker-design\n" +
	"    role: Design worker.\n" +
	"    skills: [gabo-profile-design]\n" +
	"    tools: [read, search, edit, shell, skills]\n" +
	"    launched_by: main-session\n" +
	"    profile: design\n" +
	"    template: agents/gabo-worker-profile.md\n" +
	"main_session:\n" +
	"  id: gabo-assistant\n" +
	"  role: Main session.\n" +
	"  skills: [gabo-assistant]\n" +
	"  template: agents/gabo-assistant.md\n" +
	"  block: agents/gabo-assistant-block.md\n"

const doneContract = "---\nname: x\n---\n## Done contract\n\n- `go test ./...` exits 0\n"

// newCatalog is a catalog with one profile row (design) and a docs profile
// skill that has no row yet; the gabo-pm and gabo-assistant rows are not profiles.
func newCatalog() *fakeCatalog {
	return &fakeCatalog{files: fstest.MapFS{
		testAgentsFile:                                        {Data: []byte(testAgentsYAML)},
		"gabo-agent-templates/agents/gabo-pm.md":              {Data: []byte("pm\n")},
		"gabo-agent-templates/agents/gabo-worker-profile.md":  {Data: []byte("You are {{id}}.\n")},
		"gabo-agent-templates/agents/gabo-assistant.md":       {Data: []byte("assistant\n")},
		"gabo-agent-templates/agents/gabo-assistant-block.md": {Data: []byte("block\n")},
		"gabo-pm/SKILL.md":                                    {Data: []byte("---\nname: gabo-pm\n---\n")},
		"gabo-assistant/SKILL.md":                             {Data: []byte("---\nname: gabo-assistant\n---\n")},
		"gabo-profile-design/SKILL.md":                        {Data: []byte(doneContract)},
		"gabo-profile-docs/SKILL.md":                          {Data: []byte(doneContract)},
	}}
}

// fakeCatalog is a hand-written Catalog over an in-memory catalog root.
type fakeCatalog struct {
	files  fstest.MapFS
	writes int
}

func (c *fakeCatalog) FS() fs.FS { return c.files }

func (c *fakeCatalog) ReadAgents() ([]byte, error) { return c.files[testAgentsFile].Data, nil }

func (c *fakeCatalog) WriteAgents(data []byte) error {
	c.writes++
	c.files[testAgentsFile] = &fstest.MapFile{Data: data}
	return nil
}

// fakeWaves is a hand-written OpenWaves that answers one fixed usage.
type fakeWaves struct {
	use WaveUse
	err error
}

func (f *fakeWaves) Usage(context.Context, string) (WaveUse, error) { return f.use, f.err }

func TestListReturnsTheProfileRowsOnly(t *testing.T) {
	t.Parallel()
	u := NewUseCase(newCatalog(), &fakeWaves{})
	got, err := u.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 1 || got[0].Profile != "design" || got[0].ID != "gabo-worker-design" ||
		!slices.Equal(got[0].Skills, []string{"gabo-profile-design"}) {
		t.Errorf("List = %+v, want the design profile row only", got)
	}
}

func TestAddAppendsTheRowAfterTheProfileRowsAndKeepsTheRest(t *testing.T) {
	t.Parallel()
	cat := newCatalog()
	ch, err := NewUseCase(cat, &fakeWaves{}).Add(context.Background(), "docs")
	if err != nil {
		t.Fatalf("Add docs: %v", err)
	}
	if ch.ID != "gabo-worker-docs" {
		t.Errorf("Change.ID = %q, want gabo-worker-docs", ch.ID)
	}
	out := string(cat.files[testAgentsFile].Data)
	if !strings.HasPrefix(out, testHeader) {
		t.Errorf("catalog comment lost:\n%s", out)
	}
	design := strings.Index(out, "  - id: gabo-worker-design")
	docs := strings.Index(out, "  - id: gabo-worker-docs")
	main := strings.Index(out, "main_session:")
	if !(design >= 0 && design < docs && docs < main) {
		t.Errorf("row order wrong, want design, docs, main_session:\n%s", out)
	}
	if _, err := agentspec.Load(cat.files); err != nil {
		t.Errorf("agents.yaml after add does not validate: %v", err)
	}
	if cat.writes != 1 {
		t.Errorf("writes = %d, want 1", cat.writes)
	}
}

func TestAddRefusesWithoutWritingWhenTheProfileExistsOrHasNoSkill(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, profile, want string }{
		{"existing profile", "design", "design"},
		{"no profile skill", "math", "gabo-profile-math"},
		{"bad name", "Bad Name", "profile name"},
		{"empty name", "", "profile name"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cat := newCatalog()
			_, err := NewUseCase(cat, &fakeWaves{}).Add(context.Background(), tc.profile)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Add(%q) err = %v, want one naming %q", tc.profile, err, tc.want)
			}
			if cat.writes != 0 {
				t.Errorf("a refused add wrote agents.yaml")
			}
		})
	}
}

func TestRemoveDropsOnlyThatRow(t *testing.T) {
	t.Parallel()
	cat := newCatalog()
	ch, err := NewUseCase(cat, &fakeWaves{}).Remove(context.Background(), "design")
	if err != nil {
		t.Fatalf("Remove design: %v", err)
	}
	if ch.ID != "gabo-worker-design" {
		t.Errorf("Change.ID = %q, want gabo-worker-design", ch.ID)
	}
	out := string(cat.files[testAgentsFile].Data)
	if strings.Contains(out, "gabo-worker-design") || !strings.Contains(out, "  - id: gabo-pm") ||
		!strings.HasPrefix(out, testHeader) || !strings.Contains(out, "main_session:") {
		t.Errorf("remove touched more than the design row:\n%s", out)
	}
	if _, err := agentspec.Load(cat.files); err != nil {
		t.Errorf("agents.yaml after remove does not validate: %v", err)
	}
}

func TestRemoveRefusesWhileAnOpenWaveUsesTheProfile(t *testing.T) {
	t.Parallel()
	cat := newCatalog()
	waves := &fakeWaves{use: WaveUse{Known: true, Tasks: []string{"#1200 T5"}}}
	_, err := NewUseCase(cat, waves).Remove(context.Background(), "design")
	if err == nil || !strings.Contains(err.Error(), "#1200 T5") {
		t.Fatalf("Remove err = %v, want a refusal naming the open-wave task", err)
	}
	if cat.writes != 0 {
		t.Errorf("a refused remove wrote agents.yaml")
	}
}

func TestRemoveProceedsWhenOpenWaveUseIsUnknown(t *testing.T) {
	t.Parallel()
	cat := newCatalog()
	ch, err := NewUseCase(cat, &fakeWaves{use: WaveUse{Known: false, Note: "por conectar"}}).Remove(context.Background(), "design")
	if err != nil {
		t.Fatalf("Remove with unknown open-wave use: %v", err)
	}
	if ch.Note != "open-wave use: por conectar" {
		t.Errorf("Change.Note = %q, want the unknown open-wave note", ch.Note)
	}
}

func TestRemoveUnknownProfileFailsWithoutWriting(t *testing.T) {
	t.Parallel()
	cat := newCatalog()
	if _, err := NewUseCase(cat, &fakeWaves{}).Remove(context.Background(), "math"); err == nil || cat.writes != 0 {
		t.Errorf("Remove of a profile without a row: err = %v, writes = %d", err, cat.writes)
	}
}

func TestAddGivesTheRowTheToolsOfTheDesignProfile(t *testing.T) {
	t.Parallel()
	cat := newCatalog()
	if _, err := NewUseCase(cat, &fakeWaves{}).Add(context.Background(), "docs"); err != nil {
		t.Fatalf("Add docs: %v", err)
	}
	spec, err := agentspec.Load(cat.files)
	if err != nil {
		t.Fatalf("agents.yaml after add does not validate: %v", err)
	}
	var design, docs []string
	for _, a := range spec.Agents {
		switch a.ID {
		case "gabo-worker-design":
			design = a.Tools
		case "gabo-worker-docs":
			docs = a.Tools
		}
	}
	if !slices.Equal(docs, design) || !slices.Contains(docs, "edit") {
		t.Errorf("added row tools = %v, want the design profile tools %v (with edit)", docs, design)
	}
}
