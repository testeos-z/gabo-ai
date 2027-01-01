package config

import (
	"slices"
	"strings"
	"testing"
)

// schemaKeyPaths lists every key path the layer schema accepts: each
// property that has no nested properties of its own (a $ref, a map or a
// scalar), as a dotted path. Object keys that only group are not listed.
func schemaKeyPaths(t *testing.T) []string {
	t.Helper()
	project := readSchemaJSON(t, ProjectSchemaFile)
	user := readSchemaJSON(t, UserSchemaFile)
	var out []string
	var walk func(props map[string]any, prefix string)
	walk = func(props map[string]any, prefix string) {
		for name, v := range props {
			node, _ := v.(map[string]any)
			node = expandRef(project, node)
			sub, _ := node["properties"].(map[string]any)
			if len(sub) == 0 {
				out = append(out, prefix+name)
				continue
			}
			walk(sub, prefix+name+".")
		}
	}
	walk(schemaProps(project, "projectKeys"), "")
	walk(schemaProps(user, "personalKeys"), "")
	slices.Sort(out)
	return out
}

// expandedDefs are the definitions the key walks follow a $ref into: the
// per-engine role maps, whose keys are table entries of their own.
var expandedDefs = map[string]bool{"engineRoles": true}

// expandRef returns the definition a node refers to when it is one of
// expandedDefs, else the node itself.
func expandRef(project, node map[string]any) map[string]any {
	ref, _ := node["$ref"].(string)
	name, ok := strings.CutPrefix(ref, "#/$defs/")
	if !ok || !expandedDefs[name] {
		return node
	}
	defs, _ := project["$defs"].(map[string]any)
	def, _ := defs[name].(map[string]any)
	// Keep the annotations of the referring node over the definition's.
	merged := map[string]any{}
	for k, v := range def {
		merged[k] = v
	}
	for k, v := range node {
		if k != "$ref" {
			merged[k] = v
		}
	}
	return merged
}

func schemaProps(doc map[string]any, def string) map[string]any {
	defs, _ := doc["$defs"].(map[string]any)
	d, _ := defs[def].(map[string]any)
	p, _ := d["properties"].(map[string]any)
	return p
}

// schemaNodeAt returns the schema object of a dotted key path.
func schemaNodeAt(t *testing.T, path string) (map[string]any, bool) {
	t.Helper()
	props := map[string]any{}
	for k, v := range schemaProps(readSchemaJSON(t, ProjectSchemaFile), "projectKeys") {
		props[k] = v
	}
	for k, v := range schemaProps(readSchemaJSON(t, UserSchemaFile), "personalKeys") {
		props[k] = v
	}
	project := readSchemaJSON(t, ProjectSchemaFile)
	var node map[string]any
	for _, part := range strings.Split(path, ".") {
		next, ok := props[part].(map[string]any)
		if !ok {
			return nil, false
		}
		node = expandRef(project, next)
		props, _ = node["properties"].(map[string]any)
	}
	return node, true
}

// S1: every key the schema accepts resolves to exactly one class, so a key
// added to the schema without a table entry fails here.
func TestEverySchemaKeyHasOneClass(t *testing.T) {
	t.Parallel()
	paths := schemaKeyPaths(t)
	if len(paths) < 30 {
		t.Fatalf("found only %d schema keys %v, the walk is broken", len(paths), paths)
	}
	for _, p := range paths {
		if _, ok := ClassOf(p); !ok {
			t.Errorf("schema key %q has no class: add it to KeyClasses", p)
		}
	}
}

func TestKeyClassTableHasNoDuplicateKeys(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, e := range KeyClasses {
		if seen[e.Key] {
			t.Errorf("key %q appears twice in KeyClasses", e.Key)
		}
		seen[e.Key] = true
		if e.Class != ClassTeamLocked && e.Class != ClassTeamDefault && e.Class != ClassPersonal {
			t.Errorf("key %q has class %q, want A, B or C", e.Key, e.Class)
		}
	}
}

