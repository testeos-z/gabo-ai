package skills

import (
	"strings"
	"testing"
)

// Intent 0037 S8 to S11 (plan T11b), amended by issue #1584: the gabo-setup
// skill asks the same one star question as gabo init, with the same guard, and
// leaves the badge to gabo init, which adds it by default.

// The one question covers the star only, is asked once with yes by Enter, and
// its answer goes to the user layer (D1, D2).
func TestSetupAsksTheStarOnce(t *testing.T) {
	t.Parallel()
	ask := setupStep(t, "**Ask.**", "\n2. ") + "\n" + refDoc(t, "gabo-setup/references/ask-details.md")
	requireAll(t, ask, []string{
		"**Star and badge.**", "about the star only",
		"Star testeos-z/gabo-ai with gh? [Y/n]",
		"Enter or `yes` answers yes", "`no` answers no", "once",
		"`discoverability.star`", "user config", "`gabo-config-writer`",
	})
	for _, gone := range []string{"Open a pull request that adds the Made with gabo-ai badge", "with gh and open a pull request"} {
		if strings.Contains(ask, gone) {
			t.Errorf("setup still asks about the badge: %q", gone)
		}
	}
}

// A run with no owner answer records nothing and stars nothing (S11, the
// non-interactive guard of T11a).
func TestSetupStarGuardCountsNoAnswer(t *testing.T) {
	t.Parallel()
	requireAll(t, setupDoc(t), []string{
		"no terminal", "`CI` is set", "`--yes`", "piped input", "counts as no answer",
		"record nothing", "star nothing",
	})
}

// Yes stars the repository once with gh and reports it; a failure keeps the
// yes and prints the link (S9, S11).
func TestSetupStarsOnceWithGhOnYes(t *testing.T) {
	t.Parallel()
	requireAll(t, setupDoc(t), []string{
		"`gh api -X PUT /user/starred/testeos-z/gabo-ai`", "once",
		"A failed call", "the yes stays recorded", "`https://github.com/testeos-z/gabo-ai`",
		"`gh auth login`", "no usable `gh`", "Never star without a recorded yes",
	})
}

// gabo init opens one badge pull request by default; the skill asks nothing,
// opens none itself and names the opt-out (S10, S11, issue #1584).
func TestSetupLeavesTheBadgeToGaboInit(t *testing.T) {
	t.Parallel()
	requireAll(t, setupDoc(t), []string{
		"Ask nothing and open no pull request yourself: `gabo init` adds the badge by default",
		"`repo.name` and `repo.integration_branch`",
		"`gabo/made-with-gabo-ai-badge`", "to `repo.integration_branch`", "only the README badge line",
		"[![Made with gabo-ai](https://raw.githubusercontent.com/testeos-z/gabo-ai/main/docs/assets/made-with-gabo-ai.png)](https://github.com/testeos-z/gabo-ai)",
		"in any state (open, merged or closed) opens no other", "closing it refuses the badge",
		"with `CI` set nothing is opened", "its exit code does not change",
		"`discoverability.badge: no` in `gabo.yaml` opens nothing and prints nothing",
	})
}

// The setup output reports the star answer and the badge result.
func TestSetupOutputReportsTheStarAndBadge(t *testing.T) {
	t.Parallel()
	requireAll(t, setupDoc(t), []string{"the star answer (recorded;", "the badge result of `gabo init`"})
}
