package skills

import (
	"strings"
	"testing"
)

// Intent 0035 T17 (spec S13, amendment A1): gabo-setup asks, for each engine in
// use, which model each role runs on, and gabo-config-writer writes the answers
// to the user layers only.

// modelsStep returns the setup bullet that asks the models, from its label to
// the next step.
func modelsStep(t *testing.T) string {
	t.Helper()
	_, step, ok := strings.Cut(refDoc(t, "gabo-setup/references/ask-details.md"), "**Models per engine and role.**")
	if !ok {
		t.Fatalf("%s: no **Models per engine and role.** question", setupSkill)
	}
	step, _, _ = strings.Cut(step, "\n## Star and badge")
	return step
}

// S13: one question set per engine in use, a light coder model suggested,
// availability tied to the subscription, answers written to gabo.local.yaml.
func TestSetupModelsAsksPerEngineAndRole(t *testing.T) {
	t.Parallel()
	requireAll(t, modelsStep(t), []string{
		"each engine in the engine set", "which model each role runs on",
		"`assistant`, `coder`, `pm`, `dev-lead`, `db-master`, `frontend`",
		"light model for `coder`", "depends on the owner's subscription",
		"`models.<engine>.<role>`", "`gabo.local.yaml`",
		"global user file only when the owner asks", "never `gabo.yaml`",
		"unset", "R12",
	})
}

// A1.4: OpenCode needs the provider, the effort variant is optional.
func TestSetupModelsOpenCodeRequiresTheProvider(t *testing.T) {
	t.Parallel()
	requireAll(t, modelsStep(t), []string{
		"OpenCode", "per role", "requires the provider",
		"`provider.opencode.<role>`", "`provider/model`",
		"optionally the effort variant", "`effort.opencode.<role>`",
	})
}

// A1.1: Pi is report-only, nothing is asked and nothing is written for it.
func TestSetupModelsPiAsksNothing(t *testing.T) {
	t.Parallel()
	requireAll(t, modelsStep(t), []string{
		"Pi", "asks nothing", "set the model in your Pi profile", "writes no `models.pi` key",
	})
}

// Class A roles stay a human edit of gabo.yaml and no credential is asked.
func TestSetupModelsKeepsTeamKeysAndSecretsOut(t *testing.T) {
	t.Parallel()
	requireAll(t, modelsStep(t), []string{
		"`reviewer`", "`plan-reviewer`", "team-locked", "`limits.allowed_models`",
		"R21", "model names only",
	})
	requireAll(t, setupStep(t, "**Write the config.**", "**Build the agents.**"), []string{
		"`models.<engine>.<role>`", "`gabo.local.yaml`",
	})
}

// The writer skill owns the write: the project-local file, user layers only.
func TestConfigWriterModels(t *testing.T) {
	t.Parallel()
	b, err := content.ReadFile("gabo-config-writer/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	for _, s := range []string{
		"| project-local file |", "`gabo.local.yaml`", "gitignored",
		"## Per-engine role models",
		"`models.<engine>.<role>`", "`effort.<engine>.<role>`", "`provider.<engine>.<role>`",
		"claude, codex, opencode, pi", "never to `gabo.yaml`",
		"global user file only when the owner asks", "leave an unset role unset",
		"never write `models.pi`", "`reviewer` and `plan-reviewer` stay team-locked",
		"model names only, never a credential",
	} {
		if !strings.Contains(doc, s) {
			t.Errorf("gabo-config-writer: missing %q", s)
		}
	}
}

// The codex plugin copies of the two skills stay byte-identical.
func TestSetupModelsCopiesStayByteIdentical(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"gabo-setup", "gabo-config-writer"} {
		src := "apps/cli/internal/skills/" + name + "/SKILL.md"
		cp := "plugins/codex/skills/" + name + "/SKILL.md"
		if readRepoDoc(t, src) != readRepoDoc(t, cp) {
			t.Errorf("%s differs from %s", cp, src)
		}
	}
}
