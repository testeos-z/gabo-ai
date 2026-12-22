package enginesprobe

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
)

// fakeDriver is a hand-written fake engine for the probe use case.
type fakeDriver struct {
	name      string
	version   string
	missing   bool
	untrusted bool
	checks    Checks
	err       error
	probed    []string
	trusted   []string
}

func (f *fakeDriver) Engine() string { return f.name }

func (f *fakeDriver) Version(context.Context) (string, bool, error) {
	return f.version, !f.missing, nil
}

func (f *fakeDriver) Trusted(_ context.Context, scratch string) (bool, error) {
	f.trusted = append(f.trusted, scratch)
	return !f.untrusted, nil
}

func (f *fakeDriver) Probe(_ context.Context, scratch string) (Checks, error) {
	f.probed = append(f.probed, scratch)
	return f.checks, f.err
}

type fakeScratch struct{ dirs []string }

func (s *fakeScratch) Prepare(dir string) error {
	s.dirs = append(s.dirs, dir)
	return nil
}

const (
	project = "/work/repo"
	home    = "/home/dev"
)

var allPass = Checks{SymlinkedAgent: Pass, NoModelInherits: Pass, LaunchModelChannel: Pass, PointerCanary: Pass}

func newUC(fs *kerneltest.FS, sc *fakeScratch, drivers ...Driver) *UseCase {
	return NewUseCase(fs, sc, drivers, Options{Project: project, Home: home, TempDir: "/tmp"})
}

func resultsFile() string { return filepath.Join(project, ResultsPath) }

func TestRunWritesOneObjectWithVersionAndFourChecksPerEngine(t *testing.T) {
	t.Parallel()
	fs := &kerneltest.FS{}
	sc := &fakeScratch{}
	claude := &fakeDriver{name: "claude", version: "2.1.0", checks: allPass}
	pi := &fakeDriver{name: "pi", version: "0.9.1", checks: Checks{
		SymlinkedAgent: Pass, NoModelInherits: Pass, LaunchModelChannel: Fail, PointerCanary: NotRun("no canary agent"),
	}}
	lines, err := newUC(fs, sc, claude, pi).Run(context.Background(), "")
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	want := `{
  "engines": {
    "claude": {
      "version": "2.1.0",
      "checks": {
        "symlinked_agent": "pass",
        "no_model_inherits": "pass",
        "launch_model_channel": "pass",
        "pointer_canary": "pass"
      }
    },
    "pi": {
      "version": "0.9.1",
      "checks": {
        "symlinked_agent": "pass",
        "no_model_inherits": "pass",
        "launch_model_channel": "fail",
        "pointer_canary": "not run: no canary agent"
      }
    }
  }
}
`
	if got := fs.Files[resultsFile()]; got != want {
		t.Fatalf("results file =\n%s\nwant\n%s", got, want)
	}
	if !slices.Equal(fs.Writes, []string{resultsFile()}) {
		t.Fatalf("writes = %v, want only %s", fs.Writes, resultsFile())
	}
	wantLines := []string{
		"claude 2.1.0: symlinked_agent pass, no_model_inherits pass, launch_model_channel pass, pointer_canary pass",
		"pi 0.9.1: symlinked_agent pass, no_model_inherits pass, launch_model_channel fail, pointer_canary not run: no canary agent",
	}
	if !slices.Equal(lines, wantLines) {
		t.Fatalf("lines = %q, want %q", lines, wantLines)
	}
}

func TestRunUsesAScratchProjectUnderHomePerEngine(t *testing.T) {
	t.Parallel()
	sc := &fakeScratch{}
	claude := &fakeDriver{name: "claude", version: "1", checks: allPass}
	if _, err := newUC(&kerneltest.FS{}, sc, claude).Run(context.Background(), ""); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	want := filepath.Join(home, ".local", "share", "gabo", "probe", "claude")
	if !slices.Equal(sc.dirs, []string{want}) || !slices.Equal(claude.probed, []string{want}) {
		t.Fatalf("scratch = %v, probed = %v, want %s", sc.dirs, claude.probed, want)
	}
}

