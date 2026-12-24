package update

import (
	"bytes"
	"strings"
	"testing"
)

func TestCommandPrintsUpToDate(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	cmd := NewCommand(NewUseCase(fakeLatest{v: "0.20.0"}, &fakeUpdater{}, "0.20.0"))
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got := out.String(); got != "gabo 0.20.0 is up to date\n" {
		t.Fatalf("output = %q", got)
	}
}

func TestCommandLookupFailureIsAnError(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	cmd := NewCommand(NewUseCase(fakeLatest{err: errTest}, &fakeUpdater{}, "0.20.0"))
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{})
	if err := cmd.Execute(); err == nil {
		t.Fatal("Execute() error = nil, want the lookup error")
	}
}

func TestCommandRefusesArguments(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	cmd := NewCommand(NewUseCase(fakeLatest{v: "0.20.0"}, &fakeUpdater{}, "0.20.0"))
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"extra"})
	if err := cmd.Execute(); err == nil {
		t.Fatal("Execute() accepted an argument")
	}
}

func TestRestartFailureSaysBinaryNewProjectNot(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	in := &fakeInit{project: true, err: errTest}
	cmd := NewCommand(NewUseCase(fakeLatest{v: "0.21.0"}, &fakeUpdater{updated: true}, "0.20.0").WithInit(in))
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{})
	if err := cmd.Execute(); err == nil {
		t.Fatal("Execute() error = nil, want the restart error")
	}
	got := out.String()
	if !strings.Contains(got, "binary is new") || !strings.Contains(got, "this project is not updated") || !strings.Contains(got, "run gabo init in it") {
		t.Fatalf("output = %q, want the binary is new, the project is not, and gabo init named", got)
	}
}

func TestRestartRunsOnlyAfterOutputIsPrinted(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	in := &fakeInit{project: true}
	in.onRestart = func() {
		if out.Len() == 0 {
			t.Error("gabo init restarted before the update lines were printed")
		}
	}
	cmd := NewCommand(NewUseCase(fakeLatest{v: "0.20.0"}, &fakeUpdater{}, "0.20.0").WithInit(in))
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{})
	if err := cmd.Execute(); err != nil || in.restarts != 1 {
		t.Fatalf("Execute() = %v, restarts = %d; want one restart of gabo init", err, in.restarts)
	}
}

// Intent 0047 S32: --yes reaches the updater, and only when it is given.
func TestYesFlagReachesTheUpdater(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{}, {"--yes"}, {"--yes=false"}} {
		up := &fakeUpdater{updated: true}
		cmd := NewCommand(NewUseCase(fakeLatest{v: "0.32.0"}, up, "0.30.0"))
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetArgs(args)
		if err := cmd.Execute(); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if want := len(args) == 1 && args[0] == "--yes"; up.yes != want || len(up.calls) != 1 {
			t.Errorf("%v: yes = %v, calls %v; want yes %v and one call", args, up.yes, up.calls, want)
		}
	}
}

func TestHelpSeparatesTheTwoYesFlags(t *testing.T) {
	t.Parallel()
	long := NewCommand(NewUseCase(fakeLatest{}, &fakeUpdater{}, "0.30.0")).Long
	for _, want := range []string{"blocks it in a coder session", "gabo init --yes is another flag", "never updates gabo"} {
		if !strings.Contains(long, want) {
			t.Errorf("help does not say %q", want)
		}
	}
}
