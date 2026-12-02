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

// columnNamed returns the 0-based column of a `gabo config show` line that
// the skill text names as holding the value ("the second column" -> 1), or -1.
func columnNamed(doc string) int {
	for i, w := range []string{"first", "second", "third"} {
		if strings.Contains(doc, "the value is the "+w+" column of each line") {
			return i
		}
	}
	return -1
}

// A sample line of `gabo config show` is key, value and source separated by
// tabs; reading it the way each skill text describes must yield the value.
func TestTraceValueColumnMatchesConfigShowOutput(t *testing.T) {
	const sample = "models.coder\tm\tlocal"
	cols := strings.Split(sample, "\t")
	for _, name := range []string{"gabo-coder/SKILL.md", "gabo-cycle/SKILL.md"} {
		i := columnNamed(readCatalog(t, name))
		if i < 0 || i >= len(cols) {
			t.Fatalf("%s: names no value column of the config show line", name)
		}
		if cols[i] != "m" {
			t.Errorf("%s: names column %d, which reads %q in %q, want the value %q", name, i+1, cols[i], sample, "m")
		}
	}
}
