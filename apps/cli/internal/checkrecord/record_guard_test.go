package checkrecord

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// A refused write leaves no file, and a file of another schema is never replaced.
func TestPutRejectsAnInvalidTree(t *testing.T) {
	t.Parallel()
	s := newStore(t, t0)
	id := baseIdentity()
	id.Tree = "not-a-tree"
	if err := s.Put(passed(id, t0)); err == nil {
		t.Fatal("Put accepted a tree that is not a full SHA")
	}
	if _, err := os.Stat(s.Path); !os.IsNotExist(err) {
		t.Errorf("a refused write left a file: %v", err)
	}
}

func TestPutRejectsAnEmptyCommand(t *testing.T) {
	t.Parallel()
	s := newStore(t, t0)
	id := baseIdentity()
	id.Command = ""
	if err := s.Put(passed(id, t0)); err == nil {
		t.Fatal("Put accepted an empty command")
	}
}

func TestPutLeavesAFileOfAnotherSchemaUntouched(t *testing.T) {
	t.Parallel()
	s := newStore(t, t0)
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		t.Fatal(err)
	}
	other := []byte(`{"schema":2,"records":[]}` + "\n")
	if err := os.WriteFile(s.Path, other, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.Put(passed(baseIdentity(), t0)); err == nil {
		t.Fatal("Put replaced a file of another schema")
	}
	got, err := os.ReadFile(s.Path)
	if err != nil || string(got) != string(other) {
		t.Errorf("the file of another schema changed: %q, %v", got, err)
	}
}

// Writers take the lock one at a time, so no record of a concurrent write is lost.
func TestConcurrentPutsKeepEveryRecord(t *testing.T) {
	t.Parallel()
	s := newStore(t, t0)
	const n = 20
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := baseIdentity()
			id.Command = fmt.Sprintf("check %d", i)
			errs <- s.Put(passed(id, t0))
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Error(err)
		}
	}
	recs, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != n {
		t.Errorf("kept %d of %d records", len(recs), n)
	}
}

func TestPutReleasesItsLock(t *testing.T) {
	t.Parallel()
	s := newStore(t, t0)
	if err := s.Put(passed(baseIdentity(), t0)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.Path + ".lock"); !os.IsNotExist(err) {
		t.Errorf("the lock file stayed: %v", err)
	}
}

func TestPutTakesOverAStaleLock(t *testing.T) {
	t.Parallel()
	s := newStore(t, t0)
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.Path+".lock", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(s.Path+".lock", old, old); err != nil {
		t.Fatal(err)
	}
	if err := s.Put(passed(baseIdentity(), t0)); err != nil {
		t.Fatalf("a writer that crashed blocked the record: %v", err)
	}
}

func TestPutRefusesWhenAnotherWriterHoldsTheLock(t *testing.T) {
	s := newStore(t, t0)
	old := lockWait
	lockWait = 50 * time.Millisecond
	t.Cleanup(func() { lockWait = old })
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.Path+".lock", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.Put(passed(baseIdentity(), t0)); err == nil {
		t.Fatal("Put wrote while another writer held the lock")
	}
}

func TestRedactRemovesEachSecretValue(t *testing.T) {
	t.Parallel()
	got := Redact("token=abc123 and abc1234\nuser=bob", []string{"abc123", "", "bob"})
	want := "token=[redacted] and [redacted]4\nuser=[redacted]"
	if got != want {
		t.Errorf("Redact = %q, want %q", got, want)
	}
}
