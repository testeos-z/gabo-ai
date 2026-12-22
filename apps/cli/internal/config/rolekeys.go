package config

import (
	"fmt"
	"regexp"
	"strings"
)

// ModelEngines are the engines the models, effort and provider maps and
// limits.allowed_models are keyed by (intent 0035 S1, D1).
var ModelEngines = []string{"claude", "codex", "opencode", "pi"}

// ModelRoles are the roles of an engine's models, effort and provider map:
// every agent of agents.yaml, the reviewer (a script skill, intent 0035 D9)
// and the pseudo-role default, the fallback of the others (S3).
var ModelRoles = []string{"assistant", "coder", "pm", "dev-lead", "db-master", "frontend", "plan-reviewer", "reviewer", "default"}

// teamLockedRoles are the roles of class A: independent checks stay identical
// for the whole team (intent 0035 D2, S2). The other roles are class B.
var teamLockedRoles = []string{"plan-reviewer", "reviewer"}

// RoleValues is the scalar per-role form of intent 0034 (D5, D6): one value per
// role, kept as deprecated shorthand for the role's configured engine (intent
// 0035 S14). An empty value is unset.
type RoleValues struct {
	Assistant string `yaml:"assistant,omitempty"`
	Coder     string `yaml:"coder,omitempty"`
	Reviewer  string `yaml:"reviewer,omitempty"`
}

// EngineRoles holds one value per role of one engine (intent 0035 S1). A value
// is free text the engine reads; an empty value is unset.
type EngineRoles struct {
	Assistant    string `yaml:"assistant,omitempty"`
	Coder        string `yaml:"coder,omitempty"`
	PM           string `yaml:"pm,omitempty"`
	DevLead      string `yaml:"dev-lead,omitempty"`
	DBMaster     string `yaml:"db-master,omitempty"`
	Frontend     string `yaml:"frontend,omitempty"`
	PlanReviewer string `yaml:"plan-reviewer,omitempty"`
	Reviewer     string `yaml:"reviewer,omitempty"`
	Default      string `yaml:"default,omitempty"`
}

// Role returns the value of a role in ModelRoles, or "" for an unset value or
// an unknown role.
func (r EngineRoles) Role(role string) string {
	switch role {
	case "assistant":
		return r.Assistant
	case "coder":
		return r.Coder
	case "pm":
		return r.PM
	case "dev-lead":
		return r.DevLead
	case "db-master":
		return r.DBMaster
	case "frontend":
		return r.Frontend
	case "plan-reviewer":
		return r.PlanReviewer
	case "reviewer":
		return r.Reviewer
	case "default":
		return r.Default
	}
	return ""
}

// EngineRoleValues is the shape of models, effort and provider (intent 0035
// S1, D1): a map <engine>.<role>. The embedded RoleValues is the deprecated
// 0034 scalar form models.<role>; the engine form wins over it (S14).
type EngineRoleValues struct {
	Claude     EngineRoles `yaml:"claude,omitempty"`
	Codex      EngineRoles `yaml:"codex,omitempty"`
	OpenCode   EngineRoles `yaml:"opencode,omitempty"`
	Pi         EngineRoles `yaml:"pi,omitempty"`
	RoleValues `yaml:",inline"`
}

// Engine returns the roles of one engine of ModelEngines; an unknown engine
// has none.
func (v EngineRoleValues) Engine(engine string) EngineRoles {
	switch engine {
	case "claude":
		return v.Claude
	case "codex":
		return v.Codex
	case "opencode":
		return v.OpenCode
	case "pi":
		return v.Pi
	}
	return EngineRoles{}
}

// AllowedModels lists, per engine, the exact model names a user layer may
// choose (intent 0035 S7, D6). An empty list means no restriction.
type AllowedModels struct {
	Claude   []string `yaml:"claude,omitempty"`
	Codex    []string `yaml:"codex,omitempty"`
	OpenCode []string `yaml:"opencode,omitempty"`
	Pi       []string `yaml:"pi,omitempty"`
}

// For returns the list of one engine of ModelEngines.
func (a AllowedModels) For(engine string) []string {
	switch engine {
	case "claude":
		return a.Claude
	case "codex":
		return a.Codex
	case "opencode":
		return a.OpenCode
	case "pi":
		return a.Pi
	}
	return nil
}

// Limits are the team limits of intent 0034 S7 (class A) and intent 0035 S7. A
// zero or empty value is unset: no restriction.
type Limits struct {
	AllowedEngines   []string      `yaml:"allowed_engines,omitempty"`
	AllowedProviders []string      `yaml:"allowed_providers,omitempty"`
	AllowedModels    AllowedModels `yaml:"allowed_models,omitempty"`
	MaxParallelism   *int          `yaml:"max_parallelism,omitempty"`
}

// credentialValue matches the values that look like a credential (R21): the
// well-known token prefixes. The schemas carry the same expression.
var credentialValue = regexp.MustCompile(`^(sk-|ghp_|gho_|ghu_|ghs_|ghr_|github_pat_|xox[abprs]-|AKIA|AIza|Bearer )`)

// validateRoleKeys checks the limits block and refuses a credential-looking
// value in models, effort and provider; the values are otherwise free text the
// engine reads, so only their shape (a string) is fixed, by the decoder.
func (c Config) validateRoleKeys() []error {
	var errs []error
	fail := func(field, format string, args ...any) {
		errs = append(errs, fmt.Errorf("%s: %s", field, fmt.Sprintf(format, args...)))
	}
	for _, kv := range []struct {
		key string
		v   EngineRoleValues
	}{{"models", c.Models.EngineRoleValues}, {"effort", c.Effort}, {"provider", c.Provider}} {
		check := func(key, value string) {
			if credentialValue.MatchString(value) {
				fail(key, "value looks like a credential; set a name, never a secret (R21)")
			}
		}
		check(kv.key+".assistant", kv.v.Assistant)
		check(kv.key+".coder", kv.v.Coder)
		check(kv.key+".reviewer", kv.v.Reviewer)
		for _, e := range ModelEngines {
			for _, r := range ModelRoles {
				check(kv.key+"."+e+"."+r, kv.v.Engine(e).Role(r))
			}
		}
	}
	for _, e := range ModelEngines {
		for _, m := range c.Limits.AllowedModels.For(e) {
			if strings.TrimSpace(m) == "" {
				fail("limits.allowed_models."+e, "entries must not be blank")
			}
		}
	}
	for _, e := range c.Limits.AllowedEngines {
		if e == string(RuntimeSession) || !engineNamePattern.MatchString(e) {
			fail("limits.allowed_engines", "entry %q must be %s", e, engineNameRule)
		}
	}
	for _, p := range c.Limits.AllowedProviders {
		if strings.TrimSpace(p) == "" {
			fail("limits.allowed_providers", "entries must not be blank")
		}
	}
	if m := c.Limits.MaxParallelism; m != nil && *m < 1 {
		fail("limits.max_parallelism", "must be at least 1, got %d", *m)
	}
	return errs
}
