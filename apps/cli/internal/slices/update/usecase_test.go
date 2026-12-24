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
	yes     bool
}

func (f *fakeUpdater) AssumeYes() { f.yes = true }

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

// fakeInit is the project of the current directory and the restart of gabo init.
type fakeInit struct {
	project   bool
	err       error
	restarts  int
	onRestart func()
}

func (f *fakeInit) InProject(context.Context) bool { return f.project }
func (f *fakeInit) Restart(context.Context) error {
	f.restarts++
	if f.onRestart != nil {
		f.onRestart()
	}
	return f.err
}

func TestNewerReleaseUpdatesAndRestartsInitInProject(t *testing.T) {
	t.Parallel()
	up := &fakeUpdater{updated: true}
	in := &fakeInit{project: true}
	out, err := NewUseCase(fakeLatest{v: "0.21.0"}, up, "0.20.0").WithInit(in).Run(context.Background())
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(up.calls) != 1 || up.calls[0] != [2]string{"0.21.0", "0.20.0"} {
		t.Fatalf("calls = %v, want one update to 0.21.0 from 0.20.0", up.calls)
	}
	if !out.Restart || len(out.Lines) != 0 {
		t.Fatalf("out = %+v, want a restart of gabo init and no old hint", out)
	}
}

func TestLatestBinaryRunsInitInProject(t *testing.T) {
	t.Parallel()
	up := &fakeUpdater{}
	in := &fakeInit{project: true}
	out, err := NewUseCase(fakeLatest{v: "0.20.0"}, up, "0.20.0").WithInit(in).Run(context.Background())
	if err != nil || !out.Restart || len(up.calls) != 0 {
		t.Fatalf("out = %+v, err = %v, update calls = %v; want the init step and no update", out, err, up.calls)
	}
}

func TestNotAProjectRunsNoInit(t *testing.T) {
	t.Parallel()
	in := &fakeInit{project: false}
	up := &fakeUpdater{updated: true}
	out, err := NewUseCase(fakeLatest{v: "0.21.0"}, up, "0.20.0").WithInit(in).Run(context.Background())
	if err != nil || out.Restart || in.restarts != 0 {
		t.Fatalf("out = %+v, err = %v, restarts = %d; want the binary only", out, err, in.restarts)
	}
	out, err = NewUseCase(fakeLatest{v: "0.20.0"}, &fakeUpdater{}, "0.20.0").WithInit(in).Run(context.Background())
	if err != nil || out.Restart || in.restarts != 0 {
		t.Fatalf("latest: out = %+v, err = %v, restarts = %d; want no init", out, err, in.restarts)
	}
}

func TestNoInitWiredNeverRestarts(t *testing.T) {
	t.Parallel()
	out, err := runUpdate(fakeLatest{v: "0.20.0"}, &fakeUpdater{}, "0.20.0")
	if err != nil || out.Restart {
		t.Fatalf("out = %+v, err = %v; want no restart without an init port", out, err)
	}
}

func TestRefusedUpdateExitsOneAndChangesNothing(t *testing.T) {
	t.Parallel()
	cases := []struct {
		reason string
		// last is the command line that must follow the reason; "" means none.
		last string
	}{
		{"self-update skipped: CI is set", "to update, run gabo update from a terminal"},
		{"self-update skipped: GABO_NO_SELF_UPDATE is set", "to update, run gabo update from a terminal"},
		{"self-update skipped: stdin is not a terminal", "to update, run gabo update from a terminal"},
		{"self-update unavailable: this gabo build pins no release signing key", "to update, install it with: go install github.com/testeos-z/gabo-ai/apps/cli/cmd/gabo@v0.21.0"},
		{"installed by a package manager at /usr/bin/gabo: upgrade it to 0.21.0 with that package manager", ""},
	}
	for _, c := range cases {
		t.Run(c.reason, func(t *testing.T) {
			t.Parallel()
			in := &fakeInit{project: true}
			up := &fakeUpdater{lines: []string{c.reason}}
			out, err := NewUseCase(fakeLatest{v: "0.21.0"}, up, "0.20.0").WithInit(in).Run(context.Background())
			if err == nil || out.Restart || in.restarts != 0 {
				t.Fatalf("out = %+v, err = %v, restarts = %d; want exit 1 and no init", out, err, in.restarts)
			}
			if len(out.Lines) == 0 || out.Lines[0] != c.reason {
				t.Fatalf("lines = %q, want the reason first", out.Lines)
			}
			if c.last == "" {
				if len(out.Lines) != 1 {
					t.Fatalf("lines = %q, want the reason only", out.Lines)
				}
			} else if got := out.Lines[len(out.Lines)-1]; !strings.HasPrefix(got, c.last) {
				t.Fatalf("last line = %q, want it to start with %q", got, c.last)
			}
		})
	}
}

func TestDeclinedUpdateIsNotAnError(t *testing.T) {
	t.Parallel()
	in := &fakeInit{project: true}
	up := &fakeUpdater{lines: []string{"not updated"}}
	out, err := NewUseCase(fakeLatest{v: "0.21.0"}, up, "0.20.0").WithInit(in).Run(context.Background())
	if err != nil || out.Restart || in.restarts != 0 || !slices.Equal(out.Lines, []string{"not updated"}) {
		t.Fatalf("out = %+v, err = %v, restarts = %d", out, err, in.restarts)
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
