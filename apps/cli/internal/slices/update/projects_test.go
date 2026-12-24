package update

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/knownprojects"
)

type fakeProjects struct {
	list []knownprojects.Project
	err  error
}

func (f fakeProjects) Others(context.Context) ([]knownprojects.Project, error) { return f.list, f.err }

// Intent 0047 S30: the other projects print with their version, and the one
// behind with its command, against the version this run installed.
func TestUpdateListsTheOtherProjects(t *testing.T) {
	t.Parallel()
	list := fakeProjects{list: []knownprojects.Project{
		{Path: "/p/behind", Version: "0.30.0"},
		{Path: "/p/my app's", Version: "0.22.2"},
		{Path: "/p/current", Version: "0.32.0"},
		{Path: "/p/gone", Gone: true},
		{Path: "/p/newer", Version: "0.40.0"},
		{Path: "/p/none"},
		{Path: "/p/odd", Version: "x\x1b[2J"},
		{Path: "/p/closed", Err: errors.New("permission denied")},
	}}
	want := []string{
		"your other gabo projects (gabo update does not change them):",
		"  /p/behind: 0.30.0, behind 0.32.0; to update it: cd /p/behind && gabo init",
		`  /p/my app's: 0.22.2, behind 0.32.0; to update it: cd '/p/my app'\''s' && gabo init`,
		"  /p/current: 0.32.0, up to date",
		"  /p/gone: gone",
		"  /p/newer: 0.40.0, newer than this gabo",
		"  /p/none: no gabo version; to update it: cd /p/none && gabo init",
		"  /p/odd: its .gabo/VERSION is not a version; to update it: cd /p/odd && gabo init",
		"  /p/closed: its gabo version cannot be read (permission denied)",
	}
	up := &fakeUpdater{updated: true}
	out, err := NewUseCase(fakeLatest{v: "0.32.0"}, up, "0.30.0").WithProjects(list).Run(context.Background())
	if err != nil || !out.Replaced || !slices.Equal(out.Lines, want) {
		t.Fatalf("after an update: %v\n%q\nwant\n%q", err, out.Lines, want)
	}
	out, err = NewUseCase(fakeLatest{v: "0.32.0"}, &fakeUpdater{}, "0.32.0").WithProjects(list).Run(context.Background())
	if err != nil || !slices.Equal(out.Lines, append([]string{"gabo 0.32.0 is up to date"}, want...)) {
		t.Fatalf("up to date: %v\n%q", err, out.Lines)
	}
}

func TestAnUnreadableProjectListIsOneWarning(t *testing.T) {
	t.Parallel()
	in := &fakeInit{project: true}
	out, err := NewUseCase(fakeLatest{v: "0.32.0"}, &fakeUpdater{updated: true}, "0.30.0").
		WithInit(in).WithProjects(fakeProjects{err: errors.New("broken")}).Run(context.Background())
	if err != nil || !out.Restart || !slices.Equal(out.Lines, []string{"! the list of your other gabo projects cannot be read: broken"}) {
		t.Fatalf("out = %+v, err = %v", out, err)
	}
}

func TestNoOtherProjectPrintsNothing(t *testing.T) {
	t.Parallel()
	out, err := NewUseCase(fakeLatest{v: "0.32.0"}, &fakeUpdater{updated: true}, "0.30.0").WithProjects(fakeProjects{}).Run(context.Background())
	if err != nil || len(out.Lines) != 0 {
		t.Fatalf("out = %+v, err = %v", out, err)
	}
}
