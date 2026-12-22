package main

import (
	"bytes"
	"strings"
	"testing"
)

// Intent 0046 S15 (plan T10): gabo reviewer --help lists the review subcommands,
// and the group help names the review plan, the profiles and the check scripts.
func TestReviewerHelpListsTheReviewSubcommands(t *testing.T) {
	t.Parallel()
	root := newRootCommand(deps{version: "test"})
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"reviewer", "--help"})
	if err := root.Execute(); err != nil {
		t.Fatalf("reviewer --help error = %v", err)
	}
	for _, name := range []string{"model", "plan", "profiles", "explain", "checks"} {
		if !strings.Contains(out.String(), "\n  "+name+" ") {
			t.Fatalf("reviewer --help does not list %s:\n%s", name, out.String())
		}
	}
	reviewer, _, err := newRootCommand(deps{version: "test"}).Find([]string{"reviewer"})
	if err != nil {
		t.Fatalf("find reviewer: %v", err)
	}
	for _, want := range []string{"review plan", "profiles", "check"} {
		if !strings.Contains(reviewer.Short, want) {
			t.Fatalf("reviewer Short = %q, want it to name %q", reviewer.Short, want)
		}
	}
	profiles := newRootCommand(deps{version: "test"})
	out.Reset()
	profiles.SetOut(&out)
	profiles.SetArgs([]string{"reviewer", "profiles", "--help"})
	if err := profiles.Execute(); err != nil {
		t.Fatalf("reviewer profiles --help error = %v", err)
	}
	for _, name := range []string{"list", "show", "add", "edit", "remove"} {
		if !strings.Contains(out.String(), "\n  "+name+" ") {
			t.Fatalf("reviewer profiles --help does not list %s:\n%s", name, out.String())
		}
	}
}
