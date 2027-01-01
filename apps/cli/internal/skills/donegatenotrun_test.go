package skills

import (
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewplan"
)

// doneGateSentence returns the done gate of gabo-cycle step 6 (S18): the text from "The done gate (S18)"
// up to "The report gate (S19)".
func doneGateSentence(t *testing.T) string {
	t.Helper()
	_, gate, ok := strings.Cut(step6(t, readCycleSkill(t)), "The done gate (S18)")
	if !ok {
		t.Fatal("gabo-cycle step 6: no done gate (The done gate (S18))")
	}
	gate, _, _ = strings.Cut(gate, "The report gate (S19)")
	return gate
}

// Intent 0049 S14 and the review of T1 (PR #1646): the done gate accepts a not run check only with the
// reason of the review plan. Three cases: a valid reason passes, another reason is refused, a reused
// entry passes.
func TestDoneGateAcceptsNotRunOnlyWithThePlanReason(t *testing.T) {
	t.Parallel()
	gate := doneGateSentence(t)
	t.Run("valid plan reason passes", func(t *testing.T) {
		want := "`not run: " + reviewplan.SkipReason + "`"
		if !strings.Contains(gate, want) {
			t.Errorf("done gate does not accept %s", want)
		}
	})
	t.Run("another reason is refused", func(t *testing.T) {
		if !strings.Contains(gate, "`refused: not run without a plan reason: <command>`") {
			t.Error("done gate does not refuse a not run entry with another reason")
		}
	})
	t.Run("reused entry passes", func(t *testing.T) {
		for _, s := range []string{"`reused`", "`by`", "`commit`", "`at`", "passes"} {
			if !strings.Contains(gate, s) {
				t.Errorf("done gate lacks %q for a reused entry", s)
			}
		}
	})
}

// Intent 0049 S14 (plan T9): the coder skill says what a reused entry and a not run entry are, and who may rely on them.
func TestCoderSkillNamesReusedAndNotRunChecks(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-coder/SKILL.md")
	requireIn(t, "gabo-coder/SKILL.md", doc, []string{
		"`reused`",
		"`by`", "`commit`", "`at`",
		"`not run: " + reviewplan.SkipReason + "`",
		"the review plan's reason",
		"the done gate accepts no other `not run` reason",
		"the reviewer relies on neither",
	})
}

// Intent 0049 S14 (plan T9): both agent prompts name the reused entry and the not run reason of the plan.
func TestCoderPromptsNameReusedAndNotRunChecks(t *testing.T) {
	t.Parallel()
	prompts := canonicalPrompts(t)
	for _, name := range []string{"gabo-worker-coder.md", "gabo-worker-profile.md"} {
		doc, ok := prompts[promptsPrefix+name]
		if !ok {
			t.Fatalf("%s: no canonical prompt", name)
		}
		for _, s := range []string{"`reused`", "`not run: <reason>`"} {
			if !strings.Contains(doc, s) {
				t.Errorf("%s: missing %q", name, s)
			}
		}
	}
	if doc := prompts[promptsPrefix+"gabo-worker-coder.md"]; !strings.Contains(doc, "the review plan's reason") {
		t.Error("gabo-worker-coder.md: a not run check names no review plan reason")
	}
}
