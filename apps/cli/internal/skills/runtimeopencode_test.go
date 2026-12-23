package skills

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

const runtimeOpenCode = "gabo-runtime-opencode/SKILL.md"

// openCodeReferences are the files SKILL.md loads from its references/ folder
// (intent 0040 S6): the moved text lives there.
var openCodeReferences = []string{
	"gabo-runtime-opencode/references/sources.md",
}

// runtimeOpenCodeSkill returns SKILL.md alone.
func runtimeOpenCodeSkill(t *testing.T) string {
	t.Helper()
	b, err := content.ReadFile(runtimeOpenCode)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// runtimeOpenCodeDoc returns SKILL.md with every reference it loads: a rule
// is pinned wherever the move put it, so the same text is served from there.
func runtimeOpenCodeDoc(t *testing.T) string {
	t.Helper()
	doc := runtimeOpenCodeSkill(t)
	for _, ref := range openCodeReferences {
		doc += "\n" + readCatalog(t, ref)
	}
	return doc
}

// openCodeSection returns the body of every "## <name>" heading of doc (SKILL.md
// and its references), each up to the next "## " heading.
func openCodeSection(t *testing.T, doc, name string) string {
	t.Helper()
	var out []string
	rest := doc
	for {
		_, after, ok := strings.Cut(rest, "\n## "+name+"\n")
		if !ok {
			break
		}
		sec, _, _ := strings.Cut(after, "\n## ")
		out = append(out, sec)
		rest = after
	}
	if len(out) == 0 {
		t.Fatalf("%s: no ## %s section", runtimeOpenCode, name)
	}
	return strings.Join(out, "\n")
}

// The OpenCode runtime skill ships in the catalog (intent 0004 S2, D1).
func TestRuntimeOpenCodeIsACatalogSkill(t *testing.T) {
	t.Parallel()
	if !slices.Contains(Names(), "gabo-runtime-opencode") {
		t.Fatalf("Names() = %v, lacks gabo-runtime-opencode", Names())
	}
}

// The skill has the sections of its siblings, in this order (S2).
func TestRuntimeOpenCodeSections(t *testing.T) {
	t.Parallel()
	doc := runtimeOpenCodeSkill(t)
	var got []string
	for _, l := range strings.Split(doc, "\n") {
		if h, ok := strings.CutPrefix(l, "## "); ok {
			got = append(got, h)
		}
	}
	want := []string{"Activation Contract", "Hard Rules", "Prerequisites", "Sources", "Tool Map", "Fixed-Name Links", "Build Steps", "Output Contract"}
	if !slices.Equal(got, want) {
		t.Errorf("sections = %v, want %v", got, want)
	}
}

// Sources are dated, name OpenCode 2.2.6 and carry the recheck rule that
// stops the build when the version differs and a row no longer holds (S2;
// intent 0015 T17): every row cites the V2 page it was read from and every
// (binary) row is restated from the 2.2.6 binary.
func TestRuntimeOpenCodeCitesItsSources(t *testing.T) {
	t.Parallel()
	s := openCodeSection(t, runtimeOpenCodeDoc(t), "Sources")
	for _, want := range []string{
		"2026-11-11", "OpenCode 2.2.6", "`opencode --version`", "`opencode debug agents`",
		"A version with the same major as 2.2.6 and not older than it is compatible: build without a recheck", "A row that no longer holds, or a build step the installed engine refuses: stop, build nothing",
		"https://opencode.ai/docs/agents", "https://opencode.ai/docs/skills",
		"https://opencode.ai/docs/permissions", "https://opencode.ai/docs/tools",
		"https://opencode.ai/docs/config", "https://opencode.ai/docs/plugins",
		"https://opencode.ai/docs/migrate-v1/", "https://opencode.ai/docs/build/plugins/migrate-v1",
		"(binary)", "`ctx.location.directory`",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("## Sources: missing %q", want)
		}
	}
	for _, bad := range []string{"2026-11-03", "2.0.32"} {
		if strings.Contains(s, bad) {
			t.Errorf("## Sources: still names %q", bad)
		}
	}
	for _, l := range strings.Split(s, "\n") {
		if strings.HasPrefix(l, "| ") && !strings.Contains(l, "https://") && !strings.HasSuffix(l, "| OpenCode 2.2.6 binary |") && !strings.HasPrefix(l, "| fact") && !strings.HasPrefix(l, "|---") {
			t.Errorf("## Sources: a row cites neither a page nor the 2.2.6 binary: %.80s", l)
		}
	}
}

var markdownFence = regexp.MustCompile("(?ms)^( *)```markdown\n(.*?)\n *```$")