func TestRunRefusesAHomeUnderTheTempDir(t *testing.T) {
	t.Parallel()
	for _, h := range []string{"/tmp/home", "/tmp", "", "relative/home"} {
		fs := &kerneltest.FS{}
		sc := &fakeScratch{}
		uc := NewUseCase(fs, sc, []Driver{&fakeDriver{name: "claude", checks: allPass}}, Options{Project: project, Home: h, TempDir: "/tmp"})
		if _, err := uc.Run(context.Background(), ""); err == nil {
			t.Fatalf("home %q: Run() error = nil, want a refusal", h)
		}
		if len(fs.Writes) != 0 || len(sc.dirs) != 0 {
			t.Fatalf("home %q: wrote %v and prepared %v, want nothing", h, fs.Writes, sc.dirs)
		}
	}
}

func TestRunReportsAnUntrustedCodexAsNotRun(t *testing.T) {
	t.Parallel()
	fs := &kerneltest.FS{}
	codex := &fakeDriver{name: "codex", version: "0.50.0", untrusted: true, checks: allPass}
	lines, err := newUC(fs, &fakeScratch{}, codex).Run(context.Background(), "")
	if err != nil {
		t.Fatalf("Run() error = %v, want nil (exit 0)", err)
	}
	scratch := filepath.Join(home, ".local", "share", "gabo", "probe", "codex")
	if want := []string{"codex: not run: trust " + scratch + " first"}; !slices.Equal(lines, want) {
		t.Fatalf("lines = %q, want %q", lines, want)
	}
	if len(codex.probed) != 0 {
		t.Fatalf("probed an untrusted project: %v", codex.probed)
	}
	res, found, err := Read(fs, project)
	if err != nil || !found {
		t.Fatalf("Read() = found %v, err %v", found, err)
	}
	got := res.Engines["codex"]
	reason := NotRun("trust " + scratch + " first")
	if got.Version != "0.50.0" || got.Checks != (Checks{SymlinkedAgent: reason, NoModelInherits: reason, LaunchModelChannel: reason, PointerCanary: reason}) {
		t.Fatalf("codex result = %+v", got)
	}
}

func TestRunReportsAMissingEngineAndAProbeErrorAsNotRun(t *testing.T) {
	t.Parallel()
	fs := &kerneltest.FS{}
	sc := &fakeScratch{}
	pi := &fakeDriver{name: "pi", missing: true}
	oc := &fakeDriver{name: "opencode", version: "1.0", err: errors.New("boom")}
	lines, err := newUC(fs, sc, pi, oc).Run(context.Background(), "")
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if want := []string{"pi: not run: not installed", "opencode: not run: probe error: boom"}; !slices.Equal(lines, want) {
		t.Fatalf("lines = %q, want %q", lines, want)
	}
	if slices.Contains(sc.dirs, filepath.Join(home, ".local", "share", "gabo", "probe", "pi")) {
		t.Fatalf("prepared a scratch project for an engine that is not installed: %v", sc.dirs)
	}
	res, _, _ := Read(fs, project)
	if c := res.Engines["pi"].Checks; c.PointerCanary != NotRun("not installed") {
		t.Fatalf("pi checks = %+v", c)
	}
	if c := res.Engines["opencode"].Checks; c.SymlinkedAgent != NotRun("probe error: boom") {
		t.Fatalf("opencode checks = %+v", c)
	}
}

type unconnected struct{ fakeDriver }

func (unconnected) Version(context.Context) (string, bool, error) { return "", false, ErrUnconnected }

func TestRunReportsAnUnconnectedDriverAsPorConectar(t *testing.T) {
	t.Parallel()
	sc := &fakeScratch{}
	lines, err := newUC(&kerneltest.FS{}, sc, &unconnected{fakeDriver{name: "codex"}}).Run(context.Background(), "")
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if want := []string{"codex: not run: por conectar"}; !slices.Equal(lines, want) || len(sc.dirs) != 0 {
		t.Fatalf("lines = %q, scratch = %v; want %q and no scratch", lines, sc.dirs, want)
	}
}

