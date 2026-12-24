package reviewerprofiles

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func runCmd(t *testing.T, cmd *cobra.Command, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func baseUseCase() *UseCase {
	return NewUseCase(&memFS{data: []byte(base)}, func() (string, error) { return "gabo.yaml", nil })
}

func TestListPrintsEachProfileWithItsGlobs(t *testing.T) {
	t.Parallel()
	got, err := runCmd(t, NewCommand(baseUseCase()), "list")
	if err != nil {
		t.Fatalf("list error = %v", err)
	}
	want := "docs: paths docs/**\nbackend: paths apps/cli/**\n"
	if got != want {
		t.Fatalf("list output = %q, want %q", got, want)
	}
}

func TestShowPrintsOneProfile(t *testing.T) {
	t.Parallel()
	got, err := runCmd(t, NewCommand(baseUseCase()), "show", "backend")
	if err != nil {
		t.Fatalf("show error = %v", err)
	}
	want := "profile backend\npaths: apps/cli/**\nexclude: none\nrubric: none\nchecks: go vet ./...\n"
	if got != want {
		t.Fatalf("show output = %q, want %q", got, want)
	}
	got, err = runCmd(t, NewCommand(baseUseCase()), "show", "docs")
	if err != nil {
		t.Fatalf("show docs error = %v", err)
	}
	if want := "profile docs\npaths: docs/**\nexclude: none\nrubric: docs\nchecks: none\n"; got != want {
		t.Fatalf("show docs output = %q, want %q", got, want)
	}
}

func TestShowUnknownNameIsRefused(t *testing.T) {
	t.Parallel()
	_, err := runCmd(t, NewCommand(baseUseCase()), "show", "nope")
	if err == nil || !strings.Contains(err.Error(), "nope") {
		t.Fatalf("show nope error = %v, want a refusal naming the profile", err)
	}
}

func TestExplainNamesProfileAndGlob(t *testing.T) {
	t.Parallel()
	got, err := runCmd(t, NewExplainCommand(baseUseCase()), "docs/x.md")
	if err != nil {
		t.Fatalf("explain error = %v", err)
	}
	if want := "docs/x.md matches profile docs (glob docs/**)\n"; got != want {
		t.Fatalf("explain output = %q, want %q", got, want)
	}
}

func TestExplainUnmatchedSaysFullListRuns(t *testing.T) {
	t.Parallel()
	got, err := runCmd(t, NewExplainCommand(baseUseCase()), "README.md")
	if err != nil {
		t.Fatalf("explain error = %v", err)
	}
	if want := "no profile matches: the full review.checks list runs\n"; got != want {
		t.Fatalf("explain output = %q, want %q", got, want)
	}
}