// The spec key map (section 0), one case per row, plus the most specific
// entry winning over a wildcard.
func TestClassOfFollowsTheSpecKeyMap(t *testing.T) {
	t.Parallel()
	cases := map[string]KeyClass{
		"repo.name": ClassTeamLocked,
		"repo.protection.required_approvals.main": ClassTeamLocked,
		"mode":                        ClassTeamLocked,
		"plan_change.scope":           ClassTeamLocked,
		"review.auto_merge":           ClassTeamLocked,
		"review.checks":               ClassTeamLocked,
		"review.human_only_paths":     ClassTeamLocked,
		"review.check_env":            ClassTeamLocked,
		"reviewer.placement":          ClassTeamLocked,
		"reviewer.signing.marker":     ClassTeamLocked,
		"runtimes.reviewer":           ClassTeamLocked,
		"models.reviewer":             ClassTeamLocked,
		"effort.reviewer":             ClassTeamLocked,
		"provider.reviewer":           ClassTeamLocked,
		"slots.tasks":                 ClassTeamLocked,
		"slots.repository_host":       ClassTeamLocked,
		"slots.memory":                ClassTeamLocked,
		"slots.methodology":           ClassTeamLocked,
		"slots.reviewer_placement":    ClassTeamLocked,
		"eval.cap.turns_per_task_run": ClassTeamLocked,
		"locks.shell_guard":           ClassTeamLocked,
		"wave.after":                  ClassTeamLocked,
		"developers":                  ClassTeamLocked,
		"coder.login":                 ClassTeamLocked,
		"limits.allowed_engines":      ClassTeamLocked,
		"limits.allowed_providers":    ClassTeamLocked,
		"limits.max_parallelism":      ClassTeamLocked,
		"runtimes.assistant":          ClassTeamDefault,
		"runtimes.coder":              ClassTeamDefault,
		"models.assistant":            ClassTeamDefault,
		"models.coder":                ClassTeamDefault,
		"effort.assistant":            ClassTeamDefault,
		"effort.coder":                ClassTeamDefault,
		"provider.assistant":          ClassTeamDefault,
		"provider.coder":              ClassTeamDefault,
		"parallelism":                 ClassTeamDefault,
		"slots.agent_host":            ClassTeamDefault,
		"slots.direct_sessions":       ClassTeamDefault,
		"alias":                       ClassPersonal,
		"language":                    ClassPersonal,
		"tone":                        ClassPersonal,
		"conventions":                 ClassPersonal,
		"discoverability.star":        ClassPersonal,
		"interaction_level":           ClassPersonal,
		// Intent 0035 S2: engine-keyed roles.
		"models.claude.reviewer":       ClassTeamLocked,
		"models.codex.plan-reviewer":   ClassTeamLocked,
		"effort.opencode.reviewer":     ClassTeamLocked,
		"effort.pi.plan-reviewer":      ClassTeamLocked,
		"provider.claude.reviewer":     ClassTeamLocked,
		"provider.codex.plan-reviewer": ClassTeamLocked,
		"limits.allowed_models":        ClassTeamLocked,
		"discoverability.badge":        ClassTeamLocked,
		"limits.allowed_models.claude": ClassTeamLocked,
		"models.claude.assistant":      ClassTeamDefault,
		"models.claude.coder":          ClassTeamDefault,
		"models.codex.pm":              ClassTeamDefault,
		"models.opencode.dev-lead":     ClassTeamDefault,
		"models.pi.db-master":          ClassTeamDefault,
		"models.claude.frontend":       ClassTeamDefault,
		"models.pi.default":            ClassTeamDefault,
		"effort.codex.coder":           ClassTeamDefault,
		"effort.claude.default":        ClassTeamDefault,
		"provider.opencode.assistant":  ClassTeamDefault,
		"provider.pi.default":          ClassTeamDefault,
	}
	for key, want := range cases {
		if got, ok := ClassOf(key); !ok || got != want {
			t.Errorf("ClassOf(%q) = %q, %v; want %q", key, got, ok, want)
		}
	}
	for _, key := range []string{"", "nope", "models.unknown", "models.gemini.coder", "models.claude.planner", "runtimes.unknown", "slots.unknown", "repository", "repo_x"} {
		if got, ok := ClassOf(key); ok {
			t.Errorf("ClassOf(%q) = %q, want unknown", key, got)
		}
	}
}

// The class map lives in the schemas too: each table entry whose key the
// schema defines is annotated with the same class, and no annotation
// disagrees with the table.
func TestKeyClassTableIsMirroredInSchemas(t *testing.T) {
	t.Parallel()
	for _, e := range KeyClasses {
		node, ok := schemaNodeAt(t, strings.TrimSuffix(e.Key, ".*"))
		if !ok {
			t.Errorf("table key %q is in no schema", e.Key)
			continue
		}
		if got, _ := node["x-gabo-class"].(string); got != string(e.Class) {
			t.Errorf("schema key %q has x-gabo-class %q, want %q", e.Key, got, e.Class)
		}
	}
}

// PersonalKeys is derived from the table, in table order.
func TestPersonalKeysComeFromTheTable(t *testing.T) {
	t.Parallel()
	want := []string{"alias", "interaction_level", "tone", "language", "conventions", "discoverability.star", "reading.languages", "reading.place"}
	if !slices.Equal(PersonalKeys, want) {
		t.Errorf("PersonalKeys = %v, want %v", PersonalKeys, want)
	}
	for _, k := range PersonalKeys {
		if c, _ := ClassOf(k); c != ClassPersonal {
			t.Errorf("PersonalKeys has %q of class %q", k, c)
		}
	}
}
