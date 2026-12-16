package check

import (
	"fmt"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
)

// checkSkillDRI reports each catalog skill that has no directly responsible
// individual in the DRI registry (intent 0040 S5, question 10).
func (u *UseCase) checkSkillDRI(r *Report) { checkDRI(r, skills.Names(), skills.DRI) }

// checkDRI fails for each name with no DRI entry.
func checkDRI(r *Report, names []string, dri map[string]string) {
	for _, n := range names {
		if dri[n] == "" {
			r.fail(fmt.Sprintf("✗ skill %s has no DRI (apps/cli/internal/skills/dri.go)", n))
		}
	}
}
