package docstore

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/read"
)

const docRel = "docs/product/intents/0049-x/spec.md"

const original = "# Spec\n\n| status | Draft |\r\n\r\n| accepted by | date | notes |"

// repo makes a repository root with one spec at docRel, mode 0640.
func repo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, filepath.Dir(docRel))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, docRel), []byte(original), 0o640); err != nil {
		t.Fatal(err)
	}
	return root
}

func open(t *testing.T, root string) *Store {
	t.Helper()
	s, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestLoadReturnsTextAndVersion(t *testing.T) {
	root := repo(t)
	doc, err := open(t, root).Load(docRel)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Text != original || doc.Path != docRel || doc.Version != read.VersionOf(original) {
		t.Errorf("Load = %+v", doc)
	}
}

func TestSaveWritesExactTextKeepsModeAndLeavesNoTemporaryFile(t *testing.T) {
	root := repo(t)
	const next = "# Spec\n\n| status | Accepted |\r\n"
	if err := open(t, root).Save(docRel, read.VersionOf(original), next); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, docRel)
	got, _ := os.ReadFile(path)
	if string(got) != next {
		t.Errorf("text = %q, want %q", got, next)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0o640 {
		t.Errorf("mode = %v, want 0640", info.Mode().Perm())
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("directory holds %d entries, want only the document", len(entries))
	}
}

func TestSaveRefusesChangedFile(t *testing.T) {
	root := repo(t)
	path := filepath.Join(root, docRel)
	if err := os.WriteFile(path, []byte("someone else"), 0o640); err != nil {
		t.Fatal(err)
	}
	err := open(t, root).Save(docRel, read.VersionOf(original), "# new\n")
	if !errors.Is(err, read.ErrChanged) {
		t.Fatalf("err = %v, want ErrChanged", err)
	}
	got, _ := os.ReadFile(path)
	if string(got) != "someone else" {
		t.Errorf("the changed file was overwritten: %q", got)
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("directory holds %d entries, want only the document", len(entries))
	}
}

func TestRefusesSymbolicLinkToOutside(t *testing.T) {
	root := repo(t)
	outside := filepath.Join(t.TempDir(), "spec.md")
	if err := os.WriteFile(outside, []byte(original), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, docRel)); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, docRel)); err != nil {
		t.Fatal(err)
	}
	s := open(t, root)
	if _, err := s.Load(docRel); !errors.Is(err, read.ErrUnsafePath) {
		t.Errorf("Load: err = %v, want ErrUnsafePath", err)
	}
	if err := s.Save(docRel, read.VersionOf(original), "# x\n"); !errors.Is(err, read.ErrUnsafePath) {
		t.Errorf("Save: err = %v, want ErrUnsafePath", err)
	}
	got, _ := os.ReadFile(outside)
	if string(got) != original {
		t.Errorf("the file behind the link changed: %q", got)
	}
}

func TestRefusesDirectoryLinkedOutsideRepository(t *testing.T) {
	root := t.TempDir()
	outsideDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(outsideDir, "spec.md"), []byte(original), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "docs", "product", "intents"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideDir, filepath.Join(root, "docs", "product", "intents", "0049-x")); err != nil {
		t.Fatal(err)
	}
	if _, err := open(t, root).Load(docRel); !errors.Is(err, read.ErrUnsafePath) {
		t.Errorf("Load: err = %v, want ErrUnsafePath", err)
	}
}

func TestRefusesPathsOutsideRepository(t *testing.T) {
	root := repo(t)
	s := open(t, root)
	for _, p := range []string{"", "../spec.md", "/etc/hostname", "docs/../../spec.md"} {
		if _, err := s.Load(p); !errors.Is(err, read.ErrUnsafePath) {
			t.Errorf("Load(%q): err = %v, want ErrUnsafePath", p, err)
		}
		if err := s.Save(p, read.VersionOf(original), "# x\n"); !errors.Is(err, read.ErrUnsafePath) {
			t.Errorf("Save(%q): err = %v, want ErrUnsafePath", p, err)
		}
	}
}
