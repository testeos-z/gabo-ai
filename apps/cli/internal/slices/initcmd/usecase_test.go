package initcmd

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
)

const (
	root    = "/work/p"
	config  = root + "/gabo.yaml"
	stamp   = root + "/.gabo/VERSION"
	setup   = root + "/.gabo/skills/gabo-setup/SKILL.md"
	coder   = root + "/.gabo/skills/gabo-coder/SKILL.md"
	stale   = root + "/.gabo/skills/old-skill/SKILL.md"
	userCfg = "/home/u/.config/gabo/config.yaml"
	cfgYAML = "repo:\n  name: o/r\nruntimes:\n  coder: claude\n  reviewer: claude\n  assistant: claude\n"
)

// hashFile and catalogHash are the content stamp a current project holds for
// the fixture catalog.
const hashFile = root + "/.gabo/CATALOG_HASH"

func catalogHash() string { return NewUseCase(nil, catalog, Settings{}).contentHash() + "\n" }

// claudeBlock is the engine integration block a run with cfgYAML prints
// for the given project files, as lines; cfgYAML names claude as the
// assistant engine.
func claudeBlock(files map[string]string) []string {
	in := engineconfig.Input{Files: map[string][]byte{}, Version: "1.2.3", Assistants: []string{engineconfig.Claude}}
	for path, data := range files {
		if rel, ok := strings.CutPrefix(path, root+"/"); ok {
			in.Files[rel] = []byte(data)
		}
	}
	r, _ := engineconfig.Integrate(engineconfig.Set("claude"), in)
	return strings.Split(strings.TrimSuffix(r.Render(), "\n"), "\n")
}

// claudeIntegrated is the .claude/settings.json a first run writes.
func claudeIntegrated() string {
	_, w := engineconfig.Integrate(engineconfig.Set("claude"), engineconfig.Input{Files: map[string][]byte{}, Assistants: []string{engineconfig.Claude}})
	return string(w[engineconfig.ClaudeSettings])
}

var catalog = []File{{Path: "gabo-coder/SKILL.md", Data: []byte("coder")}, {Path: "gabo-setup/SKILL.md", Data: []byte("setup")}}

// memStore adds RemoveAll and Lstat to the shared in-memory fake; Modes
// overrides the mode Lstat reports for a path (for example a symlink).
type memStore struct {
	kerneltest.FS
	Removed []string
	Modes   map[string]fs.FileMode
}

func (m *memStore) Lstat(name string) (fs.FileMode, error) {
	if mode, ok := m.Modes[name]; ok {
		return mode, nil
	}
	if _, ok := m.Files[name]; ok {
		return 0, nil
	}
	for f := range m.Files {
		if strings.HasPrefix(f, name+"/") {
			return fs.ModeDir, nil
		}
	}
	return 0, &fs.PathError{Op: "lstat", Path: name, Err: fs.ErrNotExist}
}

func (m *memStore) RemoveAll(dir string) error {
	m.Removed = append(m.Removed, dir)
	for name := range m.Files {
		if strings.HasPrefix(name, dir+"/") {
			delete(m.Files, name)
		}
	}
	return nil
}

func (m *memStore) ReadTree(dir string) (map[string][]byte, error) {
	out := map[string][]byte{}
	for name, data := range m.Files {
		if rest, ok := strings.CutPrefix(name, dir+"/"); ok {
			out[rest] = []byte(data)
		}
	}
	return out, nil
}

func newStore(files map[string]string) *memStore {
	return &memStore{FS: kerneltest.FS{Files: files}}
}

func run(t *testing.T, s *memStore, version string) (Output, error) {
	t.Helper()
	return NewUseCase(s, catalog, Settings{ProjectDir: root, Version: version}).Run(context.Background())
}

func joined(out Output) string { return strings.Join(out.Lines, "\n") }

// assertCatalog checks the copy holds exactly the embedded catalog and stamp.
func assertCatalog(t *testing.T, s *memStore, version string) {
	t.Helper()
	if s.Files[setup] != "setup" || s.Files[coder] != "coder" {
		t.Fatalf("catalog copy = %q, %q", s.Files[setup], s.Files[coder])
	}
	if _, ok := s.Files[stale]; ok {
		t.Fatal("stale catalog file kept")
	}
	if got := s.Files[stamp]; got != version+"\n" {
		t.Fatalf("stamp = %q, want %q", got, version+"\n")
	}
}

