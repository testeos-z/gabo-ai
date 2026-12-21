package reviewerchecks

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

const testRoot = "/proj"

// memFiles is an in-memory file system: a map of files and of executable files.
type memFiles struct {
	files map[string][]byte
	exec  map[string]bool
}

func newMem() *memFiles { return &memFiles{files: map[string][]byte{}, exec: map[string]bool{}} }

func (m *memFiles) Lstat(name string) (fs.FileMode, error) {
	if _, ok := m.files[name]; !ok {
		return 0, fs.ErrNotExist
	}
	return 0o644, nil
}

func (m *memFiles) ReadTree(dir string) (map[string][]byte, error) {
	out := map[string][]byte{}
	for p, data := range m.files {
		if rel, ok := strings.CutPrefix(p, dir+"/"); ok {
			out[rel] = data
		}
	}
	return out, nil
}

func (m *memFiles) WriteExecutable(name string, data []byte) error {
	m.files[name] = data
	m.exec[name] = true
	return nil
}

func testBases() []Base {
	return []Base{
		{Name: "markdown-links", Data: []byte("#!/bin/sh\necho links\n")},
		{Name: "throwaway-db", Data: []byte("#!/bin/sh\necho db\n")},
	}
}

func newUC(m *memFiles) *UseCase {
	return NewUseCase(m, func() (string, error) { return testRoot, nil }, testBases())
}

func TestNewWritesAnExecutableCopyOfTheBase(t *testing.T) {
	t.Parallel()
	m := newMem()
	if err := newUC(m).New("links", "markdown-links"); err != nil {
		t.Fatal(err)
	}
	target := testRoot + "/.gabo/review/checks/links"
	if string(m.files[target]) != "#!/bin/sh\necho links\n" {
		t.Fatalf("copy = %q", m.files[target])
	}
	if !m.exec[target] {
		t.Fatal("copy is not executable")
	}
}

func TestNewRefusesAnExistingTargetAndChangesNothing(t *testing.T) {
	t.Parallel()
	m := newMem()
	target := testRoot + "/.gabo/review/checks/links"
	m.files[target] = []byte("edited by the project")
	err := newUC(m).New("links", "markdown-links")
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("error = %v, want already exists", err)
	}
	if string(m.files[target]) != "edited by the project" || m.exec[target] {
		t.Fatal("existing target changed")
	}
}

func TestNewUnknownBaseListsTheBasesAndChangesNothing(t *testing.T) {
	t.Parallel()
	m := newMem()
	err := newUC(m).New("links", "nope")
	if err == nil || !strings.Contains(err.Error(), "markdown-links, throwaway-db") {
		t.Fatalf("error = %v, want the list of bases", err)
	}
	if len(m.files) != 0 {
		t.Fatalf("files written: %v", m.files)
	}
}

func TestNewRejectsANameThatIsNotAFileName(t *testing.T) {
	t.Parallel()
	m := newMem()
	for _, name := range []string{"", "../x", "a/b", ".hidden/x", "links.sh", "Check_links", "check.links"} {
		if err := newUC(m).New(name, "markdown-links"); err == nil {
			t.Errorf("name %q accepted", name)
		}
	}
	if len(m.files) != 0 {
		t.Fatalf("files written: %v", m.files)
	}
}

func TestNewAcceptsTheRunnerNames(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"links", "check-links"} {
		m := newMem()
		if err := newUC(m).New(name, "markdown-links"); err != nil {
			t.Errorf("name %q: New() error = %v, want none", name, err)
		}
	}
}

// The catalog bases are script names a profile can reference, so they follow the same rule.
func TestBaseNamesFollowTheRunnerRule(t *testing.T) {
	t.Parallel()
	for _, b := range Catalog() {
		if !config.ValidScriptName(b.Name) {
			t.Errorf("base %q is not a valid script name", b.Name)
		}
	}
}

func TestListReturnsTheBasesAndTheProjectScripts(t *testing.T) {
	t.Parallel()
	m := newMem()
	m.files[testRoot+"/.gabo/review/checks/links"] = []byte("x")
	m.files[testRoot+"/.gabo/review/checks/zeta"] = []byte("x")
	l, err := newUC(m).List()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(l.Bases, " ") != "markdown-links throwaway-db" {
		t.Fatalf("bases = %v", l.Bases)
	}
	if strings.Join(l.Scripts, " ") != "links zeta" {
		t.Fatalf("scripts = %v", l.Scripts)
	}
}
