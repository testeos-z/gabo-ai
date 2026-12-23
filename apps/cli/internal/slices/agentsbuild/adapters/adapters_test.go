package adapters

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
)

// S12: Read gives back what Write and Link put, a link as its target. A path
// that is missing reads as fs.ErrNotExist, and a path through a symlinked
// directory is refused: the bytes outside the project are never read.
func TestDiskReadsBackWithoutFollowingLinks(t *testing.T) {
	t.Parallel()
	root, outside := t.TempDir(), t.TempDir()
	d := Disk{Root: root}
	if err := d.Write("a.md", []byte("gabo")); err != nil {
		t.Fatal(err)
	}
	if err := d.Link("l.md", "a.md"); err != nil {
		t.Fatal(err)
	}
	if n, err := d.Read("a.md"); err != nil || string(n.Data) != "gabo" || n.Link != "" {
		t.Fatalf("file read = %+v, %v", n, err)
	}
	if n, err := d.Read("l.md"); err != nil || n.Link != "a.md" || len(n.Data) != 0 {
		t.Fatalf("link read = %+v, %v", n, err)
	}
	if _, err := d.Read("missing.md"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing read error = %v, want fs.ErrNotExist", err)
	}
	victim := filepath.Join(outside, "victim")
	if err := os.WriteFile(victim, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, ".claude")); err != nil {
		t.Fatal(err)
	}
	if n, err := d.Read(".claude/victim"); err == nil {
		t.Fatalf("read through a symlinked directory = %+v; it must be refused", n)
	}
	if err := os.Symlink(victim, filepath.Join(root, "out.md")); err != nil {
		t.Fatal(err)
	}
	if n, err := d.Read("out.md"); err != nil || n.Link != victim || len(n.Data) != 0 {
		t.Fatalf("link to outside read = %+v, %v; want its target and no bytes", n, err)
	}
}

// S23: Remove deletes a file or a link, never a directory, even an empty one.
func TestDiskRemoveRefusesDirectories(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	dir := filepath.Join(root, ".pi/skills/gabo-dir")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := (Disk{Root: root}).Remove(".pi/skills/gabo-dir"); err == nil {
		t.Fatal("an empty directory was removed")
	}
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
		t.Fatalf("directory after the refused remove = %v, %v", info, err)
	}
}

func readFile(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestDiskWritesFilesAndLinksWithTheirParents(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	d := Disk{Root: root}
	for _, data := range []string{"long first content", "two"} {
		if err := d.Write(".claude/agents/a.md", []byte(data)); err != nil {
			t.Fatal(err)
		}
	}
	if got := readFile(t, filepath.Join(root, ".claude/agents/a.md")); got != "two" {
		t.Fatalf("file = %q", got)
	}
	for range 2 { // a rerun replaces the link
		if err := d.Link(".agents/skills/x", "../../.gabo/skills/x"); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := os.Readlink(filepath.Join(root, ".agents/skills/x")); err != nil || got != "../../.gabo/skills/x" {
		t.Fatalf("link = %q, %v", got, err)
	}
	entries, err := os.ReadDir(filepath.Join(root, ".claude/agents"))
	if err != nil || len(entries) != 1 {
		t.Fatalf("leftover temp files: %v, %v", entries, err)
	}
}

// Remove deletes a link inside the project and refuses to leave it through
// a symlinked directory or a ".." path.
func TestDiskRemovesALinkInsideTheProject(t *testing.T) {
	t.Parallel()
	root, outside := t.TempDir(), t.TempDir()
	d := Disk{Root: root}
	if err := d.Link(".pi/skills/gabo-x", "../../.gabo/skills/gabo-x"); err != nil {
		t.Fatal(err)
	}
	if err := d.Remove(".pi/skills/gabo-x"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(root, ".pi/skills/gabo-x")); !os.IsNotExist(err) {
		t.Fatalf("link still there: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(root, ".claude")); err != nil {
		t.Fatal(err)
	}
	victim := filepath.Join(outside, "victim")
	if err := os.WriteFile(victim, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if d.Remove(".claude/victim") == nil || d.Remove("../victim") == nil {
		t.Fatal("a remove left the project")
	}
	if readFile(t, victim) != "mine" {
		t.Fatal("the remove followed the symlink")
	}
}

// A link at an agent path is replaced; its target, which gabo does not own,
// keeps its bytes.
func TestDiskReplacesALinkInsteadOfItsTarget(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	target := filepath.Join(root, "mine.md")
	if err := os.WriteFile(target, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("mine.md", filepath.Join(root, "a.md")); err != nil {
		t.Fatal(err)
	}
	if err := (Disk{Root: root}).Write("a.md", []byte("gabo")); err != nil {
		t.Fatal(err)
	}
	if readFile(t, target) != "mine" || readFile(t, filepath.Join(root, "a.md")) != "gabo" {
		t.Fatal("the write followed the link")
	}
}

func TestDiskNeverLeavesTheProject(t *testing.T) {
	t.Parallel()
	root, outside := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, ".claude")); err != nil {
		t.Fatal(err)
	}
	d := Disk{Root: root}
	if d.Write(".claude/a.md", nil) == nil || d.Write("../a.md", nil) == nil || d.Link(".claude/a.md", "x") == nil {
		t.Fatal("a write left the project")
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Fatalf("outside dir holds %v", entries)
	}
}

// The lock is written like every other file: inside the project only, and
// replacing a link instead of following it.
func TestLockNeverLeavesTheProject(t *testing.T) {
	t.Parallel()
	h := agentslock.Hash(nil)
	rows := []agentslock.Row{{Path: "a.md", Engine: "pi", Agent: "a", GaboVersion: "1", RecipeHash: h, SHA256: h}}

	root, outside := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, ".gabo")); err != nil {
		t.Fatal(err)
	}
	if NewLock(root).Save(rows) == nil {
		t.Error("the lock was saved through a symlinked .gabo")
	}

	root = t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".gabo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "lock"), filepath.Join(root, agentslock.Path)); err != nil {
		t.Fatal(err)
	}
	if err := NewLock(root).Save(rows); err != nil {
		t.Fatal(err)
	}
	if got, err := NewLock(root).Load(); err != nil || len(got) != 1 || got[0] != rows[0] {
		t.Fatalf("Load = %+v, %v", got, err)
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Fatalf("outside dir holds %v", entries)
	}
	if got, err := NewLock(t.TempDir()).Load(); err != nil || len(got) != 0 {
		t.Fatalf("absent lock = %v, %v", got, err)
	}
}

// TestRenderersOwnTheirD3Paths pins each registered renderer to the agent
// directory and extension of its engine (intent 0047 D3).
func TestRenderersOwnTheirD3Paths(t *testing.T) {
	t.Parallel()
	owned := map[string][2]string{
		"claude": {".claude/agents", ".md"}, "opencode": {".opencode/agents", ".md"},
		"codex": {".codex/agents", ".toml"}, "pi": {".pi/agents", ".md"},
	}
	seen := map[string]bool{}
	for _, r := range Renderers() {
		e := r.Engine()
		if seen[e.Name] {
			t.Errorf("two renderers for %s", e.Name)
		}
		seen[e.Name] = true
		if want, ok := owned[e.Name]; !ok || want != [2]string{e.AgentDir, e.Ext} {
			t.Errorf("%s renders %s/*%s, want %v", e.Name, e.AgentDir, e.Ext, want)
		}
	}
}
