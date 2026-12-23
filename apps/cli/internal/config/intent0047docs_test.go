package config

import "testing"

// Intent 0047 S5, S7, S14 and S15 (plan T23): the public README describes the
// model tiers and agent models, the launch channel per engine, the Pi file
// route, the four results of gabo models resolve, gabo engines probe with its
// Codex trust step, the agent lock and --replace-prelock, gabo status and
// gabo update.
func TestIntent0047DocsREADME(t *testing.T) {
	t.Parallel()
	readme := readDoc(t, "README.md")
	requireAll(t, "README.md", readme, []string{
		"`models.tiers.<engine>.<tier>`",
		"`models.agents.<id>`",
		"`session`",
		"`fast`, `standard`, `deep`",
		"aliases only",
		"`codex exec -m`",
		"`.pi/subagents.json`",
		"`model_profiles`",
		"`not applied: pi has no per-launch model channel`",
		"`gabo models resolve`",
		"`gabo agents build`",
		"`gabo engines probe`",
		"`.gabo/engines.probe.json`",
		"codex: not run: trust",
		"`gabo status`",
		"`gabo update`",
		"`.gabo/agents.lock`",
		"`--replace-prelock`",
		".gabo/backup/agents-<timestamp>/",
		// Fix round 2 (S28, S15): no automatic rollback, and the 0.22.2 first upgrade.
		"There is no automatic rollback.",
		"replaces only the binary",
	})
}

// Intent 0047 S19 (plan T23): MIGRATIONS and the 0.26.0 release note carry the
// 0035 keys as deprecated for one minor release, the S19 warning and the
// one-time migration of a project built before agents.lock.
func TestIntent0047DocsMigrationsAndReleaseNote(t *testing.T) {
	t.Parallel()
	mig := readDoc(t, "docs/product/MIGRATIONS.md")
	requireAll(t, "docs/product/MIGRATIONS.md", mig, []string{
		"| 13 | [0047](intents/0047-one-agent-list-for-every-engine/spec.md)",
		"`models.<engine>.<role>`",
		"`models.tiers`",
		"`models.agents`",
		"one minor release",
		"gabo init --replace-prelock",
	})
	note := readDoc(t, "docs/product/intents/0047-one-agent-list-for-every-engine/release-note.md")
	requireAll(t, "release-note.md", note, []string{
		"draft",
		"not published",
		"intent 0047",
		"intent 0046",
		"`models.tiers`",
		"`models.agents`",
		"models.<engine>.<role> is deprecated; use models.agents and models.tiers",
		"one minor release",
		"`gabo agents build`",
		"`gabo status`",
		"`gabo update`",
		"`.gabo/agents.lock`",
		"`--replace-prelock`",
		"0.22.2",
		// Fix round 2: the spec's "must say" rows for 0.26.0 (S28, S15 first upgrade,
		// and question 21: what 0.26.0 ships without).
		"There is no automatic rollback.",
		"replaces only the binary",
		"`.gabo/backup/agents-<timestamp>/`",
		"`.gabo/agents.lock` is written last",
		"Not in 0.26.0",
		"automatic rollback",
		"known project list",
		"session-start notice",
		"unattended update",
		"preview",
	})
}
