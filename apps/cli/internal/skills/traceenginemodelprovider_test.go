package skills

import (
	"bytes"
	"context"
	"io/fs"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/configshow"
)

// Intent 0034 S10, D8 (plan T8) and intent 0035 S10 (plan T16): the task PR body
// and the wave ledger entry of a task record the engine, model and provider
// that produced it. The engine is the one the coder ran on, never the
// configured `runtimes.coder`; model and provider are the APPLIED values read
// from `gabo config show models.<engine>.coder` and
// `gabo config show provider.<engine>.coder`: the value when its fourth column
// says it is applied (agent file, launch), `default` when it is unset or not
// applied (Pi, an S5 fallback). No credential name or value is recorded.
const (
	traceModelProviderCmds = "`gabo config show models.<engine>.coder` and `gabo config show provider.<engine>.coder`"
	traceAppliedRule       = "the recorded model and provider are the applied ones: the value when the fourth column of its line is `agent file` or `launch`, and `default` when the fourth column starts with `not applied`"
	traceColumn4           = "the fourth column is how the value is applied"
	traceLabels            = "in the order engine, model, provider: the labels are the words engine, model and provider, each followed by a colon, a space and then the value"
	traceColumn            = "the value is the second column of each line (the four tab-separated columns are `<key>`, `<value>`, `<source>` and `<applied>`)"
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
		traceColumn4,
		traceAppliedRule,
		"a key that reads empty or unset is written `default`",
		"never a credential name or value",
	})
	if strings.Contains(doc, traceEngineConfigCmd) {
		t.Errorf("gabo-coder: reads the engine from `%s`; a fixed runtimes.coder can differ from the engine the coder ran on", traceEngineConfigCmd)
	}
}

// Intent 0046 S7 (#1515): the coder names the task's worker profile right after
// the engine, model and provider lines, in the form the reviewer reads.
func TestCoderPRBodyNamesTheWorkerProfile(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-coder", readCatalog(t, "gabo-coder/SKILL.md"), []string{
		"After those three lines the PR body holds one line `worker profile: <profile>`",
		"the one your handoff names, else `coder`",
		"never removes a check or a rubric",
	})
}

func TestCycleLedgerTraceEngineModelProvider(t *testing.T) {
	t.Parallel()
	doc := readCycleSkill(t)
	requireIn(t, "gabo-cycle", doc, []string{
		"each task's ledger entry also carries three fields, " + traceLabels,
		"The engine value is always the session engine (the coders run in-process on it), never read from `runtimes.coder` and never `session`",
		// Intent 0047 S7: the model is the one gabo models resolve printed.
		"The model value is the one `gabo models resolve <id> --engine <e>` printed for that task's launch",
		"the `not applied: <reason>` line as printed",
		"the cycle never reads the models of `gabo.yaml` itself",
		// The provider still comes from config show.
		"The provider value is read with `gabo config show provider.<engine>.coder`",
		"run from the main checkout",
		traceColumn,
		traceColumn4,
		"and `default` when it starts with `not applied`",
		"a key that reads empty or unset is written `default`",
		"never a credential name or value",
	})
	if strings.Contains(doc, traceEngineConfigCmd) {
		t.Errorf("gabo-cycle: reads the engine from `%s`; a fixed runtimes.coder can differ from the session engine", traceEngineConfigCmd)
	}
	if strings.Contains(doc, "config show models.") {
		t.Error("gabo-cycle: the ledger reads the model with `gabo config show models.`; it must record the model gabo models resolve printed (intent 0047 S7)")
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

// appliedColumnNamed is the same for the applied column ("the fourth column").
func appliedColumnNamed(doc string) int {
	if strings.Contains(doc, "the fourth column is how the value is applied") {
		return 3
	}
	return -1
}

// showLine runs the real `gabo config show <key>` over res and returns its
// tab-separated columns, so a change of the column order fails here.
func showLine(t *testing.T, res config.Resolution, key string) []string {
	t.Helper()
	cmd := configshow.NewCommand(func(context.Context) (config.Resolution, error) { return res, nil })
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"show", key})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimRight(out.String(), "\n"), "\t")
}

