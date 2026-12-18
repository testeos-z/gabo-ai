package skills

import (
	"strings"
	"testing"
)

// Intent 0040 S18, D9, S19, S20 (plan T29): gabo-status-task lists the current
// wave's tasks, lets the owner pick one and explains that task's status. It is
// read-only, lists the tasks again on an invalid pick, cites the tracker, PR and
// trace it read, carries the S19 trace fields and never repeats the intent table
// of gabo-status.
func gaboStatusTaskText(t *testing.T) string {
	t.Helper()
	b, err := content.ReadFile("gabo-status-task/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestGaboStatusTaskIsAnInvocableSkill(t *testing.T) {
	t.Parallel()
	fm, ok := frontmatter(gaboStatusTaskText(t))
	if !ok {
		t.Fatal("gabo-status-task/SKILL.md: no frontmatter")
	}
	if fm["name"] != "gabo-status-task" {
		t.Errorf("name %q, want gabo-status-task", fm["name"])
	}
	if d := fm["description"]; !strings.Contains(d, "Trigger: ") {
		t.Errorf("description %q must start with Trigger:", d)
	}
}

func TestGaboStatusTaskListsTheWaveTasksAndExplainsThePick(t *testing.T) {
	t.Parallel()
	text := gaboStatusTaskText(t)
	for _, s := range []string{
		"list the wave's tasks", "pick", "what was done", "checks", "review",
		"blockers", "next step", "tracker", "PR", "trace",
	} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-status-task/SKILL.md: missing %q", s)
		}
	}
}

func TestGaboStatusTaskListsTheTasksAgainOnAnInvalidPick(t *testing.T) {
	t.Parallel()
	text := gaboStatusTaskText(t)
	for _, s := range []string{"invalid pick", "lists the tasks again"} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-status-task/SKILL.md: missing %q", s)
		}
	}
}

func TestGaboStatusTaskIsReadOnlyAndWritesNothing(t *testing.T) {
	t.Parallel()
	text := gaboStatusTaskText(t)
	for _, s := range []string{
		"read-only", "writes nothing", "never merges", "never approves",
		"no `gabo` binary command", "D18",
	} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-status-task/SKILL.md: missing %q", s)
		}
	}
}

func TestGaboStatusTaskCarriesTheS19Fields(t *testing.T) {
	t.Parallel()
	text := gaboStatusTaskText(t)
	for _, s := range []string{
		"trace id", "sources", "prompt version", "model", "cost", "unknown",
		"author", "review status",
	} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-status-task/SKILL.md: missing S19 field %q", s)
		}
	}
}

func TestGaboStatusTaskDoesNotRepeatTheIntentTable(t *testing.T) {
	t.Parallel()
	text := gaboStatusTaskText(t)
	for _, s := range []string{"does not repeat", "gabo-status", "intent table"} {
		if !strings.Contains(text, s) {
			t.Errorf("gabo-status-task/SKILL.md: missing %q", s)
		}
	}
	if strings.Contains(text, "Code, Name, Status, Product card, Agent, Session, Machine") {
		t.Error("gabo-status-task/SKILL.md repeats the intent table columns of gabo-status")
	}
}
