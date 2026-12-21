package check

import (
	"errors"
	"fmt"
	"io/fs"
	"path"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// profileScriptDir is where a profile's check scripts live (intent 0046 S9).
const profileScriptDir = ".gabo/review/checks"

// checkProfileScripts reports each script: entry of review.profiles whose
// script is not in .gabo/review/checks of the project (intent 0046 S9). The
// config is valid here, so each script name follows the runner's name rule.
func (u *UseCase) checkProfileScripts(r *Report, projectPath string, cfg config.Config) error {
	for i, p := range cfg.Review.Profiles {
		if p.Checks == nil {
			continue
		}
		for _, e := range *p.Checks {
			name := e.ScriptName()
			if e.Script == nil || name == "" {
				continue
			}
			_, err := fs.Stat(u.project, path.Join(profileScriptDir, name))
			switch {
			case errors.Is(err, fs.ErrNotExist):
				r.fail(fmt.Sprintf("✗ %s: review.profiles[%d]: script %s not found", projectPath, i, name))
			case err != nil:
				return fmt.Errorf("read check script %s: %w", name, err)
			}
		}
	}
	return nil
}
