package config

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
)

// catalogAgentIDs returns the agent ids of the catalog agents.yaml, the main
// session included: the ids models.agents may name (intent 0047 S5).
func catalogAgentIDs(t *testing.T) []string {
	t.Helper()
	spec, err := agentspec.Load(os.DirFS("../skills"))
	if err != nil {
		t.Fatalf("load agents.yaml: %v", err)
	}
	ids := spec.IDs()
	if spec.MainSession != nil {
		ids = append(ids, spec.MainSession.ID)
	}
	if len(ids) < 5 {
		t.Fatalf("agents.yaml lists only %v", ids)
	}
	return ids
}

func parseModels(t *testing.T, extra string) Config {
	t.Helper()
	cfg, err := Parse([]byte(with(extra)))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return cfg
}

// D4: the tiers are fast, standard and deep; session is the default and is
// never a tier of models.tiers.
func TestModelTierVocabulary(t *testing.T) {
	t.Parallel()
	if want := []string{"fast", "standard", "deep"}; !slices.Equal(ModelTiers, want) {
		t.Errorf("ModelTiers = %v, want %v", ModelTiers, want)
	}
	if TierSession != "session" {
		t.Errorf("TierSession = %q, want session", TierSession)
	}
}

// S5: with no models key every agent resolves to session on every engine,
// with no warning.
func TestModelTierDefaultIsSession(t *testing.T) {
	t.Parallel()
	cfg := parseModels(t, "")
	for _, id := range catalogAgentIDs(t) {
		for _, e := range ModelEngines {
			got := cfg.Models.ResolveAgent(id, e)
			if got.Model != TierSession || got.Tier != TierSession || got.Warning != "" {
				t.Errorf("ResolveAgent(%s, %s) = %+v, want session with no warning", id, e, got)
			}
		}
	}
}

// S5: a mapped tier resolves to its model on the engine that maps it, and to
// session with a warning on an engine that does not.
func TestModelTierResolvesPerEngine(t *testing.T) {
	t.Parallel()
	cfg := parseModels(t, "models:\n  agents: {gabo-worker-coder: fast}\n  tiers: {claude: {fast: haiku}}")
	claude := cfg.Models.ResolveAgent("gabo-worker-coder", "claude")
	if claude.Model != "haiku" || claude.Tier != "fast" || claude.Key != "models.tiers.claude.fast" || claude.Warning != "" {
		t.Errorf("claude = %+v, want haiku from models.tiers.claude.fast", claude)
	}
	codex := cfg.Models.ResolveAgent("gabo-worker-coder", "codex")
	if codex.Model != TierSession || codex.Tier != "fast" || codex.Key != "" {
		t.Errorf("codex = %+v, want session for tier fast", codex)
	}
	if line := "! " + codex.Warning; line != "! tier fast unmapped on codex" {
		t.Errorf("codex warning line = %q, want %q", line, "! tier fast unmapped on codex")
	}
	// Another agent keeps the session default.
	if pm := cfg.Models.ResolveAgent("gabo-pm", "claude"); pm.Model != TierSession || pm.Warning != "" {
		t.Errorf("gabo-pm = %+v, want session", pm)
	}
	// An explicit session is the default, never looked up in models.tiers.
	cfg = parseModels(t, "models:\n  agents: {gabo-pm: session}\n  tiers: {claude: {fast: haiku}}")
	if pm := cfg.Models.ResolveAgent("gabo-pm", "claude"); pm.Model != TierSession || pm.Tier != TierSession || pm.Warning != "" {
		t.Errorf("explicit session = %+v, want session", pm)
	}
	// A null tier value is unmapped.
	cfg = parseModels(t, "models:\n  agents: {gabo-pm: deep}\n  tiers: {pi: {deep: null}}")
	if pm := cfg.Models.ResolveAgent("gabo-pm", "pi"); pm.Model != TierSession || pm.Warning != "tier deep unmapped on pi" {
		t.Errorf("null tier = %+v, want session with the unmapped warning", pm)
	}
}

