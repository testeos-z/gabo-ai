package engineconfig

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// pluginsOf returns the "plugins" strings of a JSONC config, comments removed.
func pluginsOf(t *testing.T, b []byte) []string {
	t.Helper()
	clean, err := blankJSONC(b)
	if err != nil {
		t.Fatalf("config is not JSONC: %v", err)
	}
	var v struct {
		Plugins []string `json:"plugins"`
	}
	if err := json.Unmarshal(clean, &v); err != nil {
		t.Fatalf("config does not parse: %v", err)
	}
	return v.Plugins
}

const pluginEntry = "@gabo-ai/opencode@0.2.6"

// Intent 0038 S13, D9: gabo init writes the OpenCode plugins entry of the
// npm package into the S2 config, the one OpenCode loads.
func TestOpencodePluginEntryCreatesTheConfig(t *testing.T) {
	res := opencodeRule(Input{Files: map[string][]byte{}, Version: "0.2.6"})
	src := res.Writes[OpencodeNewConfig]
	if src == nil {
		t.Fatalf("no write to %s; lines %q", OpencodeNewConfig, res.Section.Lines)
	}
	if got := pluginsOf(t, src); !slices.Equal(got, []string{pluginEntry}) {
		t.Errorf("plugins = %q, want [%s]", got, pluginEntry)
	}
	if slices.Contains(res.Section.Steps, opencodeStep) {
		t.Errorf("steps %q still ask for the file copy", res.Section.Steps)
	}
}

func TestOpencodePluginEntryKeepsEveryOtherByteAndComment(t *testing.T) {
	src := "// opencode project config\n{\n  // the model\n  \"model\": \"x/y\", // trailing\n  \"$schema\": \"https://opencode.ai/config.json\"\n}\n"
	res := opencodeRule(Input{Files: map[string][]byte{"opencode.jsonc": []byte(src)}, Version: "0.2.6"})
	got := string(res.Writes["opencode.jsonc"])
	for _, line := range strings.Split(strings.TrimSpace(src), "\n") {
		if !strings.Contains(got, strings.TrimSpace(line)) {
			t.Errorf("line %q lost:\n%s", line, got)
		}
	}
	if p := pluginsOf(t, []byte(got)); !slices.Contains(p, pluginEntry) {
		t.Errorf("plugins = %q, want %s", p, pluginEntry)
	}
	if _, ok := res.Writes["opencode.json"]; ok {
		t.Errorf("created opencode.json next to opencode.jsonc")
	}
}

func TestOpencodePluginEntryUpdatesAnotherVersion(t *testing.T) {
	src := `{"plugins": ["@gabo-ai/opencode@0.2.5", "other-plugin@1.0.0"]}`
	res := opencodeRule(Input{Files: map[string][]byte{"opencode.json": []byte(src)}, Version: "0.2.6"})
	want := []string{pluginEntry, "other-plugin@1.0.0"}
	if got := pluginsOf(t, res.Writes["opencode.json"]); !slices.Equal(got, want) {
		t.Errorf("plugins = %q, want %q", got, want)
	}
}

// A second run changes nothing and prints the unchanged line.
func TestOpencodePluginEntryIsIdempotent(t *testing.T) {
	first := opencodeRule(Input{Files: map[string][]byte{"opencode.json": []byte("{}\n")}, Version: "0.2.6"})
	again := opencodeRule(Input{Files: map[string][]byte{"opencode.json": first.Writes["opencode.json"]}, Version: "0.2.6"})
	if got := again.Writes["opencode.json"]; got != nil && string(got) != string(first.Writes["opencode.json"]) {
		t.Errorf("second run changed the config:\n%s", got)
	}
	want := "unchanged opencode.json: plugins entry " + pluginEntry + " present"
	if !slices.Contains(again.Section.Lines, want) {
		t.Errorf("lines %q lack %q", again.Section.Lines, want)
	}
}

// A development build has no published package to pin: nothing is written
// for the entry and the manual step is printed, as the Pi rule does.
func TestOpencodePluginEntryDevelopmentBuildWritesNothing(t *testing.T) {
	res := opencodeRule(Input{Files: map[string][]byte{"opencode.json": []byte("{}\n")}, Version: "dev"})
	if got := pluginsOf(t, res.Writes["opencode.json"]); len(got) != 0 {
		t.Errorf("plugins = %q, want none", got)
	}
	line := "opencode: development build dev; no published @gabo-ai/opencode to pin; nothing written"
	if !slices.Contains(res.Section.Lines, line) {
		t.Errorf("lines %q lack %q", res.Section.Lines, line)
	}
	if !slices.ContainsFunc(res.Section.Steps, func(s string) bool { return strings.Contains(s, "@gabo-ai/opencode@<version>") }) {
		t.Errorf("steps %q lack the manual entry step", res.Section.Steps)
	}
}

// Invalid JSONC writes nothing and prints one failure line, as the other
// OpenCode keys do.
func TestOpencodePluginEntryInvalidJSONCWritesNothing(t *testing.T) {
	res := opencodeRule(Input{Files: map[string][]byte{"opencode.json": []byte("{ \"model\": ")}, Version: "0.2.6"})
	if len(res.Writes) != 0 {
		t.Errorf("writes %q, want none", res.Writes)
	}
	n := 0
	for _, l := range res.Section.Lines {
		if strings.HasPrefix(l, FailurePrefix) {
			n++
		}
	}
	if n != 1 {
		t.Errorf("failure lines = %d, want 1: %q", n, res.Section.Lines)
	}
}

// Intent 0038 Q6: with the file copy present, init writes no entry and
// says so with one step; the copy and the package must not both load.
func TestOpencodePluginEntryYieldsToTheFileCopy(t *testing.T) {
	res := opencodeRule(Input{Files: map[string][]byte{OpencodeStageGate: []byte("x"), "opencode.json": []byte("{}\n")}, Version: "0.2.6"})
	if got := pluginsOf(t, res.Writes["opencode.json"]); len(got) != 0 {
		t.Errorf("plugins = %q, want none while the copy is present", got)
	}
	var steps []string
	for _, s := range res.Section.Steps {
		if strings.Contains(s, "gabo-stage-gate.js") {
			steps = append(steps, s)
		}
	}
	if len(steps) != 1 || !strings.Contains(steps[0], "delete "+OpencodeStageGate) {
		t.Errorf("stage-gate steps = %q, want one delete step", steps)
	}
}

// With the entry present the report no longer asks the agent to copy the file.
func TestOpencodePluginEntryPresentDropsTheCopyStep(t *testing.T) {
	res := opencodeRule(Input{Files: map[string][]byte{"opencode.json": []byte(`{"plugins": ["` + pluginEntry + `"]}`)}, Version: "0.2.6"})
	if slices.Contains(res.Section.Steps, opencodeStep) {
		t.Errorf("steps %q still ask for the file copy", res.Section.Steps)
	}
}
