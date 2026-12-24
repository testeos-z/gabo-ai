package stage_test

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/stage"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/stage/stagetest"
)

const work = ".gabo/backup/init-test"

// project is a folder with files of every kind a run may touch.
func project(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, data := range map[string]string{
		"README.md":                 "readme\n",
		".gabo/VERSION":             "1.0.0\n",
		".gabo/skills/a/SKILL.md":   "old a\n",
		".gabo/skills/a/run.sh":     "#!/bin/sh\n",
		".gabo/skills/gone/X.md":    "gone\n",
		".gabo/skills/gone/in/Y.md": "gone too\n",
		"agents/keep.md":            "keep\n",
		"agents/edit.md":            "old edit\n",
	} {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(filepath.Join(dir, ".gabo/skills/a/run.sh"), 0o777); err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{"agents/link": "keep.md", ".gabo/skills/gone/l": "../a", "skills": ".gabo/skills"} {
		if err := os.Symlink(target, filepath.Join(dir, filepath.FromSlash(name))); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// change stages one change of every kind.
func change(t *testing.T, s *stage.Stage) {
	t.Helper()
	for _, err := range []error{
		s.RemoveAll(".gabo/skills"),
		s.WriteFile(".gabo/skills/a/SKILL.md", []byte("new a\n")),
		s.WriteFile(".gabo/skills/a/run.sh", []byte("#!/bin/sh\necho\n")),
		s.WriteFile(".gabo/skills/b/deep/SKILL.md", []byte("new b\n")),
		s.WriteFile("agents/edit.md", []byte("new edit\n")),
		s.WriteFile("agents/keep.md", []byte("keep\n")), // the same bytes
		s.Symlink("edit.md", "agents/link"),
		s.Symlink("../.gabo/skills/b", "links/b"),
		s.WriteFile(".gabo/agents.lock", []byte("lock\n")),
		s.WriteFile(".gabo/VERSION", []byte("2.0.0\n")),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
}

func commit(s *stage.Stage) (string, error) {
	return s.Commit(stage.Options{WorkDir: work, Last: []string{".gabo/agents.lock", ".gabo/VERSION"}})
}

func TestStageTouchesNothingBeforeCommit(t *testing.T) {
	t.Parallel()
	dir := project(t)
	before := stagetest.Snapshot(t, dir)
	disk := stagetest.Open(t, dir)
	s := stage.New(disk)
	change(t, s)
	if disk.Writes != 0 || !maps.Equal(before, stagetest.Snapshot(t, dir)) {
		t.Fatalf("staging wrote to the disk (%d writes)", disk.Writes)
	}
}

func TestCommitWritesEveryChangeAndLeavesNoPreparedFile(t *testing.T) {
	t.Parallel()
	dir := project(t)
	s := stage.New(stagetest.Open(t, dir))
	change(t, s)
	got, err := s.Changes()
	if err != nil {
		t.Fatal(err)
	}
	want := []stage.Change{
		{Path: ".gabo/VERSION", Kind: stage.Replace},
		{Path: ".gabo/agents.lock", Kind: stage.Create},
		{Path: ".gabo/skills/a/SKILL.md", Kind: stage.Replace},
		{Path: ".gabo/skills/a/run.sh", Kind: stage.Replace},
		{Path: ".gabo/skills/b/deep/SKILL.md", Kind: stage.Create},
		{Path: ".gabo/skills/gone/X.md", Kind: stage.Remove},
		{Path: ".gabo/skills/gone/in/Y.md", Kind: stage.Remove},
		{Path: ".gabo/skills/gone/l", Kind: stage.Remove},
		{Path: "agents/edit.md", Kind: stage.Replace},
		{Path: "agents/link", Kind: stage.Replace},
		{Path: "links/b", Kind: stage.Create},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("changes = %v\nwant %v", got, want)
	}
	if left, err := commit(s); err != nil || left != "" {
		t.Fatalf("Commit = %q, %v", left, err)
	}
	after := stagetest.Snapshot(t, dir)
	for name, content := range map[string]string{
		".gabo/VERSION":                "-rw-r--r-- 2.0.0\n",
		".gabo/skills/a/SKILL.md":      "-rw-r--r-- new a\n",
		".gabo/skills/b/deep/SKILL.md": "-rw-r--r-- new b\n",
		"agents/keep.md":               "-rw-r--r-- keep\n",
		"agents/link":                  "link edit.md",
		"links/b":                      "link ../.gabo/skills/b",
	} {
		if after[name] != content {
			t.Errorf("%s = %q, want %q", name, after[name], content)
		}
	}
	for name := range after {
		if strings.Contains(name, "backup") || strings.Contains(name, "gone") {
			t.Errorf("%s is left after a good run", name)
		}
	}
	if list, err := stage.New(stagetest.Open(t, dir)).Changes(); err != nil || len(list) != 0 {
		t.Fatalf("an empty stage has changes: %v, %v", list, err)
	}
}

// done is the project after a good run.
func done(t *testing.T) map[string]string {
	t.Helper()
	dir := project(t)
	s := stage.New(stagetest.Open(t, dir))
	change(t, s)
	if _, err := commit(s); err != nil {
		t.Fatal(err)
	}
	return stagetest.Snapshot(t, dir)
}

// The copies of a run that is killed never reach git: the work folder ignores
// itself before it holds any of them.
func TestTheWorkFolderIgnoresItselfFirst(t *testing.T) {
	t.Parallel()
	dir := project(t)
	disk := stagetest.Open(t, dir)
	ignored := false
	disk.Fail = func(_ int, op, name string) bool {
		if op == "WriteFile" && strings.HasPrefix(name, work+"/") && !ignored {
			ignored = true
			if name != work+"/.gitignore" {
				t.Errorf("the first file is %s", name)
			}
		}
		if op == "Rename" { // the project is still unchanged here
			if b, err := os.ReadFile(filepath.Join(dir, work, ".gitignore")); err != nil || string(b) != "*\n" {
				t.Errorf(".gitignore = %q, %v", b, err)
			}
		}
		return false
	}
	s := stage.New(disk)
	change(t, s)
	if _, err := commit(s); err != nil || !ignored {
		t.Fatal(err, ignored)
	}
}

// Intent 0047 S28: a write that fails at any step leaves every project file as
// it was, and no prepared file.
func TestCommitThatFailsAtAnyStepRestoresEveryFile(t *testing.T) {
	t.Parallel()
	for name, fault := range map[string]func(*stagetest.Disk, int){
		"fails": func(d *stagetest.Disk, at int) { d.Fail = func(n int, _, _ string) bool { return n == at } },
		"lies":  func(d *stagetest.Disk, at int) { d.Lie = func(n int, _, _ string) bool { return n == at } },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := project(t)
			before := stagetest.Snapshot(t, dir)
			good := done(t)
			for at := 1; ; at++ {
				disk := stagetest.Open(t, dir)
				fault(disk, at)
				s := stage.New(disk)
				change(t, s)
				left, err := commit(s)
				if err == nil {
					if disk.Writes < at {
						if at < 30 {
							t.Fatalf("only %d writes were tried", at-1)
						}
						return // every step was tried
					}
					// Only the last cleanup can fail after a good run; put the project back.
					if name == "fails" && left != work {
						t.Fatalf("write %d failed and Commit reported nothing", at)
					}
					after := stagetest.Snapshot(t, dir)
					maps.DeleteFunc(after, func(p, _ string) bool { return p == ".gabo/backup" || strings.HasPrefix(p, work) })
					if !maps.Equal(good, after) {
						t.Fatalf("write %d: Commit reported success with\n%v\nwant\n%v", at, after, good)
					}
					dir = project(t)
					continue
				}
				var failed *stage.CommitError
				if !errors.As(err, &failed) || len(failed.NotRestored) != 0 {
					t.Fatalf("write %d: %v, not restored %v", at, err, failed)
				}
				if after := stagetest.Snapshot(t, dir); !maps.Equal(before, after) {
					t.Fatalf("write %d (%v): the project changed\nbefore %v\nafter  %v", at, err, before, after)
				}
			}
		})
	}
}

// Intent 0047 S28: a restore that fails names the file and its backup, which stays.
func TestCommitNamesAFileItCannotRestore(t *testing.T) {
	t.Parallel()
	dir := project(t)
	disk := stagetest.Open(t, dir)
	broken := false
	disk.Fail = func(_ int, op, name string) bool {
		if op == "Rename" && name == ".gabo/VERSION" {
			broken = true // the last write of the run
			return true
		}
		return broken && op == "Rename" && name == "agents/edit.md"
	}
	s := stage.New(disk)
	change(t, s)
	_, err := commit(s)
	var failed *stage.CommitError
	if !errors.As(err, &failed) || !errors.Is(err, stagetest.ErrInjected) {
		t.Fatalf("err = %v", err)
	}
	backup := work + "/old/agents/edit.md"
	want := []string{"agents/edit.md was not restored (injected failure); its old copy is in " + backup}
	if got := failed.Lines(); !slices.Equal(got, want) {
		t.Fatalf("lines = %q, want %q", got, want)
	}
	after := stagetest.Snapshot(t, dir)
	if after[backup] != "-rw-r--r-- old edit\n" {
		t.Errorf("backup = %q", after[backup])
	}
	if after[".gabo/skills/a/SKILL.md"] != "-rw-r--r-- old a\n" || after["agents/link"] != "link keep.md" {
		t.Errorf("another file was not restored: %v", after)
	}
}

func TestCommitNamesACreatedFileItCannotRemove(t *testing.T) {
	t.Parallel()
	dir := project(t)
	disk := stagetest.Open(t, dir)
	disk.Fail = func(_ int, op, name string) bool {
		return op == "Rename" && name == ".gabo/VERSION" || op == "Remove" && name == "links/b"
	}
	s := stage.New(disk)
	change(t, s)
	_, err := commit(s)
	var failed *stage.CommitError
	if !errors.As(err, &failed) {
		t.Fatalf("err = %v", err)
	}
	want := []string{"links/b was not restored (injected failure); this run created it: delete it by hand"}
	if got := failed.Lines(); !slices.Equal(got, want) {
		t.Fatalf("lines = %q", got)
	}
}

func TestCommitRefusesAWorkFolderThatExists(t *testing.T) {
	t.Parallel()
	dir := project(t)
	kept := filepath.Join(dir, filepath.FromSlash(work), "old", "x")
	if err := os.MkdirAll(kept, 0o755); err != nil {
		t.Fatal(err)
	}
	before := stagetest.Snapshot(t, dir)
	s := stage.New(stagetest.Open(t, dir))
	change(t, s)
	if _, err := commit(s); err == nil || !strings.Contains(err.Error(), "already there") {
		t.Fatalf("err = %v", err)
	}
	if !maps.Equal(before, stagetest.Snapshot(t, dir)) {
		t.Fatal("an older backup changed")
	}
}

// A change that leads out of the project is never staged, and the run cannot commit.
func TestStageNeverLeavesTheProject(t *testing.T) {
	t.Parallel()
	outside := t.TempDir()
	dir := project(t)
	if err := os.Symlink(outside, filepath.Join(dir, "out")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"out/x", "../x", "/x"} {
		disk := stagetest.Open(t, dir)
		s := stage.New(disk)
		if err := s.WriteFile(name, []byte("x")); err == nil {
			t.Errorf("WriteFile(%q) was accepted", name)
		}
		if _, err := commit(s); err == nil || disk.Writes != 0 {
			t.Errorf("Commit after a refused %q = %v with %d writes", name, err, disk.Writes)
		}
	}
	if left, _ := os.ReadDir(outside); len(left) != 0 {
		t.Fatalf("written outside: %v", left)
	}
}

func TestStageRefusesAFileInPlaceOfAFolder(t *testing.T) {
	t.Parallel()
	s := stage.New(stagetest.Open(t, project(t)))
	if err := s.WriteFile("agents", nil); err == nil {
		t.Error("a file replaced a folder")
	}
	s = stage.New(stagetest.Open(t, project(t)))
	if err := s.WriteFile("README.md/x", nil); err == nil {
		t.Error("a file was staged below a file")
	}
}

func TestAFolderMayBecomeAFileAndAFileAFolder(t *testing.T) {
	t.Parallel()
	dir := project(t)
	before := stagetest.Snapshot(t, dir)
	run := func(at int) (*stagetest.Disk, error) {
		disk := stagetest.Open(t, dir)
		disk.Fail = func(n int, _, _ string) bool { return n == at }
		s := stage.New(disk)
		for _, err := range []error{
			s.RemoveAll(".gabo/skills/gone"), s.WriteFile(".gabo/skills/gone", []byte("file\n")),
			s.RemoveAll("README.md"), s.WriteFile("README.md/index", []byte("folder\n")),
		} {
			if err != nil {
				t.Fatal(err)
			}
		}
		_, err := commit(s)
		return disk, err
	}
	for at := 1; ; at++ {
		d, err := run(at)
		if err == nil {
			break
		}
		if after := stagetest.Snapshot(t, dir); !maps.Equal(before, after) {
			t.Fatalf("write %d of %d (%v): the project changed: %v", at, d.Writes, err, after)
		}
	}
	after := stagetest.Snapshot(t, dir)
	if after[".gabo/skills/gone"] != "-rw-r--r-- file\n" || after["README.md/index"] != "-rw-r--r-- folder\n" {
		t.Fatalf("after = %v", after)
	}
}

func TestTreeIsTheProjectAsItWillBe(t *testing.T) {
	t.Parallel()
	dir := project(t)
	s := stage.New(stagetest.Open(t, dir))
	change(t, s)
	tree := s.Tree()
	for name, want := range map[string]string{
		"skills/a/SKILL.md":     "new a\n", // through the folder link
		"links/b/deep/SKILL.md": "new b\n",
		"agents/link":           "new edit\n",
		"README.md":             "readme\n",
	} {
		if b, err := fs.ReadFile(tree, name); err != nil || string(b) != want {
			t.Errorf("ReadFile(%s) = %q, %v", name, b, err)
		}
	}
	for _, name := range []string{".gabo/skills/gone/X.md", ".gabo/skills/gone", "skills/gone"} {
		if _, err := fs.Lstat(tree, name); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("Lstat(%s) = %v", name, err)
		}
	}
	if target, err := fs.ReadLink(tree, "links/b"); err != nil || target != "../.gabo/skills/b" {
		t.Errorf("ReadLink = %q, %v", target, err)
	}
	var names []string
	list, err := fs.ReadDir(tree, ".gabo/skills")
	for _, e := range list {
		names = append(names, e.Name())
	}
	if err != nil || !slices.Equal(names, []string{"a", "b"}) {
		t.Errorf("ReadDir = %v, %v", names, err)
	}
	if err := fstest.TestFS(tree, "README.md", ".gabo/skills/b/deep/SKILL.md", "links/b"); err != nil {
		t.Error(err)
	}
	// After the commit the disk reads the same.
	if _, err := commit(s); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "skills", "a", "SKILL.md")); err != nil || string(b) != "new a\n" {
		t.Errorf("on disk = %q, %v", b, err)
	}
}
