package skills

import (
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
