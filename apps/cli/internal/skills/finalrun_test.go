package skills

import "testing"

// Intent 0048 plan T13 (S9, S10, S12, D6, D7): the final run skill and the
// landing rules that start it. Each test carries the proof row of its case.

// V13 and S9: the final run skill says how a fresh agent follows the `agent`
// close rows with only proof.md and the user docs, and what it writes.
func TestI0048V13FinalRunSkillSaysHowAFreshAgentRuns(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-final-run/SKILL.md", readCatalog(t, "gabo-final-run/SKILL.md"), []string{
		"name: gabo-final-run",
		"a fresh context",
		"`agent` close rows",
		"`proof.md`",
		"the user docs",
		"no coder report",
		"`pass`", "`fail`", "`not run: <reason>`",
		"commit where each row was tried",
		"clean environment",
		"temporary home",
		"only the login of its engine",
		"`not run: <tool> not available`",
		"A `pass` without evidence counts as `not run`",
		"Nobody tells the agent where a fault is",
		"in a temporary project or an isolated browser",
		"the reviewer runs every scripted close row on the intent pull request",
		"the owner reads the record on the intent pull request",
		"held back: <reason>",
		"The `Seen:` text always goes with the row",
		"a credential or personal data",
		"before it opens he is needed only for a waiver",
		"`context` rows",
		"`owner` rows",
		"`proven in <NNNN>`",
		"never as passed",
	})
}

// V13 and S9.2, S10.1, S10.2: the landing rules start the final run after the
// sync, save its record, post it on the intent pull request, stop the pour on
// a fail or not run row with no waiver, and run rows again after a new commit.
func TestI0048V13LandingRulesStartTheFinalRun(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-cycle/references/landing-branches.md", readCatalog(t, "gabo-cycle/references/landing-branches.md"), []string{
		"Final run (intent 0048 S9, S10, S12, D7)",
		"after the sync",
		"`gabo-final-run`",
		"`gabo/trace/<run id>`",
		"on the intent pull request",
		"A `fail` or `not run` row stops the pour",
		"the owner waives that row in writing",
		"run again after a new commit",
		"impact is `unknown`",
		"each `proven` line as `proven in <NNNN>`",
		"At the repetition limit of the plan nothing more runs, and one question goes to the owner.",
		"An intent with no close row has no final run",
		"The reviewer never merges the intent pull request of an intent with close rows",
		"With close rows and a BLOCKED task there is no final run, so the intent pull request does not open; the wave report says so.",
	})
}

// V13 and D6: the close and the wave close point at the final run, and the
// end-to-end review skill keeps its steps for the web surface of a code task;
// the person-like check of a finished intent runs in the final run.
func TestI0048V13CloseAndE2EPointAtTheFinalRun(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-cycle/references/close-and-report.md", readCatalog(t, "gabo-cycle/references/close-and-report.md"), []string{
		"`gabo-final-run`",
		"through `repository_host` only (one `Refs #<task>` line per merged task), request its review",
		"once the owner's merge is verified",
	})
	requireIn(t, "gabo-assistant/references/wave-close.md", readCatalog(t, "gabo-assistant/references/wave-close.md"), []string{
		"`gabo-final-run`",
		"When the intent has close rows, the summary also carries the `gabo-final-run` record: the `owner` rows as questions, each `proven` line as `proven in <NNNN>`, and the rows approved without the owner.",
		"`owner` rows as questions",
	})
	requireIn(t, "gabo-review-e2e/SKILL.md", readCatalog(t, "gabo-review-e2e/SKILL.md"), []string{
		"`gabo-final-run`",
		"D6",
	})
}
