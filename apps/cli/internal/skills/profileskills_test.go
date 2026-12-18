package skills

import (
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
)

// profileSkills are the profile skills of the shared worker template (intent
// 0041 S8): each one declares the done contract its worker must meet, and
// names the rule its check reads.
var profileSkills = map[string][]string{
	"gabo-profile-design": {"DESIGN.md", "rule id", "pass or fail"},
	"gabo-profile-math":   {"rubric", "scratch", "units"},
	"gabo-profile-docs":   {"rubric", "gabo check", "link"},
}

func TestProfileSkillsDeclareADoneContract(t *testing.T) {
	t.Parallel()
	for name, phrases := range profileSkills {
		skill := name + "/SKILL.md"
		if err := agentspec.CheckDoneContract(Catalog(), skill); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		requireIn(t, name, readCatalog(t, skill), phrases)
	}
}
