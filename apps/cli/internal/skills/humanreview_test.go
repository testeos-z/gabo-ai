package skills

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// humanReviewSkills are the human-like review skills of intent 0041 S12 (plan
// T21). Each one reviews a task type that the deterministic gate cannot judge;
// the gate itself (gabo-reviewer) stays as it is.
var humanReviewSkills = map[string][]string{
	"gabo-review-design": {"DESIGN.md", "rule id", "pass", "fail", "evidence"},
	"gabo-review-rubric": {"rubric", "pass", "fail", "evidence", "gabo-standards", "rubric item"},
	"gabo-review-e2e":    {"Orca browser", "isolated profile", "no owner logged-in sessions"},
}

var (
	designResultLine = regexp.MustCompile(`(?m)^- ([A-Z][A-Za-z]*[0-9]+): (pass|fail)\. Evidence: \S`)
	rubricResultLine = regexp.MustCompile(`(?m)^- (R[0-9]+): (pass|fail)\. Evidence: \S`)
)

func TestHumanReviewSkillsLaunchNoAgent(t *testing.T) {
	t.Parallel()
	for name := range humanReviewSkills {
		requireIn(t, name, readCatalog(t, name+"/SKILL.md"), []string{"launch no agent"})
	}
}

func TestHumanReviewSkillsLeaveTheGateAlone(t *testing.T) {
	t.Parallel()
	for name := range humanReviewSkills {
		requireIn(t, name, readCatalog(t, name+"/SKILL.md"), []string{"VERDICT", "reviewer/tests", "reviewer/review", "gabo-reviewer"})
	}
}

func TestHumanReviewDesignFixtureListsEveryRule(t *testing.T) {
	t.Parallel()
	fixture := readCatalog(t, "gabo-review-design/examples/design-review.md")
	applies := ruleList(t, fixture, "Rule ids that apply:")
	results := designResultLine.FindAllStringSubmatch(fixture, -1)
	seen := map[string]bool{}
	var listed []string
	for _, m := range results {
		seen[m[1]] = true
		listed = append(listed, m[1])
	}
	for _, id := range applies {
		if !seen[id] {
			t.Errorf("design review fixture leaves out rule id %s", id)
		}
	}
	if len(listed) != len(applies) {
		t.Errorf("design review fixture lists %d rule ids, %d apply: %v", len(listed), len(applies), listed)
	}
	requireIn(t, "gabo-review-design", readCatalog(t, "gabo-review-design/SKILL.md"), []string{"Rule ids that apply", "never invent a rule id"})
}

func TestHumanReviewRubricScoresEveryItem(t *testing.T) {
	t.Parallel()
	fixture := readCatalog(t, "gabo-review-rubric/examples/docs-review.md")
	items := ruleList(t, fixture, "Rubric items:")
	scored := map[string]bool{}
	for _, m := range rubricResultLine.FindAllStringSubmatch(fixture, -1) {
		scored[m[1]] = true
	}
	for _, id := range items {
		if !scored[id] {
			t.Errorf("rubric fixture does not score item %s", id)
		}
	}
	if !slices.Contains(items, "R3") {
		t.Errorf("rubric fixture lacks the item handed over by gabo-standards")
	}
	requireIn(t, "gabo-review-rubric", readCatalog(t, "gabo-review-rubric/SKILL.md"), []string{"Rubric items:", "docs", "math"})
}

func TestHumanReviewRubricTakesUncheckableStandards(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-review-rubric", readCatalog(t, "gabo-review-rubric/SKILL.md"), []string{"gabo-standards", "rubric item", "cannot check"})
	requireIn(t, "gabo-standards", readCatalog(t, "gabo-standards/SKILL.md"), []string{"rubric item of the S12 review"})
}

// e2eResultLine is one browser step result: "- E1: pass. Evidence: <path or step>".
var e2eResultLine = regexp.MustCompile(`(?m)^- (E[0-9]+): (pass|fail)\. Evidence: \S`)

func TestHumanReviewE2ERunsBrowserStepsOnTheProbedDriver(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-review-e2e", readCatalog(t, "gabo-review-e2e/SKILL.md"), []string{
		"Orca browser", "isolated profile", "Chrome headless", "fresh empty profile", "Orca is not running",
		"no owner logged-in sessions", "skipped: no web surface", "launch no agent",
	})
	fixture := readCatalog(t, "gabo-review-e2e/examples/e2e-review.md")
	requireIn(t, "gabo-review-e2e fixture", fixture, []string{"Driver:", "Orca browser", "isolated profile"})
	steps := ruleList(t, fixture, "Browser steps:")
	seen := map[string]bool{}
	results := e2eResultLine.FindAllStringSubmatch(fixture, -1)
	for _, m := range results {
		seen[m[1]] = true
	}
	for _, id := range steps {
		if !seen[id] {
			t.Errorf("e2e review fixture does not report browser step %s", id)
		}
	}
	if len(results) != len(steps) {
		t.Errorf("e2e review fixture reports %d steps, %d are listed", len(results), len(steps))
	}
}

func TestHumanReviewE2ESkipsCodeWithoutWebSurface(t *testing.T) {
	t.Parallel()
	skip := readCatalog(t, "gabo-review-e2e/examples/no-web-surface.md")
	requireIn(t, "gabo-review-e2e no-web-surface fixture", skip, []string{"E2E: skipped: no web surface. Reason:"})
	if strings.Contains(skip, "Browser steps:") {
		t.Errorf("a task without a web surface must run no browser step")
	}
}

// ruleList reads the comma-separated ids on the line that starts with label.
func ruleList(t *testing.T, text, label string) []string {
	t.Helper()
	for _, line := range strings.Split(text, "\n") {
		if rest, ok := strings.CutPrefix(line, label); ok {
			var ids []string
			for _, id := range strings.Split(rest, ",") {
				ids = append(ids, strings.TrimSpace(id))
			}
			return ids
		}
	}
	t.Fatalf("fixture has no %q line", label)
	return nil
}
