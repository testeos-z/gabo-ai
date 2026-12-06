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

// Intent 0035 S12, T11: the OpenCode row is filled from the T3 probe: the
// frontmatter key model carries provider/model#variant; effort is the variant
// suffix of that value, so there is no separate effort key; the launch flag is
// --model.
func TestNativeKeysOpencodeRow(t *testing.T) {
	t.Parallel()
	got, ok := NativeKeysFor("opencode")
	if !ok {
		t.Fatal("NativeKeysFor(opencode) has no row")
	}
	want := NativeKeys{
		ModelKey:      "model",
		EffortKey:     "",
		LaunchChannel: "opencode run --model provider/model#variant",
	}
	if got != want {
		t.Errorf("opencode row = %+v, want %+v", got, want)
	}
}

// Intent 0035 S4, S12, T11: the OpenCode team value is provider/model with the
// effort appended as #variant (T3 probe, Implications for T11); a value with
// no provider is joined from provider.opencode.<role> then its default, and
// when none is set nothing is written.
func TestTeamModelSettingOpencode(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		project   string
		user, loc string
		agent     string
		wantValue string
		wantOK    bool
	}{
		{"qualified model", "models:\n  opencode:\n    coder: p/m\n", "", "", "gabo-coder", "p/m", true},
		{"provider joined", "models:\n  opencode:\n    coder: m\nprovider:\n  opencode:\n    coder: p\n", "", "", "gabo-coder", "p/m", true},
		{"provider default fallback", "models:\n  opencode:\n    coder: m\nprovider:\n  opencode:\n    default: dp\n", "", "", "gabo-coder", "dp/m", true},
		{"model provider wins", "models:\n  opencode:\n    coder: q/m\nprovider:\n  opencode:\n    coder: p\n", "", "", "gabo-coder", "q/m", true},
		{"no provider writes nothing", "models:\n  opencode:\n    coder: m\n", "", "", "gabo-coder", "", false},
		{"effort appended", "models:\n  opencode:\n    coder: p/m\neffort:\n  opencode:\n    coder: high\n", "", "", "gabo-coder", "p/m#high", true},
		{"effort default without a model", "models:\n  opencode:\n    coder: m\nprovider:\n  opencode:\n    default: p\neffort:\n  opencode:\n    default: low\n", "", "", "gabo-pm", "", false},
		{"effort without model writes nothing", "effort:\n  opencode:\n    coder: high\n", "", "", "gabo-coder", "", false},
		{"model variant is kept", "models:\n  opencode:\n    coder: p/m#max\neffort:\n  opencode:\n    coder: low\n", "", "", "gabo-coder", "p/m#max", true},
		{"unset writes nothing", "runtimes:\n  coder: opencode\n", "", "", "gabo-coder", "", false},
		{"user layer never reaches the file", "", "models:\n  opencode:\n    coder: p/mine\n", "", "gabo-coder", "", false},
		{"local provider never reaches the file", "models:\n  opencode:\n    coder: m\n", "", "provider:\n  opencode:\n    coder: p\n", "gabo-coder", "", false},
		{"other engine value never written", "models:\n  claude:\n    coder: p/m\n", "", "", "gabo-coder", "", false},
		{"assistant agent", "models:\n  opencode:\n    assistant: p/a\n", "", "", "gabo-assistant", "p/a", true},
		{"reviewer is no agent file", "models:\n  opencode:\n    reviewer: p/r\n", "", "", "gabo-reviewer", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			res := resolveWith(t, with(c.project), c.user, c.loc)
			key, value, ok := res.TeamModelSetting("opencode", c.agent)
			wantKey := ""
			if c.wantOK {
				wantKey = "model"
			}
			if key != wantKey || value != c.wantValue || ok != c.wantOK {
				t.Errorf("TeamModelSetting(opencode, %s) = (%q, %q, %v), want (%q, %q, %v)",
					c.agent, key, value, ok, wantKey, c.wantValue, c.wantOK)
			}
		})
	}
}

// Intent 0035 S6, S12, D5, T12: Pi has a row from the T4 probe and it is empty:
// no model key, no effort key and no per-launch channel, because gabo writes no
// Pi model; the owner sets it in the Pi profile.
func TestNativeKeysPiRowIsEmpty(t *testing.T) {
	t.Parallel()
	got, ok := NativeKeysFor("pi")
	if !ok {
		t.Fatal("NativeKeysFor(pi) has no row")
	}
	if got != (NativeKeys{}) {
		t.Errorf("pi row = %+v, want the empty row", got)
	}
}

// Intent 0035 S6, T12: no Pi team value is ever returned for an agent file,
// whatever models, effort and provider hold for pi.
func TestTeamModelSettingPiWritesNothing(t *testing.T) {
	t.Parallel()
	res := resolveWith(t, with("models:\n  pi:\n    coder: m\n    default: d\neffort:\n  pi:\n    coder: high\nprovider:\n  pi:\n    coder: p\n"), "", "")
	for _, agent := range []string{"gabo-coder", "gabo-pm", "gabo-assistant"} {
		if key, value, ok := res.TeamModelSetting("pi", agent); ok || key != "" || value != "" {
			t.Errorf("TeamModelSetting(pi, %s) = (%q, %q, %v), want nothing", agent, key, value, ok)
		}
	}
}

