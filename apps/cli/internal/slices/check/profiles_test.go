package check

import "testing"

// scriptProfile is validConfig with one profile whose check is a script with
// arguments and a timeout (S1, S9).
const scriptProfile = validConfig + `  profiles:
    - name: links
      paths: ["docs/**"]
      checks:
        - script: check-links --strict
          timeout: 120
      rubric: docs
`

// A profile whose script is in .gabo/review/checks of the project passes.
func TestReviewProfilesScriptPresentPasses(t *testing.T) {
	t.Parallel()
	proj := with(project(), map[string]string{".gabo/review/checks/check-links": "#!/bin/sh\nexit 0\n"})
	r := run(t, proj, configFiles{projectFile: scriptProfile}, Settings{})
	wantPassed(t, r, PassedLine)
}

// A referenced script missing from .gabo/review/checks fails gabo check on
// the profile's line (S9).
func TestReviewProfilesMissingScriptFails(t *testing.T) {
	t.Parallel()
	r := run(t, project(), configFiles{projectFile: scriptProfile}, Settings{})
	wantFailed(t, r, "✗ "+projectFile+": review.profiles[0]: script check-links not found")
}

// An invalid profile prints its config line and the config next step (S1).
func TestReviewProfilesInvalidRubricFails(t *testing.T) {
	t.Parallel()
	bad := validConfig + `  profiles:
    - name: docs
      paths: ["docs/**"]
      checks: []
      rubric: frontend
`
	r := run(t, project(), configFiles{projectFile: bad}, Settings{})
	wantFailed(t, r, "✗ merged from "+projectFile+": review.profiles[0]: rubric \"frontend\" is unknown; use one of code, design, e2e, docs", NextFixConfig)
}
