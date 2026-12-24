package knownprojects

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 24, 1, 2, 3, 0, time.UTC)

func newStore(t *testing.T) Store {
	t.Helper()
	return Store{Path: filepath.Join(t.TempDir(), "state", "gabo", "projects.json")}
}

func put(t *testing.T, p, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDefaultPath(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ state, home, want string }{
		{"/s", "/h", "/s/gabo/projects.json"},
		{"", "/h", "/h/.local/state/gabo/projects.json"},
		{"", "", ""},
		{"rel", "/h", ""},
	} {
		s, err := Default(func(k string) string {
			return map[string]string{"XDG_STATE_HOME": tt.state, "HOME": tt.home}[k]
		})
		if s.Path != filepath.FromSlash(tt.want) || (err != nil) != (tt.want == "") {
			t.Errorf("%+v: %q, %v", tt, s.Path, err)
		}
	}
}

func TestRecordKeepsOneEntryPerProjectAndOnlyTheUserReadsIt(t *testing.T) {
	t.Parallel()
	s, a, b := newStore(t), t.TempDir(), t.TempDir()
	for i, dir := range []string{b, a, a + "/"} {
		if err := s.Record(dir, now.Add(time.Duration(i)*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Load()
	want := []Entry{{a, now.Add(2 * time.Hour)}, {b, now}}
	slices.SortFunc(want, func(x, y Entry) int { return strings.Compare(x.Path, y.Path) })
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("list = %v, %v; want %v", got, err, want)
	}
	info, err := os.Stat(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v", info.Mode())
	}
	if left, _ := os.ReadDir(filepath.Dir(s.Path)); len(left) != 1 {
		t.Errorf("files left: %v", left)
	}
	if err := s.Record("rel", now); err == nil {
		t.Error("a relative path was recorded")
	}
}

func TestRecordSkipsALinkedWorktree(t *testing.T) {
	t.Parallel()
	s, tree, sub := newStore(t), t.TempDir(), t.TempDir()
	put(t, filepath.Join(tree, ".git"), "gitdir: /repo/.git/worktrees/fix\n")
	put(t, filepath.Join(sub, ".git"), "gitdir: ../.git/modules/sub\n")
	for _, dir := range []string{tree, sub} {
		if err := s.Record(dir, now); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Load()
	if err != nil || len(got) != 1 || got[0].Path != sub {
		t.Fatalf("list = %v, %v; want only the submodule", got, err)
	}
}

func TestOthersReadsEachProjectAndKeepsAGoneOne(t *testing.T) {
	t.Parallel()
	s, root := newStore(t), t.TempDir()
	dir := func(n string) string { return filepath.Join(root, n) }
	put(t, filepath.Join(dir("a"), ".gabo", "VERSION"), "0.30.0\n")
	put(t, filepath.Join(dir("b"), "gabo.yaml"), "")
	put(t, filepath.Join(dir("here"), ".gabo", "VERSION"), "0.32.0\n")
	for _, n := range []string{"a", "b", "gone", "here"} {
		if err := s.Record(dir(n), now); err != nil {
			t.Fatal(err)
		}
	}
	want := []Project{{Path: dir("a"), Version: "0.30.0"}, {Path: dir("b")}, {Path: dir("gone"), Gone: true}}
	for range 2 { // the entry of a gone project stays
		got, err := s.Others(dir("here"))
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("others = %v, %v; want %v", got, err, want)
		}
	}
}

func TestAnUnreadableListIsAnErrorAndIsNotOverwritten(t *testing.T) {
	t.Parallel()
	for _, data := range []string{"not json", `{"schema": 2, "projects": []}`} {
		s := newStore(t)
		put(t, s.Path, data)
		if _, err := s.Others("/x"); err == nil {
			t.Errorf("%q was read", data)
		}
		if err := s.Record(t.TempDir(), now); err == nil {
			t.Errorf("%q was overwritten", data)
		}
		if b, _ := os.ReadFile(s.Path); string(b) != data {
			t.Errorf("the file changed to %q", b)
		}
	}
	if got, err := newStore(t).Others("/x"); err != nil || got != nil {
		t.Errorf("a missing list = %v, %v", got, err)
	}
}
