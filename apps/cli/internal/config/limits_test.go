package config

import (
	"slices"
	"strings"
	"testing"
)

// S7, D4, D7: a user value beyond a team limit is ignored with a warning
// naming the key, the value and the limit; the next compliant layer applies.
func TestLoadLayersLimitsIgnoreNonCompliantUserValues(t *testing.T) {
	t.Parallel()
	limits := "limits:\n  allowed_engines: [claude, codex]\n  allowed_providers: [anthropic]\n  max_parallelism: 3\n"
	cases := []struct {
		name        string
		project     string
		user, local string
		check       func(*testing.T, Config)
		warn        []string // substrings of the one expected warning
		file        string
	}{
		{"engine in local falls back to global", with(limits + "runtimes:\n  coder: claude\n"),
			"runtimes:\n  coder: codex\n", "runtimes:\n  coder: pi\n",
			func(t *testing.T, c Config) { eq(t, "runtimes.coder", string(c.Runtimes.Coder), "codex") },
			[]string{"runtimes.coder", "pi", "allowed_engines", "claude, codex"}, localFile},
		{"engine in local falls back to project", with(limits),
			"", "runtimes:\n  coder: pi\n",
			func(t *testing.T, c Config) { eq(t, "runtimes.coder", string(c.Runtimes.Coder), "claude") },
			[]string{"runtimes.coder", "pi", "allowed_engines"}, localFile},
		{"engine in global falls back to project", with(limits),
			"runtimes:\n  coder: pi\n", "",
			func(t *testing.T, c Config) { eq(t, "runtimes.coder", string(c.Runtimes.Coder), "claude") },
			[]string{"runtimes.coder", "pi", "allowed_engines"}, userFile},
		{"assistant list keeps the compliant entries", with(limits),
			"runtimes:\n  assistant: [pi, codex]\n", "",
			func(t *testing.T, c Config) {
				eq(t, "runtimes.assistant", strings.Join(runtimeStrings(c.Runtimes.Assistant), ","), "codex")
			},
			[]string{"runtimes.assistant", "pi", "allowed_engines"}, userFile},
		{"provider beyond the limit", with(limits + "provider:\n  coder: anthropic\n"),
			"", "provider:\n  coder: other\n",
			func(t *testing.T, c Config) { eq(t, "provider.coder", c.Provider.Coder, "anthropic") },
			[]string{"provider.coder", "other", "allowed_providers", "anthropic"}, localFile},
		{"parallelism clamps to the limit", with(limits),
			"parallelism: 8\n", "",
			func(t *testing.T, c Config) { eq(t, "parallelism", itoa(c.Parallelism), "3") },
			[]string{"parallelism", "8", "max_parallelism", "3"}, userFile},
		{"parallelism within the limit is kept", with(limits),
			"parallelism: 2\n", "", func(t *testing.T, c Config) { eq(t, "parallelism", itoa(c.Parallelism), "2") }, nil, ""},
		{"compliant engine is kept", with(limits),
			"", "runtimes:\n  coder: codex\n",
			func(t *testing.T, c Config) { eq(t, "runtimes.coder", string(c.Runtimes.Coder), "codex") }, nil, ""},
		{"no limits means no restriction", with("runtimes:\n  coder: claude\n"),
			"parallelism: 8\nruntimes:\n  coder: pi\nprovider:\n  coder: any\n", "",
			func(t *testing.T, c Config) {
				eq(t, "runtimes.coder", string(c.Runtimes.Coder), "pi")
				eq(t, "parallelism", itoa(c.Parallelism), "8")
				eq(t, "provider.coder", c.Provider.Coder, "any")
			}, nil, ""},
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
			tc.check(t, res.Config)
			// The limits act on the deprecated scalar form (0034), so these
			// cases set it on purpose: only its exact deprecation warnings are
			// set aside (intent 0035 S14); the limit warnings stay strict.
			expected := expectedDeprecations(t, r)
			if tc.warn != nil {
				// The ignored value is gone before the scalar warnings run.
				expected = slices.DeleteFunc(expected, func(p string) bool { return strings.HasPrefix(p, tc.file+":") })
			}
			warnings := withoutDeprecation(t, res.Warnings, expected)
			if tc.warn == nil {
				if len(warnings) != 0 {
					t.Errorf("warnings = %q, want none", warnings)
				}
				return
			}
			if len(warnings) != 1 {
				t.Fatalf("warnings = %q, want exactly one", warnings)
			}
			for _, part := range append(tc.warn, tc.file) {
				if !strings.Contains(warnings[0], part) {
					t.Errorf("warning %q lacks %q", warnings[0], part)
				}
			}
		})
	}
}

// D4: the project file's own value is not touched by the loader even when it
// breaks its limit; gabo check reports that as an error (S8).
func TestLoadLayersLimitsLeaveTheProjectValueAlone(t *testing.T) {
	t.Parallel()
	res, err := LoadLayers(files{projectFile: with("parallelism: 5\nlimits:\n  max_parallelism: 3\n")}, threeLayers())
	if err != nil {
		t.Fatalf("LoadLayers() error = %v", err)
	}
	eq(t, "parallelism", itoa(res.Config.Parallelism), "5")
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}
