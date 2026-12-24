package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// Intent 0035 S5, D3, D8, A1 (plan T14) and intent 0047 S7, D5 (plan T19): the
// cycle resolves the model of every launch with `gabo models resolve` and
// passes its value through the engine's launch channel. The committed agent
// file is never touched. The engine rows come from the native-key table of
// config.NativeKeysFor.

// launchChannels maps each engine to the sentences the reference pins for it.
var launchChannels = map[string][]string{
	"claude": {
		"the Agent tool `model` parameter, alias only",
		"the Agent tool `effort` parameter",
		"a full model ID is not applied: `gabo models resolve` prints `not applied: claude launches take aliases only, not <model>`",
	},
	"codex": {
		"`codex exec -m <model>`",
		"`-c model_reasoning_effort=<value>`",
		"Codex has no S5 fallback",
	},
	"opencode": {
		"`opencode run --agent <agent> --model provider/model#variant`",
		"the effort is appended as `#<effort>` unless the model already carries a `#`",
		"a primary or all-mode agent only",
		"a subagent-mode agent is not used by `opencode run --agent`",
	},
	"pi": {
		"Pi has no per-launch model channel",
		"`not applied: pi has no per-launch model channel`",
	},
}

// The cycle skill resolves every launch before it runs; the reference says
// what each printed line means.
func TestCycleLaunchResolvesTheModelBeforeEveryLaunch(t *testing.T) {
	t.Parallel()
	skill := readCatalog(t, "gabo-cycle/SKILL.md")
	requireIn(t, "gabo-cycle SKILL.md", skill, []string{
		"## Launch Models (intent 0035 S5, D3, D8, A1; intent 0047 S7, D5)",
		"Before every launch, run `gabo models resolve <id> --engine <e> [--tier <t>]` from the main checkout",
		"a resumed or replacement coder alike",
		"Use `--tier` only when the owner picks a tier for that launch",
		"Neither skill reads the models of `gabo.yaml` itself",
		"Load `references/launch-models.md`",
	})

	doc := readCatalog(t, "gabo-cycle/references/launch-models.md")
	requireIn(t, "gabo-cycle launch-models.md", doc, []string{
		"## Launch Models (intent 0035 S5, D3, D8, A1; intent 0047 S7, D5)",
		// D3: team value in the file, user value at launch.
		"A user-layer model never changes a committed agent file",
		"the agent file still carries the team value",
		// The four printed shapes of `gabo models resolve`.
		"`<model> launch`",
		"`<model> file`",
		"`session`",
		"`not applied: <reason>`",
		"launch with no override",
		// The resolver reads the model; effort and provider stay on config show.
		"`gabo config show effort.<engine>.coder` and `gabo config show provider.<engine>.coder`",
		"run from the main checkout",
		// Ledger: every not applied line is recorded.
		"record each `not applied: <reason>` line in the task's ledger entry",
		// D8: no name validation, a refused model stops the task.
		"stops that task as BLOCKED with the engine's error text on its ledger line",
		"tries no other model",
	})
	if strings.Contains(doc, "config show models.") {
		t.Error("gabo-cycle launch-models.md still reads models with `gabo config show models.`; the resolver reads them (intent 0047 S7)")
	}
	for engine, want := range launchChannels {
		requireIn(t, "gabo-cycle ("+engine+")", doc, want)
	}
}

// The three copies of the cycle skill stay identical (catalog, .gabo, codex).
func TestCycleSkillCopiesIdentical(t *testing.T) {
	t.Parallel()
	catalog := readCatalog(t, "gabo-cycle/SKILL.md")
	for _, p := range []string{".gabo/skills/gabo-cycle/SKILL.md", "plugins/codex/skills/gabo-cycle/SKILL.md"} {
		b, err := os.ReadFile(filepath.Join(repoRoot, p))
		if err != nil {
			t.Fatal(err)
		}
		if string(b) != catalog {
			t.Errorf("%s differs from the catalog gabo-cycle/SKILL.md", p)
		}
	}
}

// The cycle skill covers exactly the engines of the native-key table: an
// engine with a launch channel there has a pinned channel here, and one without
// has none.
func TestCycleLaunchChannelsMatchTheNativeKeyTable(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-cycle/references/launch-models.md")
	for engine := range launchChannels {
		keys, ok := config.NativeKeysFor(engine)
		if !ok {
			t.Fatalf("engine %q has no row in the native-key table", engine)
		}
		has := keys.LaunchChannel != ""
		if has && len(launchChannels[engine]) == 0 {
			t.Errorf("%s has a channel in the table but the test pins none", engine)
		}
		if !has && engine != "pi" {
			t.Errorf("%s has no channel in the table; only pi is expected to lack one", engine)
		}
	}
	if !strings.Contains(doc, "An engine without a channel launches on the team value") {
		t.Error("gabo-cycle: missing the no-channel fallback rule")
	}
}
