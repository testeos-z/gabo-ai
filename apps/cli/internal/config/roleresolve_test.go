package config

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// expectedDeprecations lists, from the layer files a test loads, the exact
// deprecation warning prefix of every set 0034 scalar key (S14), one per key
// and file, so a test of 0034 behavior that uses the scalar form on purpose
// still asserts every warning it gets.
func expectedDeprecations(t *testing.T, layerFiles files) []string {
	t.Helper()
	var out []string
	for name, content := range layerFiles {
		var doc map[string]any
		if err := yaml.Unmarshal([]byte(content), &doc); err != nil {
			t.Fatalf("decode %s: %v", name, err)
		}
		for _, kind := range roleKinds {
			for _, role := range scalarRoles {
				key := string(kind) + "." + role
				if v, ok := lookup(doc, key); ok && !isUnset(v) {
					out = append(out, fmt.Sprintf("%s: key %q is deprecated: use %s.", name, key, kind))
				}
			}
		}
	}
	return out
}

// withoutDeprecation removes exactly the expected deprecation warnings (each
// must be present once) and returns the others, which the caller asserts as
// strictly as before.
func withoutDeprecation(t *testing.T, warnings, expected []string) []string {
	t.Helper()
	rest := slices.Clone(warnings)
	for _, prefix := range expected {
		i := slices.IndexFunc(rest, func(w string) bool { return strings.HasPrefix(w, prefix) })
		if i < 0 {
			t.Errorf("missing deprecation warning %q in %q", prefix, warnings)
			continue
		}
		rest = slices.Delete(rest, i, i+1)
	}
	return rest
}

func resolveWith(t *testing.T, project, user, local string) Resolution {
	t.Helper()
	r := files{projectFile: project}
	if user != "" {
		r[userFile] = user
	}
	if local != "" {
		r[localFile] = local
	}
	res, err := LoadLayers(r, threeLayers())
	if err != nil {
		t.Fatalf("LoadLayers() error = %v", err)
	}
	return res
}

// S3: for each (engine, role) the three maps resolve independently by the
// 0034 precedence, trying <engine>.<role> then <engine>.default in each layer
// before the next layer; nothing set is unset.
func TestResolveRoleTable(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name                 string
		project, user, local string
		kind                 RoleKind
		engine, role         string
		want                 RoleValue
	}{
		{"local role beats project default", "models:\n  claude:\n    default: light\n", "", "models:\n  claude:\n    coder: heavy\n",
			KindModels, "claude", "coder", RoleValue{"heavy", SourceLocal, "models.claude.coder"}},
		{"project default serves another role", "models:\n  claude:\n    default: light\n", "", "models:\n  claude:\n    coder: heavy\n",
			KindModels, "claude", "pm", RoleValue{"light", SourceProject, "models.claude.default"}},
		{"local default beats project role", "models:\n  claude:\n    coder: team\n", "", "models:\n  claude:\n    default: mine\n",
			KindModels, "claude", "coder", RoleValue{"mine", SourceLocal, "models.claude.default"}},
		{"role beats default inside one layer", "models:\n  claude:\n    default: d\n    coder: c\n", "", "",
			KindModels, "claude", "coder", RoleValue{"c", SourceProject, "models.claude.coder"}},
		{"global user between project and local", "models:\n  claude:\n    coder: team\n", "models:\n  claude:\n    coder: global\n", "",
			KindModels, "claude", "coder", RoleValue{"global", SourceUser, "models.claude.coder"}},
		{"local beats global", "", "models:\n  claude:\n    coder: global\n", "models:\n  claude:\n    default: loc\n",
			KindModels, "claude", "coder", RoleValue{"loc", SourceLocal, "models.claude.default"}},
		{"other engine is untouched", "models:\n  claude:\n    default: light\n", "", "",
			KindModels, "codex", "coder", RoleValue{"", SourceDefault, ""}},
		{"nothing set is unset", "", "", "",
			KindModels, "claude", "coder", RoleValue{"", SourceDefault, ""}},
		{"effort resolves apart from models", "models:\n  claude:\n    coder: m\neffort:\n  claude:\n    default: high\n", "", "",
			KindEffort, "claude", "coder", RoleValue{"high", SourceProject, "effort.claude.default"}},
		{"provider resolves apart from models", "models:\n  claude:\n    coder: m\n", "", "provider:\n  claude:\n    coder: bedrock\n",
			KindProvider, "claude", "coder", RoleValue{"bedrock", SourceLocal, "provider.claude.coder"}},
		{"unset local value does not override", "models:\n  claude:\n    coder: team\n", "", "models:\n  claude:\n    coder: \"\"\n",
			KindModels, "claude", "coder", RoleValue{"team", SourceProject, "models.claude.coder"}},
		{"class A role ignored in a user layer", "models:\n  claude:\n    reviewer: team\n", "", "models:\n  claude:\n    reviewer: mine\n",
			KindModels, "claude", "reviewer", RoleValue{"team", SourceProject, "models.claude.reviewer"}},
		{"unknown role is unset", "models:\n  claude:\n    default: d\n", "", "",
			KindModels, "claude", "nobody", RoleValue{"", SourceDefault, ""}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			res := resolveWith(t, with(tc.project), tc.user, tc.local)
			if got := res.ResolveRole(tc.kind, tc.engine, tc.role); got != tc.want {
				t.Errorf("ResolveRole(%s, %s, %s) = %+v, want %+v", tc.kind, tc.engine, tc.role, got, tc.want)
			}
		})
	}
}

