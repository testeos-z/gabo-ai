package docscheck

import (
	"encoding/json"
	"testing"
)

// The discovery keywords of the packages and plugins that ship with the
// release: the AI-native SDLC terms plus the one the host looks for.
func TestManifestsCarryTheDiscoveryKeywords(t *testing.T) {
	common := []string{"ai-native-sdlc", "agentic-sdlc", "spec-driven-development", "claude-code", "codex", "opencode", "pi"}
	cases := []struct {
		file  string
		extra string
	}{
		{"packages/pi/package.json", "pi-package"},
		{"packages/opencode/package.json", "opencode-plugin"},
		{"plugins/claude-code/.claude-plugin/plugin.json", "claude-code-plugin"},
	}
	for _, c := range cases {
		var m struct {
			Keywords []string `json:"keywords"`
		}
		if err := json.Unmarshal([]byte(read(t, c.file)), &m); err != nil {
			t.Fatalf("%s: %v", c.file, err)
		}
		have := map[string]bool{}
		for _, k := range m.Keywords {
			have[k] = true
		}
		for _, want := range append([]string{c.extra}, common...) {
			if !have[want] {
				t.Errorf("%s: keywords missing %q (have %v)", c.file, want, m.Keywords)
			}
		}
	}
}
