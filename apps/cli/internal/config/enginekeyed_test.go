package config

import (
	"fmt"
	"strings"
	"testing"
)

// roleValuesOf picks the engine-keyed map of one key from a config.
func roleValuesOf(c Config, key string) EngineRoleValues {
	switch key {
	case "models":
		return c.Models.EngineRoleValues
	case "effort":
		return c.Effort
	}
	return c.Provider
}

// S1: models, effort and provider are maps <engine>.<role> over the four
// engines and the nine roles; every value is kept apart.
func TestParseEngineKeyedRoleValues(t *testing.T) {
	t.Parallel()
	if got := strings.Join(ModelEngines, ","); got != "claude,codex,opencode,pi" {
		t.Fatalf("ModelEngines = %s, want claude,codex,opencode,pi", got)
	}
	if got := strings.Join(ModelRoles, ","); got != "assistant,coder,pm,dev-lead,db-master,frontend,plan-reviewer,reviewer,default" {
		t.Fatalf("ModelRoles = %s", got)
	}
	var b strings.Builder
	for _, key := range []string{"models", "effort", "provider"} {
		b.WriteString(key + ":\n")
		for _, e := range ModelEngines {
			b.WriteString("  " + e + ":\n")
			for _, r := range ModelRoles {
				fmt.Fprintf(&b, "    %s: %s-%s-%s\n", r, key, e, r)
			}
		}
	}
	cfg, err := Parse([]byte(with(b.String())))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	for _, key := range []string{"models", "effort", "provider"} {
		for _, e := range ModelEngines {
			for _, r := range ModelRoles {
				want := fmt.Sprintf("%s-%s-%s", key, e, r)
				if got := roleValuesOf(cfg, key).Engine(e).Role(r); got != want {
					t.Errorf("%s.%s.%s = %q, want %q", key, e, r, got, want)
				}
			}
		}
	}
}

// S1 acceptance: models.claude.coder and models.codex.coder are independent.
func TestParseEngineValuesAreIndependent(t *testing.T) {
	t.Parallel()
	cfg, err := Parse([]byte(with("models:\n  claude: {coder: m1}\n  codex: {coder: m2}\n")))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	m := cfg.Models
	if m.Engine("claude").Role("coder") != "m1" || m.Engine("codex").Role("coder") != "m2" ||
		m.Engine("claude").Role("pm") != "" || m.Engine("pi").Role("coder") != "" {
		t.Errorf("models = %+v, want claude.coder m1, codex.coder m2 and nothing else", m)
	}
}

// S14 groundwork: the 0034 scalar form still parses next to the engine form.
func TestParseKeepsTheScalarRoleForm(t *testing.T) {
	t.Parallel()
	cfg, err := Parse([]byte(with("models: {coder: m, claude: {coder: n}}\n")))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if cfg.Models.Coder != "m" || cfg.Models.Engine("claude").Role("coder") != "n" {
		t.Errorf("models = %+v, want scalar coder m and claude.coder n", cfg.Models)
	}
}

// D6: limits.allowed_models.<engine> is a list of exact model names.
func TestParseAllowedModels(t *testing.T) {
	t.Parallel()
	cfg, err := Parse([]byte(with("limits:\n  allowed_models:\n    claude: [a, b]\n    pi: [c]\n")))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	am := cfg.Limits.AllowedModels
	if strings.Join(am.For("claude"), ",") != "a,b" || strings.Join(am.For("pi"), ",") != "c" || len(am.For("codex")) != 0 {
		t.Errorf("allowed_models = %+v, want claude [a b], pi [c], codex none", am)
	}
}

// S1, R21: the refusal names the key; an unknown engine or role is refused and
// a credential-looking value is never accepted as a model, effort or provider.
func TestParseRefusesBadEngineKeyedValues(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ doc, want string }{
		"unknown engine":          {"models: {gemini: {coder: x}}", "gemini"},
		"unknown role":            {"models: {claude: {planner: x}}", "planner"},
		"credential model":        {"models: {claude: {coder: sk-abc123}}", "models.claude.coder"},
		"credential effort":       {"effort: {codex: {default: ghp_abcdef}}", "effort.codex.default"},
		"credential provider":     {"provider: {pi: {pm: AKIAABCDEFGH}}", "provider.pi.pm"},
		"credential scalar form":  {"models: {coder: github_pat_abc}", "models.coder"},
		"unknown allowed engine":  {"limits: {allowed_models: {gemini: [m]}}", "gemini"},
		"blank allowed model":     {"limits: {allowed_models: {claude: [\" \"]}}", "limits.allowed_models.claude"},
		"allowed models not list": {"limits: {allowed_models: {claude: a}}", "unmarshal"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := Parse([]byte(with(tc.doc)))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Parse() error = %v, want one naming %q", err, tc.want)
			}
		})
	}
}

// S2: a team-locked engine key in gabo.local.yaml is ignored with the 0034
// warning; a class B key applies.
func TestLoadLayersEngineKeyedClasses(t *testing.T) {
	t.Parallel()
	local := "models:\n  claude:\n    reviewer: lr\n    plan-reviewer: lp\n    pm: lpm\n    coder: lc\n" +
		"effort:\n  codex:\n    reviewer: high\n    default: low\n" +
		"limits:\n  allowed_models:\n    claude: [x]\n"
	r := files{"/src/p/gabo.yaml": minimal, "/src/p/gabo.local.yaml": local}
	res, err := LoadLayers(r, threeLayers())
	if err != nil {
		t.Fatalf("LoadLayers() error = %v", err)
	}
	m := res.Config.Models.Engine("claude")
	if m.Role("pm") != "lpm" || m.Role("coder") != "lc" || m.Role("reviewer") != "" || m.Role("plan-reviewer") != "" {
		t.Errorf("models.claude = %+v, want pm and coder from local, reviewer and plan-reviewer ignored", m)
	}
	if e := res.Config.Effort.Engine("codex"); e.Role("default") != "low" || e.Role("reviewer") != "" {
		t.Errorf("effort.codex = %+v, want default low and reviewer ignored", e)
	}
	if len(res.Config.Limits.AllowedModels.For("claude")) != 0 {
		t.Errorf("allowed_models = %+v, want the local value ignored", res.Config.Limits.AllowedModels)
	}
	joined := strings.Join(res.Warnings, "\n")
	for _, key := range []string{"models.claude.reviewer", "models.claude.plan-reviewer", "effort.codex.reviewer", "limits.allowed_models.claude"} {
		want := "/src/p/gabo.local.yaml: key \"" + key + "\" is team-locked and ignored in a user layer; set it in gabo.yaml"
		if !strings.Contains(joined, want) {
			t.Errorf("warnings:\n%s\nwant %q", joined, want)
		}
	}
	if strings.Contains(joined, "models.claude.pm") || strings.Contains(joined, "models.claude.coder") {
		t.Errorf("warnings:\n%s\nwant none for class B keys", joined)
	}
}
