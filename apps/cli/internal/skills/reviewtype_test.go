package skills

import (
	"strings"
	"testing"
)

// profileReviewTypes maps each profile skill to the review skill its tasks are
// reviewed with (intent 0041 S13, plan T23). The coder's review is the
// deterministic gate, gabo-reviewer, so its review skill has no review record.
var profileReviewTypes = map[string]string{
	"gabo-profile-design": "gabo-review-design",
	"gabo-profile-math":   "gabo-review-rubric",
	"gabo-profile-docs":   "gabo-review-rubric",
	"gabo-coder":          "gabo-reviewer",
}

func TestProfileSkillsDeclareTheirReviewType(t *testing.T) {
	t.Parallel()
	for profile, review := range profileReviewTypes {
		requireIn(t, profile, readCatalog(t, profile+"/SKILL.md"), []string{"Review type: " + review})
		if review != "gabo-reviewer" {
			readCatalog(t, review+"/SKILL.md")
			requireIn(t, review, readCatalog(t, review+"/SKILL.md"), []string{"Name this skill as the review type that ran"})
		}
	}
}

// Intent 0041 question 4: a human-like finding blocks the merge only when it
// fails a spec acceptance criterion, and counts as a fix round; any other
// finding is advisory on the PR.
func TestHumanReviewFindingsBlockOnlyOnFailedAcceptanceCriterion(t *testing.T) {
	t.Parallel()
	for name := range humanReviewSkills {
		skill := readCatalog(t, name+"/SKILL.md")
		requireIn(t, name, skill, []string{
			"fails an acceptance criterion of the spec",
			"counts as a fix round",
			"advisory on the PR",
			"Report each `fail` as a finding on the PR with its evidence",
		})
		if strings.Contains(skill, "until then") {
			t.Errorf("%s still defers the blocking rule with \"until then\"", name)
		}
	}
}