// S5: an unknown tier, a mapped session and an unknown engine are refused by
// the Go validation and by the schema, each naming its key.
func TestModelTierRefusalsNameTheKey(t *testing.T) {
	t.Parallel()
	for doc, key := range map[string]string{
		"models: {agents: {gabo-pm: huge}}":        "models.agents.gabo-pm",
		"models: {agents: {gabo-pm: [fast]}}":      "models.agents",
		"models: {tiers: {claude: {session: x}}}":  "models.tiers.claude.session",
		"models: {tiers: {claude: {ultra: x}}}":    "models.tiers.claude.ultra",
		"models: {tiers: {gemini: {fast: x}}}":     "models.tiers.gemini",
		"models: {tiers: {claude: fast}}":          "models.tiers.claude",
		"models: {tiers: {codex: {deep: sk-abc}}}": "models.tiers.codex.deep",
	} {
		_, goErr := Parse([]byte(with(doc)))
		// A wrong shape is a decoder error, which names the line, not the key.
		shape := goErr != nil && strings.HasPrefix(goErr.Error(), "decode yaml:")
		if goErr == nil || (!shape && !strings.Contains(goErr.Error(), key)) {
			t.Errorf("Parse(%s) error = %v, want one naming %s", doc, goErr, key)
		}
		schemaErr := ValidateSchema(SchemaFile, []byte(with(doc)))
		// A closed object names the parent key and the refused name.
		parent, name := key[:strings.LastIndex(key, ".")], key[strings.LastIndex(key, ".")+1:]
		closed := schemaErr != nil && strings.Contains(schemaErr.Error(), parent+": additional properties '"+name+"'")
		if schemaErr == nil || (!closed && !strings.Contains(schemaErr.Error(), key)) {
			t.Errorf("schema(%s) error = %v, want one naming %s", doc, schemaErr, key)
		}
	}
}

// S5: an agent id models.agents names must be an agents.yaml id; the error
// names the key.
func TestModelTierAgentsAreCheckedAgainstAgentsYAML(t *testing.T) {
	t.Parallel()
	ids := catalogAgentIDs(t)
	cfg := parseModels(t, "models:\n  agents: {gabo-worker-coder: fast, gabo-assistant: deep, gabo-nobody: fast}")
	errs := cfg.Models.AgentErrors(ids)
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "models.agents.gabo-nobody") {
		t.Fatalf("AgentErrors = %v, want one error naming models.agents.gabo-nobody", errs)
	}
	if errs := parseModels(t, "").Models.AgentErrors(ids); len(errs) != 0 {
		t.Errorf("AgentErrors without models = %v, want none", errs)
	}
}

// D4: both keys are team defaults a user layer may override (class B).
func TestModelTierKeysAreClassB(t *testing.T) {
	t.Parallel()
	for _, key := range []string{"models.tiers", "models.tiers.claude", "models.tiers.claude.fast", "models.agents", "models.agents.gabo-pm"} {
		if c, ok := ClassOf(key); !ok || c != ClassTeamDefault {
			t.Errorf("ClassOf(%q) = %q, %v; want B", key, c, ok)
		}
	}
}

