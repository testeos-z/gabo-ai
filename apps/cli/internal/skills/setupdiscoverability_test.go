package skills

import "testing"

// Intent 0037 S8 to S11 (plan T11b): the gabo-setup skill states the same one
// star and badge question as gabo init (T11a), with the same guard and answers.

// The one question is asked once, with yes by Enter, and both answers are
// recorded in their own layer (D1, D2).
func TestSetupAsksTheStarAndBadgeOnce(t *testing.T) {
	t.Parallel()
	ask := setupStep(t, "**Ask.**", "\n2. ") + "\n" + refDoc(t, "gabo-setup/references/ask-details.md")
	requireAll(t, ask, []string{
		"**Star and badge.**",
		"Star testeos-z/gabo-ai with gh and open a pull request that adds the Made with gabo-ai badge to this project's README? [Y/n]",
		"Star testeos-z/gabo-ai with gh? [Y/n]",
		"Open a pull request that adds the Made with gabo-ai badge to this project's README? [Y/n]",
		"Enter or `yes` answers yes", "`no` answers no", "asked once",
		"`discoverability.star`", "user config", "`discoverability.badge`", "`gabo.yaml`",
		"`repo.name` and `repo.integration_branch`", "`gabo-config-writer`",
	})
}

// A run with no owner answer records nothing, stars nothing and opens no
// pull request (S11, the non-interactive guard of T11a).
func TestSetupStarAndBadgeGuardCountsNoAnswer(t *testing.T) {
	t.Parallel()
	requireAll(t, setupDoc(t), []string{
		"no terminal", "`CI` is set", "`--yes`", "piped input", "counts as no answer",
		"record nothing", "star nothing", "open no pull request",
	})
}

// Yes stars the repository once with gh and reports it; a failure keeps the
// yes and prints the link (S9, S11).
func TestSetupStarsOnceWithGhOnYes(t *testing.T) {
	t.Parallel()
	requireAll(t, setupDoc(t), []string{
		"`gh api -X PUT /user/starred/testeos-z/gabo-ai`", "once",
		"A failed call", "the yes stays recorded", "`https://github.com/testeos-z/gabo-ai`",
		"`gh auth login`", "no usable `gh`", "nothing is written to the repository",
	})
}

// Yes on the badge opens one pull request to the integration branch that
// touches only the README badge line; a rerun opens none (S10, S11).
func TestSetupOpensOneBadgePullRequest(t *testing.T) {
	t.Parallel()
	requireAll(t, setupDoc(t), []string{
		"`gabo/made-with-gabo-ai-badge`", "to `repo.integration_branch`", "only the README badge line",
		"[![Made with gabo-ai](https://raw.githubusercontent.com/testeos-z/gabo-ai/main/docs/assets/made-with-gabo-ai.png)](https://github.com/testeos-z/gabo-ai)",
		"no second pull request while one is open or merged",
		"A no or an unanswered state performs no write", "Never star or edit without a recorded yes",
	})
}

// The setup output reports the star and badge answers and what each did.
func TestSetupOutputReportsTheStarAndBadge(t *testing.T) {
	t.Parallel()
	requireAll(t, setupDoc(t), []string{"the star and badge answers"})
}
