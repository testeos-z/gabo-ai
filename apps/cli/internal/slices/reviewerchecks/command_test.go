package reviewerchecks

import (
	"bytes"
	"strings"
	"testing"
)

func TestChecksCommandHasNewAndList(t *testing.T) {
	t.Parallel()
	cmd := NewCommand(newUC(newMem()))
	names := map[string]bool{}
	for _, c := range cmd.Commands() {
		names[c.Name()] = true
	}
	for _, want := range []string{"new", "list"} {
		if !names[want] {
			t.Errorf("checks has no %s subcommand", want)
		}
	}
}

func TestChecksNewRequiresFromAndWritesTheCopy(t *testing.T) {
	t.Parallel()
	m := newMem()
	cmd := NewCommand(newUC(m))
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"new", "links", "--from", "markdown-links"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if _, ok := m.files[testRoot+"/.gabo/review/checks/links"]; !ok {
		t.Fatal("copy not written")
	}
	if !strings.Contains(out.String(), "script: links") {
		t.Fatalf("output = %q", out.String())
	}
}

func TestChecksListPrintsBasesAndProjectScripts(t *testing.T) {
	t.Parallel()
	m := newMem()
	cmd := NewCommand(newUC(m))
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"list"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	want := "bases:\n  markdown-links\n  throwaway-db\nproject (.gabo/review/checks):\n  (none)\n"
	if out.String() != want {
		t.Fatalf("output = %q, want %q", out.String(), want)
	}
}
