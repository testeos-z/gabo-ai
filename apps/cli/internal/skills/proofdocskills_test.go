package skills

import (
	"strings"
	"testing"
)

// Intent 0048 plan T14 (S3, S4, S6, S7, S8, S15): the skills write, check and
// respect the proof document. Each test carries the proof row of its case.

// V6, S3 and S4: gabo-pm writes proof.md after the acceptance and before the
// plan, and returns a requirement with no limit to the owner with a closed list.
func TestI0048V6GaboPmWritesProofBeforeThePlan(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-pm/SKILL.md")
	requireIn(t, "gabo-pm/SKILL.md", doc, []string{
		"write the intent's `proof.md` from `templates/proof.md`",
		"before the plan is written",
		"a person merges both before a wave starts",
		"has no limit",
		"a closed list of the cases it covers",
		"what stays outside it",
		"No plan starts until the owner accepts the changed text",
		"Ask this question of each requirement before you present a spec",
	})
	if strings.Contains(doc, "every secret") {
		t.Errorf("gabo-pm/SKILL.md quotes the requirement example of the spec")
	}
}

// V6 and S6: gabo-pm lists the scripts first, marks each one reused or new, and
// asks that the pull request of a new script shows a failed run.
func TestI0048V6GaboPmListsScriptsFirst(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-pm/SKILL.md", readCatalog(t, "gabo-pm/SKILL.md"), []string{
		"run `gabo reviewer checks list`",
		"list the scripts first",
		"`(reused)`",
		"`(new)`",
		"shows one run with a wrong expected result that fails",
		"until that merge the row does not count",
	})
}

// V6 and S3: gabo-dev-lead asks the approval of both documents, and the
// pre-write check refuses a plan until proof.md exists.
func TestI0048V6GaboDevLeadAsksApprovalOfBoth(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-dev-lead/SKILL.md", readCatalog(t, "gabo-dev-lead/SKILL.md"), []string{
		"ask the owner to approve both `plan.md` and `proof.md` in one question",
		"`gabo check --pre-write` refuses `plan.md` until `proof.md` exists",
	})
}

// V6, S3, S7 and S8: the cycle does not start a wave before the proof gate
// passes, stops on exit 1 except for a new close script, and stops only the
// tasks that a change of proof.md affects.
func TestI0048V6CycleRunsTheProofGate(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-cycle/SKILL.md", readCycleSkill(t), []string{
		"A change of its `proof.md` travels in its own pull request into the integration branch",
		"passes or does not apply",
		"stops only the tasks its rows affect",
		"the final run waits for it",
	})
	requireIn(t, "gabo-cycle/references/wave-start.md", readCatalog(t, "gabo-cycle/references/wave-start.md"), []string{
		"Proof gate (intent 0048 S3, S5, S8, S15)",
		"`gabo reviewer plan --intent <NNNN-slug> --base origin/<repo.integration_branch> --head HEAD`",
		"exit 1 stops the wave",
		"A `new` close script does not fail the gate",
		"`review.profiles is not set`",
		"When `plan.md` is not on `repo.integration_branch`, the wave does not start",
		"Run `git fetch origin` first",
		"ask the owner one question",
		"The wave does not start until the owner answers",
		"the gate does not run and the wave starts as today (S5)",
		"Proof gate (intent 0048 S3, S5, S8, S15), before step 2",
	})
}

// V6 and S8: the assistant's wave start points at the same proof gate.
func TestI0048V6AssistantWaveStartPointsAtTheProofGate(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-assistant/references/wave-start.md", readCatalog(t, "gabo-assistant/references/wave-start.md"), []string{
		"proof gate",
		"`gabo reviewer plan --intent`",
	})
}
