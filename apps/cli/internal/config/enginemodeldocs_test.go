package config

import "testing"

// Intent 0035 S5, S11, S14 (plan T18): the public README describes the
// engine-keyed role values, the launch channel, the Pi limit, the deprecated
// scalar form and the gabo config show columns.
func TestEngineModelDocsREADME(t *testing.T) {
	t.Parallel()
	readme := readDoc(t, "README.md")
	requireAll(t, "README.md", readme, []string{
		"### Per-engine role models",
		"`models.<engine>.<role>`",
		"`effort.<engine>.<role>`",
		"`provider.<engine>.<role>`",
		"`plan-reviewer`",
		"`limits.allowed_models.<engine>`",
		"agent file",
		"per-launch",
		"aliases only",
		"subagent-mode",
		"no per-launch model channel",
		"not applied: set it in your Pi profile",
		"deprecated: use models.<engine>.<role>",
		"`models.<engine>.default`",
	})
}

func TestEngineModelDocsMigrationsAndReleaseNote(t *testing.T) {
	t.Parallel()
	mig := readDoc(t, "docs/product/MIGRATIONS.md")
	requireAll(t, "docs/product/MIGRATIONS.md", mig, []string{
		"| 11 | [0035](intents/0035-per-engine-role-models/spec.md)",
		"`models.<engine>.<role>`",
		"`limits.allowed_models`",
		"deprecated shorthand",
	})
	note := readDoc(t, "docs/releases/v0.7.0.md")
	requireAll(t, "docs/releases/v0.7.0.md", note, []string{
		"intent 0035",
		"`models.<engine>.<role>`",
		"`limits.allowed_models`",
		"deprecated: use models.<engine>.<role>",
		"per-launch",
		"Pi",
		"`gabo config show`",
		"agent file",
		"not applied",
	})
}