func TestFreshProjectCopiesCatalogAndStamp(t *testing.T) {
	t.Parallel()
	s := newStore(map[string]string{userCfg: "user"})
	out, err := run(t, s, "1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	assertCatalog(t, s, "1.2.3")
	if _, ok := s.Files[config]; ok {
		t.Fatal("init created gabo.yaml")
	}
	if s.Files[userCfg] != "user" {
		t.Fatal("init changed the global user file")
	}
	for _, w := range s.Writes {
		if !strings.HasPrefix(w, root+"/.gabo/") {
			t.Fatalf("write outside .gabo/: %s", w)
		}
	}
	if last := out.Lines[len(out.Lines)-1]; last != "next: open your agent in this project and paste this prompt" {
		t.Fatalf("last line = %q\n%s", last, joined(out))
	}
}

func TestSameVersionProducesSameFiles(t *testing.T) {
	t.Parallel()
	a, b := newStore(nil), newStore(nil)
	if _, err := run(t, a, "1.2.3"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, b, "1.2.3"); err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(a.Files, b.Files) {
		t.Fatalf("files differ:\n%v\n%v", a.Files, b.Files)
	}
}

// Older or missing stamp refreshes the catalog, with or without a config,
// and never touches the config.
func TestOlderOrMissingStampRefreshesCatalog(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		files  map[string]string
		before string
	}{
		{"older stamp with config", map[string]string{config: cfgYAML, stamp: "1.2.2\n", stale: "old"}, "1.2.2"},
		{"older minor", map[string]string{config: cfgYAML, stamp: "0.9.10\n", stale: "old"}, "0.9.10"},
		{"missing stamp with config", map[string]string{config: cfgYAML, stale: "old"}, "none"},
		{"older stamp without config", map[string]string{stamp: "1.0.0\n", stale: "old"}, "1.0.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newStore(maps.Clone(tt.files))
			_, hadConfig := tt.files[config]
			out, err := run(t, s, "1.2.3")
			if err != nil {
				t.Fatal(err)
			}
			assertCatalog(t, s, "1.2.3")
			if got, ok := s.Files[config]; ok != hadConfig || (ok && got != cfgYAML) {
				t.Fatalf("config = %q (present %v)", got, ok)
			}
			want := []string{
				"catalog updated " + tt.before + " → 1.2.3",
				"next: ask your agent to rebuild the agents, then run gabo check",
			}
			if hadConfig {
				want = append(want, claudeBlock(tt.files)...)
			}
			if joined(out) != strings.Join(want, "\n") {
				t.Fatalf("output:\n%s", joined(out))
			}
		})
	}
}

func TestMatchingStampChangesNothing(t *testing.T) {
	t.Parallel()
	integrated := map[string]string{config: cfgYAML, claudeFile: claudeIntegrated()}
	for _, tt := range []struct {
		files map[string]string
		after []string
	}{
		{integrated, claudeBlock(integrated)},
		{map[string]string{}, nil},
	} {
		s := newStore(tt.files)
		if _, err := run(t, s, "1.2.3"); err != nil {
			t.Fatal(err)
		}
		s.Writes, s.Removed = nil, nil
		before := maps.Clone(s.Files)
		out, err := run(t, s, "v1.2.3")
		if err != nil {
			t.Fatal(err)
		}
		if len(s.Writes) != 0 || len(s.Removed) != 0 || !maps.Equal(s.Files, before) {
			t.Fatalf("writes %v removed %v", s.Writes, s.Removed)
		}
		want := append([]string{"catalog is current (1.2.3); nothing changed"}, tt.after...)
		if joined(out) != strings.Join(want, "\n") {
			t.Fatalf("output:\n%s", joined(out))
		}
	}
}

// runWith runs init with a given embedded catalog.
func runWith(t *testing.T, s *memStore, files []File, version string) (Output, error) {
	t.Helper()
	return NewUseCase(s, files, Settings{ProjectDir: root, Version: version}).Run(context.Background())
}