// S14: models.<role> is shorthand for the role's configured engine; the engine
// form wins when both are set.
func TestResolveRoleScalarShorthand(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name           string
		project, local string
		kind           RoleKind
		engine, role   string
		want           RoleValue
		warnings       int
	}{
		{"scalar maps to the runtime engine", "runtimes:\n  coder: codex\nmodels:\n  coder: m\n", "",
			KindModels, "codex", "coder", RoleValue{"m", SourceProject, "models.coder"}, 1},
		{"scalar is not read for another engine", "runtimes:\n  coder: codex\nmodels:\n  coder: m\n", "",
			KindModels, "claude", "coder", RoleValue{"", SourceDefault, ""}, 1},
		{"engine form wins in one layer", "runtimes:\n  coder: codex\nmodels:\n  coder: old\n  codex:\n    coder: new\n", "",
			KindModels, "codex", "coder", RoleValue{"new", SourceProject, "models.codex.coder"}, 1},
		{"engine default wins over scalar in one layer", "runtimes:\n  coder: codex\nmodels:\n  coder: old\n  codex:\n    default: dflt\n", "",
			KindModels, "codex", "coder", RoleValue{"dflt", SourceProject, "models.codex.default"}, 1},
		{"higher layer scalar beats lower engine form", "runtimes:\n  coder: codex\nmodels:\n  codex:\n    coder: team\n", "models:\n  coder: mine\n",
			KindModels, "codex", "coder", RoleValue{"mine", SourceLocal, "models.coder"}, 1},
		{"effort scalar", "runtimes:\n  coder: codex\neffort:\n  coder: high\n", "",
			KindEffort, "codex", "coder", RoleValue{"high", SourceProject, "effort.coder"}, 1},
		{"single-engine assistant list", "runtimes:\n  assistant: [opencode]\nprovider:\n  assistant: p\n", "",
			KindProvider, "opencode", "assistant", RoleValue{"p", SourceProject, "provider.assistant"}, 1},
		{"session runtime has no engine to read", "runtimes:\n  coder: session\nmodels:\n  coder: m\n", "",
			KindModels, "claude", "coder", RoleValue{"", SourceDefault, ""}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			res := resolveWith(t, with(tc.project), "", tc.local)
			if got := res.ResolveRole(tc.kind, tc.engine, tc.role); got != tc.want {
				t.Errorf("ResolveRole(%s, %s, %s) = %+v, want %+v", tc.kind, tc.engine, tc.role, got, tc.want)
			}
			n := 0
			for _, w := range res.Warnings {
				if strings.Contains(w, "deprecated: use ") {
					n++
				}
			}
			if n != tc.warnings {
				t.Errorf("deprecation warnings = %d (%q), want %d", n, res.Warnings, tc.warnings)
			}
		})
	}
}

// --config reads one file as one layer; the resolver reads it too.
func TestResolveRoleFromASingleFile(t *testing.T) {
	t.Parallel()
	res, err := LoadFile(files{"/c/gabo.yaml": with("models:\n  claude:\n    default: d\n")}, "/c/gabo.yaml")
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}
	want := RoleValue{"d", LayerFlag, "models.claude.default"}
	if got := res.ResolveRole(KindModels, "claude", "pm"); got != want {
		t.Errorf("ResolveRole() = %+v, want %+v", got, want)
	}
}

// S14: the warning names the scalar key, the file and what replaces it: the
// engine form for effort and provider, the tier keys for models, whose engine
// form is deprecated too (intent 0047 S19).
func TestScalarShorthandWarningText(t *testing.T) {
	t.Parallel()
	for key, use := range map[string]string{
		"models":   "models.agents and models.tiers",
		"effort":   "effort.codex.coder",
		"provider": "provider.codex.coder",
	} {
		res := resolveWith(t, with("runtimes:\n  coder: codex\n"+key+":\n  coder: m\n"), "", "")
		want := projectFile + ": key \"" + key + ".coder\" is deprecated: use " + use
		if len(res.Warnings) != 1 || res.Warnings[0] != want {
			t.Errorf("warnings = %q, want [%q]", res.Warnings, want)
		}
	}
}

// A project with no role keys, or only engine-form effort, warns of nothing;
// engine-form models give the one intent 0047 S19 warning and no scalar one.
func TestEngineFormGivesNoScalarWarning(t *testing.T) {
	t.Parallel()
	for extra, want := range map[string][]string{
		"":                                      nil,
		"effort:\n  claude:\n    coder: high\n": nil,
		"models:\n  claude:\n    coder: m\n":    {roleModelsWarning},
	} {
		res := resolveWith(t, with(extra), "", "")
		if !slices.Equal(res.Warnings, want) {
			t.Errorf("warnings = %q, want %q for %q", res.Warnings, want, extra)
		}
	}
}
