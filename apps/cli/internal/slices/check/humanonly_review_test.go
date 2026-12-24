package check

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// I0046 S13: .gabo/review/ is human-only for a coder session with no entry in
// review.human_only_paths, as gabo.yaml is (the reviewer's built-in rule).
const reviewBlock = "✗ human_only_paths: a coder write to the human-only path %s is blocked\nnext: " + humanOnlyRoute + "\n"

// reviewWrites returns the human-only paths a shell command writes with an
// empty review.human_only_paths, judged in the coder rules.
func reviewWrites(t *testing.T, command string, fold bool) []string {
	t.Helper()
	u := humanUseCase(Settings{Root: "/proj", FoldCase: fold})
	var out []string
	for _, h := range u.humanOnlyShellWrites(command, true, nil) {
		out = append(out, h.raw)
	}
	return out
}

func TestHumanOnlyPathProtectsGaboReviewAlways(t *testing.T) {
	t.Parallel()
	u := humanUseCase(Settings{Root: "/proj"})
	blocked := []string{".gabo/review/checks/x", ".gabo/review", "./.gabo/review/checks/x", "/proj/.gabo/review/x"}
	for _, p := range blocked {
		if !humanPath(u, p, nil) {
			t.Errorf("humanPath(%q) with no entries = false; want human-only", p)
		}
	}
	allowed := []string{".gabo/skills/x", ".gabo/reviewer/x", ".gabo/x", "gabo/review/x", "docs/.gabo/review/x"}
	for _, p := range allowed {
		if humanPath(u, p, nil) {
			t.Errorf("humanPath(%q) with no entries = true; want allowed", p)
		}
	}
}

func TestHumanOnlyPathGaboReviewFoldsCase(t *testing.T) {
	t.Parallel()
	u := humanUseCase(Settings{Root: "/proj", FoldCase: true})
	if !humanPath(u, ".GABO/Review/checks/x", nil) {
		t.Errorf("fold: .GABO/Review/checks/x is allowed; want human-only")
	}
}

func TestHumanOnlyShellWritesGaboReviewLiteralAndGlob(t *testing.T) {
	t.Parallel()
	blocked := []string{
		"echo x > .gabo/review/checks/x",
		"tee .gabo/review/checks/x",
		"rm -f .gabo/review/checks/x",
		"cp a .gabo/review/checks/x",
		"rm -f .gabo/*/checks/x",
		"rm -f .gabo/re*/checks/*",
		// A folder that contains .gabo/review/ is removed with it (the ancestor rule of
		// listed folder entries, I0028 S7); flagged for review in the PR body.
		"rm -rf .gabo",
		"sed -i s/a/b/ .gabo/review/checks/x",
	}
	for _, c := range blocked {
		if got := reviewWrites(t, c, false); len(got) == 0 {
			t.Errorf("%q is allowed; want blocked", c)
		}
	}
	allowed := []string{
		"echo x > .gabo/skills/x",
		"rm -f .gabo/reviewer/x",
		"echo x > .gabo/x",
		"rm -f apps/cli/x.go",
	}
	for _, c := range allowed {
		if got := reviewWrites(t, c, false); len(got) != 0 {
			t.Errorf("%q is blocked by %v; want allowed", c, got)
		}
	}
}

func TestHumanOnlyShellWritesGaboReviewFoldsCase(t *testing.T) {
	t.Parallel()
	if got := reviewWrites(t, "rm -f .GABO/RE*/checks/x", true); len(got) == 0 {
		t.Errorf("fold: .GABO/RE*/checks/x is allowed; want blocked")
	}
}

func TestJudgeShellGaboReviewBlocksCoder(t *testing.T) {
	t.Parallel()
	out := &fakeOutcomes{}
	v, err := judgeShell(t, configFiles{projectFile: validConfig}, "claude", "a1", "echo x > .gabo/review/checks/x", out)
	want := "✗ human_only_paths: a coder shell command writes the human-only path .gabo/review/checks/x\nnext: " + humanOnlyRoute + "\n"
	if err != nil || v.Exit != ExitFailed || v.Out != want {
		t.Fatalf("verdict = %+v, err = %v; want exit %d and out %q", v, err, ExitFailed, want)
	}
	if len(out.lines) != 1 || !strings.Contains(out.lines[0], `"outcome":"blocked"`) {
		t.Fatalf("records = %q, want one blocked record", out.lines)
	}
}

func TestWriteGaboReviewBlockedForCoder(t *testing.T) {
	t.Parallel()
	out := &fakeOutcomes{}
	got, err := runWriteHook(t, project(), configFiles{projectFile: validConfig}, "claude", out, coderWriteJSON(".gabo/review/checks/x"), "--pre-write")
	var exit *ExitError
	if !errors.As(err, &exit) || exit.Code != ExitFailed {
		t.Fatalf("err = %v, want exit %d", err, ExitFailed)
	}
	want := fmt.Sprintf(reviewBlock, ".gabo/review/checks/x")
	if got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

// Pinned: the main session may write .gabo/review/ (no coder session).
func TestWriteGaboReviewPassesInMainSession(t *testing.T) {
	t.Parallel()
	stdin := `{"tool_input":{"file_path":".gabo/review/checks/x"}}`
	got, err := runWriteHook(t, project(), configFiles{projectFile: validConfig}, "claude", &fakeOutcomes{}, stdin, "--pre-write")
	if err != nil || got != "" {
		t.Fatalf("main session: output = %q, err = %v; want no output and no error", got, err)
	}
}

// Pinned: a listed entry still blocks, and a path outside .gabo/review/ is unchanged.
func TestHumanOnlyPathListedEntryAndOutsidePinned(t *testing.T) {
	t.Parallel()
	u := humanUseCase(Settings{Root: "/proj"})
	list := []string{".github/"}
	if !humanPath(u, ".github/ci.yml", list) {
		t.Errorf("listed .github/ci.yml is allowed; want human-only")
	}
	if humanPath(u, "apps/cli/main.go", list) {
		t.Errorf("apps/cli/main.go is human-only; want allowed")
	}
}