// Equal stamp but a catalog that differs from the embedded one: init refreshes
// the copy and says so (issue #524).
func TestSameVersionDifferentContentRefreshesCatalog(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name  string
		files map[string]string
		next  []File
	}{
		{"changed file", map[string]string{config: cfgYAML}, []File{{Path: "gabo-coder/SKILL.md", Data: []byte("coder v2")}, catalog[1]}},
		{"removed file", nil, catalog[:1]},
		{"added file", nil, append(slices.Clone(catalog), File{Path: "gabo-new/SKILL.md", Data: []byte("new")})},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newStore(maps.Clone(tt.files))
			if _, err := run(t, s, "1.2.3"); err != nil {
				t.Fatal(err)
			}
			files := maps.Clone(s.Files)
			out, err := runWith(t, s, tt.next, "1.2.3")
			if err != nil {
				t.Fatal(err)
			}
			if len(s.Removed) == 0 || s.Removed[len(s.Removed)-1] != root+"/.gabo/skills" {
				t.Fatalf("catalog dir not replaced: %v", s.Removed)
			}
			for _, f := range tt.next {
				if got := s.Files[root+"/.gabo/skills/"+f.Path]; got != string(f.Data) {
					t.Fatalf("%s = %q, want %q", f.Path, got, f.Data)
				}
			}
			for _, old := range catalog {
				if !slices.ContainsFunc(tt.next, func(f File) bool { return f.Path == old.Path }) {
					if _, ok := s.Files[root+"/.gabo/skills/"+old.Path]; ok {
						t.Fatalf("stale %s kept", old.Path)
					}
				}
			}
			if got := s.Files[stamp]; got != "1.2.3\n" {
				t.Fatalf("stamp = %q", got)
			}
			want := []string{
				"catalog refreshed 1.2.3: content differs from the embedded catalog",
				"next: ask your agent to rebuild the agents, then run gabo check",
			}
			if tt.files != nil {
				want = append(want, claudeBlock(files)...)
			}
			if joined(out) != strings.Join(want, "\n") {
				t.Fatalf("output:\n%s", joined(out))
			}
			// The refresh is stable: a second run with the same catalog is a no-op.
			before := maps.Clone(s.Files)
			writes := len(s.Writes)
			out, err = runWith(t, s, tt.next, "1.2.3")
			if err != nil {
				t.Fatal(err)
			}
			if len(s.Writes) != writes || !maps.Equal(s.Files, before) {
				t.Fatalf("second run wrote %v", s.Writes[writes:])
			}
			if !strings.HasPrefix(joined(out), "catalog is current (1.2.3); nothing changed") {
				t.Fatalf("second output:\n%s", joined(out))
			}
		})
	}
}

// A project stamped with the binary version but never given a content
// stamp (copied by an older gabo) is refreshed once, then stays current.
func TestSameVersionWithoutContentStampRefreshesOnce(t *testing.T) {
	t.Parallel()
	s := newStore(map[string]string{stamp: "1.2.3\n", setup: "setup", coder: "coder"})
	out, err := run(t, s, "1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(joined(out), "catalog refreshed 1.2.3: content differs from the embedded catalog") {
		t.Fatalf("output:\n%s", joined(out))
	}
	out, err = run(t, s, "1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	if joined(out) != "catalog is current (1.2.3); nothing changed" {
		t.Fatalf("second output:\n%s", joined(out))
	}
}

func TestNewerStampChangesNothingAndFails(t *testing.T) {
	t.Parallel()
	for _, files := range []map[string]string{
		{config: cfgYAML, stamp: "1.10.0\n", setup: "newer"},
		{stamp: "2.0.0\n"},
	} {
		s := newStore(files)
		before := maps.Clone(s.Files)
		_, err := run(t, s, "1.2.3")
		if err == nil {
			t.Fatal("newer stamp accepted")
		}
		if len(s.Writes) != 0 || len(s.Removed) != 0 || !maps.Equal(s.Files, before) {
			t.Fatalf("writes %v removed %v", s.Writes, s.Removed)
		}
		w := strings.TrimSpace(files[stamp])
		for _, want := range []string{
			"catalog version " + w + " is newer than gabo 1.2.3",
			"go install github.com/testeos-z/gabo-ai/apps/cli/cmd/gabo@v" + w,
		} {
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("error %q lacks %q", err, want)
			}
		}
	}
}

