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
	for _, h := range enforceLimits(cp, limits) {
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

func contains(list []string, s string) bool {
	for _, e := range list {
		if e == s {
			return true
		}
	}
	return false
}
