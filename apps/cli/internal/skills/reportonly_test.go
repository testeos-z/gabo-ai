package skills

import (
	"strings"
	"testing"
)

// Spec 0036 S8 (plan T5): a new convention is report-only until the owner makes
// it mandatory; a deviation of a non-mandatory convention is reported and nothing
// is enforced. Only the owner sets mandatory, through the documents PR (T3).
func TestConventionsAreReportOnlyUntilTheOwnerMakesThemMandatory(t *testing.T) {
	t.Parallel()
	_, sec, ok := strings.Cut(readCatalog(t, "gabo-assistant/references/personalization.md"), "## Personalization (D22)")
	if !ok {
		t.Fatal("gabo-assistant/SKILL.md: no Personalization section")
	}
	sec, _, _ = strings.Cut(sec, "\n## ")
	requireIn(t, "gabo-assistant Personalization", sec, []string{
		"**Report-only default (intent 0036 S8):**",
		"a new convention is `report-only`",
		"a deviation is reported and nothing is enforced",
		"only the owner sets `mandatory` in `docs/product/CONVENTIONS.md` through the documents PR",
		"a mandatory convention is no longer report-only",
		"a deviation of a non-mandatory convention yields a report and no action",
	})
}