// recordedValue reads a line the way the skill text describes: the value of
// the value column when the applied column is "agent file" or "launch",
// "default" when the value is empty or the applied column says "not applied".
func recordedValue(cols []string, valueCol, appliedCol int) string {
	if valueCol >= len(cols) || appliedCol >= len(cols) {
		return "?"
	}
	v := cols[valueCol]
	if v == "" || strings.HasPrefix(cols[appliedCol], "not applied") {
		return "default"
	}
	return v
}

func TestTraceReadsTheAppliedValueFromConfigShow(t *testing.T) {
	t.Parallel()
	// The coder PR body reads its model from config show; the cycle ledger
	// reads only its provider from config show (intent 0047 S7: the model is
	// the one gabo models resolve printed).
	for _, c := range []struct{ name, key string }{
		{"gabo-coder/SKILL.md", "models.coder"},
		{"gabo-cycle/SKILL.md", "provider.coder"},
	} {
		res := config.Resolution{Settings: []config.Setting{{Key: c.key, Value: "m", Source: "local"}}}
		cols := showLine(t, res, c.key)
		doc := readCatalog(t, c.name)
		if strings.HasPrefix(c.name, "gabo-cycle") {
			doc = readCycleSkill(t)
		}
		i := columnNamed(doc)
		if i < 0 || i >= len(cols) || cols[i] != "m" {
			t.Errorf("%s: names value column %d of %q, want the value %q", c.name, i+1, cols, "m")
		}
		if appliedColumnNamed(doc) < 0 {
			t.Errorf("%s: names no applied column", c.name)
		}
	}
}

type mapReader map[string]string

func (m mapReader) ReadFile(name string) ([]byte, error) {
	if s, ok := m[name]; ok {
		return []byte(s), nil
	}
	return nil, fs.ErrNotExist
}

const traceProject = "version: 1\nrepo:\n  name: o/r\n  integration_branch: dev\nruntimes:\n  coder: claude\n  reviewer: claude\n  assistant: [claude]\nparallelism: 3\nreview:\n  checks: [go test ./...]\n  human_only_paths: [.github/]\n"

// loadRoles loads a project file (gabo.yaml) and a local file (gabo.local.yaml)
// through the real layer loader.
func loadRoles(t *testing.T, project, local string) config.Resolution {
	t.Helper()
	layers := config.LayerPaths(func(string) string { return "" }, "/p")
	files := mapReader{"/p/" + config.ProjectFile: traceProject + project}
	if local != "" {
		files["/p/"+config.LocalFile] = local
	}
	res, err := config.LoadLayers(files, layers)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// Intent 0035 S10: the recorded provider follows what config show says is
// applied. The model is no longer read here (intent 0047 S7).
func TestTraceRecordsTheAppliedProviderOnly(t *testing.T) {
	t.Parallel()
	doc := readCycleSkill(t)
	v, a := columnNamed(doc), appliedColumnNamed(doc)
	if v < 0 || a < 0 {
		t.Fatalf("gabo-cycle names value column %d and applied column %d", v, a)
	}
	for _, tc := range []struct {
		name, project, local, key, want string
	}{
		// The OpenCode coder is a subagent-mode agent: its provider line reads
		// "not applied at launch: subagent-mode agent", so the ledger records default.
		{"user provider on an opencode subagent", "provider:\n  opencode: {coder: p}\n", "provider:\n  opencode: {coder: q}\n", "provider.opencode.coder", "default"},
		// A team value is written to the agent file, so its line reads "agent file".
		{"team provider written to the agent file", "provider:\n  opencode: {coder: p}\n", "", "provider.opencode.coder", "p"},
		{"unset", "", "", "provider.opencode.coder", "default"},
	} {
		cols := showLine(t, loadRoles(t, tc.project, tc.local), tc.key)
		if len(cols) != 4 {
			t.Errorf("%s: `gabo config show %s` printed %d columns, want 4: %q", tc.name, tc.key, len(cols), cols)
		}
		if got := recordedValue(cols, v, a); got != tc.want {
			t.Errorf("%s: recorded %q, want %q (line %q)", tc.name, got, tc.want, cols)
		}
	}
}
