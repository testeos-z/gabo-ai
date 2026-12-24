package check

import (
	"strings"
	"testing"
	"testing/fstest"
)

// unsetPrefix starts the warning of a project with no review.profiles
// (intent 0047 S25).
const unsetPrefix = "! review.profiles is not set"

// unsetLines lists the output lines that carry the unset warning.
func unsetLines(r Report) []string {
	var out []string
	for _, l := range r.Lines {
		if strings.HasPrefix(l, unsetPrefix) {
			out = append(out, l)
		}
	}
	return out
}

// A project with no review.profiles prints the warning once with its next
// step, and the exit code does not change (intent 0047 S25).
func TestReviewProfilesUnsetWarnsOnce(t *testing.T) {
	t.Parallel()
	r := run(t, project(), configFiles{projectFile: bareConfig}, Settings{})
	if r.Failed {
		t.Fatalf("Failed = true, want false; output:\n%s", joined(r))
	}
	hits := unsetLines(r)
	if len(hits) != 1 {
		t.Fatalf("%d warning lines, want 1; output:\n%s", len(hits), joined(r))
	}
	if !strings.Contains(hits[0], "; next: ") {
		t.Fatalf("warning %q has no next step", hits[0])
	}
	wantPassed(t, r, PassedLine)
}

// An empty review.profiles list counts as not set (intent 0047 S25).
func TestReviewProfilesEmptyListWarns(t *testing.T) {
	t.Parallel()
	r := run(t, project(), configFiles{projectFile: bareConfig + "  profiles: []\n"}, Settings{})
	if r.Failed || len(unsetLines(r)) != 1 {
		t.Fatalf("Failed = %v, warnings = %d, want false and 1; output:\n%s", r.Failed, len(unsetLines(r)), joined(r))
	}
}

// A project with review profiles prints no unset warning (intent 0047 S25).
func TestReviewProfilesSetPrintsNothing(t *testing.T) {
	t.Parallel()
	proj := with(project(), nil)
	proj[".gabo/review/checks/check-links"] = &fstest.MapFile{Data: []byte("#!/bin/sh\nexit 0\n"), Mode: 0o755}
	r := run(t, proj, configFiles{projectFile: scriptProfile}, Settings{})
	if got := unsetLines(r); len(got) != 0 {
		t.Fatalf("warning lines = %q, want none; output:\n%s", got, joined(r))
	}
	wantPassed(t, r, PassedLine)
}
