package config

import (
	"errors"
	"slices"
	"testing"
)

func settingsByKey(t *testing.T, res Resolution) map[string]Setting {
	t.Helper()
	m := map[string]Setting{}
	for _, s := range res.Settings {
		if _, dup := m[s.Key]; dup {
			t.Fatalf("key %q listed twice", s.Key)
		}
		m[s.Key] = s
	}
	return m
}

// S11: every class B and C key is listed once, in table order, with its
// effective value and the layer it came from.
func TestLoadLayersExposesTheEffectiveValueAndSourceOfEveryBAndCKey(t *testing.T) {
	t.Parallel()
	r := files{
		projectFile: with("models:\n  coder: team-model\nslots:\n  agent_host:\n    adapter: host.md\n"),
		userFile:    "models:\n  coder: global-model\nalias: Leo\nparallelism: 2\n",
		localFile:   "models:\n  coder: local-model\ntone: calm\n",
	}
	res, err := LoadLayers(r, threeLayers())
	if err != nil {
		t.Fatalf("LoadLayers() error = %v", err)
	}
	var keys, want []string
	for _, s := range res.Settings {
		keys = append(keys, s.Key)
	}
	want = append(keysOfClass(ClassTeamDefault), keysOfClass(ClassPersonal)...)
	if !slices.Equal(keys, want) {
		t.Fatalf("keys = %v, want %v", keys, want)
	}
	got := settingsByKey(t, res)
	for key, w := range map[string]Setting{
		"models.coder":          {Value: "local-model", Source: SourceLocal},
		"tone":                  {Value: "calm", Source: SourceLocal},
		"alias":                 {Value: "Leo", Source: SourceUser},
		"parallelism":           {Value: "2", Source: SourceUser},
		"runtimes.assistant":    {Value: "claude", Source: SourceProject},
		"runtimes.coder":        {Value: "claude", Source: SourceProject},
		"slots.agent_host":      {Value: "host.md", Source: SourceProject},
		"models.assistant":      {Value: "", Source: SourceDefault},
		"language":              {Value: "", Source: SourceDefault},
		"interaction_level":     {Value: "", Source: SourceDefault},
		"provider.coder":        {Value: "", Source: SourceDefault},
		"slots.direct_sessions": {Value: "", Source: SourceDefault},
	} {
		if g := got[key]; g.Value != w.Value || g.Source != w.Source {
			t.Errorf("%s = %q from %q, want %q from %q", key, g.Value, g.Source, w.Value, w.Source)
		}
	}
}

// S11, S7: the values are the effective ones after the limits: a value
// beyond a limit is not the source, the next compliant layer is.
func TestLoadLayersSettingsAreAfterLimits(t *testing.T) {
	t.Parallel()
	r := files{
		projectFile: with("limits:\n  allowed_engines: [claude, codex]\n  max_parallelism: 3\n"),
		userFile:    "runtimes:\n  coder: codex\n",
		localFile:   "runtimes:\n  coder: pi\nparallelism: 8\n",
	}
	res, err := LoadLayers(r, threeLayers())
	if err != nil {
		t.Fatalf("LoadLayers() error = %v", err)
	}
	got := settingsByKey(t, res)
	if g := got["runtimes.coder"]; g.Value != "codex" || g.Source != SourceUser {
		t.Errorf("runtimes.coder = %q from %q, want codex from user", g.Value, g.Source)
	}
	if g := got["parallelism"]; g.Value != "3" || g.Source != SourceLocal {
		t.Errorf("parallelism = %q from %q, want 3 from local", g.Value, g.Source)
	}
}

// S11, S3: a class C value in the project file is ignored, so its source
// is not project.
func TestLoadLayersSettingsNeverTakeAPersonalKeyFromTheProject(t *testing.T) {
	t.Parallel()
	res, err := LoadLayers(files{projectFile: with("tone: loud\n")}, threeLayers())
	if err != nil {
		t.Fatalf("LoadLayers() error = %v", err)
	}
	if g := settingsByKey(t, res)["tone"]; g.Value != "" || g.Source != SourceDefault {
		t.Errorf("tone = %q from %q, want default", g.Value, g.Source)
	}
}

// A list value reads as its items joined by a comma.
func TestLoadLayersSettingsJoinAListValue(t *testing.T) {
	t.Parallel()
	res, err := LoadLayers(files{projectFile: with("runtimes:\n  assistant: [claude, codex]\n")}, threeLayers())
	if err != nil {
		t.Fatalf("LoadLayers() error = %v", err)
	}
	if g := settingsByKey(t, res)["runtimes.assistant"]; g.Value != "claude,codex" || g.Source != SourceProject {
		t.Errorf("runtimes.assistant = %q from %q", g.Value, g.Source)
	}
}

// With no file at all the settings still read as defaults, next to ErrNoConfig.
func TestLoadLayersSettingsWithoutAnyFileAreDefaults(t *testing.T) {
	t.Parallel()
	res, err := LoadLayers(files{}, threeLayers())
	if !errors.Is(err, ErrNoConfig) {
		t.Fatalf("error = %v, want ErrNoConfig", err)
	}
	if len(res.Settings) == 0 {
		t.Fatal("no settings")
	}
	for _, s := range res.Settings {
		if s.Value != "" || s.Source != SourceDefault {
			t.Errorf("%s = %q from %q, want default", s.Key, s.Value, s.Source)
		}
	}
}
