package update

import (
	"context"
	"slices"
	"strings"
	"testing"
)

type fakeLatest struct {
	v   string
	err error
}

func (f fakeLatest) Latest(context.Context) (string, error) { return f.v, f.err }

type fakeUpdater struct {
	lines   []string
	updated bool
	err     error
	calls   [][2]string
}

func (f *fakeUpdater) Update(_ context.Context, want, have string) ([]string, bool, error) {
	f.calls = append(f.calls, [2]string{want, have})
	return f.lines, f.updated, f.err
}

func runUpdate(latest Latest, up *fakeUpdater, have string) (Output, error) {
	return NewUseCase(latest, up, have).Run(context.Background())
}

func TestSameVersionIsUpToDateAndChangesNothing(t *testing.T) {
	t.Parallel()
	up := &fakeUpdater{}
	out, err := runUpdate(fakeLatest{v: "0.20.0"}, up, "0.20.0")
	if err != nil || !slices.Equal(out.Lines, []string{"gabo 0.20.0 is up to date"}) {
		t.Fatalf("out = %q, err = %v", out.Lines, err)
	}
	if len(up.calls) != 0 {
		t.Fatalf("self-update called %v, want none", up.calls)
	}
}

func TestOlderLatestIsUpToDate(t *testing.T) {
	t.Parallel()
	up := &fakeUpdater{}
	out, err := runUpdate(fakeLatest{v: "0.9.9"}, up, "0.20.0")
	if err != nil || !slices.Equal(out.Lines, []string{"gabo 0.20.0 is up to date"}) || len(up.calls) != 0 {
		t.Fatalf("out = %q, err = %v, calls = %v", out.Lines, err, up.calls)
	}
}

func TestNumericComparisonNotLexical(t *testing.T) {
	t.Parallel()
	up := &fakeUpdater{updated: true}
	if _, err := runUpdate(fakeLatest{v: "0.20.0"}, up, "0.9.9"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(up.calls[0][:], []string{"0.20.0", "0.9.9"}) {
		t.Fatalf("calls = %v, want one update to 0.20.0 from 0.9.9", up.calls)
	}
}

func TestNewerReleaseUpdatesAndTellsToRunInit(t *testing.T) {
	t.Parallel()
	up := &fakeUpdater{updated: true}
	out, err := runUpdate(fakeLatest{v: "0.21.0"}, up, "0.20.0")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(up.calls) != 1 || up.calls[0] != [2]string{"0.21.0", "0.20.0"} {
		t.Fatalf("calls = %v, want one update to 0.21.0 from 0.20.0", up.calls)
	}
	if !slices.Equal(out.Lines, []string{"run gabo init in each project to refresh its catalog"}) {
		t.Fatalf("lines = %q", out.Lines)
	}
}

func TestNewerReleaseNotReplacedPrintsReason(t *testing.T) {
	t.Parallel()
	up := &fakeUpdater{lines: []string{"self-update skipped: CI is set"}}
	out, err := runUpdate(fakeLatest{v: "0.21.0"}, up, "0.20.0")
	if err != nil || !slices.Equal(out.Lines, []string{"self-update skipped: CI is set"}) {
		t.Fatalf("out = %q, err = %v", out.Lines, err)
	}
}

func TestLookupFailureIsAnErrorAndChangesNothing(t *testing.T) {
	t.Parallel()
	up := &fakeUpdater{}
	_, err := runUpdate(fakeLatest{err: errTest}, up, "0.20.0")
	if err == nil || !strings.Contains(err.Error(), "nothing changed") {
		t.Fatalf("err = %v, want a lookup error saying nothing changed", err)
	}
	if len(up.calls) != 0 {
		t.Fatalf("self-update called %v, want none", up.calls)
	}
}

func TestDevBuildCannotBeCompared(t *testing.T) {
	t.Parallel()
	up := &fakeUpdater{updated: true}
	_, err := runUpdate(fakeLatest{v: "0.21.0"}, up, "dev")
	if err == nil || !strings.Contains(err.Error(), "no release version to compare") {
		t.Fatalf("err = %v", err)
	}
	if len(up.calls) != 0 {
		t.Fatalf("self-update called %v, want none", up.calls)
	}
}

func TestFailedDownloadIsAnError(t *testing.T) {
	t.Parallel()
	up := &fakeUpdater{lines: []string{"self-update failed: download checksums.txt; nothing changed"}}
	out, err := runUpdate(fakeLatest{v: "0.21.0"}, up, "0.20.0")
	if err == nil || len(out.Lines) != 1 {
		t.Fatalf("out = %q, err = %v; want the failure lines and an error", out.Lines, err)
	}
}

var errTest = errorString("lookup down")

type errorString string

func (e errorString) Error() string { return string(e) }
