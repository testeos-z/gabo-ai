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

// applyLimits enforces the limits on one user layer's document and returns
// one warning per ignored or clamped value, sorted by key.
func applyLimits(doc map[string]any, l Limits, file string) []string {
	var warnings []string
	warn := func(key, value, limit string) {
		warnings = append(warnings, fmt.Sprintf(
			"%s: key %q value %s is beyond the team limit %s and is ignored; the next layer applies", file, key, value, limit))
	}
	if len(l.AllowedEngines) > 0 {
		limit := "limits.allowed_engines [" + strings.Join(l.AllowedEngines, ", ") + "]"
		rt, _ := doc["runtimes"].(map[string]any)
		if v, ok := rt["coder"].(string); ok && v != string(RuntimeSession) && !contains(l.AllowedEngines, v) {
			warn("runtimes.coder", v, limit)
			delete(rt, "coder")
		}
		switch v := rt["assistant"].(type) {
		case string:
			if v != string(RuntimeSession) && !contains(l.AllowedEngines, v) {
				warn("runtimes.assistant", v, limit)
				delete(rt, "assistant")
			}
		case []any:
			kept := make([]any, 0, len(v))
			for _, e := range v {
				if s, ok := e.(string); ok && s != string(RuntimeSession) && !contains(l.AllowedEngines, s) {
					warn("runtimes.assistant", s, limit)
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
				warn("provider."+role, v, limit)
				delete(pv, role)
			}
		}
	}
	if m := l.MaxParallelism; m != nil {
		if n, ok := doc["parallelism"].(int); ok && n > *m {
			warnings = append(warnings, fmt.Sprintf(
				"%s: key %q value %d is beyond the team limit limits.max_parallelism %d and is clamped to %d",
				file, "parallelism", n, *m, *m))
			doc["parallelism"] = *m
		}
	}
	sort.Strings(warnings)
	return warnings
}

func contains(list []string, s string) bool {
	for _, e := range list {
		if e == s {
			return true
		}
	}
	return false
}
