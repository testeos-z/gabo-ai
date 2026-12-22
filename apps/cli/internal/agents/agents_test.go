package agents

import (
	"io/fs"
	"strings"
	"testing"
)

// TestCoderPromptNamesTheReviewCommand: the canonical coder prompt asks for the
// engine-neutral review command and holds no reviewer script path (intent 0047
// S11, D8). The engine notes keep only what the engine itself needs.
func TestCoderPromptNamesTheReviewCommand(t *testing.T) {
	t.Parallel()
	raw, err := fs.ReadFile(FS(), "gabo-worker-coder.md")
	if err != nil {
		t.Fatal(err)
	}
	prompt := string(raw)
	for _, want := range []string{
		"`REVIEWER_BASE_BRANCH=<the intent branch the handoff names> gabo reviewer head <n> <sha>`",
		"gabo reviewer head <n> <sha> engine <engine>`",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("coder prompt lacks %q", want)
		}
	}
	for _, banned := range []string{"reviewer.sh", "<reviewer script>", "Reviewer script:", "gabo-reviewer/scripts"} {
		if strings.Contains(prompt, banned) {
			t.Errorf("coder prompt still holds %q", banned)
		}
	}
	_, notes := Split(prompt)
	for engine, body := range notes {
		if strings.Contains(body, "reviewer") && strings.Contains(body, "/scripts/") {
			t.Errorf("engine notes of %s still hold a reviewer script path", engine)
		}
	}
}
