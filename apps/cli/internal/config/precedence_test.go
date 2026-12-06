package config

import (
	"strconv"
	"strings"
	"testing"
)

const (
	userFile    = "/home/o/.config/gabo/config.yaml"
	projectFile = "/src/p/gabo.yaml"
	localFile   = "/src/p/gabo.local.yaml"
)

// S2, D3, D9: a class A key in either user layer is ignored with one warning
// naming the key, the file and "team-locked"; the project value stays.
func TestLoadLayersClassAIsIgnoredInUserLayers(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		project string
		user    string
		key     string
		got     func(Config) string
		want    string
	}{
		{"review.auto_merge", with("review:\n  auto_merge: true\n"), "review:\n  auto_merge: false\n", "review.auto_merge",
			func(c Config) string { return boolText(c.Review.AutoMerge) }, "true"},
		{"memory slot", with("slots:\n  memory:\n    adapter: a.md\n"), "slots:\n  memory:\n    adapter: b.md\n", "slots.memory",
			func(c Config) string { return c.Slots["memory"].Adapter }, "a.md"},
		{"mode", with("mode: auto\n"), "mode: manual\n", "mode",
			func(c Config) string { return string(c.Mode) }, "auto"},
		{"reviewer.*", with("reviewer:\n  signing:\n    marker: team-bot\n"), "reviewer:\n  signing:\n    marker: mine\n", "reviewer.signing.marker",
			func(c Config) string { return c.Reviewer.Signing.Marker }, "team-bot"},
		{"runtimes.reviewer", minimal, "runtimes:\n  reviewer: codex\n", "runtimes.reviewer",
			func(c Config) string { return string(c.Runtimes.Reviewer) }, "claude"},
	}
	for _, tc := range cases {
		for _, layer := range []struct{ name, file string }{{LayerUser, userFile}, {LayerLocal, localFile}} {
			t.Run(tc.name+" in "+layer.name, func(t *testing.T) {
				t.Parallel()
				r := files{projectFile: tc.project, layer.file: tc.user}
				res, err := LoadLayers(r, threeLayers())
				if err != nil {
					t.Fatalf("LoadLayers() error = %v", err)
				}
				if got := tc.got(res.Config); got != tc.want {
					t.Errorf("%s = %q, want the project value %q", tc.key, got, tc.want)
				}
				if len(res.Warnings) != 1 {
					t.Fatalf("warnings = %q, want exactly one", res.Warnings)
				}
				w := res.Warnings[0]
				for _, part := range []string{tc.key, layer.file, "team-locked"} {
					if !strings.Contains(w, part) {
						t.Errorf("warning %q lacks %q", w, part)
					}
				}
			})
		}
	}
}

