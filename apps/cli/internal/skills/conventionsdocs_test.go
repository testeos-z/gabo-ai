package skills

import "testing"

// Intent 0036 S5, S8, S10 and S11 (plan T14): the public docs, the README, the
// v0.8.0 release note and the migrations log, describe the observation flow and
// its kinds, the person and company conventions with their destinations and the
// owner's approval, report-only by default, the two convention and status files,
// the claim comment machine field, gabo-status for Claude Code and Pi only, and
// the upgrade after gabo init (intent 0047: gabo init rebuilds the agent files).
func TestPublicDocsDescribeConventionsAndStatus(t *testing.T) {
	t.Parallel()
	requireIn(t, "README.md", repoFile(t, "README.md"), []string{
		"## Learned conventions and the status table (intent 0036)",
		"`preference`, `convention` or `mistake`",
		"one repeat counter",
		"a person convention is proposed after 3 repeats",
		"a company convention is proposed after 3 repeats across at least 2 distinct intents or people",
		"branch naming, manual cleanups by the owner, merge order and repeated answers to the same question",
		"tone and style stay `preference`",
		"`conventions` list of `~/.config/gabo/config.yaml`",
		"only after you approve it",
		"no repository file",
		"`docs/product/CONVENTIONS.md`",
		"documents PR",
		"`report-only` until you set it `mandatory`",
		"`docs/product/intents/STATUS.md`",
		"the claim comment records the machine (`local` or `cloud`)",
		"leftover worktrees and branches",
		"## Intent status table and `gabo-status`",
		"`/gabo-status`",
		"`/skill:gabo-status`",
		"shipped and probed for Claude Code and Pi only",
		"Codex and OpenCode",
		"not covered or probed in v1",
		"Upgrading: `gabo init` (also run by `gabo update`) adds the new skill links and rebuilds the agent files",
	})
	requireIn(t, "docs/releases/v0.8.0.md", repoFile(t, "docs/releases/v0.8.0.md"), []string{
		"### Learned conventions and the status table (intent 0036)",
		"`preference`, `convention` or `mistake`",
		"one repeat counter",
		"`conventions`",
		"`docs/product/CONVENTIONS.md`",
		"documents PR",
		"report-only",
		"`mandatory`",
		"`docs/product/intents/STATUS.md`",
		"claim comment",
		"`machine`",
		"`gabo-status`",
		"`/gabo-status`",
		"`/skill:gabo-status`",
		"shipped and probed for Claude Code and Pi only",
		"not covered or probed in v1",
		"leftover worktrees and branches",
		"ask your agent to rebuild",
	})
	requireIn(t, "docs/product/MIGRATIONS.md", repoFile(t, "docs/product/MIGRATIONS.md"), []string{
		"| 12 | [0036](intents/0036-learned-work-conventions/spec.md)",
		"`conventions`",
		"`docs/product/intents/STATUS.md`",
		"none: additive",
	})
}
