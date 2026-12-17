package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// Intent 0035 S5, D3, D8, A1 (plan T14): the cycle applies a user-layer model
// at launch through the per-launch channel of the session engine and never
// touches the committed agent file. Every channel is pinned by the skill text;
// the engine rows come from the native-key table of config.NativeKeysFor.

// launchChannels maps each engine to the sentences the skill pins for it.
var launchChannels = map[string][]string{
	"claude": {
		"the Agent tool `model` parameter, alias only",
		"the Agent tool `effort` parameter",
		"a full model ID is not applied: the launch uses the team value and prints one warning",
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
		"not applied: set it in your Pi profile",
	},
}

func TestCycleLaunchAppliesUserModelsThroughTheEngineChannel(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-cycle/references/launch-models.md")
	requireIn(t, "gabo-cycle", doc, []string{
		"## Launch Models (intent 0035 S5, D3, D8, A1)",
		// D3: team value in the file, user value at launch.
		"A user-layer model never changes a committed agent file",
		"the agent file still carries the team value",
		// Where the values come from.
		"`gabo config show models.<engine>.coder`, `gabo config show effort.<engine>.coder` and `gabo config show provider.<engine>.coder`",
		"run from the main checkout",
		"A value whose source is `local` or `user` is a user value",
		// Fallback shape: one warning naming key, engine and reason.
		"`warning: <key> on <engine>: <reason>`",
		"naming the key, the engine and the reason",
		"no per-launch model channel",
		"not applied at launch: alias only",
		"not applied at launch: subagent-mode agent",
		// D8: no name validation, a refused model stops the task.
		"stops that task as BLOCKED with the engine's error text on its ledger line",
		"tries no other model",
	})
	for engine, want := range launchChannels {
		requireIn(t, "gabo-cycle ("+engine+")", doc, want)
	}
}

// The skill covers exactly the engines of the native-key table: an engine with
// a launch channel there has a pinned channel here, and one without has none.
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