// Intent 0035 S4, S12, T10: Codex is filled from the T2 probe (probes.md,
// section Codex): the agent TOML keys model and model_reasoning_effort, and the
// per-launch channel codex exec -m and -c model_reasoning_effort.
func TestNativeKeysCodexRow(t *testing.T) {
	t.Parallel()
	got, ok := NativeKeysFor("codex")
	if !ok {
		t.Fatal("NativeKeysFor(codex) has no row")
	}
	want := NativeKeys{
		ModelKey:      "model",
		EffortKey:     "model_reasoning_effort",
		LaunchChannel: "codex exec -m <model>; -c model_reasoning_effort=<value>",
	}
	if got != want {
		t.Errorf("codex row = %+v, want %+v", got, want)
	}
}

// An engine whose probe task has not filled its row has none, and so does an
// unknown name: the table never invents a key (S12).
func TestNativeKeysUnfilledAndUnknownEngines(t *testing.T) {
	t.Parallel()
	for _, engine := range []string{"bogus", ""} {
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
		{"engine without a filled row", "models:\n  pi:\n    coder: m\n", "", "", "pi", "gabo-coder", "", "", false},
		{"codex scalar shorthand of the configured engine", "runtimes:\n  coder: codex\nmodels:\n  coder: old\n", "", "", "codex", "gabo-coder", "model", "old", true},
		{"codex scalar ignored when the role runs on another engine", "runtimes:\n  coder: claude\nmodels:\n  coder: old\n", "", "", "codex", "gabo-coder", "", "", false},
		{"codex role value", "models:\n  codex:\n    coder: m\n", "", "", "codex", "gabo-coder", "model", "m", true},
		{"codex default fallback", "models:\n  codex:\n    default: d\n", "", "", "codex", "gabo-pm", "model", "d", true},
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
		{"model", "p/m#high", "model: p/m#high"},
		{"model", "#x", "model: '#x'"},
		{"model", "a: b", "model: 'a: b'"},
		{"model", "it's", "model: 'it''s'"},
	} {
		if got := FrontmatterLine(c.key, c.value); got != c.want {
			t.Errorf("FrontmatterLine(%q, %q) = %q, want %q", c.key, c.value, got, c.want)
		}
	}
}

// Intent 0035 S4, D3, T10: the team effort of an agent reads the project layer
// only, tries <engine>.<role> then <engine>.default, and names the engine's
// native effort key.
func TestTeamEffortSetting(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name               string
		project, user, loc string
		engine, agent      string
		wantKey, wantValue string
		wantOK             bool
	}{
		{"codex scalar shorthand of the configured engine", "runtimes:\n  coder: codex\neffort:\n  coder: low\n", "", "", "codex", "gabo-coder", "model_reasoning_effort", "low", true},
		{"codex engine form beats the scalar", "runtimes:\n  coder: codex\neffort:\n  coder: low\n  codex:\n    coder: high\n", "", "", "codex", "gabo-coder", "model_reasoning_effort", "high", true},
		{"codex scalar ignored when the role runs on another engine", "runtimes:\n  coder: claude\neffort:\n  coder: low\n", "", "", "codex", "gabo-coder", "", "", false},
		{"codex role value", "effort:\n  codex:\n    coder: low\n", "", "", "codex", "gabo-coder", "model_reasoning_effort", "low", true},
		{"codex default fallback", "effort:\n  codex:\n    default: medium\n    coder: low\n", "", "", "codex", "gabo-pm", "model_reasoning_effort", "medium", true},
		{"claude effort key", "effort:\n  claude:\n    coder: high\n", "", "", "claude", "gabo-coder", "effort", "high", true},
		{"unset writes nothing", "models:\n  codex:\n    coder: m\n", "", "", "codex", "gabo-coder", "", "", false},
		{"user layer never reaches the file", "", "effort:\n  codex:\n    coder: max\n", "", "codex", "gabo-coder", "", "", false},
		{"other engine never written", "effort:\n  claude:\n    coder: low\n", "", "", "codex", "gabo-coder", "", "", false},
		{"opencode has no effort key (variant suffix)", "effort:\n  opencode:\n    coder: high\n", "", "", "opencode", "gabo-coder", "", "", false},
		{"engine without a row", "effort:\n  pi:\n    coder: low\n", "", "", "pi", "gabo-coder", "", "", false},
		{"reviewer is no agent file", "effort:\n  codex:\n    reviewer: low\n", "", "", "codex", "gabo-reviewer", "", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			res := resolveWith(t, with(c.project), c.user, c.loc)
			key, value, ok := res.TeamEffortSetting(c.engine, c.agent)
			if key != c.wantKey || value != c.wantValue || ok != c.wantOK {
				t.Errorf("TeamEffortSetting(%s, %s) = (%q, %q, %v), want (%q, %q, %v)",
					c.engine, c.agent, key, value, ok, c.wantKey, c.wantValue, c.wantOK)
			}
		})
	}
}

// The TOML line writes a value as a basic string.
func TestTOMLLine(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ key, value, want string }{
		{"model", "m", `model = "m"`},
		{"model", `a"b`, `model = "a\"b"`},
		{"model", `a\b`, `model = "a\\b"`},
		{"model", "a\nb", `model = "a\nb"`},
		{"model", "a\x01b", `model = "a\u0001b"`},
	} {
		if got := TOMLLine(c.key, c.value); got != c.want {
			t.Errorf("TOMLLine(%q, %q) = %s, want %s", c.key, c.value, got, c.want)
		}
	}
}
