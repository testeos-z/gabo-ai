package skills

import (
	"io/fs"
	"testing"
)

// Intent 0046 S15 and S18 (plan T10): the reviewer docs describe review.profiles,
// the Review plan section, each new reviewer subcommand with an example, and the
// S18 limit: the model runs nothing outside the plan, and on Codex that is
// enforced by the prompt only (-s read-only has no command allowlist).
func TestReviewerDocsDescribeProfilesPlanAndSubcommands(t *testing.T) {
	t.Parallel()
	docs := map[string][]string{
		"gabo-reviewer/SKILL.md": {
			"review.profiles",
			"### Review plan",
			"gabo reviewer plan",
			"gabo reviewer profiles add",
			"gabo reviewer profiles list",
			"gabo reviewer profiles show",
			"gabo reviewer explain",
			"gabo reviewer checks new",
			"gabo reviewer checks list",
			"script: <name>",
			"outside the plan",
			"-s read-only",
			"no command allowlist",
			"enforced by the prompt only",
		},
		"gabo-reviewer-notes/SKILL.md": {
			"review.profiles",
			"### Review plan",
			"outside the plan",
			"enforced by the prompt only",
			"no command allowlist",
		},
		"gabo-reviewer/README.md": {
			"review.profiles",
			"gabo reviewer plan",
			"gabo reviewer profiles add",
			"gabo reviewer checks new",
			"outside the plan",
			"enforced by the prompt only",
			".gabo/review/",
		},
	}
	for path, want := range docs {
		b, err := fs.ReadFile(content, path)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		requireIn(t, path, string(b), want)
	}
}
