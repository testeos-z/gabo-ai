package agentsbuild_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild/agentsbuildtest"
)

const (
	migStamp    = "20261222T100000Z"
	migWorker   = ".claude/agents/gabo-worker-coder.md"
	migOld      = "---\nname: gabo-worker-coder\ngabo-version: 0.22.0\n---\nold body\n"
	migUnstamp  = "hand written, no stamp\n"
	migLockBody = "old body" // what the lock row hashes for migWorker
)

// migRow is the lock row init wrote for path with the bytes data.
func migRow(path, agent, data string) agentslock.Row {
	return agentslock.Row{
		Path: path, Engine: "claude", Agent: agent, GaboVersion: "0.22.0",
		RecipeHash: agentslock.Hash([]byte("recipe")), SHA256: agentslock.Hash([]byte(data)),
		BodyMode: agentslock.Pointer,
	}
}

// migLock encodes the lock file holding rows.
func migLock(t *testing.T, rows ...agentslock.Row) string {
	t.Helper()
	data, err := agentslock.Encode(rows)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// migrate loads and computes the build of p as init does, then migrates it.
func migrate(t *testing.T, p *agentsbuildtest.Project, opt agentsbuild.MigrateOptions) agentsbuild.Migration {
	t.Helper()
	in, err := agentsbuild.Load(p.Tree, fakes(), "0.23.0")
	if err != nil {
		t.Fatal(err)
	}
	set, err := agentsbuild.Compute(in, "")
	if err != nil {
		t.Fatal(err)
	}
	return agentsbuild.Migrate(in, set, opt)
}

func migReplaces(set agentsbuild.Set, path string) bool {
	for _, f := range set.Files {
		if f.Path == path {
			return true
		}
	}
	return false
}

func TestMigrateReplacesUntouchedLockedFile(t *testing.T) {
	t.Parallel()
	lock := migLock(t, migRow(migWorker, "gabo-worker-coder", migLockBody))
	p := project(map[string]string{migWorker: migLockBody, agentslock.Path: lock})
	m := migrate(t, p, agentsbuild.MigrateOptions{Stamp: migStamp})
	if !migReplaces(m.Set, migWorker) || len(m.Kept) != 0 {
		t.Fatalf("untouched locked file: replaced = %v, kept = %v; want replaced and none kept", migReplaces(m.Set, migWorker), m.Kept)
	}
}

func TestMigrateKeepsEditedLockedFileWithWarning(t *testing.T) {
	t.Parallel()
	lock := migLock(t, migRow(migWorker, "gabo-worker-coder", migLockBody))
	p := project(map[string]string{migWorker: "edited by hand\n", agentslock.Path: lock})
	m := migrate(t, p, agentsbuild.MigrateOptions{Stamp: migStamp})
	if migReplaces(m.Set, migWorker) {
		t.Fatal("an edited locked file was replaced; S15 keeps it")
	}
	if !slices.Equal(m.Kept, []string{migWorker}) {
		t.Fatalf("kept = %v, want [%s]", m.Kept, migWorker)
	}
	want := migWorker + " edited since the last build; left unchanged"
	if !slices.Contains(m.Set.Notes, want) {
		t.Fatalf("notes = %v, want %q", m.Set.Notes, want)
	}
}

func TestMigrateKeepsPrelockStampedFileWithoutFlag(t *testing.T) {
	t.Parallel()
	p := project(map[string]string{migWorker: migOld})
	m := migrate(t, p, agentsbuild.MigrateOptions{Stamp: migStamp})
	if migReplaces(m.Set, migWorker) || !slices.Equal(m.Kept, []string{migWorker}) {
		t.Fatalf("pre-lock file without the flag: kept = %v; want kept", m.Kept)
	}
	if len(m.Backup) != 0 {
		t.Fatalf("backup = %v without --replace-prelock; want none", m.Backup)
	}
	if !slices.ContainsFunc(m.Set.Notes, func(n string) bool {
		return strings.HasPrefix(n, migWorker+" built before agents.lock")
	}) {
		t.Fatalf("notes = %v, want the built-before-agents.lock warning", m.Set.Notes)
	}
}

func TestMigrateReplacesPrelockStampedFileWithFlagAndBacksItUp(t *testing.T) {
	t.Parallel()
	p := project(map[string]string{migWorker: migOld})
	m := migrate(t, p, agentsbuild.MigrateOptions{ReplacePrelock: true, Stamp: migStamp})
	if !migReplaces(m.Set, migWorker) || len(m.Kept) != 0 {
		t.Fatalf("pre-lock file with the flag: kept = %v; want replaced", m.Kept)
	}
	if got := string(m.Backup[migWorker]); got != migOld {
		t.Fatalf("backup of %s = %q, want the old bytes", migWorker, got)
	}
	if !slices.ContainsFunc(m.Set.Notes, func(n string) bool {
		return strings.HasPrefix(n, migWorker+" built before agents.lock; replaced") &&
			strings.Contains(n, agentsbuild.BackupDir(migStamp))
	}) {
		t.Fatalf("notes = %v, want the replaced warning naming %s", m.Set.Notes, agentsbuild.BackupDir(migStamp))
	}
}

func TestMigrateKeepsUnlockedFileWithoutStamp(t *testing.T) {
	t.Parallel()
	p := project(map[string]string{migWorker: migUnstamp})
	m := migrate(t, p, agentsbuild.MigrateOptions{ReplacePrelock: true, Stamp: migStamp})
	if migReplaces(m.Set, migWorker) || !slices.Equal(m.Kept, []string{migWorker}) {
		t.Fatalf("file with no row and no stamp: kept = %v; want kept even with the flag", m.Kept)
	}
	if !slices.ContainsFunc(m.Set.Notes, func(n string) bool {
		return strings.HasPrefix(n, migWorker) && strings.Contains(n, "is not in agents.lock")
	}) {
		t.Fatalf("notes = %v, want the not-in-agents.lock warning", m.Set.Notes)
	}
}

func TestBackupDirIsOneFolderPerRun(t *testing.T) {
	t.Parallel()
	if got, want := agentsbuild.BackupDir(migStamp), ".gabo/backup/agents-"+migStamp; got != want {
		t.Fatalf("BackupDir = %q, want %q", got, want)
	}
}

func TestBackupWritesEveryFileUnderTheRunFolder(t *testing.T) {
	t.Parallel()
	p := &agentsbuildtest.Project{Tree: fstest.MapFS{}}
	dir, err := agentsbuild.Backup(p, migStamp, map[string][]byte{
		migWorker:              []byte("a"),
		".codex/agents/x.toml": []byte("b"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if dir != agentsbuild.BackupDir(migStamp) {
		t.Fatalf("dir = %q, want %q", dir, agentsbuild.BackupDir(migStamp))
	}
	want := []string{dir + "/.claude/agents/gabo-worker-coder.md", dir + "/.codex/agents/x.toml"}
	if !slices.Equal(p.Writes, want) {
		t.Fatalf("writes = %v, want %v", p.Writes, want)
	}
	if got := string(p.Tree[want[0]].Data); got != "a" {
		t.Fatalf("backup content = %q, want a", got)
	}
}

// S12: a backup copy that reads back differently fails the backup, naming the
// file, before the file it copies is replaced.
func TestBackupReadsBackEachCopy(t *testing.T) {
	t.Parallel()
	p := project(nil)
	p.Mangle = map[string][]byte{agentsbuild.BackupDir(migStamp) + "/" + migWorker: []byte("not the copy")}
	_, err := agentsbuild.Backup(p, migStamp, map[string][]byte{migWorker: []byte(migOld)})
	if err == nil || !strings.Contains(err.Error(), migWorker) {
		t.Fatalf("Backup error = %v, want a read-back failure naming %s", err, migWorker)
	}
}

func TestLoadReadsEveryRenderedPath(t *testing.T) {
	t.Parallel()
	const unlocked = ".claude/agents/gabo-coder.md"
	p := project(map[string]string{unlocked: migUnstamp})
	in, err := agentsbuild.Load(p.Tree, fakes(), "0.23.0")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := in.Current[unlocked]; !ok {
		t.Fatalf("Load did not read %s, a path with no lock row that the build renders", unlocked)
	}
}

// D18 (b, c): Load reads every path the build writes, so the migration sees
// each one: a pre-lock file, an unlocked file, the CLAUDE.md link and a skill
// link.
func TestLoadReadsEveryPathTheBuildWrites(t *testing.T) {
	t.Parallel()
	p := project(map[string]string{migWorker: migOld, ".claude/agents/gabo-coder.md": migUnstamp})
	link(p, "CLAUDE.md", "AGENTS.md")
	link(p, ".claude/skills/gabo-coder", "../../.gabo/skills/gabo-coder")
	in, err := agentsbuild.Load(p.Tree, fakes(), "0.23.0")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{migWorker, ".claude/agents/gabo-coder.md", "CLAUDE.md", ".claude/skills/gabo-coder"} {
		if _, ok := in.Current[path]; !ok {
			t.Errorf("Load did not read %s", path)
		}
	}
	if n := in.Current["CLAUDE.md"]; n.Link != "AGENTS.md" {
		t.Errorf("CLAUDE.md = %+v, want its link target", n)
	}
}

func TestLoadRefusesLinkOutOfProject(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "gabo-coder.md"), []byte(migUnstamp), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, f := range project(nil).Tree {
		full := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, f.Data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Only the agent directory is a link: a link at .claude would also break
	// the managed skill directories, which Load reads as well (T13).
	if err := os.Mkdir(filepath.Join(dir, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, ".claude", "agents")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	const linked = ".claude/agents/gabo-coder.md"
	in, err := agentsbuild.Load(root.FS(), fakes(), "0.23.0")
	if err != nil {
		t.Fatalf("Load: %v; a rendered path behind a link is recorded, not fatal", err)
	}
	if n, ok := in.Current[linked]; ok {
		t.Fatalf("Load read %s through a link that leaves the project: %q", linked, n.Data)
	}
	if err := in.Unreadable[linked]; err == nil || !strings.Contains(err.Error(), "escape") {
		t.Fatalf("Unreadable[%s] = %v, want the escape refusal", linked, err)
	}
}

func TestMigrateKeepsRenderedPathThatCannotBeRead(t *testing.T) {
	t.Parallel()
	p := project(nil)
	in, err := agentsbuild.Load(p.Tree, fakes(), "0.23.0")
	if err != nil {
		t.Fatal(err)
	}
	in.Unreadable[migWorker] = errors.New("path escapes from parent")
	set, err := agentsbuild.Compute(in, "")
	if err != nil {
		t.Fatal(err)
	}
	m := agentsbuild.Migrate(in, set, agentsbuild.MigrateOptions{ReplacePrelock: true, Stamp: migStamp})
	if migReplaces(m.Set, migWorker) || !slices.Equal(m.Kept, []string{migWorker}) {
		t.Fatalf("unreadable path: kept = %v; want kept", m.Kept)
	}
	if !slices.ContainsFunc(m.Set.Notes, func(n string) bool {
		return strings.HasPrefix(n, migWorker+" cannot be read (path escapes from parent)")
	}) {
		t.Fatalf("notes = %v, want the cannot-be-read warning", m.Set.Notes)
	}
}
