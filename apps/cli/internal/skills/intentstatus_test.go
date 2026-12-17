package skills

import (
	"strings"
	"testing"
)

// Spec 0036 S10 (plan T9): the intent status table has one fixed path, one
// row per intent folder, seven columns in order, a status and machine
// emoji legend and a per-status footer. The template and the gabo-assistant
// skill state the same format; the three copies of each stay byte-identical.
const statusTablePath = "docs/product/intents/STATUS.md"

func TestStatusTemplateFixesThePathColumnsLegendAndFooter(t *testing.T) {
	t.Parallel()
	tpl := readCatalog(t, "gabo-assistant/templates/status.md")
	requireIn(t, "gabo-assistant/templates/status.md", tpl, []string{
		"`" + statusTablePath + "`",
		"| Code | Name | Status | Product card | Agent | Session | Machine |",
		"| `I0001` |",
		"⚪ Draft", "🟡 Specified", "🟣 Planned", "🔵 In wave", "🟢 Done", "🔴 Blocked",
		"💻 Local", "☁️ Cloud", "unknown",
		"Draft: <n>", "Specified: <n>", "Planned: <n>", "In wave: <n>", "Done: <n>", "Blocked: <n>",
		"one row per intent folder",
		"never invented",
	})
	if !strings.Contains(tpl, "Session a dash") && !strings.Contains(tpl, "Session shows a dash") {
		t.Error("status.md: a planning-only intent must show a dash as Session")
	}
}

func TestAssistantSkillFixesTheStatusTableFormat(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-assistant/references/intent-status-table.md")
	_, sec, ok := strings.Cut(doc, "## Intent Status Table")
	if !ok {
		t.Fatal("gabo-assistant/references/intent-status-table.md: no ## Intent Status Table section")
	}
	sec, _, _ = strings.Cut(sec, "\n## ")
	requireIn(t, "gabo-assistant Intent Status Table", sec, []string{
		"`" + statusTablePath + "`",
		"`templates/status.md`",
		"one row per intent folder under `docs/product/intents/`",
		"Code, Name, Status, Product card, Agent, Session, Machine",
		"Draft, Specified, Planned, In wave, Done",
		"plus Blocked",
		"white Draft", "yellow Specified", "purple Planned", "blue In wave", "green Done", "red Blocked",
		"Local or Cloud",
		"footer",
		"count per status",
		"a planning-only intent",
		"Agent is the agent that wrote it",
		"Session a dash",
		"claim comment",
		"Machine `unknown`",
		"never invented",
		"`gabo-cycle`",
	})
}

func TestStatusTemplateAndSkillCopiesStayByteIdentical(t *testing.T) {
	t.Parallel()
	for _, rel := range []string{"SKILL.md", "templates/status.md"} {
		base := readRepoDoc(t, "apps/cli/internal/skills/gabo-assistant/"+rel)
		for _, p := range []string{".gabo/skills/gabo-assistant/" + rel, "plugins/codex/skills/gabo-assistant/" + rel} {
			if readRepoDoc(t, p) != base {
				t.Errorf("%s differs from the catalog copy", p)
			}
		}
	}
}
