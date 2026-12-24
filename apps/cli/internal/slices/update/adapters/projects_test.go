package adapters

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/knownprojects"
)

// Intent 0047 S30: the list comes from the user's state folder, without the
// project that holds the current directory.
func TestProjectsLeavesOutTheCurrentProject(t *testing.T) {
	t.Parallel()
	state, current, other := t.TempDir(), t.TempDir(), t.TempDir()
	getenv := func(name string) string {
		if name == "XDG_STATE_HOME" {
			return state
		}
		return ""
	}
	store, err := knownprojects.Default(getenv)
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{current, other} {
		if err := store.Record(dir, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	p := Projects{Getenv: getenv, Dir: inDir(filepath.Join(current, "sub")), Runner: gitTop(current)}
	got, err := p.Others(context.Background())
	if err != nil || len(got) != 1 || got[0].Path != other {
		t.Fatalf("Others = %+v, %v; want only %s", got, err, other)
	}
}
