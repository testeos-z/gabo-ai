package config

import (
	"slices"
	"strings"
	"testing"
)

// S7, D6: a user-layer model outside limits.allowed_models.<engine> is ignored,
// the next compliant layer applies and one warning names the key, the value
// and the limit; no list means no restriction; the project layer is not
// limited here (gabo check reports it, intent 0035 T8).
func TestLoadLayersAllowedModels(t *testing.T) {
	t.Parallel()
	lim := "limits:\n  allowed_models:\n    claude: [a, b]\n"
	cases := []struct {
		name        string
		project     string
		user, local string
		role        string // role resolved on claude
		want        string
		wantSource  string
		warnKey     string // empty: no limit warning expected
		warnValue   string
		warnFile    string
	}{
		{"local outside falls to user", with(lim), "models:\n  claude:\n    coder: b\n", "models:\n  claude:\n    coder: c\n",
			"coder", "b", SourceUser, "models.claude.coder", "c", localFile},
		{"local outside falls to project", with(lim + "models:\n  claude:\n    coder: a\n"), "", "models:\n  claude:\n    coder: c\n",
			"coder", "a", SourceProject, "models.claude.coder", "c", localFile},
		{"user outside with nothing below is unset", with(lim), "models:\n  claude:\n    coder: c\n", "",
			"coder", "", SourceDefault, "models.claude.coder", "c", userFile},
		{"default role is limited too", with(lim), "models:\n  claude:\n    default: c\n", "",
			"pm", "", SourceDefault, "models.claude.default", "c", userFile},
		{"allowed value is kept", with(lim), "models:\n  claude:\n    coder: a\n", "",
			"coder", "a", SourceUser, "", "", ""},
		{"scalar form of the resolved engine is limited", with(lim), "models:\n  coder: c\n", "",
			"coder", "", SourceDefault, "models.coder", "c", userFile},
		{"scalar form allowed is kept", with(lim), "models:\n  coder: b\n", "",
			"coder", "b", SourceUser, "", "", ""},
		{"another engine's list does not limit", with("limits:\n  allowed_models:\n    codex: [a]\n"), "models:\n  claude:\n    coder: c\n", "",
			"coder", "c", SourceUser, "", "", ""},
		{"no list means no restriction", with(""), "models:\n  claude:\n    coder: c\n", "",
			"coder", "c", SourceUser, "", "", ""},
		{"project layer is never limited here", with(lim + "models:\n  claude:\n    coder: c\n"), "", "",
			"coder", "c", SourceProject, "", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := files{projectFile: tc.project}
			if tc.user != "" {
				r[userFile] = tc.user
			}
			if tc.local != "" {
				r[localFile] = tc.local
			}
			res, err := LoadLayers(r, threeLayers())
			if err != nil {
				t.Fatalf("LoadLayers() error = %v", err)
			}
			got := res.ResolveRole(KindModels, "claude", tc.role)
			eq(t, "value", got.Value, tc.want)
			eq(t, "source", got.Source, tc.wantSource)
			expected := expectedDeprecations(t, r)
			if tc.warnKey != "" {
				// The ignored value is gone before the scalar warnings run.
				expected = slices.DeleteFunc(expected, func(p string) bool { return strings.HasPrefix(p, tc.warnFile+":") })
			}
			// A surviving engine form gives the intent 0047 S19 warning.
			if strings.HasPrefix(got.Key, "models.claude.") {
				expected = append(expected, roleModelsWarning)
			}
			warnings := withoutDeprecation(t, res.Warnings, expected)
			if tc.warnKey == "" {
				if len(warnings) != 0 {
					t.Errorf("warnings = %q, want none", warnings)
				}
				return
			}
			if len(warnings) != 1 {
				t.Fatalf("warnings = %q, want exactly one", warnings)
			}
			for _, part := range []string{tc.warnKey, tc.warnValue, "allowed_models", "a, b", tc.warnFile} {
				if !strings.Contains(warnings[0], part) {
					t.Errorf("warning %q lacks %q", warnings[0], part)
				}
			}
		})
	}
}
