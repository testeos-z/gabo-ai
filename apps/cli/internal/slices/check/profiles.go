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

// NextProfiles is the next step of a project with no review.profiles (intent
// 0047 S25): the owner's agent proposes them, and only the accepted ones are
// written.
const NextProfiles = "next: ask your agent to propose review profiles with gabo-setup, then rerun gabo check"

// checkProfilesSet warns once when the project config has no review.profiles
// (intent 0047 S25). An empty list counts as not set. It is a warning: the
// exit code does not change.
func checkProfilesSet(r *Report, cfg config.Config) {
	if len(cfg.Review.Profiles) > 0 {
		return
	}
	r.warn("review.profiles is not set; " + NextProfiles)
}

// checkProfileScripts reports each script: entry of review.profiles whose
// script is not in .gabo/review/checks of the project, or is not the
// executable regular file the reviewer runs (intent 0046 S9). The config is
// valid here, so each script name follows the runner's name rule.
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
			// Lstat: the reviewer refuses a symlink, whatever it points to.
			info, err := fs.Lstat(u.project, path.Join(profileScriptDir, name))
			switch {
			case errors.Is(err, fs.ErrNotExist):
				r.fail(fmt.Sprintf("✗ %s: review.profiles[%d]: script %s not found", projectPath, i, name))
			case err != nil:
				return fmt.Errorf("read check script %s: %w", name, err)
			// The owner's bit is the one git records as mode 100755.
			case !info.Mode().IsRegular() || info.Mode()&0o100 == 0:
				r.fail(fmt.Sprintf("✗ %s: review.profiles[%d]: script %s is not an executable regular file", projectPath, i, name))
			}
		}
	}
	return nil
}
