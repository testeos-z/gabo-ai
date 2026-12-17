package skills

import (
	"strings"
	"testing"
)

// Spec 0036 S4: a person convention is proposed for the conventions list of
// ~/.config/gabo/config.yaml plus the global-scope memory record, only after
// the owner approves; never a repository file, never a secret.
func TestPersonConventionProposalNeedsOwnerApproval(t *testing.T) {
	t.Parallel()
	b, err := content.ReadFile("gabo-assistant/references/personalization.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := strings.Cut(string(b), "## Personalization (D22)")
	if !ok {
		t.Fatal("no Personalization section")
	}
	section, _, _ := strings.Cut(rest, "\n## ")
	for _, s := range []string{
		"**Person conventions (intent 0036 S4):**",
		"the `conventions` list of `~/.config/gabo/config.yaml`",
		"plus the global-scope memory record",
		"only after the owner approves it",
		"Unapproved, the proposal stays pending and nothing is written",
		"never touches a repository file",
		"stores no secret or sensitive personal data",
	} {
		if !strings.Contains(section, s) {
			t.Errorf("gabo-assistant Personalization: missing %q", s)
		}
	}
}