func TestUnusableVersionsChangeNothing(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, version string
		files         map[string]string
		want          string
	}{
		{"dev binary", "dev", map[string]string{}, `binary version "dev"`},
		{"vcs pseudo-version", "v1.4.1-0.20261027120000-abc123def456+dirty", map[string]string{}, `binary version "v1.4.1-0.20261027120000-abc123def456+dirty"`},
		{"garbage stamp", "1.2.3", map[string]string{stamp: "latest\n"}, `.gabo/VERSION holds "latest"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newStore(tt.files)
			_, err := run(t, s, tt.version)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want %q", err, tt.want)
			}
			if len(s.Writes) != 0 || len(s.Removed) != 0 {
				t.Fatalf("writes %v removed %v", s.Writes, s.Removed)
			}
		})
	}
}

// gabo no longer ships an MCP server (T042) nor places skills in runtime
// folders (T039): every write stays under .gabo/.
func TestWritesNoRuntimeFoldersNorMCP(t *testing.T) {
	t.Parallel()
	s := newStore(nil)
	out, err := run(t, s, "1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range s.Writes {
		if strings.Contains(w, "/.claude/") || strings.Contains(w, "/.pi/") {
			t.Fatalf("runtime folder write: %s", w)
		}
	}
	if strings.Contains(strings.ToLower(joined(out)), "mcp") {
		t.Fatalf("output mentions MCP:\n%s", joined(out))
	}
}

// A symlinked .gabo, .gabo/skills or stamp would make init delete or write
// outside the project, so init refuses before any change.
func TestRefusesSymlinkedCatalogPaths(t *testing.T) {
	t.Parallel()
	for _, p := range []string{root + "/.gabo", root + "/.gabo/skills", root + "/.gabo/agents", stamp} {
		for _, files := range []map[string]string{{}, {config: cfgYAML}} {
			s := newStore(files)
			s.Modes = map[string]fs.FileMode{p: fs.ModeSymlink}
			_, err := run(t, s, "1.2.3")
			if err == nil || !strings.Contains(err.Error(), "symlink") {
				t.Fatalf("%s: err = %v", p, err)
			}
			if len(s.Writes) != 0 || len(s.Removed) != 0 {
				t.Fatalf("%s: writes %v removed %v", p, s.Writes, s.Removed)
			}
		}
	}
	s := newStore(nil)
	s.Modes = map[string]fs.FileMode{root + "/.gabo": 0}
	if _, err := run(t, s, "1.2.3"); err == nil || len(s.Writes) != 0 {
		t.Fatalf(".gabo as a file: err %v writes %v", err, s.Writes)
	}
}

// TestSetupPromptPrintedOnlyOnFreshProject: a fresh project gets the setup
// prompt verbatim right after the next step; any other run never prints it,
// and init writes it nowhere (TRD 9.4, D25).
func TestSetupPromptPrintedOnlyOnFreshProject(t *testing.T) {
	t.Parallel()
	const prompt = "Set up gabo-ai.\n\n1. Run gabo init.\n"
	runWith := func(s *memStore) (Output, error) {
		return NewUseCase(s, catalog, Settings{ProjectDir: root, Version: "1.2.3", SetupPrompt: prompt}).Run(context.Background())
	}
	s := newStore(map[string]string{})
	out, err := runWith(s)
	if err != nil {
		t.Fatal(err)
	}
	want := "catalog copied to .gabo/skills (1.2.3)\n" +
		noConfigLine + "\n" +
		"next: open your agent in this project and paste this prompt\n" + prompt
	if got := joined(out) + "\n"; got != want {
		t.Fatalf("output:\n%q\nwant:\n%q", got, want)
	}
	for name, data := range s.Files {
		if strings.Contains(data, "Set up gabo-ai") {
			t.Fatalf("init wrote the prompt to %s", name)
		}
	}
	for name, files := range map[string]map[string]string{
		"config without stamp":   {config: cfgYAML},
		"config, older stamp":    {config: cfgYAML, stamp: "1.2.2\n"},
		"config, matching stamp": {config: cfgYAML, stamp: "1.2.3\n", hashFile: catalogHash()},
		"stamp without config":   {stamp: "1.2.3\n", hashFile: catalogHash()},
	} {
		out, err := runWith(newStore(files))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if strings.Contains(joined(out), "Set up gabo-ai") {
			t.Fatalf("%s: prompt printed:\n%s", name, joined(out))
		}
	}
}

// S10: the engine step runs on every path with a gabo.yaml (missing,
// older and current stamp) and its block ends the output; gabo.yaml is
// never changed.
func TestEngineStepRunsOnEveryPathWithConfig(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		files   map[string]string
		catalog []string
	}{
		{"missing stamp", map[string]string{config: cfgYAML}, []string{"catalog updated none → 1.2.3", "next: ask your agent to rebuild the agents, then run gabo check"}},
		{"older stamp", map[string]string{config: cfgYAML, stamp: "1.2.2\n"}, []string{"catalog updated 1.2.2 → 1.2.3", "next: ask your agent to rebuild the agents, then run gabo check"}},
		{"current stamp", map[string]string{config: cfgYAML, stamp: "1.2.3\n", hashFile: catalogHash()}, []string{"catalog is current (1.2.3); nothing changed"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newStore(maps.Clone(tt.files))
			out, err := run(t, s, "1.2.3")
			if err != nil {
				t.Fatal(err)
			}
			want := append(append([]string(nil), tt.catalog...), claudeBlock(tt.files)...)
			if joined(out) != strings.Join(want, "\n") {
				t.Fatalf("output:\n%s\nwant:\n%s", joined(out), strings.Join(want, "\n"))
			}
			if s.Files[claudeFile] != claudeIntegrated() {
				t.Fatalf("%s = %q", claudeFile, s.Files[claudeFile])
			}
			if s.Files[config] != cfgYAML || s.Files[stamp] != "1.2.3\n" {
				t.Fatalf("config %q stamp %q", s.Files[config], s.Files[stamp])
			}
		})
	}
}

// S10: a fresh project writes no engine file and says why right before the
// setup prompt.
func TestFreshProjectWritesNoEngineFile(t *testing.T) {
	t.Parallel()
	s := newStore(map[string]string{})
	out, err := NewUseCase(s, catalog, Settings{ProjectDir: root, Version: "1.2.3", SetupPrompt: "PROMPT\n"}).Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range s.Writes {
		if !strings.HasPrefix(w, root+"/.gabo/") {
			t.Fatalf("write outside .gabo/: %s", w)
		}
	}
	i := slices.Index(out.Lines, "next: open your agent in this project and paste this prompt")
	if i < 1 || out.Lines[i-1] != "engine integration: no gabo.yaml yet; after your agent writes it, run gabo init again" {
		t.Fatalf("output:\n%s", joined(out))
	}
}

// S10: a gabo.yaml that is not YAML or has no runtimes mapping gets one
// ✗ gabo.yaml: line, no engine file and an error, after the catalog step.
func TestUnreadableConfigFailsWithoutEngineFiles(t *testing.T) {
	t.Parallel()
	for name, cfg := range map[string]string{
		"not yaml":         "runtimes: [\n",
		"no runtimes":      "repo:\n  name: o/r\n",
		"runtimes scalar":  "runtimes: claude\n",
		"runtimes list":    "runtimes:\n  - claude\n",
		"empty":            "",
		"runtime not text": "runtimes:\n  coder: {a: b}\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := newStore(map[string]string{config: cfg, stamp: "1.2.2\n"})
			out, err := run(t, s, "1.2.3")
			if !errors.Is(err, ErrEngineFailures) {
				t.Fatalf("err = %v, want ErrEngineFailures", err)
			}
			var bad []string
			for _, l := range out.Lines {
				if strings.Contains(l, "✗") {
					bad = append(bad, l)
				}
			}
			if len(bad) != 1 || !strings.HasPrefix(bad[0], "✗ gabo.yaml: ") {
				t.Fatalf("✗ lines = %q\n%s", bad, joined(out))
			}
			for _, w := range s.Writes {
				if !strings.HasPrefix(w, root+"/.gabo/") {
					t.Fatalf("write outside .gabo/: %s", w)
				}
			}
			if s.Files[config] != cfg || s.Files[stamp] != "1.2.3\n" {
				t.Fatalf("config %q stamp %q", s.Files[config], s.Files[stamp])
			}
		})
	}
}

// S5 through Run: a symlinked .claude is refused with one ✗ line, codex is
// still written, the stamp is still written and the run fails after the
// report.
func TestSymlinkedEngineDirFailsAfterTheReport(t *testing.T) {
	t.Parallel()
	cfg := "runtimes:\n  coder: codex\n  reviewer: claude\n  assistant: claude\n"
	s := newStore(map[string]string{config: cfg, stamp: "1.2.2\n"})
	s.Modes = map[string]fs.FileMode{root + "/.claude": fs.ModeSymlink}
	out, err := run(t, s, "1.2.3")
	if !errors.Is(err, ErrEngineFailures) {
		t.Fatalf("err = %v", err)
	}
	if s.Files[stamp] != "1.2.3\n" || s.Files[config] != cfg {
		t.Fatalf("stamp %q config %q", s.Files[stamp], s.Files[config])
	}
	if _, ok := s.Files[claudeFile]; ok || !slices.Contains(s.Writes, codexFile) {
		t.Fatalf("writes = %v", s.Writes)
	}
	text := joined(out)
	if strings.Count(text, "✗") != 1 || !strings.Contains(text, "✗ .claude/settings.json: .claude is a symlink") {
		t.Fatalf("output:\n%s", text)
	}
	if !strings.Contains(text, "engine integration:\n  claude:") || !strings.Contains(text, "\n  codex:\n") {
		t.Fatalf("report missing sections:\n%s", text)
	}
}
