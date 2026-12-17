package skills

import (
	"strings"
	"testing"
)

// Spec 0036 S1: one observation flow whose entries carry a kind and share one
// repeat counter; preference and mistake keep their existing destinations.
func TestObservationFlowKindAndCounter(t *testing.T) {
	t.Parallel()
	read := func(name string) string {
		t.Helper()
		b, err := content.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	section := func(text, heading string) string {
		t.Helper()
		_, rest, ok := strings.Cut(text, heading)
		if !ok {
			t.Fatalf("no %q section", heading)
		}
		rest, _, _ = strings.Cut(rest, "\n## ")
		return rest
	}
	assistant := section(read("gabo-assistant/references/personalization.md"), "## Personalization (D22)")
	memory := read("gabo-contract-memory/SKILL.md")
	flow := section(memory, "## Observation Flow")
	for name, text := range map[string]string{"gabo-assistant Personalization": assistant, "gabo-contract-memory observation flow": flow} {
		for _, s := range []string{
			"one observation flow", "`kind`", "`preference`", "`convention`", "`mistake`",
			"one repeat counter", "equal observation",
			"`user/preferences`", "D22", "intent 0030", "S17", "S18",
			"`docs/product/CONVENTIONS.md`", "`~/.config/gabo/config.yaml`",
		} {
			if !strings.Contains(text, s) {
				t.Errorf("%s: missing %q", name, s)
			}
		}
	}
	// The existing preference path and the two-times mistake rule stay.
	for _, s := range []string{"`save preference`", "`read preferences`", "## Repeated mistakes"} {
		if !strings.Contains(read("gabo-assistant/references/personalization.md"), s) {
			t.Errorf("gabo-assistant: existing text lost %q", s)
		}
	}
	for _, s := range []string{"### save preference", "### read preferences", "`user/preferences`"} {
		if !strings.Contains(memory, s) {
			t.Errorf("gabo-contract-memory: existing text lost %q", s)
		}
	}
}
