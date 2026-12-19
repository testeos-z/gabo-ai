package update

import (
	"bytes"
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
