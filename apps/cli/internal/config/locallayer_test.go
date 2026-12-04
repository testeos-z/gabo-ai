package config

import (
	"strings"
	"testing"
)

func threeLayers() []Layer {
	return []Layer{
		{Name: LayerUser, Path: "/home/o/.config/gabo/config.yaml"},
		{Name: LayerProject, Path: "/src/p/gabo.yaml"},
		{Name: LayerLocal, Path: "/src/p/gabo.local.yaml"},
	}
}

// S4, D1: gabo.local.yaml is the top layer; its keys apply over the others.
func TestLoadLayersLocalIsTheTopLayer(t *testing.T) {
	t.Parallel()
	r := files{
		"/home/o/.config/gabo/config.yaml": "alias: Leo\nparallelism: 4\n",
		"/src/p/gabo.yaml":                 minimal,
		"/src/p/gabo.local.yaml":           "parallelism: 2\nalias: Local\nmodels: {coder: m1}\nprovider: {coder: p1}\neffort: {assistant: high}\n",
	}
	res, err := LoadLayers(r, threeLayers())
	if err != nil {
		t.Fatalf("LoadLayers() error = %v", err)
	}
	c := res.Config
	if c.Parallelism != 2 || c.Alias != "Local" {
		t.Errorf("parallelism = %d, alias = %q; want the local layer's 2 and Local", c.Parallelism, c.Alias)
	}
	if c.Models.Coder != "m1" || c.Provider.Coder != "p1" || c.Effort.Assistant != "high" {
		t.Errorf("models, provider, effort = %+v, %+v, %+v; want the local values", c.Models, c.Provider, c.Effort)
	}
	if got := res.Layers[2]; got.Name != LayerLocal || !got.Found {
		t.Errorf("layer 2 = %+v, want the local layer found", got)
	}
}

// S4: with no gabo.local.yaml loading is what it was.
func TestLoadLayersWithoutLocalFileIsUnchanged(t *testing.T) {
	t.Parallel()
	r := files{"/src/p/gabo.yaml": minimal}
	withLocal, err := LoadLayers(r, threeLayers())
	if err != nil {
		t.Fatalf("LoadLayers(three layers) error = %v", err)
	}
	without, err := LoadLayers(r, twoLayers())
	if err != nil {
		t.Fatalf("LoadLayers(two layers) error = %v", err)
	}
	if withLocal.Config.Parallelism != without.Config.Parallelism || withLocal.Config.Repo != without.Config.Repo ||
		withLocal.Config.Runtimes.Coder != without.Config.Runtimes.Coder || len(withLocal.Warnings) != len(without.Warnings) {
		t.Errorf("config differs without the local file: %+v vs %+v", withLocal.Config, without.Config)
	}
	if withLocal.Layers[2].Found {
		t.Errorf("local layer reported found: %+v", withLocal.Layers[2])
	}
}

// S4: a bad local file fails naming the file and the key.
func TestLoadLayersLocalErrorsNameFileAndKey(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ doc, key string }{
		"unknown key":           {"colour: blue\n", "colour"},
		"unknown nested key":    {"limits: {max_cores: 2}\n", "max_cores"},
		"unknown model role":    {"models: {planner: m}\n", "planner"},
		"bad limit":             {"limits: {max_parallelism: 0}\n", "limits.max_parallelism"},
		"bad engine name":       {"runtimes: {coder: \"Foo Bar\"}\n", "runtimes.coder"},
		"bad interaction":       {"interaction_level: max\n", "interaction_level"},
		"credential not a name": {"review: {pi_credential_env: sk-abc123}\n", "review.pi_credential_env"},
		"check env not a name":  {"review: {check_env: [\"sk-abc123\"]}\n", "review.check_env"},
		"locks refused":         {"locks: {enabled: false}\n", "locks"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := files{"/src/p/gabo.yaml": minimal, "/src/p/gabo.local.yaml": tc.doc}
			_, err := LoadLayers(r, threeLayers())
			if err == nil || !strings.Contains(err.Error(), "/src/p/gabo.local.yaml") || !strings.Contains(err.Error(), tc.key) {
				t.Fatalf("error = %v, want it to name /src/p/gabo.local.yaml and %s", err, tc.key)
			}
		})
	}
}

// S9, D5, D6: the user-layer schema, one for the global and the local file,
// accepts the new keys with per-role values and refuses the rest.
func TestUserLayerSchemaValidatesTheNewKeys(t *testing.T) {
	t.Parallel()
	for _, doc := range []string{
		"models: {assistant: m, coder: x}\neffort: {coder: high}\nprovider: {assistant: p}\n",
		"models: {reviewer: m}\n",
		"models:\neffort:\nprovider:\nlimits:\n",
		"limits: {allowed_engines: [claude, codex], allowed_providers: [anthropic], max_parallelism: 3}\n",
		"limits: {allowed_engines: null, allowed_providers: null, max_parallelism: null}\n",
	} {
		if err := ValidateSchema(SchemaUser, []byte(doc)); err != nil {
			t.Errorf("ValidateSchema(user, %q) error = %v", doc, err)
		}
	}
	for doc, key := range map[string]string{
		"models: {planner: m}\n":                     "models",
		"effort: {extra: low}\n":                     "effort",
		"provider: {coder: [a]}\n":                   "provider.coder",
		"limits: {max_parallelism: 0}\n":             "limits.max_parallelism",
		"limits: {max_parallelism: two}\n":           "limits.max_parallelism",
		"limits: {allowed_engines: [session]}\n":     "limits.allowed_engines",
		"limits: {allowed_engines: [\"Foo Bar\"]}\n": "limits.allowed_engines",
		"limits: {allowed_providers: [\" \"]}\n":     "limits.allowed_providers",
		"limits: {allowed_models: [m]}\n":            "limits",
	} {
		err := ValidateSchema(SchemaUser, []byte(doc))
		if err == nil || !strings.Contains(err.Error(), key) {
			t.Errorf("ValidateSchema(user, %q) error = %v, want it to name %s", doc, err, key)
		}
	}
}
