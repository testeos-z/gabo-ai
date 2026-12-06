package config

import (
	"fmt"
	"sort"
)

// Class-aware precedence (intent 0034 S2, S3, S5, D2). The project layer is
// the base. Class A keys come from it alone, and a value in a user layer is
// dropped with a warning. Class B and C keys resolve one key at a time through
// the global user file, then the project-local file; class B falls back to the
// project, class C never reads it (dropPersonalKeys). A value is unset when it
// is null, empty or an empty collection, and an unset value does not override.

// mergeOrder returns the indexes of layers in merge order, lowest first: the
// project layer, then the global user file, then the project-local file; any
// other layer keeps its place after them.
func mergeOrder(layers []Layer) []int {
	rank := func(name string) int {
		switch name {
		case LayerProject:
			return 0
		case LayerUser:
			return 1
		case LayerLocal:
			return 2
		}
		return 3
	}
	idx := make([]int, len(layers))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return rank(layers[idx[a]].Name) < rank(layers[idx[b]].Name) })
	return idx
}

// dropTeamLockedKeys removes every class A key from a user layer and returns
// one warning per set value, sorted by key. The version key is class A but
// each file carries its own, so it is dropped without a warning; an unset
// value is dropped silently.
func dropTeamLockedKeys(doc map[string]any, file string) []string {
	var locked []string
	takeClassA(doc, "", &locked)
	sort.Strings(locked)
	warnings := make([]string, 0, len(locked))
	for _, k := range locked {
		warnings = append(warnings, fmt.Sprintf(
			"%s: key %q is team-locked and ignored in a user layer; set it in gabo.yaml", file, k))
	}
	return warnings
}

// takeClassA deletes the class A entries of doc, collecting the leaf paths
// of their set values (never version), and any mapping it empties.
func takeClassA(doc map[string]any, prefix string, locked *[]string) {
	for k, v := range doc {
		p := prefix + k
		if class, ok := ClassOf(p); ok {
			if class == ClassTeamLocked {
				if p != "version" {
					collectLeaves(v, p, locked)
				}
				delete(doc, k)
			}
			continue
		}
		if m, ok := v.(map[string]any); ok {
			takeClassA(m, p+".", locked)
			if len(m) == 0 {
				delete(doc, k)
			}
		}
	}
}

// collectLeaves lists the leaf paths below v that hold a set value.
func collectLeaves(v any, path string, out *[]string) {
	if m, ok := v.(map[string]any); ok {
		for k, c := range m {
			collectLeaves(c, path+"."+k, out)
		}
		return
	}
	if !isUnset(v) {
		*out = append(*out, path)
	}
}

// isUnset reports a value that is null, empty or an empty collection.
func isUnset(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return x == ""
	case []any:
		return len(x) == 0
	case map[string]any:
		return len(x) == 0
	}
	return false
}

// pruneUnset removes unset values from doc, depth first, so an unset key in
// a user layer never overrides a lower layer.
func pruneUnset(doc map[string]any) {
	for k, v := range doc {
		if m, ok := v.(map[string]any); ok {
			pruneUnset(m)
		}
		if isUnset(doc[k]) {
			delete(doc, k)
		}
	}
}