// numberedItems returns the top-level "N. " items of a section, in order.
func numberedItems(s string) []string {
	var items []string
	for _, l := range strings.Split(s, "\n") {
		if len(l) > 2 && l[0] >= '1' && l[0] <= '9' && strings.HasPrefix(l[1:], ". ") {
			items = append(items, l)
		}
	}
	return items
}

// The build first checks opencode --version, before anything is built or
// written; build step 1 runs the prerequisites (S8).
func TestRuntimeOpenCodeChecksOpenCodeFirst(t *testing.T) {
	t.Parallel()
	doc := runtimeOpenCodeDoc(t)
	pre := numberedItems(openCodeSection(t, doc, "Prerequisites"))
	if len(pre) == 0 || !strings.Contains(pre[0], "`opencode --version` must succeed") {
		t.Fatalf("## Prerequisites: first item does not check `opencode --version`: %v", pre)
	}
	steps := numberedItems(openCodeSection(t, doc, "Build Steps"))
	if len(steps) == 0 || !strings.HasPrefix(steps[0], "1. Run the Prerequisites") {
		t.Errorf("## Build Steps: step 1 does not run the Prerequisites first: %v", steps)
	}
}

var textFence = regexp.MustCompile("(?ms)^( *)```text\n(.*?)\n *```$")

// The Sources row of opencode.session_move records the P5 finding and the
// rule that the coder never calls it; the Tool Map has no row for it.
func TestRuntimeOpenCodeSessionMoveNeverCalled(t *testing.T) {
	t.Parallel()
	doc := runtimeOpenCodeDoc(t)
	var row string
	for _, l := range strings.Split(openCodeSection(t, doc, "Sources"), "\n") {
		if strings.Contains(l, "`opencode.session_move`") && strings.Contains(l, "(binary)") {
			row = l
		}
	}
	for _, want := range []string{
		"Agent not found: \"gabo-coder\"",
		"that used `workdir` and no session move completed normally",
		"the coder never calls it",
		"https://github.com/testeos-z/gabo-ai/issues/487#issuecomment-6810538380",
		"`workdir`",
	} {
		if !strings.Contains(row, want) {
			t.Errorf("## Sources session_move row: missing %q", want)
		}
	}
	if strings.Contains(openCodeSection(t, doc, "Tool Map"), "session_move") {
		t.Errorf("## Tool Map names session_move")
	}
}

// The binary facts behind the worktree step are cited (S2).
func TestRuntimeOpenCodeCitesPrerequisiteFacts(t *testing.T) {
	t.Parallel()
	s := openCodeSection(t, runtimeOpenCodeDoc(t), "Sources")
	for _, want := range []string{"`opencode.session_move`", "`workdir`"} {
		found := false
		for _, l := range strings.Split(s, "\n") {
			if strings.Contains(l, want) && strings.Contains(l, "(binary)") {
				found = true
			}
		}
		if !found {
			t.Errorf("## Sources: no (binary) row for %s", want)
		}
	}
}

// intent 0008 S2, D1: OpenCode names an agent by its file name, so there is
// no agent_name.
func TestRuntimeOpenCodeDeclaresAgentPlaces(t *testing.T) {
	t.Parallel()
	skills, name := runtimeAgentPlaces(t, "gabo-runtime-opencode/SKILL.md")
	if skills != "line:Skills:" || name != "" {
		t.Fatalf("agent_skills, agent_name = %q, %q; want line:Skills: and none", skills, name)
	}
}

// intent 0008 S5, D6: the Sources cite the T9 probe of OpenCode with the same
// skill in .claude/skills and .agents/skills.
func TestRuntimeOpenCodeCitesTheDuplicateProbe(t *testing.T) {
	t.Parallel()
	s := openCodeSection(t, runtimeOpenCodeDoc(t), "Sources")
	for _, want := range []string{
		"https://github.com/testeos-z/gabo-ai/issues/315#issuecomment-6689595417",
		"lists it once",
		"`.claude/skills` before `.agents/skills`",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("## Sources: missing %q", want)
		}
	}
}

// gabo check reads the main-session entry of OpenCode from its runtime skill
// (spec 0009 D5): default_agent in the project config, in OpenCode's lookup
// order.
func TestRuntimeOpencodeDeclaresMainSession(t *testing.T) {
	t.Parallel()
	wantMainSession(t, runtimeOpenCode, mainSessionMeta{Kind: "agent",
		Config: []string{"opencode.json", "opencode.jsonc", ".opencode/opencode.json", ".opencode/opencode.jsonc"}, Key: "default_agent"})
}
