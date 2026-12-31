package checkrecord

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

const testCommit = "0123456789abcdef0123456789abcdef01234567"

var t0 = time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)

func baseIdentity() Identity {
	return Identity{
		Tree:        testCommit,
		Command:     "go -C apps/cli test ./...",
		Machine:     "box-1",
		GaboVersion: "0.32.2",
		Env:         []string{"AISHARE_TEST_DATABASE_URL"},
	}
}

func newStore(t *testing.T, now time.Time) Store {
	t.Helper()
	return Store{
		Path: filepath.Join(t.TempDir(), "state", "gabo", "checks.json"),
		Now:  func() time.Time { return now },
	}
}

func passed(id Identity, at time.Time) Record {
	return Record{Identity: id, Commit: testCommit, By: "reviewer", Exit: 0, Output: "ok", At: at}
}

func TestLookupReusesAPassUntilTwentyFourHours(t *testing.T) {
	t.Parallel()
	s := newStore(t, t0)
	if err := s.Put(passed(baseIdentity(), t0)); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name string
		at   time.Time
		want bool
	}{
		{"at 23:59", t0.Add(24*time.Hour - time.Minute), true},
		{"at 24:00", t0.Add(24 * time.Hour), false},
	} {
		at := tt.at
		s.Now = func() time.Time { return at }
		if _, ok := s.Lookup(baseIdentity()); ok != tt.want {
			t.Errorf("%s: found = %v, want %v", tt.name, ok, tt.want)
		}
	}
}

func TestLookupRefusesAnyChangedIdentityField(t *testing.T) {
	t.Parallel()
	s := newStore(t, t0)
	if err := s.Put(passed(baseIdentity(), t0)); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Identity){
		"tree":         func(i *Identity) { i.Tree = "1123456789abcdef0123456789abcdef01234567" },
		"command":      func(i *Identity) { i.Command = "go -C apps/cli test -short ./..." },
		"script":       func(i *Identity) { i.ScriptHash = ContentHash([]byte("changed")) },
		"machine":      func(i *Identity) { i.Machine = "box-2" },
		"gabo version": func(i *Identity) { i.GaboVersion = "0.32.3" },
		"env names":    func(i *Identity) { i.Env = nil },
	} {
		id := baseIdentity()
		change(&id)
		if _, ok := s.Lookup(id); ok {
			t.Errorf("a changed %s was reused", name)
		}
	}
}

func TestLookupIgnoresTheOrderOfEnvNames(t *testing.T) {
	t.Parallel()
	s := newStore(t, t0)
	id := baseIdentity()
	id.Env = []string{"B_URL", "A_URL"}
	if err := s.Put(passed(id, t0)); err != nil {
		t.Fatal(err)
	}
	other := baseIdentity()
	other.Env = []string{"A_URL", "B_URL"}
	if _, ok := s.Lookup(other); !ok {
		t.Error("the same names in another order were not reused")
	}
}

func TestLookupRefusesAFailureAndAFutureRecord(t *testing.T) {
	t.Parallel()
	s := newStore(t, t0)
	failed := passed(baseIdentity(), t0)
	failed.Exit = 1
	if err := s.Put(failed); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Lookup(baseIdentity()); ok {
		t.Error("a failed check was reused")
	}
	future := Record{Identity: Identity{Tree: testCommit, Command: "other", Machine: "m", GaboVersion: "v"}, Commit: testCommit, By: "coder", Exit: 0, At: t0.Add(time.Hour)}
	if err := s.Put(future); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Lookup(future.Identity); ok {
		t.Error("a record from the future was reused")
	}
}

func TestAnUnreadableRecordReadsAsNoResultAndIsNotOverwritten(t *testing.T) {
	t.Parallel()
	s := newStore(t, t0)
	garbage := []byte("{not a record")
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.Path, garbage, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Lookup(baseIdentity()); ok {
		t.Error("an unreadable record gave a result")
	}
	if err := s.Put(passed(baseIdentity(), t0)); err == nil {
		t.Error("Put wrote over a record it cannot read")
	}
	if got, _ := os.ReadFile(s.Path); string(got) != string(garbage) {
		t.Errorf("the unreadable file was changed to %q", got)
	}
}

