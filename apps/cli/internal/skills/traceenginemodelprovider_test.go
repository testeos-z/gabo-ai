package skills

import (
	"strings"
	"testing"
)

// Intent 0034 S10, D8 (plan T8): the task PR body and the wave ledger entry
// of a task record the engine, model and provider that produced it, read from
// the effective config; an unset key reads `default` and no credential name or
// value is recorded.
const traceCmds = "`gabo config show runtimes.coder`, `gabo config show models.coder` and `gabo config show provider.coder`"

func TestCoderPRBodyTraceEngineModelProvider(t *testing.T) {
	doc := readCatalog(t, "gabo-coder/SKILL.md")
	requireIn(t, "gabo-coder", doc, []string{
		"The PR body also holds three lines, in the order engine, model, provider, each written as the label, a colon, a space and the value",
		traceCmds,
		"run from the main checkout",
		"the engine value is your session engine (`{{engine}}`), never `session`",
		"a key that reads empty or unset is written `default`",
		"never a credential name or value",
	})
}

func TestCycleLedgerTraceEngineModelProvider(t *testing.T) {
	doc := readCatalog(t, "gabo-cycle/SKILL.md")
	requireIn(t, "gabo-cycle", doc, []string{
		"each task's ledger entry also carries three fields, in the order engine, model, provider",
		traceCmds,
		"run from the main checkout",
		"the engine value is the session engine, never `session`",
		"a key that reads empty or unset is written `default`",
		"never a credential name or value",
	})
}

// traceLines renders the three lines the skills describe: label, colon, space,
// value, in the order engine, model, provider; an empty value reads default and
// a session engine resolves to the session engine.
func traceLines(sessionEngine, engine, model, provider string) string {
	if engine == "session" {
		engine = sessionEngine
	}
	val := func(v string) string {
		if v == "" {
			return "default"
		}
		return v
	}
	return strings.Join([]string{"engine: " + val(engine), "model: " + val(model), "provider: " + val(provider)}, "\n")
}

func TestTraceLinesFixtureExamples(t *testing.T) {
	cases := []struct{ name, got, want string }{
		{"concrete", traceLines("claude", "claude", "m", "p"), "engine: claude\nmodel: m\nprovider: p"},
		{"unset", traceLines("claude", "", "", ""), "engine: default\nmodel: default\nprovider: default"},
		{"session", traceLines("codex", "session", "m", ""), "engine: codex\nmodel: m\nprovider: default"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, c.got, c.want)
		}
	}
}
