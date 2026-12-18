package osfs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadTreeReturnsEveryFileRelativeToDir(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "skills")
	for rel, data := range map[string]string{
		"gabo-profile-x/SKILL.md":  "x",
		"gabo-profile-x/refs/a.md": "a",
	} {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := FS{}.ReadTree(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || string(got["gabo-profile-x/SKILL.md"]) != "x" || string(got["gabo-profile-x/refs/a.md"]) != "a" {
		t.Fatalf("ReadTree = %q", got)
	}
}

func TestReadTreeOfMissingDirIsEmpty(t *testing.T) {
	t.Parallel()
	got, err := FS{}.ReadTree(filepath.Join(t.TempDir(), "absent"))
	if err != nil || len(got) != 0 {
		t.Fatalf("ReadTree(missing) = %q, %v; want empty and no error", got, err)
	}
}
