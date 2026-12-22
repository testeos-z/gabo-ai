package config

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Model tiers (intent 0047 S5, D4). models.tiers.<engine>.<tier> maps a
// logical tier to the model an engine reads (free text), and
// models.agents.<id> picks the tier of one agents.yaml agent. session is the
// default of every agent and is never mapped: it means "inherit the main
// session's model". A tier with no mapping on an engine resolves to session
// there, with a warning. Both keys are class B (plan 0047 resolved decision 4).

// TierSession is the default tier: the agent inherits the main session's model.
const TierSession = "session"

// ModelTiers are the tiers models.tiers may map, in order.
var ModelTiers = []string{"fast", "standard", "deep"}

// tierChoice and agentTierChoice name the accepted values in error messages.
var (
	tierChoice      = "fast, standard or deep"
	agentTierChoice = "fast, standard, deep or session"
)

// ModelValues is the models block: the engine-keyed role form of intent 0035
// (with the 0034 scalar form inside it) plus the tier keys of intent 0047.
type ModelValues struct {
	EngineRoleValues `yaml:",inline"`
	// Tiers maps <engine> to <tier> to a model name; a null value is unmapped.
	Tiers map[string]map[string]string `yaml:"tiers,omitempty"`
	// Agents maps an agents.yaml id to a tier or session; a null value is
	// session.
	Agents map[string]string `yaml:"agents,omitempty"`
}

// TierResolution is the model of one agent on one engine.
type TierResolution struct {
	// Model is the mapped model name, or TierSession.
	Model string
	// Tier is the agent's tier, TierSession when unset and "" when a
	// deprecated models.<engine>.<role> value applies (intent 0047 S19).
	Tier string
	// Key is models.tiers.<engine>.<tier> when a mapping gave Model, the
	// deprecated key when that did, else "".
	Key string
	// Warning is set when the agent's tier has no mapping on the engine:
	// "tier <tier> unmapped on <engine>", or when a deprecated OpenCode model
	// has no provider. Callers print it as "! <warning>".
	Warning string
}

// ResolveAgent returns the model of agent id on engine from the tier keys
// alone: the agent's tier (session when unset), then that tier's mapping on the
// engine; an unmapped tier resolves to session with a warning.
// Resolution.ResolveAgent also reads the deprecated role keys.
//
// An alias of agentAliases follows the tier of its target while
// models.agents does not name the alias itself: an unset or null entry
// names nothing, an explicit tier or session does.
func (m ModelValues) ResolveAgent(id, engine string) TierResolution {
	if m.Agents[id] == "" {
		if target, ok := agentAliases[id]; ok {
			id = target
		}
	}
	return m.ResolveTier(m.Agents[id], engine)
}

// ResolveTier returns the model a tier maps to on engine; "" is session.
func (m ModelValues) ResolveTier(tier, engine string) TierResolution {
	if tier == "" || tier == TierSession {
		return TierResolution{Model: TierSession, Tier: TierSession}
	}
	if model := m.Tiers[engine][tier]; model != "" {
		return TierResolution{Model: model, Tier: tier, Key: "models.tiers." + engine + "." + tier}
	}
	return TierResolution{Model: TierSession, Tier: tier, Warning: fmt.Sprintf("tier %s unmapped on %s", tier, engine)}
}

// AgentErrors returns one error per models.agents id that is not in ids (the
// agents.yaml ids, main session included), sorted by key. Parse cannot run
// this check: agents.yaml is catalog data, not config.
func (m ModelValues) AgentErrors(ids []string) []error {
	var keys []string
	for id := range m.Agents {
		if !slices.Contains(ids, id) {
			keys = append(keys, "models.agents."+id)
		}
	}
	sort.Strings(keys)
	errs := make([]error, 0, len(keys))
	for _, k := range keys {
		errs = append(errs, fmt.Errorf("%s: unknown agent; name an id of agents.yaml", k))
	}
	return errs
}

// validateTierKeys checks the tier keys: known engines and tiers, no mapped
// session, no credential-looking model, and a tier or session per agent. The
// schema carries the same rules (TestSchemaAndGoValidationAgree).
func (m ModelValues) validateTierKeys() []error {
	var errs []error
	fail := func(key, format string, args ...any) {
		errs = append(errs, fmt.Errorf("%s: %s", key, fmt.Sprintf(format, args...)))
	}
	for _, e := range sortedKeys(m.Tiers) {
		key := "models.tiers." + e
		if !slices.Contains(ModelEngines, e) {
			fail(key, "unknown engine; want one of %s", strings.Join(ModelEngines, ", "))
			continue
		}
		for _, t := range sortedKeys(m.Tiers[e]) {
			tkey := key + "." + t
			switch {
			case t == TierSession:
				fail(tkey, "session is never mapped: it inherits the main session's model; map %s", tierChoice)
			case !slices.Contains(ModelTiers, t):
				fail(tkey, "unknown tier; want %s", tierChoice)
			case credentialValue.MatchString(m.Tiers[e][t]):
				fail(tkey, "value looks like a credential; set a name, never a secret (R21)")
			}
		}
	}
	for _, id := range sortedKeys(m.Agents) {
		if v := m.Agents[id]; v != "" && v != TierSession && !slices.Contains(ModelTiers, v) {
			fail("models.agents."+id, "unknown tier %q; want %s", v, agentTierChoice)
		}
	}
	return errs
}