// D4, resolved decision 4: a user layer overrides one tier or one agent and
// keeps the project's other values, with no team-locked warning.
func TestModelTierUserLayerOverridesPerKey(t *testing.T) {
	t.Parallel()
	project := with("models:\n  agents: {gabo-pm: deep, gabo-frontend: fast}\n  tiers: {claude: {deep: opus, fast: haiku}}")
	user := "models:\n  agents: {gabo-pm: fast}\n  tiers: {claude: {fast: sonnet}}\n"
	res, err := LoadLayers(files{projectFile: project, localFile: user}, threeLayers())
	if err != nil {
		t.Fatalf("LoadLayers() error = %v", err)
	}
	for _, w := range res.Warnings {
		if strings.Contains(w, "models.") {
			t.Errorf("unexpected warning %q", w)
		}
	}
	m := res.Config.Models
	if got := m.ResolveAgent("gabo-pm", "claude").Model; got != "sonnet" {
		t.Errorf("gabo-pm = %q, want sonnet (local tier fast, local model)", got)
	}
	if got := m.ResolveAgent("gabo-frontend", "claude").Model; got != "sonnet" {
		t.Errorf("gabo-frontend = %q, want sonnet (project tier fast, local model)", got)
	}
	if got := m.Tiers["claude"]["deep"]; got != "opus" {
		t.Errorf("tiers.claude.deep = %q, want the project value opus", got)
	}
}

// limits.allowed_models binds the tier models too (intent 0035 S7, S8): a user
// layer's tier model beyond the list is ignored with a warning, so the
// project's applies, and the project's own tier model beyond it is an error.
func TestModelTierObeysAllowedModels(t *testing.T) {
	t.Parallel()
	project := with("limits: {allowed_models: {claude: [haiku, sonnet]}}\nmodels:\n  agents: {gabo-pm: fast}\n  tiers: {claude: {fast: haiku}}")
	user := "models:\n  tiers: {claude: {fast: opus, deep: sonnet}, codex: {fast: gpt-x}}\n"
	res, err := LoadLayers(files{projectFile: project, localFile: user}, threeLayers())
	if err != nil {
		t.Fatalf("LoadLayers() error = %v", err)
	}
	tiers := res.Config.Models.Tiers
	if tiers["claude"]["fast"] != "haiku" || tiers["claude"]["deep"] != "sonnet" || tiers["codex"]["fast"] != "gpt-x" {
		t.Errorf("tiers = %v, want claude.fast haiku (opus ignored), claude.deep sonnet, codex.fast gpt-x", tiers)
	}
	var hit []string
	for _, w := range res.Warnings {
		if strings.Contains(w, "models.tiers") {
			hit = append(hit, w)
		}
	}
	if len(hit) != 1 || !strings.Contains(hit[0], `"models.tiers.claude.fast" value opus is beyond the team limit limits.allowed_models.claude`) {
		t.Errorf("tier warnings = %q, want one for models.tiers.claude.fast opus", hit)
	}

	doc := map[string]any{
		"limits": map[string]any{"allowed_models": map[string]any{"claude": []any{"haiku"}}},
		"models": map[string]any{"tiers": map[string]any{"claude": map[string]any{"deep": "opus", "fast": "haiku"}}},
	}
	errs := ProjectLimitErrors(projectFile, doc)
	if len(errs) != 1 || !strings.Contains(errs[0], "models.tiers.claude.deep: value opus is beyond limits.allowed_models.claude") {
		t.Errorf("ProjectLimitErrors = %q, want one for models.tiers.claude.deep", errs)
	}
}

