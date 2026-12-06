package main

import (
	"bytes"
	"strings"
	"testing"
)

func helpOf(t *testing.T, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	root := newRootCommand(deps{version: "1.2.3"})
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(append(args, "--help"))
	if err := root.Execute(); err != nil {
		t.Fatalf("%v: %v", args, err)
	}
	return out.String()
}

// Intent 0035 S5, S11 (plan T18): the help text of `gabo config show` names
// the apply column, its three values and the Pi limit.
func TestConfigHelpMatchesEngineDocs(t *testing.T) {
	t.Parallel()
	got := helpOf(t, "config", "show")
	for _, s := range []string{"how it is applied", "agent file", "launch", "not applied: <reason>", "Pi profile", "models.<engine>.<role>", "deprecated"} {
		if !strings.Contains(got, s) {
			t.Errorf("config show --help: missing %q:\n%s", s, got)
		}
	}
}

// Intent 0034 S5, S11 (plan T9): the help text of `gabo config` and
// `gabo config show` matches the public docs.
func TestConfigHelpMatchesDocs(t *testing.T) {
	t.Parallel()
	want := map[string][]string{
		"config":      {"gabo.local.yaml", "lowest to highest", "team-locked", "user-overridable", "personal"},
		"config show": {"gabo.local.yaml", "local", "user", "project", "default", "team-locked"},
	}
	for name, args := range map[string][]string{"config": {"config"}, "config show": {"config", "show"}} {
		got := helpOf(t, args...)
		for _, s := range want[name] {
			if !strings.Contains(got, s) {
				t.Errorf("%s --help: missing %q:\n%s", name, s, got)
			}
		}
	}
}
