package check

import (
	"slices"
	"testing"
	"testing/fstest"
)

// Spec 0036 S5 (plan T3): a docs/product/CONVENTIONS.md beside the intent folders
// is never a gabo check failure, and it changes no line of the check output.
func TestCompanyConventionsFileBesideIntentsMakesNoFailure(t *testing.T) {
	t.Parallel()
	base := run(t, withTree(t, project(), "valid"), configFiles{projectFile: validConfig}, Settings{})
	proj := withTree(t, project(), "valid")
	proj["docs/product/CONVENTIONS.md"] = &fstest.MapFile{Data: []byte("# Company conventions\n\n| id | convention | level | enforcement | evidence | date |\n|---|---|---|---|---|---|\n")}
	r := run(t, proj, configFiles{projectFile: validConfig}, Settings{})
	if r.Failed || base.Failed {
		t.Fatalf("Failed = %v (base %v), lines = %q", r.Failed, base.Failed, r.Lines)
	}
	if !slices.Equal(r.Lines, base.Lines) {
		t.Fatalf("lines = %q, want %q", r.Lines, base.Lines)
	}
}
