package skills

import (
	"strings"
	"testing"
)

// Intent 0036 S11 (plan T11): gabo-status is an on-demand skill that refreshes
// the S10 intent status table from the tracker and the claim comments, writes
// it to docs/product/intents/STATUS.md and shows it in the session. It runs no
// gabo binary command (D18) and never invents a value.
func gaboStatusText(t *testing.T) string {
	t.Helper()
	b, err := content.ReadFile("gabo-status/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestGaboStatusIsAnInvocableSkill(t *testing.T) {
	t.Parallel()
	fm, ok := frontmatter(gaboStatusText(t))
	if !ok {
		t.Fatal("gabo-status/SKILL.md: no frontmatter")
	}
	if fm["name"] != "gabo-status" {
		t.Errorf("name %q, want gabo-status", fm["name"])
	}
	if d := fm["description"]; !strings.Contains(d, "Trigger: ") {
		t.Errorf("description %q must start with Trigger:", d)
	}
}

func TestGaboStatusRefreshesWritesAndShowsTheTable(t *testing.T) {
	t.Parallel()
	text := gaboStatusText(t)
	for _, s := range []string{
		"refresh", "docs/product/intents/STATUS.md", "one row per intent folder",
		"Code, Name, Status, Product card, Agent, Session, Machine",
		"Draft, Specified, Planned, In wave, Done, Blocked",
		"footer", "show the table", "in the session",
		"claim comment", "intent issue",
	} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-status/SKILL.md: missing %q", s)
		}
	}
}

func TestGaboStatusNotRefreshedRowKeepsItsLastValue(t *testing.T) {
	t.Parallel()
	text := gaboStatusText(t)
	for _, s := range []string{
		"cannot be refreshed", "keeps its last value", "not refreshed",
		"with the reason", "counts", "never invents a value",
		"tracker is unreachable for every row", "writes nothing", "tells the owner",
	} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-status/SKILL.md: missing %q", s)
		}
	}
}

func TestGaboStatusMachineComesOnlyFromAClaimThatCarriesIt(t *testing.T) {
	t.Parallel()
	text := gaboStatusText(t)
	for _, s := range []string{
		"Machine", "unknown", "only from a claim comment that carries it",
		"Session a dash", "planning-only",
	} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-status/SKILL.md: missing %q", s)
		}
	}
}

func TestGaboStatusRunsNoGaboBinaryCommand(t *testing.T) {
	t.Parallel()
	text := gaboStatusText(t)
	for _, s := range []string{
		"D18", "no `gabo` binary command", "reads files and the tracker only",
		"not a `gabo` subcommand",
	} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-status/SKILL.md: missing %q", s)
		}
	}
}

func TestGaboStatusLeavesTheAssistantAutomaticPathInPlace(t *testing.T) {
	t.Parallel()
	text := gaboStatusText(t)
	for _, s := range []string{"gabo-assistant", "automatic path", "same file"} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-status/SKILL.md: missing %q", s)
		}
	}
}
