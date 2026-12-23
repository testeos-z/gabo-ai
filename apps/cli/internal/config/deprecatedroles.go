package config

import (
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// Deprecated role models and the Claude alias rule (intent 0047 S8, S19, D13).
// models.<engine>.<role> (intent 0035) keeps working for one minor release as
// the explicit model of the role's agents on that engine; models.agents and
// models.tiers replace it.

// roleModelsDeprecated is the S19 warning. It names the form, not a key, so it
// is given once however many keys and layers use it.
const roleModelsDeprecated = "models.<engine>.<role> is deprecated; use models.agents and models.tiers"

// ClaudeTierAliases are the values models.tiers.claude.<tier> may have: a
// Claude launch takes an alias, never a full model ID (D13).
var ClaudeTierAliases = []string{"haiku", "sonnet", "opus", "inherit"}

// ResolveAgent returns the model of agent id on engine from every layer:
// models.agents when it names the agent, in any layer, else the deprecated
// role value with its 0035 fallbacks (ResolveRole), else session. A deprecated
// value has no Tier; Key names the key that set it.
func (r Resolution) ResolveAgent(id, engine string) TierResolution {
	return r.resolveAgent(r.Config.Models, id, engine, false)
}

// ResolveTeamAgent is ResolveAgent from the team layer alone (gabo.yaml, or
// the one --config file): the only model a rendered file may carry (intent
// 0047 S8), never a user-layer value.
func (r Resolution) ResolveTeamAgent(id, engine string) TierResolution {
	return r.resolveAgent(r.teamModels(), id, engine, true)
}

// teamModels decodes the models block of the team layer's document.
func (r Resolution) teamModels() ModelValues {
	var m ModelValues
	for i, l := range r.Layers {
		if !l.Found || i >= len(r.docs) || (l.Name != LayerProject && l.Name != LayerFlag) {
			continue
		}
		if b, err := yaml.Marshal(r.docs[i]["models"]); err == nil {
			// The layer already passed its schema, so this cannot fail.
			_ = yaml.Unmarshal(b, &m)
		}
	}
	return m
}

func (r Resolution) resolveAgent(m ModelValues, id, engine string, teamOnly bool) TierResolution {
	role, isAgent := agentRole(id)
	if m.Agents[id] != "" || !isAgent {
		return m.ResolveAgent(id, engine)
	}
	if target, ok := agentAliases[id]; ok && m.Agents[target] != "" {
		// The alias follows its target's tier model (intent 0047 T12): a
		// deprecated role value does not outrank the target's own tier,
		// exactly as on the target itself.
		return m.ResolveAgent(id, engine)
	}
	v := r.resolveRole(KindModels, engine, role, teamOnly)
	if v.Value == "" {
		return m.ResolveAgent(id, engine)
	}
	if engine == "opencode" {
		model, ok := r.opencodeModel(role, v.Value, teamOnly)
		if !ok {
			return TierResolution{Model: TierSession, Warning: fmt.Sprintf("%s: %s has no provider", v.Key, v.Value)}
		}
		return TierResolution{Model: model, Key: v.Key}
	}
	return TierResolution{Model: v.Value, Key: v.Key}
}

// roleModelWarnings returns the S19 warning when any layer sets a
// models.<engine>.<role> value, default included.
func roleModelWarnings(docs []map[string]any) []string {
	for _, doc := range docs {
		for _, engine := range ModelEngines {
			for _, role := range ModelRoles {
				if v, ok := lookup(doc, "models."+engine+"."+role); ok && !isUnset(v) {
					return []string{roleModelsDeprecated}
				}
			}
		}
	}
	return nil
}

// ClaudeTierErrors returns one error per models.tiers.claude.<tier> that some
// layer sets to anything but an alias, in tier order. Every layer is read, so
// a bad team value is found even when a user layer overrides it.
func (r Resolution) ClaudeTierErrors() []error {
	var errs []error
	for _, tier := range ModelTiers {
		key := "models.tiers.claude." + tier
		if slices.ContainsFunc(r.docs, func(doc map[string]any) bool {
			v, ok := lookup(doc, key)
			return ok && !isUnset(v) && !slices.Contains(ClaudeTierAliases, formatValue(v))
		}) {
			errs = append(errs, fmt.Errorf("%s: Claude launches take aliases only (%s)", key, strings.Join(ClaudeTierAliases, ", ")))
		}
	}
	return errs
}
