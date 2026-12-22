package config

import (
	"fmt"
	"slices"
	"sort"
)

// Role resolver (intent 0035 S3, S14, D1). For one (engine, role) the three
// role maps resolve independently by the 0034 precedence: layers from the
// highest (project-local file) to the lowest (project file), and inside each
// layer <engine>.<role>, then <engine>.default, then the deprecated 0034
// scalar <role> when the role's configured engine is that engine, so the
// engine form wins when both are set in one layer. The first set value wins; a
// value that is unset (null, empty) never overrides; nothing set is unset.
// Layer order is tried before key form (plan T6): the engine form wins over the
// scalar only inside one layer, and a scalar in a higher layer still beats an
// engine form in a lower one.

// RoleKind names a role map the resolver reads.
type RoleKind string

// The three role maps.
const (
	KindModels   RoleKind = "models"
	KindEffort   RoleKind = "effort"
	KindProvider RoleKind = "provider"
)

// roleKinds lists the maps in a stable order.
var roleKinds = []RoleKind{KindModels, KindEffort, KindProvider}

// RoleValue is the effective value of one (engine, role) and where it came
// from: the layer (SourceLocal, SourceUser, SourceProject, or SourceDefault
// when unset) and the dotted key that set it.
type RoleValue struct {
	Value  string
	Source string
	Key    string
}

// scalarRoles are the roles of the 0034 scalar form.
var scalarRoles = []string{"assistant", "coder", "reviewer"}

// ResolveRole returns the effective value of kind for (engine, role). Layers
// are the ones the Resolution was loaded from, after the class, personal and
// limit rules, so an ignored value never wins. An unknown kind, engine or role
// resolves to an unset value.
func (r Resolution) ResolveRole(kind RoleKind, engine, role string) RoleValue {
	return r.resolveRole(kind, engine, role, false)
}

// resolveRole is ResolveRole; teamOnly reads the team layers alone (the
// project file, or the one --config file), the only ones a committed agent
// file may carry (intent 0035 D3).
func (r Resolution) resolveRole(kind RoleKind, engine, role string, teamOnly bool) RoleValue {
	unset := RoleValue{Source: SourceDefault}
	if !slices.Contains(roleKinds, kind) || !slices.Contains(ModelEngines, engine) || !slices.Contains(ModelRoles, role) {
		return unset
	}
	scalar := slices.Contains(scalarRoles, role) && r.roleEngine(role) == engine
	order := mergeOrder(r.Layers)
	for i := len(order) - 1; i >= 0; i-- {
		l := r.Layers[order[i]]
		if !l.Found || order[i] >= len(r.docs) {
			continue
		}
		if teamOnly && l.Name != LayerProject && l.Name != LayerFlag {
			continue
		}
		keys := []string{string(kind) + "." + engine + "." + role, string(kind) + "." + engine + ".default"}
		if scalar {
			keys = append(keys, string(kind)+"."+role)
		}
		for _, key := range keys {
			if v, ok := lookup(r.docs[order[i]], key); ok && !isUnset(v) {
				return RoleValue{Value: formatValue(v), Source: l.Name, Key: key}
			}
		}
	}
	return unset
}

// roleEngine returns the engine configured for a role of the scalar form
// (runtimes.<role>), or "" when it is not one engine: session, or a list.
func (r Resolution) roleEngine(role string) string {
	var rt Runtime
	switch role {
	case "coder":
		rt = r.Config.Runtimes.Coder
	case "reviewer":
		rt = r.Config.Runtimes.Reviewer
	case "assistant":
		rt = r.Config.Runtimes.Assistant.Single()
	}
	if rt == RuntimeSession {
		return ""
	}
	return string(rt)
}

// scalarWarnings returns one warning per set 0034 scalar key of a layer's
// document, sorted by key, naming what replaces it: the engine form (S14), or
// the tier keys for models.
func scalarWarnings(r Resolution, doc map[string]any, file string) []string {
	var out []string
	for _, kind := range roleKinds {
		for _, role := range scalarRoles {
			key := string(kind) + "." + role
			if v, ok := lookup(doc, key); !ok || isUnset(v) {
				continue
			}
			engine := r.roleEngine(role)
			if engine == "" {
				engine = "<engine>"
			}
			use := string(kind) + "." + engine + "." + role
			if kind == KindModels {
				// models.<engine>.<role> is deprecated too (intent 0047 S19).
				use = "models.agents and models.tiers"
			}
			out = append(out, fmt.Sprintf("%s: key %q is deprecated: use %s", file, key, use))
		}
	}
	sort.Strings(out)
	return out
}