func TestRunFillsAnUnreportedCheckAsNotRun(t *testing.T) {
	t.Parallel()
	fs := &kerneltest.FS{}
	claude := &fakeDriver{name: "claude", version: "1", checks: Checks{SymlinkedAgent: Pass, PointerCanary: Status("maybe")}}
	if _, err := newUC(fs, &fakeScratch{}, claude).Run(context.Background(), ""); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	res, _, _ := Read(fs, project)
	c := res.Engines["claude"].Checks
	if c.NoModelInherits != NotRun("not reported") || c.PointerCanary != NotRun("not reported") {
		t.Fatalf("checks = %+v, want not run: not reported for empty and unknown values", c)
	}
}

func TestRunOneEngineKeepsTheOtherEnginesLastResults(t *testing.T) {
	t.Parallel()
	fs := &kerneltest.FS{}
	claude := &fakeDriver{name: "claude", version: "1", checks: allPass}
	pi := &fakeDriver{name: "pi", version: "1", checks: allPass}
	if _, err := newUC(fs, &fakeScratch{}, claude, pi).Run(context.Background(), ""); err != nil {
		t.Fatalf("first Run() error = %v", err)
	}
	pi.version = "2"
	pi.checks.PointerCanary = Fail
	claude.checks.PointerCanary = Fail
	if _, err := newUC(fs, &fakeScratch{}, claude, pi).Run(context.Background(), "pi"); err != nil {
		t.Fatalf("second Run() error = %v", err)
	}
	if len(claude.probed) != 1 {
		t.Fatalf("claude probed %d times, want 1", len(claude.probed))
	}
	res, _, _ := Read(fs, project)
	if res.Engines["claude"].Checks.PointerCanary != Pass {
		t.Fatalf("claude result changed: %+v", res.Engines["claude"])
	}
	if got := res.Engines["pi"]; got.Version != "2" || got.Checks.PointerCanary != Fail {
		t.Fatalf("pi result = %+v, want the new run", got)
	}
}

func TestRunRefusesAnUnknownEngine(t *testing.T) {
	t.Parallel()
	fs := &kerneltest.FS{}
	_, err := newUC(fs, &fakeScratch{}, &fakeDriver{name: "claude"}).Run(context.Background(), "vim")
	if err == nil || !strings.Contains(err.Error(), "vim") || !strings.Contains(err.Error(), "claude") {
		t.Fatalf("Run(vim) error = %v, want one naming vim and the known engines", err)
	}
	if len(fs.Writes) != 0 {
		t.Fatalf("writes = %v, want none", fs.Writes)
	}
}

func TestReadMissingFileIsNoProbe(t *testing.T) {
	t.Parallel()
	res, found, err := Read(&kerneltest.FS{}, project)
	if err != nil || found || len(res.Engines) != 0 {
		t.Fatalf("Read() = %+v, found %v, err %v; want no probe", res, found, err)
	}
	if _, ok := res.Engine("claude"); ok {
		t.Fatal("Engine(claude) ok on no probe")
	}
}

func TestReadReturnsTheLastResultPerEngine(t *testing.T) {
	t.Parallel()
	fs := &kerneltest.FS{Files: map[string]string{resultsFile(): `{"engines":{"codex":{"version":"0.5","checks":{"symlinked_agent":"pass","no_model_inherits":"fail","launch_model_channel":"pass","pointer_canary":"not run: trust /h first"}}}}`}}
	res, found, err := Read(fs, project)
	if err != nil || !found {
		t.Fatalf("Read() found %v err %v", found, err)
	}
	got, ok := res.Engine("codex")
	if !ok || got.Version != "0.5" || got.Checks.NoModelInherits != Fail || got.Checks.PointerCanary.Reason() != "trust /h first" {
		t.Fatalf("Engine(codex) = %+v, %v", got, ok)
	}
}

func TestReadMalformedFileIsAnErrorNamingThePath(t *testing.T) {
	t.Parallel()
	fs := &kerneltest.FS{Files: map[string]string{resultsFile(): "{not json"}}
	_, _, err := Read(fs, project)
	if err == nil || !strings.Contains(err.Error(), ResultsPath) {
		t.Fatalf("Read() error = %v, want one naming %s", err, ResultsPath)
	}
}
