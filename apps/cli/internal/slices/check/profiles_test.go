package check

import (
	"io/fs"
	"testing"
	"testing/fstest"
)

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
	proj := with(project(), nil)
	proj[".gabo/review/checks/check-links"] = &fstest.MapFile{Data: []byte("#!/bin/sh\nexit 0\n"), Mode: 0o755}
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

// The reviewer runs only a regular file git records as executable (S9):
// anything else at the script's path fails gabo check before the review does.
func TestReviewProfilesScriptMustBeAnExecutableRegularFile(t *testing.T) {
	t.Parallel()
	tests := map[string]*fstest.MapFile{
		"not executable":            {Data: []byte("#!/bin/sh\n"), Mode: 0o644},
		"executable by others only": {Data: []byte("#!/bin/sh\n"), Mode: 0o655},
		"directory":                 {Mode: fs.ModeDir | 0o755},
		"symlink to an executable":  {Data: []byte("real"), Mode: fs.ModeSymlink | 0o777},
	}
	for name, f := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			proj := with(project(), nil)
			proj[".gabo/review/checks/real"] = &fstest.MapFile{Data: []byte("#!/bin/sh\n"), Mode: 0o755}
			proj[".gabo/review/checks/check-links"] = f
			r := run(t, proj, configFiles{projectFile: scriptProfile}, Settings{})
			wantFailed(t, r, "✗ "+projectFile+": review.profiles[0]: script check-links is not an executable regular file")
		})
	}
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
