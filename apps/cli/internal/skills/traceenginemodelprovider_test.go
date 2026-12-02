package skills

import "testing"

// Intent 0034 S10, D8 (plan T8): the task PR body and the wave ledger entry
// of a task record the engine, model and provider that produced it, read from
// the effective config; an unset key reads `default` and no credential name or
// value is recorded.
func TestCoderPRBodyTraceEngineModelProvider(t *testing.T) {
	doc := readCatalog(t, "gabo-coder/SKILL.md")
	requireIn(t, "gabo-coder", doc, []string{
		"The PR body also holds the three lines `engine: <engine>`, `model: <model>` and `provider: <provider>`",
		"`gabo config show runtimes.coder`, `gabo config show models.coder` and `gabo config show provider.coder`",
		"a key that reads empty or unset is written `default`",
		"never a credential name or value",
	})
}

func TestCycleLedgerTraceEngineModelProvider(t *testing.T) {
	doc := readCatalog(t, "gabo-cycle/SKILL.md")
	requireIn(t, "gabo-cycle", doc, []string{
		"each task's ledger entry also carries `engine: <engine>`, `model: <model>` and `provider: <provider>`",
		"`gabo config show runtimes.coder`, `gabo config show models.coder` and `gabo config show provider.coder`",
		"a key that reads empty or unset is written `default`",
		"never a credential name or value",
	})
}
