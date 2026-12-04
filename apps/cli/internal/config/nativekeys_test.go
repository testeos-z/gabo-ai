package config

import "testing"

// Intent 0035 S12, T9: one table holds, per engine, the native model key, the
// effort key and the per-launch channel; Claude is filled from the T1 probe.
func TestNativeKeysClaudeRow(t *testing.T) {
	t.Parallel()
	got, ok := NativeKeysFor("claude")
	if !ok {
		t.Fatal("NativeKeysFor(claude) has no row")
	}
	want := NativeKeys{
		ModelKey:      "model",
		EffortKey:     "effort",
		LaunchChannel: "Agent tool model parameter (alias only)",
	}
	if got != want {
		t.Errorf("claude row = %+v, want %+v", got, want)
	}
}

// An engine whose probe task has not filled its row has none, and so does an
// unknown name: the table never invents a key (S12).
func TestNativeKeysUnfilledAndUnknownEngines(t *testing.T) {
	t.Parallel()
	for _, engine := range []string{"codex", "opencode", "pi", "bogus", ""} {
		if _, ok := NativeKeysFor(engine); ok {
			t.Errorf("NativeKeysFor(%q) has a row before its task fills it", engine)
		}
	}
}

// Intent 0035 S4, D3: the team value of an agent for an engine reads only the
// project layer, tries <engine>.<role> then <engine>.default, and names the
// engine's native key.
func TestTeamModelSetting(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name               string
		project, user, loc string
		engine, agent      string
		wantKey, wantValue string
		wantOK             bool
	}{
		{"role value", "models:\n  claude:\n    coder: m\n", "", "", "claude", "gabo-coder", "model", "m", true},
		{"engine default fallback", "models:\n  claude:\n    default: light\n    coder: heavy\n", "", "", "claude", "gabo-pm", "model", "light", true},
		{"role beats default", "models:\n  claude:\n    default: light\n    coder: heavy\n", "", "", "claude", "gabo-coder", "model", "heavy", true},
		{"unset writes nothing", "runtimes:\n  coder: claude\n", "", "", "claude", "gabo-coder", "", "", false},
		{"other engine value never written", "models:\n  codex:\n    coder: m\n", "", "", "claude", "gabo-coder", "", "", false},
		{"user layer never reaches the file", "", "models:\n  claude:\n    coder: mine\n", "", "claude", "gabo-coder", "", "", false},
		{"local layer never reaches the file", "models:\n  claude:\n    coder: team\n", "", "models:\n  claude:\n    coder: mine\n", "claude", "gabo-coder", "model", "team", true},
		{"scalar shorthand of the configured engine", "runtimes:\n  coder: claude\nmodels:\n  coder: old\n", "", "", "claude", "gabo-coder", "model", "old", true},
		{"assistant agent", "models:\n  claude:\n    assistant: a\n", "", "", "claude", "gabo-assistant", "model", "a", true},
		{"id without the gabo prefix is no agent", "models:\n  claude:\n    default: d\n", "", "", "claude", "coder", "", "", false},
		{"default is not an agent", "models:\n  claude:\n    default: d\n", "", "", "claude", "gabo-default", "", "", false},
		{"reviewer is a script skill, not an agent file", "models:\n  claude:\n    reviewer: r\n", "", "", "claude", "gabo-reviewer", "", "", false},
		{"engine without a filled row", "models:\n  codex:\n    coder: m\n", "", "", "codex", "gabo-coder", "", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			res := resolveWith(t, with(c.project), c.user, c.loc)
			key, value, ok := res.TeamModelSetting(c.engine, c.agent)
			if key != c.wantKey || value != c.wantValue || ok != c.wantOK {
				t.Errorf("TeamModelSetting(%s, %s) = (%q, %q, %v), want (%q, %q, %v)",
					c.engine, c.agent, key, value, ok, c.wantKey, c.wantValue, c.wantOK)
			}
		})
	}
}

// The frontmatter line quotes a value a plain YAML scalar cannot hold.
func TestFrontmatterModelLine(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ key, value, want string }{
		{"model", "m", "model: m"},
		{"model", "claude-opus-5-5", "model: claude-opus-5-5"},
		{"model", "a: b", "model: 'a: b'"},
		{"model", "it's", "model: 'it''s'"},
	} {
		if got := FrontmatterLine(c.key, c.value); got != c.want {
			t.Errorf("FrontmatterLine(%q, %q) = %q, want %q", c.key, c.value, got, c.want)
		}
	}
}
