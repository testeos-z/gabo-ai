package config

import (
	"slices"
	"testing"
)

const roleModelsWarning = "models.<engine>.<role> is deprecated; use models.agents and models.tiers"

func countWarning(res Resolution, want string) int {
	n := 0
	for _, w := range res.Warnings {
		if w == want {
			n++
		}
	}
	return n
}

// Intent 0047 S19: a deprecated models.<engine>.<role> value is the explicit
// model of the role's agents on that engine; models.agents wins when both name
// the same agent.
func TestDeprecatedRoleModelsResolve(t *testing.T) {
	t.Parallel()
	// The models block of this repository's gabo.yaml.
	const repo = "models:\n  claude:\n    coder: haiku\n    pm: sonnet\n    reviewer: sonnet\n"
	cases := []struct {
		name           string
		project, local string
		id, engine     string
		want           TierResolution
	}{
		{"role model", repo, "", "gabo-worker-coder", "claude",
			TierResolution{Model: "haiku", Key: "models.claude.coder"}},
		{"coder alias", repo, "", "gabo-coder", "claude",
			TierResolution{Model: "haiku", Key: "models.claude.coder"}},
		{"other engine", repo, "", "gabo-worker-coder", "codex",
			TierResolution{Model: TierSession, Tier: TierSession}},
		{"agent with no role value", repo, "", "gabo-frontend", "claude",
			TierResolution{Model: TierSession, Tier: TierSession}},
		{"agent with no role", repo, "", "gabo-worker-docs", "claude",
			TierResolution{Model: TierSession, Tier: TierSession}},
		{"engine default", "models:\n  claude:\n    default: opus\n", "", "gabo-pm", "claude",
			TierResolution{Model: "opus", Key: "models.claude.default"}},
		{"user layer", repo, "models:\n  claude:\n    coder: opus\n", "gabo-worker-coder", "claude",
			TierResolution{Model: "opus", Key: "models.claude.coder"}},
		{"models.agents wins", repo + "  agents: {gabo-worker-coder: deep}\n  tiers: {claude: {deep: opus}}\n", "",
			"gabo-worker-coder", "claude",
			TierResolution{Model: "opus", Tier: "deep", Key: "models.tiers.claude.deep"}},
		{"models.agents wins over a higher layer", "models:\n  agents: {gabo-worker-coder: deep}\n  tiers: {claude: {deep: opus}}\n",
			"models:\n  claude:\n    coder: haiku\n", "gabo-worker-coder", "claude",
			TierResolution{Model: "opus", Tier: "deep", Key: "models.tiers.claude.deep"}},
		{"explicit session wins", repo + "  agents: {gabo-worker-coder: session}\n", "", "gabo-worker-coder", "claude",
			TierResolution{Model: TierSession, Tier: TierSession}},
		{"unmapped tier wins", repo + "  agents: {gabo-worker-coder: fast}\n", "", "gabo-worker-coder", "claude",
			TierResolution{Model: TierSession, Tier: "fast", Warning: "tier fast unmapped on claude"}},
		{"null agent names nothing", repo + "  agents: {gabo-worker-coder: null}\n", "", "gabo-worker-coder", "claude",
			TierResolution{Model: "haiku", Key: "models.claude.coder"}},
		{"opencode provider and effort are joined",
			"models:\n  opencode:\n    coder: big\nprovider:\n  opencode:\n    coder: p\n", "effort:\n  opencode:\n    coder: high\n",
			"gabo-worker-coder", "opencode",
			TierResolution{Model: "p/big#high", Key: "models.opencode.coder"}},
		{"opencode model without provider", "models:\n  opencode:\n    coder: big\n", "", "gabo-worker-coder", "opencode",
			TierResolution{Model: TierSession, Warning: "models.opencode.coder: big has no provider"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			res := resolveWith(t, with(tc.project), "", tc.local)
			if got := res.ResolveAgent(tc.id, tc.engine); got != tc.want {
				t.Errorf("ResolveAgent(%s, %s) = %+v, want %+v", tc.id, tc.engine, got, tc.want)
			}
		})
	}
}

// Intent 0047 S8: the team resolution, the only one a file may carry, never
// reads a user layer, for the tier keys and for the deprecated form.
func TestResolveTeamAgentIgnoresTheUserLayers(t *testing.T) {
	t.Parallel()
	const user = "models:\n  agents: {gabo-pm: deep}\n  tiers: {pi: {fast: mine, deep: mine}}\n  pi: {coder: mine}\n"
	res := resolveWith(t, with("models:\n  agents: {gabo-pm: fast}\n  tiers: {pi: {fast: team}}\n  pi: {coder: old}\n"), user, user)
	for id, want := range map[string]TierResolution{
		"gabo-pm":           {Model: "team", Tier: "fast", Key: "models.tiers.pi.fast"},
		"gabo-worker-coder": {Model: "old", Key: "models.pi.coder"},
		"gabo-frontend":     {Model: TierSession, Tier: TierSession},
	} {
		if got := res.ResolveTeamAgent(id, "pi"); got != want {
			t.Errorf("ResolveTeamAgent(%s) = %+v, want %+v", id, got, want)
		}
	}
	if got := res.ResolveAgent("gabo-pm", "pi").Model; got != "mine" {
		t.Errorf("ResolveAgent(gabo-pm) = %q, want the user value", got)
	}
	// With no team models key the user layer still does not leak in.
	res = resolveWith(t, with(""), "", user)
	if got := res.ResolveTeamAgent("gabo-pm", "pi"); got.Model != TierSession {
		t.Errorf("ResolveTeamAgent without team models = %+v, want session", got)
	}
}

// S19: the warning is printed once, however many keys and layers use the form,
// and only for a set models value.
func TestDeprecatedRoleModelsWarnOnce(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		project, local string
		want           int
	}{
		"two engines and two layers": {"models:\n  claude: {coder: haiku, pm: sonnet}\n  codex: {default: m}\n", "models:\n  claude: {coder: opus}\n", 1},
		"local layer only":           {"", "models:\n  pi: {coder: m}\n", 1},
		"null value":                 {"models:\n  claude: {coder: null}\n", "", 0},
		"tier keys only":             {"models:\n  agents: {gabo-pm: fast}\n  tiers: {claude: {fast: haiku}}\n", "", 0},
		"effort only":                {"effort:\n  claude: {coder: high}\n", "", 0},
		"ignored team-locked role":   {"", "models:\n  claude: {reviewer: m}\n", 0},
	} {
		if res := resolveWith(t, with(tc.project), "", tc.local); countWarning(res, roleModelsWarning) != tc.want {
			t.Errorf("%s: warnings = %q, want %d of %q", name, res.Warnings, tc.want, roleModelsWarning)
		}
	}
	res, err := LoadFile(files{"/c/gabo.yaml": with("models:\n  claude: {coder: haiku}\n")}, "/c/gabo.yaml")
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}
	if !slices.Equal(res.Warnings, []string{roleModelsWarning}) {
		t.Errorf("--config warnings = %q, want [%q]", res.Warnings, roleModelsWarning)
	}
}