// T1 decision: version is class A but a version key in a user layer is not
// warned about; every layer carries its own version.
func TestLoadLayersVersionInAUserLayerDoesNotWarn(t *testing.T) {
	t.Parallel()
	res, err := LoadLayers(files{projectFile: minimal, userFile: "version: 1\n", localFile: "version: 1\n"}, threeLayers())
	if err != nil {
		t.Fatalf("LoadLayers() error = %v", err)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}

// S5, D2, D5, D6: a class B key resolves local, else global, else project,
// one key at a time and, for the role maps, one role at a time.
func TestLoadLayersClassBResolvesPerKey(t *testing.T) {
	t.Parallel()
	project := with("models:\n  coder: m-project\n  assistant: a-project\nruntimes:\n  coder: claude\n  assistant: [claude]\nparallelism: 3\n")
	cases := []struct {
		name        string
		user, local string
		check       func(*testing.T, Config)
	}{
		{"models.coder in all three layers: local wins", "models:\n  coder: m-user\n", "models:\n  coder: m-local\n",
			func(t *testing.T, c Config) { eq(t, "models.coder", c.Models.Coder, "m-local") }},
		{"models.coder unset locally: global wins", "models:\n  coder: m-user\n", "",
			func(t *testing.T, c Config) { eq(t, "models.coder", c.Models.Coder, "m-user") }},
		{"models.coder unset in both user layers: project", "", "",
			func(t *testing.T, c Config) { eq(t, "models.coder", c.Models.Coder, "m-project") }},
		{"empty local value is unset", "models:\n  coder: m-user\n", "models:\n  coder: \"\"\n",
			func(t *testing.T, c Config) { eq(t, "models.coder", c.Models.Coder, "m-user") }},
		{"roles resolve independently", "models:\n  assistant: a-user\n", "models:\n  coder: m-local\n",
			func(t *testing.T, c Config) {
				eq(t, "models.coder", c.Models.Coder, "m-local")
				eq(t, "models.assistant", c.Models.Assistant, "a-user")
			}},
		{"runtimes.coder: global beats project", "runtimes:\n  coder: codex\n", "",
			func(t *testing.T, c Config) { eq(t, "runtimes.coder", string(c.Runtimes.Coder), "codex") }},
		{"runtimes.coder: local beats global", "runtimes:\n  coder: codex\n", "runtimes:\n  coder: pi\n",
			func(t *testing.T, c Config) { eq(t, "runtimes.coder", string(c.Runtimes.Coder), "pi") }},
		{"runtimes.assistant: global beats project", "runtimes:\n  assistant: [codex]\n", "",
			func(t *testing.T, c Config) {
				eq(t, "runtimes.assistant", strings.Join(runtimeStrings(c.Runtimes.Assistant), ","), "codex")
			}},
		{"parallelism: global beats project", "parallelism: 5\n", "",
			func(t *testing.T, c Config) { eq(t, "parallelism", itoa(c.Parallelism), "5") }},
		{"parallelism: local beats global", "parallelism: 5\n", "parallelism: 2\n",
			func(t *testing.T, c Config) { eq(t, "parallelism", itoa(c.Parallelism), "2") }},
		{"effort and provider per role", "effort:\n  coder: high\n", "provider:\n  coder: p-local\n",
			func(t *testing.T, c Config) {
				eq(t, "effort.coder", c.Effort.Coder, "high")
				eq(t, "provider.coder", c.Provider.Coder, "p-local")
			}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := files{projectFile: project}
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
			// These cases use the deprecated scalar form on purpose (0034
			// behavior kept, intent 0035 S14): only its exact deprecation
			// warnings are set aside; any other warning still fails.
			if w := withoutDeprecation(t, res.Warnings, expectedDeprecations(t, r)); len(w) != 0 {
				t.Errorf("warnings = %q, want none for a class B key", w)
			}
			tc.check(t, res.Config)
		})
	}
}

// S5: a class C key resolves local, then global, never the project; a
// project value keeps the existing warning (S3).
func TestLoadLayersClassCResolvesFromUserLayersOnly(t *testing.T) {
	t.Parallel()
	t.Run("local beats global", func(t *testing.T) {
		t.Parallel()
		res, err := LoadLayers(files{projectFile: minimal, userFile: "alias: Leo\n", localFile: "alias: Local\n"}, threeLayers())
		if err != nil {
			t.Fatalf("LoadLayers() error = %v", err)
		}
		eq(t, "alias", res.Config.Alias, "Local")
	})
	t.Run("global when local is unset", func(t *testing.T) {
		t.Parallel()
		res, err := LoadLayers(files{projectFile: minimal, userFile: "alias: Leo\n"}, threeLayers())
		if err != nil {
			t.Fatalf("LoadLayers() error = %v", err)
		}
		eq(t, "alias", res.Config.Alias, "Leo")
	})
	t.Run("never the project", func(t *testing.T) {
		t.Parallel()
		res, err := LoadLayers(files{projectFile: with("alias: Team\ntone: loud\n")}, threeLayers())
		if err != nil {
			t.Fatalf("LoadLayers() error = %v", err)
		}
		eq(t, "alias", res.Config.Alias, "")
		eq(t, "tone", res.Config.Tone, "")
		if len(res.Warnings) != 2 || !strings.Contains(res.Warnings[0], "personal key \"alias\" is ignored in the project file") {
			t.Errorf("warnings = %q, want the two existing personal-key warnings", res.Warnings)
		}
	})
}

func eq(t *testing.T, key, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %q, want %q", key, got, want)
	}
}

func boolText(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func itoa(n int) string { return strconv.Itoa(n) }

func runtimeStrings(l RuntimeList) []string {
	out := make([]string, 0, len(l))
	for _, r := range l {
		out = append(out, string(r))
	}
	return out
}
