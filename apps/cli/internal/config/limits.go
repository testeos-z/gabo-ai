package config

import (
	"fmt"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Team limits (intent 0034 S7, D4, D7). The limits are the project's (class
// A). A value in a user layer beyond a limit is ignored with a warning, so the
// next layer that complies applies; parallelism above max_parallelism is
// clamped to it. The project file's own values are never changed here: gabo
// check reports those as errors (S8).

// projectLimits reads the limits block of the project layer's document.
func projectLimits(doc map[string]any) Limits {
	var l Limits
	raw, ok := doc["limits"]
	if !ok || raw == nil {
		return l
	}
	if b, err := yaml.Marshal(raw); err == nil {
		_ = yaml.Unmarshal(b, &l)
	}
	return l
}

// limitHit is one value beyond a team limit. Clamp is set for a value that is
// reduced to the limit instead of dropped.
type limitHit struct {
	Key, Value, Limit string
	Clamp             *int
}

// applyLimits enforces the limits on one user layer's document and returns
// one warning per ignored or clamped value, sorted by key.
func applyLimits(doc map[string]any, l Limits, file string) []string {
	var warnings []string
	for _, h := range enforceLimits(doc, l) {
		if h.Clamp != nil {
			warnings = append(warnings, fmt.Sprintf(
				"%s: key %q value %s is beyond the team limit %s and is clamped to %d", file, h.Key, h.Value, h.Limit, *h.Clamp))
			continue
		}
		warnings = append(warnings, fmt.Sprintf(
			"%s: key %q value %s is beyond the team limit %s and is ignored; the next layer applies", file, h.Key, h.Value, h.Limit))
	}
	sort.Strings(warnings)
	return warnings
}

// ProjectLimitErrors returns one error line per class B default of the project
// file's own document that is beyond the project's limits (intent 0034 S8,
// D4): the team file is shared code, so unlike a user layer it is an error,
// never a warning. doc is not modified. Lines are sorted by key.
func ProjectLimitErrors(file string, doc map[string]any) []string {
	limits := projectLimits(doc)
	b, err := yaml.Marshal(doc)
	if err != nil {
		return nil
	}
	var cp map[string]any
	if err := yaml.Unmarshal(b, &cp); err != nil {
		return nil
	}
	var out []string
	hits := enforceLimits(cp, limits)
	hits = append(hits, modelLimitHits(cp, limits, docScalarRoleEngines(cp))...)
	for _, h := range hits {
		out = append(out, fmt.Sprintf("%s: %s: value %s is beyond %s", file, h.Key, h.Value, h.Limit))
	}
	sort.Strings(out)
	return out
}

// enforceLimits removes or clamps, in doc, every value beyond a limit and
// returns what it found.
func enforceLimits(doc map[string]any, l Limits) []limitHit {
	var hits []limitHit
	if len(l.AllowedEngines) > 0 {
		limit := "limits.allowed_engines [" + strings.Join(l.AllowedEngines, ", ") + "]"
		rt, _ := doc["runtimes"].(map[string]any)
		if v, ok := rt["coder"].(string); ok && v != string(RuntimeSession) && !contains(l.AllowedEngines, v) {
			hits = append(hits, limitHit{Key: "runtimes.coder", Value: v, Limit: limit})
			delete(rt, "coder")
		}
		switch v := rt["assistant"].(type) {
		case string:
			if v != string(RuntimeSession) && !contains(l.AllowedEngines, v) {
				hits = append(hits, limitHit{Key: "runtimes.assistant", Value: v, Limit: limit})
				delete(rt, "assistant")
			}
		case []any:
			kept := make([]any, 0, len(v))
			for _, e := range v {
				if s, ok := e.(string); ok && s != string(RuntimeSession) && !contains(l.AllowedEngines, s) {
					hits = append(hits, limitHit{Key: "runtimes.assistant", Value: s, Limit: limit})
					continue
				}
				kept = append(kept, e)
			}
			if len(kept) != len(v) {
				if len(kept) == 0 {
					delete(rt, "assistant")
				} else {
					rt["assistant"] = kept
				}
			}
		}
	}
	if len(l.AllowedProviders) > 0 {
		limit := "limits.allowed_providers [" + strings.Join(l.AllowedProviders, ", ") + "]"
		pv, _ := doc["provider"].(map[string]any)
		for _, role := range []string{"assistant", "coder"} {
			if v, ok := pv[role].(string); ok && !contains(l.AllowedProviders, v) {
				hits = append(hits, limitHit{Key: "provider." + role, Value: v, Limit: limit})
				delete(pv, role)
			}
		}
	}
	if m := l.MaxParallelism; m != nil {
		if n, ok := doc["parallelism"].(int); ok && n > *m {
			hits = append(hits, limitHit{Key: "parallelism", Value: fmt.Sprint(n),
				Limit: fmt.Sprintf("limits.max_parallelism %d", *m), Clamp: m})
			doc["parallelism"] = *m
		}
	}
	return hits
}

// scalarRoleEngines returns, per role of the 0034 scalar form, the single
// engine its merged runtimes names; a role on session, a list or nothing is
// absent. The layers are merged as LoadLayers merges them.
func scalarRoleEngines(layers []Layer, docs []map[string]any) map[string]string {
	var merged map[string]any
	for _, i := range mergeOrder(layers) {
		if layers[i].Found {
			merged = Merge(merged, docs[i])
		}
	}
	return docScalarRoleEngines(merged)
}

// docScalarRoleEngines is scalarRoleEngines for one merged document.
func docScalarRoleEngines(merged map[string]any) map[string]string {
	out := map[string]string{}
	raw, ok := merged["runtimes"]
	if !ok || raw == nil {
		return out
	}
	var rt Runtimes
	if b, err := yaml.Marshal(raw); err != nil || yaml.Unmarshal(b, &rt) != nil {
		return out
	}
	for role, r := range map[string]Runtime{"coder": rt.Coder, "reviewer": rt.Reviewer, "assistant": rt.Assistant.Single()} {
		if r != "" && r != RuntimeSession {
			out[role] = string(r)
		}
	}
	return out
}

// applyModelLimits enforces limits.allowed_models (intent 0035 S7, D6) on one
// user layer's document: a models.<engine>.<role> value outside the engine's
// list, a 0034 scalar models.<role> whose role runs on that engine, and a
// models.tiers.<engine>.<tier> value (intent 0047) outside the list, is
// removed (each one) so the next compliant layer applies. It returns one warning per
// removed value, sorted by key. An engine without a list is not restricted.
func applyModelLimits(doc map[string]any, l Limits, roleEngines map[string]string, file string) []string {
	var warnings []string
	for _, h := range modelLimitHits(doc, l, roleEngines) {
		warnings = append(warnings, fmt.Sprintf(
			"%s: key %q value %s is beyond the team limit %s and is ignored; the next layer applies", file, h.Key, h.Value, h.Limit))
	}
	sort.Strings(warnings)
	return warnings
}

// modelLimitHits removes, in doc, every model beyond limits.allowed_models and
// returns what it found. gabo check reports the project layer's hits as errors
// (intent 0035 S8).
func modelLimitHits(doc map[string]any, l Limits, roleEngines map[string]string) []limitHit {
	models, _ := doc["models"].(map[string]any)
	if models == nil {
		return nil
	}
	var hits []limitHit
	ignore := func(m map[string]any, field, key, value, limit string) {
		delete(m, field)
		hits = append(hits, limitHit{Key: key, Value: value, Limit: limit})
	}
	for _, engine := range ModelEngines {
		allowed := l.AllowedModels.For(engine)
		if len(allowed) == 0 {
			continue
		}
		limit := "limits.allowed_models." + engine + " [" + strings.Join(allowed, ", ") + "]"
		if em, ok := models[engine].(map[string]any); ok {
			for _, role := range ModelRoles {
				if v, ok := em[role].(string); ok && v != "" && !contains(allowed, v) {
					ignore(em, role, "models."+engine+"."+role, v, limit)
				}
			}
			if len(em) == 0 {
				delete(models, engine)
			}
		}
		for _, role := range scalarRoles {
			if v, ok := models[role].(string); ok && v != "" && roleEngines[role] == engine && !contains(allowed, v) {
				ignore(models, role, "models."+role, v, limit)
			}
		}
		// The tier models of intent 0047 S5 are models of the engine too.
		tiers, _ := models["tiers"].(map[string]any)
		if et, ok := tiers[engine].(map[string]any); ok {
			for _, tier := range ModelTiers {
				if v, ok := et[tier].(string); ok && v != "" && !contains(allowed, v) {
					ignore(et, tier, "models.tiers."+engine+"."+tier, v, limit)
				}
			}
			if len(et) == 0 {
				delete(tiers, engine)
			}
		}
		if tiers != nil && len(tiers) == 0 {
			delete(models, "tiers")
		}
	}
	return hits
}

func contains(list []string, s string) bool {
	for _, e := range list {
		if e == s {
			return true
		}
	}
	return false
}
