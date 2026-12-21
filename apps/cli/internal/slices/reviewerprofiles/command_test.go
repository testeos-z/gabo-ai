package reviewerprofiles

import "testing"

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