// Carried from T5 (#1471, intent 0041 S9): gabo-coder is an alias of
// gabo-worker-coder. While the alias exists it follows the team model of its
// target unless models.agents.gabo-coder is set; an explicit session counts
// as set, a null value names nothing.
func TestAliasFollowsItsTargetTier(t *testing.T) {
	t.Parallel()
	const tiers = "  tiers: {pi: {fast: pi-fast, deep: pi-deep}, claude: {fast: haiku}}\n"
	for name, tc := range map[string]struct {
		agents string
		want   TierResolution
	}{
		"target tier reaches the alias": {
			"models:\n  agents: {gabo-worker-coder: fast}\n" + tiers,
			TierResolution{Model: "pi-fast", Tier: "fast", Key: "models.tiers.pi.fast"}},
		"own tier wins": {
			"models:\n  agents: {gabo-worker-coder: fast, gabo-coder: deep}\n" + tiers,
			TierResolution{Model: "pi-deep", Tier: "deep", Key: "models.tiers.pi.deep"}},
		"explicit session wins": {
			"models:\n  agents: {gabo-worker-coder: fast, gabo-coder: session}\n" + tiers,
			TierResolution{Model: TierSession, Tier: TierSession}},
		"null names nothing and follows the target": {
			"models:\n  agents: {gabo-worker-coder: fast, gabo-coder: null}\n" + tiers,
			TierResolution{Model: "pi-fast", Tier: "fast", Key: "models.tiers.pi.fast"}},
		"unmapped target tier warns on the alias too": {
			"models:\n  agents: {gabo-worker-coder: fast}\n" + tiers,
			TierResolution{Model: TierSession, Tier: "fast", Warning: "tier fast unmapped on codex"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			engine := "pi"
			if strings.Contains(name, "unmapped") {
				engine = "codex"
			}
			cfg := parseModels(t, tc.agents)
			if got := cfg.Models.ResolveAgent("gabo-coder", engine); got != tc.want {
				t.Errorf("Models.ResolveAgent(gabo-coder, %s) = %+v, want %+v", engine, got, tc.want)
			}
			res := resolveWith(t, with(tc.agents), "", "")
			if got := res.ResolveTeamAgent("gabo-coder", engine); got != tc.want {
				t.Errorf("ResolveTeamAgent(gabo-coder, %s) = %+v, want %+v", engine, got, tc.want)
			}
		})
	}
	// A target tier outranks a deprecated role value on the alias, as it
	// does on the target itself; without a target tier the deprecated
	// value still reaches the alias through the shared coder role.
	res := resolveWith(t, with("models:\n  agents: {gabo-worker-coder: fast}\n  tiers: {pi: {fast: pi-fast}}\n  pi: {coder: old}\n"), "", "")
	if got := res.ResolveTeamAgent("gabo-coder", "pi"); got.Model != "pi-fast" {
		t.Errorf("alias with target tier and deprecated role = %+v, want pi-fast", got)
	}
	res = resolveWith(t, with("models:\n  pi: {coder: old}\n"), "", "")
	if got := res.ResolveTeamAgent("gabo-coder", "pi"); got.Model != "old" || got.Key != "models.pi.coder" {
		t.Errorf("alias with only the deprecated role = %+v, want old", got)
	}
	// The team resolution of the alias never reads a user layer, not even
	// the target's tier there.
	res = resolveWith(t, with("models:\n  agents: {gabo-worker-coder: fast}\n  tiers: {pi: {fast: team}}\n"),
		"models:\n  agents: {gabo-worker-coder: deep}\n  tiers: {pi: {deep: mine}}\n",
		"models:\n  agents: {gabo-worker-coder: deep}\n  tiers: {pi: {deep: mine}}\n")
	if got := res.ResolveTeamAgent("gabo-coder", "pi"); got.Model != "team" {
		t.Errorf("team alias = %+v, want team", got)
	}
	if got := res.ResolveAgent("gabo-coder", "pi"); got.Model != "mine" {
		t.Errorf("full alias = %q, want the user value mine", got.Model)
	}
}

// The old engine-keyed role form keeps decoding next to the new keys.
func TestModelTierKeysLiveBesideTheRoleForm(t *testing.T) {
	t.Parallel()
	cfg := parseModels(t, "models:\n  coder: m\n  claude: {coder: n}\n  agents: {gabo-pm: standard}\n  tiers: {opencode: {standard: a/b}}")
	if cfg.Models.Coder != "m" || cfg.Models.Engine("claude").Role("coder") != "n" {
		t.Errorf("role form lost: %+v", cfg.Models)
	}
	if got := cfg.Models.ResolveAgent("gabo-pm", "opencode"); got.Model != "a/b" {
		t.Errorf("gabo-pm on opencode = %+v, want a/b", got)
	}
}
