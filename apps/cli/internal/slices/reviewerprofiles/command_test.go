package reviewerprofiles

import (
	"io"
	"strings"
	"testing"
)

func TestProfilesHelpListsSubcommands(t *testing.T) {
	t.Parallel()
	cmd := NewCommand(NewUseCase(&memFS{}, func() (string, error) { return "gabo.yaml", nil }))
	names := map[string]bool{}
	for _, c := range cmd.Commands() {
		names[c.Name()] = true
	}
	for _, want := range []string{"add", "edit", "remove"} {
		if !names[want] {
			t.Errorf("profiles has no %s subcommand", want)
		}
	}
}

// edit refuses --full with --check or --script, as add does, and writes nothing.
func TestEditRefusesFullWithChecks(t *testing.T) {
	t.Parallel()
	const want = "review.profiles[1]: set either checks or full: true, not both"
	for _, flags := range [][]string{{"--check", "go vet ./..."}, {"--script", "links"}} {
		mem := &memFS{data: []byte(base)}
		cmd := NewCommand(NewUseCase(mem, func() (string, error) { return "gabo.yaml", nil }))
		cmd.SetArgs(append([]string{"edit", "backend", "--full"}, flags...))
		cmd.SetOut(io.Discard)
		cmd.SetErr(io.Discard)
		if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("edit --full %v: error = %v, want %q", flags, err, want)
		}
		if mem.writes != 0 || string(mem.data) != base {
			t.Errorf("edit --full %v: gabo.yaml changed after a refused edit", flags)
		}
	}
}
