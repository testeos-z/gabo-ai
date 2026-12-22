package check

import (
	"io/fs"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
)

// NextRestorePrompts follows a canonical prompt finding: gabo init installs
// the canonical prompts with the catalog copy (intent 0047 S1).
const NextRestorePrompts = "next: run gabo init to restore the canonical prompts, then rerun gabo check"

// checkPrompts fails each canonical prompt of the spec that is missing under
// agentspec.PromptsDir or still holds a slot.
func (u *UseCase) checkPrompts(r *Report, spec agentspec.Spec) {
	prompts, err := fs.Sub(u.project, agentspec.PromptsDir)
	if err != nil {
		r.fail("✗ "+agentspec.PromptsDir+": "+err.Error(), NextRestorePrompts)
		return
	}
	for _, p := range agentspec.CheckPrompts(prompts, spec) {
		r.fail("✗ "+agentspec.PromptsDir+"/"+p.File+": "+p.Problem, NextRestorePrompts)
	}
}
