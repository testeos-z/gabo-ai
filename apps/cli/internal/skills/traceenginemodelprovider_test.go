package skills

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/configshow"
)

// Intent 0034 S10, D8 (plan T8): the task PR body and the wave ledger entry
// of a task record the engine, model and provider that produced it. The engine
// is the one the coder ran on, never the configured `runtimes.coder`; model and
// provider come from the effective config; an unset key reads `default` and no
// credential name or value is recorded.
const (
	traceModelProviderCmds = "`gabo config show models.coder` and `gabo config show provider.coder`"
	traceLabels            = "in the order engine, model, provider: the labels are the words engine, model and provider, each followed by a colon, a space and then the value"
	traceColumn            = "the value is the second column of each line (the tab-separated `<key>`, `<value>`, `<source>`)"
	traceEngineConfigCmd   = "gabo config show runtimes.coder"
)

func TestCoderPRBodyTraceEngineModelProvider(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-coder/SKILL.md")
	requireIn(t, "gabo-coder", doc, []string{
		"The PR body also holds three lines, " + traceLabels,
		"The engine value is always your own engine (`{{engine}}`, the engine of the built agent you run on), never read from `runtimes.coder` and never `session`",
		traceModelProviderCmds,
		"run from the main checkout",
		traceColumn,
		"a key that reads empty or unset is written `default`",
		"never a credential name or value",
	})
	if strings.Contains(doc, traceEngineConfigCmd) {
		t.Errorf("gabo-coder: reads the engine from `%s`; a fixed runtimes.coder can differ from the engine the coder ran on", traceEngineConfigCmd)
	}
}

func TestCycleLedgerTraceEngineModelProvider(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-cycle/SKILL.md")
	requireIn(t, "gabo-cycle", doc, []string{
		"each task's ledger entry also carries three fields, " + traceLabels,
		"The engine value is always the session engine (the coders run in-process on it), never read from `runtimes.coder` and never `session`",
		traceModelProviderCmds,
		"run from the main checkout",
		traceColumn,
		"a key that reads empty or unset is written `default`",
		"never a credential name or value",
	})
	if strings.Contains(doc, traceEngineConfigCmd) {
		t.Errorf("gabo-cycle: reads the engine from `%s`; a fixed runtimes.coder can differ from the session engine", traceEngineConfigCmd)
	}
}

// columnNamed returns the 0-based column the skill text names as the value
// ("the second column" -> 1), or -1.
func columnNamed(doc string) int {
	for i, w := range []string{"first", "second", "third"} {
		if strings.Contains(doc, "the value is the "+w+" column of each line") {
			return i
		}
	}
	return -1
}

// The sample line is produced by the real `gabo config show` command, so a
// change of its column order fails here; reading it the way each skill text
// describes must yield the value.
func TestTraceValueColumnMatchesConfigShowOutput(t *testing.T) {
	t.Parallel()
	load := func(context.Context) (config.Resolution, error) {
		return config.Resolution{Settings: []config.Setting{{Key: "models.coder", Value: "m", Source: "local"}}}, nil
	}
	cmd := configshow.NewCommand(load)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"show", "models.coder"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	cols := strings.Split(strings.TrimRight(out.String(), "\n"), "\t")
	for _, name := range []string{"gabo-coder/SKILL.md", "gabo-cycle/SKILL.md"} {
		i := columnNamed(readCatalog(t, name))
		if i < 0 || i >= len(cols) {
			t.Fatalf("%s: names no value column of the config show line %q", name, cols)
		}
		if cols[i] != "m" {
			t.Errorf("%s: names column %d, which reads %q in %q, want the value %q", name, i+1, cols[i], cols, "m")
		}
	}
}
