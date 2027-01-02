package skills

import (
	"strings"
	"testing"
)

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
		"Look for it before you say that it is missing",
		"one tool that does not answer is not the end of the search",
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


// Intent 0048 T15 (S16), I0048V19: the final run writes the stamps the wave report
// prints, so a finished wave does not print unknown by default.
func TestI0048V19LandingRulesStampTheFinalRun(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-cycle/references/landing-branches.md", readCatalog(t, "gabo-cycle/references/landing-branches.md"), []string{
		"`final-run-started`",
		"one `final-run-row` for each record line",
		"`final-run-finished` when the record is complete",
		"`final-run-cost`",
		"scripted close row",
		"from the reviewer's comment on the intent pull request",
	})
}

// Intent 0048 T15 (S16), I0048V19: each review of a head stamps its code read.
func TestI0048V19OutcomesStampTheCodeReads(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-cycle/references/outcomes.md", readCatalog(t, "gabo-cycle/references/outcomes.md"), []string{
		"stamp code-read",
		"last `code read:` line",
		"once per pull request and head",
		"the intent pull request's review",
	})
}

// Intent 0048 T15 (S16), I0048V19: the wave report no longer says the cycle writes nothing.
func TestI0048V19WaveReportStampsCodeReadsBeforeTheFinalRun(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-wave-report/SKILL.md")
	requireIn(t, "gabo-wave-report", doc, []string{
		"Before running `final-run`, stamp each missing code read as `gabo-cycle/references/outcomes.md` describes",
		"`gabo-cycle/references/landing-branches.md`",
	})
	if strings.Contains(doc, "the cycle does not write them yet") {
		t.Error("gabo-wave-report SKILL.md still says the cycle does not write the final run and code read stamps")
	}
}

// Intent 0048 T15 (S16), I0048V19, follow-up of T13: a secret or personal value is never copied in Seen.
func TestI0048V19FinalRunNeverCopiesASecretInSeen(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-final-run/SKILL.md", readCatalog(t, "gabo-final-run/SKILL.md"), []string{
		"A secret or personal value is never copied in `Seen:`",
		"the text describes it",
	})
}