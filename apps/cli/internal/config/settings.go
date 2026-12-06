package config

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Sources of an effective value (intent 0034 S11): the layer that set it, or
// SourceDefault when no layer did.
const (
	SourceLocal   = LayerLocal
	SourceUser    = LayerUser
	SourceProject = LayerProject
	SourceDefault = "default"
)

// Setting is the effective value of one class B or C key and the layer it
// came from. Value is empty when the key is unset in every layer.
type Setting struct {
	Key    string
	Value  string
	Source string
}

// effectiveSettings lists every class B key, then every class C key, in table
// order. docs are the layer documents after class, personal and limit rules,
// so a dropped or ignored value is never the source; the source is the
// highest layer that still sets the key.
func effectiveSettings(layers []Layer, docs []map[string]any) []Setting {
	order := mergeOrder(layers)
	keys := settingKeys()
	out := make([]Setting, 0, len(keys))
	for _, key := range keys {
		s := Setting{Key: key, Source: SourceDefault}
		for _, i := range order {
			if !layers[i].Found {
				continue
			}
			if v, ok := lookup(docs[i], key); ok && !isUnset(v) {
				s.Value, s.Source = formatValue(v), layers[i].Name
			}
		}
		out = append(out, s)
	}
	return out
}

// settingKeys lists the keys of effectiveSettings: class B, then class C, in
// table order. The engine-keyed role values are not listed here; they get their
// own rows (intent 0035 S11, a later task).
func settingKeys() []string {
	var out []string
	for _, k := range append(keysOfClass(ClassTeamDefault), keysOfClass(ClassPersonal)...) {
		if !isEngineRoleKey(k) {
			out = append(out, k)
		}
	}
	return out
}

// lookup reads a dotted key path from a decoded document.
func lookup(doc map[string]any, key string) (any, bool) {
	var cur any = doc
	for _, p := range strings.Split(key, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		if cur, ok = m[p]; !ok {
			return nil, false
		}
	}
	return cur, true
}

// formatValue renders a value on one line without a tab or newline: a list as
// its items joined by a comma, a slot as its adapter, any other mapping as
// JSON.
func formatValue(v any) string {
	switch x := v.(type) {
	case []any:
		items := make([]string, len(x))
		for i, e := range x {
			items[i] = formatValue(e)
		}
		return strings.Join(items, ",")
	case map[string]any:
		if a, ok := x["adapter"].(string); ok && len(x) == 1 {
			return a
		}
		b, _ := json.Marshal(x)
		return string(b)
	}
	return strings.NewReplacer("\t", " ", "\n", " ", "\r", " ").Replace(fmt.Sprint(v))
}
