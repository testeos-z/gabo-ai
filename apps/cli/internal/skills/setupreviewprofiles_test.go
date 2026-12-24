package skills

import (
	"strings"
	"testing"
)

// The proposal of review profiles (intent 0047 S25) lives in its reference
// file: it proposes before it asks, writes only after the owner accepts, and
// a declined proposal writes nothing.
func TestSetupReviewProfilesProposalWritesOnlyAfterAccept(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-setup/references/review-profiles.md")
	requireAll(t, doc, []string{"## Propose", "## Accept", "## Write", "gabo reviewer profiles add", "byte-identical"})
	propose := strings.Index(doc, "## Propose")
	accept := strings.Index(doc, "## Accept")
	write := strings.Index(doc, "## Write")
	add := strings.Index(doc, "gabo reviewer profiles add")
	if !(propose < accept && accept < write && write <= add) {
		t.Fatalf("sections out of order: Propose %d, Accept %d, Write %d, add %d; nothing may be written before the accept", propose, accept, write, add)
	}
}

// Each check of a proposed profile is shown as configured (already in
// review.checks) or new, in one table (intent 0047 S25).
func TestSetupReviewProfilesProposalShowsCheckStatus(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-setup/references/review-profiles.md")
	requireAll(t, doc, []string{"| profile | paths | check | status |", "| configured |", "| new |"})
}

// SKILL.md loads the reference and names the one gabo command it may run
// for this step, next to its four-command rule (intent 0047 S25).
func TestSetupSkillLoadsReviewProfiles(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-setup/SKILL.md")
	requireAll(t, doc, []string{"references/review-profiles.md", "Four commands", "gabo reviewer profiles add"})
}
