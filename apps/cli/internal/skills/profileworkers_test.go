package skills

import (
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
)

// profileWorkers are the profile workers built from the shared worker template
// (intent 0041 S8, plan T16 part 2). The coder keeps its own template.
var profileWorkers = map[string]string{
	"gabo-worker-design": "design",
	"gabo-worker-math":   "math",
	"gabo-worker-docs":   "docs",
}

const sharedWorkerTemplate = "gabo-worker-profile.md"

func TestProfileWorkersShareOneTemplateAndTheirProfileSkill(t *testing.T) {
	t.Parallel()
	spec, err := agentspec.Load(Catalog())
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]agentspec.Agent{}
	for _, a := range spec.Agents {
		byID[a.ID] = a
	}
	for id, profile := range profileWorkers {
		a, ok := byID[id]
		if !ok {
			t.Errorf("no spec row %s", id)
			continue
		}
		if a.Profile != profile {
			t.Errorf("%s: profile %q, want %q", id, a.Profile, profile)
		}
		if a.Template != "agents/"+sharedWorkerTemplate {
			t.Errorf("%s: template %q, want the shared agents/%s", id, a.Template, sharedWorkerTemplate)
		}
		if !slices.Contains(a.Skills, "gabo-profile-"+profile) {
			t.Errorf("%s: skills %v miss gabo-profile-%s", id, a.Skills, profile)
		}
	}
}

func TestSharedWorkerTemplateHoldsOnlyTheSharedRules(t *testing.T) {
	t.Parallel()
	doc := agentTemplates(t)[templatesPrefix+sharedWorkerTemplate]
	requireIn(t, "shared worker template", doc, []string{
		"gabo-version: {{gabo_version}}", "gabo-engine: {{engine}}", "You are {{id}}", "{{role}}",
		"gabo-profile-", "done contract", "toon",
	})
	for _, banned := range []string{"gabo-worker-coder", "gabo-coder", "{{reviewer_script}}", "Task Close", "PR #", "pull request"} {
		if strings.Contains(doc, banned) {
			t.Errorf("shared worker template names %q: that is coder text, not a shared rule", banned)
		}
	}
}

// T16 acceptance (intent 0041 S8): the code profile's skill declares its done
// contract too: build, vet and test of the review checks.
func TestCodeProfileSkillDeclaresADoneContract(t *testing.T) {
	t.Parallel()
	if err := agentspec.CheckDoneContract(Catalog(), "gabo-coder/SKILL.md"); err != nil {
		t.Fatal(err)
	}
	requireIn(t, "gabo-coder done contract", readCatalog(t, "gabo-coder/SKILL.md"), []string{
		"## Done contract", "build, vet and test", "`review.checks`",
	})
}