func TestAnotherSchemaReadsAsNoResult(t *testing.T) {
	t.Parallel()
	s := newStore(t, t0)
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.Path, []byte(`{"schema": 99, "records": []}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Lookup(baseIdentity()); ok {
		t.Error("a record of another schema gave a result")
	}
}

func TestConcurrentWritersLeaveOneWholeRecord(t *testing.T) {
	t.Parallel()
	s := newStore(t, t0)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id := baseIdentity()
			id.Command = fmt.Sprintf("check %d", i)
			if err := s.Put(passed(id, t0)); err != nil {
				t.Errorf("writer %d: %v", i, err)
			}
		}()
	}
	wg.Wait()
	raw, err := os.ReadFile(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(raw) {
		t.Fatalf("the record is not whole JSON: %q", raw)
	}
	recs, err := s.Load()
	if err != nil {
		t.Fatalf("the record cannot be read: %v", err)
	}
	if len(recs) == 0 {
		t.Fatal("no record was kept")
	}
}

func TestRecordFileIsOnlyReadableByItsUser(t *testing.T) {
	t.Parallel()
	s := newStore(t, t0)
	if err := s.Put(passed(baseIdentity(), t0)); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm&0o077 != 0 {
		t.Errorf("the record file mode is %o; others can read it", perm)
	}
	dir, err := os.Stat(filepath.Dir(s.Path))
	if err != nil {
		t.Fatal(err)
	}
	if perm := dir.Mode().Perm(); perm&0o077 != 0 {
		t.Errorf("the record folder mode is %o; others can list it", perm)
	}
}

func TestPutDropsRecordsOlderThanADay(t *testing.T) {
	t.Parallel()
	s := newStore(t, t0)
	old := passed(baseIdentity(), t0.Add(-25*time.Hour))
	old.Command = "old"
	if err := s.Put(old); err != nil {
		t.Fatal(err)
	}
	if err := s.Put(passed(baseIdentity(), t0)); err != nil {
		t.Fatal(err)
	}
	recs, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 1 || recs[0].Command != baseIdentity().Command {
		t.Errorf("records = %+v; want only the new one", recs)
	}
}

func TestPutRejectsAnInvalidRecord(t *testing.T) {
	t.Parallel()
	s := newStore(t, t0)
	bad := passed(baseIdentity(), t0)
	bad.Commit = "abc"
	if err := s.Put(bad); err == nil {
		t.Error("a record without a full commit SHA was written")
	}
	bad = passed(baseIdentity(), t0)
	bad.By = "someone"
	if err := s.Put(bad); err == nil {
		t.Error("a record written by neither coder nor reviewer was written")
	}
}

func TestSetNamesKeepsOnlyTheSetOnes(t *testing.T) {
	t.Parallel()
	env := map[string]string{"A_URL": "1", "B_URL": "", "C_URL": "x"}
	got := SetNames([]string{"C_URL", "B_URL", "A_URL"}, func(k string) string { return env[k] })
	if len(got) != 2 || got[0] != "A_URL" || got[1] != "C_URL" {
		t.Errorf("SetNames = %q", got)
	}
}

func TestDefaultPathIsInTheUserStateFolder(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ state, home, want string }{
		{"/s", "/h", "/s/gabo/checks.json"},
		{"", "/h", "/h/.local/state/gabo/checks.json"},
		{"", "", ""},
		{"rel", "/h", ""},
	} {
		s, err := Default(func(k string) string {
			return map[string]string{"XDG_STATE_HOME": tt.state, "HOME": tt.home}[k]
		})
		if (err != nil) != (tt.want == "") {
			t.Errorf("state=%q home=%q: err = %v", tt.state, tt.home, err)
			continue
		}
		if tt.want != "" && s.Path != filepath.FromSlash(tt.want) {
			t.Errorf("state=%q home=%q: path = %q, want %q", tt.state, tt.home, s.Path, tt.want)
		}
	}
}

func TestTheSameTreeFromAnotherCommitIsReused(t *testing.T) {
	t.Parallel()
	s := newStore(t, t0)
	coder := passed(baseIdentity(), t0)
	coder.Commit = "2123456789abcdef0123456789abcdef01234567"
	if err := s.Put(coder); err != nil {
		t.Fatal(err)
	}
	merged := passed(baseIdentity(), t0)
	merged.Commit = "3123456789abcdef0123456789abcdef01234567"
	merged.By = "coder"
	if err := s.Put(merged); err != nil {
		t.Fatal(err)
	}
	recs, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 1 {
		t.Fatalf("records = %d; want one record for the identity", len(recs))
	}
	got, ok := s.Lookup(baseIdentity())
	if !ok || got.Commit != merged.Commit {
		t.Errorf("Lookup = %+v, %v; want the record of the second commit", got, ok)
	}
}

func TestAFailureReplacesAPassWithTheSameIdentity(t *testing.T) {
	t.Parallel()
	s := newStore(t, t0)
	if err := s.Put(passed(baseIdentity(), t0)); err != nil {
		t.Fatal(err)
	}
	failed := passed(baseIdentity(), t0)
	failed.Exit = 1
	if err := s.Put(failed); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Lookup(baseIdentity()); ok {
		t.Error("a pass was reused after a failure of the same identity")
	}
}
