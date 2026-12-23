package skills

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Intent 0047 S24 (plan T28): gabo-status-setting runs the status command and
// shows its output as printed, with no summary, diagnosis or fix. Its text
// states how it differs from gabo-status, and its triggers do not overlap.
func gaboStatusSettingText(t *testing.T) string {
	t.Helper()
	return readCatalog(t, "gabo-status-setting/SKILL.md")
}

func TestGaboStatusSettingIsInTheCatalog(t *testing.T) {
	t.Parallel()
	if !slices.Contains(Names(), "gabo-status-setting") {
		t.Fatal("Names() does not list gabo-status-setting")
	}
	fm, ok := frontmatter(gaboStatusSettingText(t))
	if !ok {
		t.Fatal("gabo-status-setting/SKILL.md: no frontmatter")
	}
	if fm["name"] != "gabo-status-setting" {
		t.Errorf("name %q, want gabo-status-setting", fm["name"])
	}
	d := fm["description"]
	if !strings.HasPrefix(d, `"Trigger: `) || !strings.HasSuffix(d, `"`) || len(d) > 252 {
		t.Errorf("description %q must be one quoted line starting with Trigger: and <= 250 chars", d)
	}
}

func TestGaboStatusSettingDescriptionNamesTheOtherSkill(t *testing.T) {
	t.Parallel()
	fm, _ := frontmatter(gaboStatusSettingText(t))
	d := fm["description"]
	for _, s := range []string{"gabo-status shows", "intent progress", "configured on each engine"} {
		if !strings.Contains(d, s) {
			t.Errorf("description %q: missing %q", d, s)
		}
	}
}

// The only command the skill names is the status command, and the skill tells
// the agent to copy its output unchanged.
func TestGaboStatusSettingRunsOnlyTheStatusCommand(t *testing.T) {
	t.Parallel()
	doc := gaboStatusSettingText(t)
	cmds := regexp.MustCompile("`gabo [^`]*`").FindAllString(doc, -1)
	if len(cmds) == 0 {
		t.Fatal("gabo-status-setting/SKILL.md names no gabo command")
	}
	for _, c := range cmds {
		if c != "`gabo status`" {
			t.Errorf("gabo-status-setting/SKILL.md names command %s, want only the status command", c)
		}
	}
	for _, s := range []string{"copy the output unchanged", "no summary", "diagnosis", "fix"} {
		if !strings.Contains(doc, s) {
			t.Errorf("gabo-status-setting/SKILL.md: missing %q", s)
		}
	}
}

func skillTriggers(t *testing.T, doc string) []string {
	t.Helper()
	fm, ok := frontmatter(doc)
	if !ok {
		t.Fatal("no frontmatter")
	}
	d, ok := strings.CutPrefix(strings.Trim(fm["description"], `"`), "Trigger: ")
	if !ok {
		t.Fatalf("description %q does not start with Trigger:", fm["description"])
	}
	list, _, _ := strings.Cut(d, ". ")
	var out []string
	for _, s := range strings.Split(list, ", ") {
		out = append(out, strings.TrimSpace(s))
	}
	return out
}

func TestGaboStatusSettingTriggersDoNotOverlapGaboStatus(t *testing.T) {
	t.Parallel()
	mine := skillTriggers(t, gaboStatusSettingText(t))
	other := skillTriggers(t, readCatalog(t, "gabo-status/SKILL.md"))
	if len(mine) == 0 || len(other) == 0 {
		t.Fatal("a skill has no triggers")
	}
	for _, m := range mine {
		if slices.Contains(other, m) {
			t.Errorf("trigger %q is shared with gabo-status", m)
		}
	}
}

// The Codex plugin copy and the project copy are byte-identical to the catalog.
func TestGaboStatusSettingCopiesAreIdentical(t *testing.T) {
	t.Parallel()
	want := gaboStatusSettingText(t)
	for _, copy := range []string{".gabo/skills/gabo-status-setting/SKILL.md", "plugins/codex/skills/gabo-status-setting/SKILL.md"} {
		if got := repoFile(t, copy); got != want {
			t.Errorf("%s differs from apps/cli/internal/skills/gabo-status-setting/SKILL.md", copy)
		}
	}
}
