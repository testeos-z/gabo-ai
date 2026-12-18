package initcmd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/osfs"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
)

// The user-level reviewer copy installed from the embedded skill keeps the
// review-head.sh source byte for byte, a regeneration leaves it equal, and the
// Codex runtime still points its roles at the stable launcher path (I0039 T4, S4).
func TestEmbeddedReviewerInstallKeepsLauncherSource(t *testing.T) {
	t.Parallel()
	embedded, err := skills.ReviewerFiles()
	if err != nil {
		t.Fatal(err)
	}
	files := make([]File, 0, len(embedded))
	var source []byte
	for _, f := range embedded {
		p := strings.TrimPrefix(f.Path, "gabo-reviewer/")
		files = append(files, File{Path: p, Data: f.Data})
		if p == "scripts/review-head.sh" {
			source = f.Data
		}
	}
	if len(source) == 0 {
		t.Fatal("embedded gabo-reviewer has no scripts/review-head.sh")
	}
	dir := filepath.Join(t.TempDir(), "xdg", "gabo", "skills", "gabo-reviewer")
	r := NewReviewer(osfs.FS{}, files, ReviewerSettings{Dir: dir, ProjectDir: t.TempDir(), Version: "1.2.3"})
	ctx := context.Background()
	if _, err := r.Install(ctx); err != nil {
		t.Fatalf("first install: %v", err)
	}
	again, err := r.Install(ctx)
	if err != nil {
		t.Fatalf("regeneration: %v", err)
	}
	if len(again.Lines) != 1 || !strings.HasPrefix(again.Lines[0], "reviewer skill is current") {
		t.Fatalf("regeneration output = %q, want the copy kept current", again.Lines)
	}
	installed, err := os.ReadFile(filepath.Join(dir, "scripts", "review-head.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(installed, source) {
		t.Fatal("installed scripts/review-head.sh differs from the embedded source after regeneration")
	}
	cat, err := skills.Files()
	if err != nil {
		t.Fatal(err)
	}
	const launcher = "$HOME/.agents/skills/gabo-reviewer/scripts/reviewer.sh"
	found := false
	for _, f := range cat {
		if f.Path == "gabo-runtime-codex/SKILL.md" {
			found = true
			if !strings.Contains(string(f.Data), launcher) {
				t.Errorf("gabo-runtime-codex/SKILL.md does not name the Codex launcher %q", launcher)
			}
		}
	}
	if !found {
		t.Fatal("embedded catalog has no gabo-runtime-codex/SKILL.md")
	}
}
