package skills

import (
	"strings"
	"testing"
)

// Spec 0036 S9 (plan T6): when the opposite pattern of a convention is observed
// 3 times, gabo proposes retiring or changing it to the owner; fewer than 3 send
// no proposal, and a convention is retired only with the owner's approval.
func TestConventionRetirementNeedsThreeOppositeObservationsAndOwnerApproval(t *testing.T) {
	t.Parallel()
	b := readCatalog(t, "gabo-assistant/references/personalization.md")
	_, rest, ok := strings.Cut(b, "## Personalization (D22)")
	if !ok {
		t.Fatal("no Personalization section")
	}
	section, _, _ := strings.Cut(rest, "\n## ")
	requireIn(t, "gabo-assistant Personalization", section, []string{
		"**Retirement (intent 0036 S9):**",
		"when the opposite pattern of a convention is observed 3 times, the assistant proposes to the owner to retire or change that convention",
		"fewer than 3 opposite observations send no proposal",
		"A convention is retired only with the owner's approval",
		"without it the convention stays in force",
		"the entry stays in force until the owner approves that PR",
	})
}
