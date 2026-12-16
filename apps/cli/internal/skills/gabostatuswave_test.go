package skills

import (
	"strings"
	"testing"
)

// Intent 0040 S17, D9, S19, S20, S2 (plan T28): gabo-status-wave prints one table
// of the current wave's tasks and one paragraph on how the wave is going. It is
// read-only, writes nothing, says so when there is no wave, and carries the S19
// trace fields. It never repeats the intent table of gabo-status.
func gaboStatusWaveText(t *testing.T) string {
	t.Helper()
	b, err := content.ReadFile("gabo-status-wave/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestGaboStatusWaveIsAnInvocableSkill(t *testing.T) {
	t.Parallel()
	fm, ok := frontmatter(gaboStatusWaveText(t))
	if !ok {
		t.Fatal("gabo-status-wave/SKILL.md: no frontmatter")
	}
	if fm["name"] != "gabo-status-wave" {
		t.Errorf("name %q, want gabo-status-wave", fm["name"])
	}
	if d := fm["description"]; !strings.Contains(d, "Trigger: ") {
		t.Errorf("description %q must start with Trigger:", d)
	}
}

func TestGaboStatusWavePrintsOneTableAndOneParagraph(t *testing.T) {
	t.Parallel()
	text := gaboStatusWaveText(t)
	for _, s := range []string{
		"one table", "Task | Profile | State | PR | Review result",
		"one paragraph", "running or closed wave",
	} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-status-wave/SKILL.md: missing %q", s)
		}
	}
}

func TestGaboStatusWaveSaysSoWhenThereIsNoWave(t *testing.T) {
	t.Parallel()
	text := gaboStatusWaveText(t)
	for _, s := range []string{"no wave", "says so"} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-status-wave/SKILL.md: missing %q", s)
		}
	}
}

func TestGaboStatusWaveIsReadOnlyAndWritesNothing(t *testing.T) {
	t.Parallel()
	text := gaboStatusWaveText(t)
	for _, s := range []string{
		"read-only", "writes nothing", "never merges", "never approves",
		"no `gabo` binary command", "D18",
	} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-status-wave/SKILL.md: missing %q", s)
		}
	}
}

func TestGaboStatusWaveCarriesTheS19Fields(t *testing.T) {
	t.Parallel()
	text := gaboStatusWaveText(t)
	for _, s := range []string{
		"trace id", "sources", "prompt version", "model", "cost", "unknown",
		"author", "review status",
	} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-status-wave/SKILL.md: missing S19 field %q", s)
		}
	}
}

func TestGaboStatusWaveDoesNotRepeatTheIntentTable(t *testing.T) {
	t.Parallel()
	text := gaboStatusWaveText(t)
	for _, s := range []string{"does not repeat", "gabo-status", "intent table"} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-status-wave/SKILL.md: missing %q", s)
		}
	}
	if strings.Contains(text, "Code, Name, Status, Product card, Agent, Session, Machine") {
		t.Error("gabo-status-wave/SKILL.md repeats the intent table columns of gabo-status")
	}
}

func TestGaboStatusWaveShowsAClosedWaveLikeARunningOne(t *testing.T) {
	t.Parallel()
	text := gaboStatusWaveText(t)
	for _, s := range []string{"a closed wave", "running or closed wave"} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-status-wave/SKILL.md: missing %q", s)
		}
	}
	if strings.Contains(text, "already seen") {
		t.Error("gabo-status-wave/SKILL.md hides a closed wave the owner has seen; S17 shows a running or closed wave")
	}
}
