package skills

import (
	"io/fs"
	"strings"
	"testing"
)

// shippedRuntimes are the four runtime skills that call the build (intent
// 0047 S18).
var shippedRuntimes = []string{"claude", "codex", "opencode", "pi"}

// runtimeDocs returns SKILL.md and every reference of a runtime skill, so a
// text check finds a rule wherever it moved.
func runtimeDocs(t *testing.T, engine string) string {
	t.Helper()
	var doc strings.Builder
	err := fs.WalkDir(content, "gabo-runtime-"+engine, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".md") {
			return err
		}
		doc.WriteString(readCatalog(t, p))
		doc.WriteString("\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return doc.String()
}

// S18: the build step of each runtime skill runs the build for its own
// engine and reports its output; it names no other engine.
func TestRuntimeSkillsCallAgentsBuildForTheirEngine(t *testing.T) {
	t.Parallel()
	for _, e := range shippedRuntimes {
		skill := readCatalog(t, "gabo-runtime-"+e+"/SKILL.md")
		_, steps, ok := strings.Cut(skill, "\n## Build Steps\n")
		if !ok {
			t.Errorf("gabo-runtime-%s: no ## Build Steps section", e)
			continue
		}
		steps, _, _ = strings.Cut(steps, "\n## ")
		mustContainIn(t, "gabo-runtime-"+e+" Build Steps", steps,
			"`gabo agents build --engine "+e+"`", "report its output")
		for _, other := range shippedRuntimes {
			if other != e && strings.Contains(steps, "--engine "+other) {
				t.Errorf("gabo-runtime-%s Build Steps names the build of %s", e, other)
			}
		}
	}
}

// S17: no runtime skill holds agent body text or a step that edits one. The
// canonical prompts in .gabo/agents are the only place an agent's rules are
// written; the runtime skills only call the build.
var runtimeBodyText = []string{
	"{{", "Engine notes", "codex-coder-launch", "codex-coder-verifier",
	"fill its template", "Fill only the template slots", "Fill each spec agent template",
	"| slot | value |", "First step, before any other tool call",
	"You launch no agent except the fresh-context verifier",
}

func TestRuntimeSkillsHoldNoAgentBodyText(t *testing.T) {
	t.Parallel()
	for _, e := range shippedRuntimes {
		doc := runtimeDocs(t, e)
		for _, s := range runtimeBodyText {
			if strings.Contains(doc, s) {
				t.Errorf("gabo-runtime-%s holds agent body text or a body-editing step: %q", e, s)
			}
		}
	}
}

// S23 c: the Pi runtime skill declares the user-level reviewer link that gabo
// init writes for Pi, so gabo check judges it (the Go writer is T29).
func TestRuntimePiDeclaresReviewerLink(t *testing.T) {
	t.Parallel()
	const want = "${GENTLE_PI_AGENT_HOME:-${PI_CODING_AGENT_DIR:-$HOME/.pi/agent}}/skills/gabo-reviewer"
	head, _, ok := strings.Cut(strings.TrimPrefix(readCatalog(t, "gabo-runtime-pi/SKILL.md"), "---\n"), "\n---\n")
	if !ok {
		t.Fatal("gabo-runtime-pi/SKILL.md: no frontmatter")
	}
	if !strings.Contains(head, "\n  reviewer_link: "+want+"\n") {
		t.Errorf("gabo-runtime-pi frontmatter does not declare metadata.reviewer_link %q", want)
	}
}

// S18: the builder tells a new engine to add a Go renderer, because the build
// lives in the binary and not in a runtime skill.
func TestRuntimeBuilderAddsAGoRenderer(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, runtimeBuilder)
	mustContainIn(t, runtimeBuilder, doc, "a Go renderer for it")
	mustLackIn(t, runtimeBuilder, doc, "Adding a runtime needs no Go change")
}

// S17: the agent-templates skill states the recipe in its Hard Rules: one
// canonical prompt per agent under .gabo/agents, and no runtime skill fills
// the body.
func TestAgentTemplatesSkillStatesTheRecipe(t *testing.T) {
	t.Parallel()
	_, rules, ok := strings.Cut(readCatalog(t, "gabo-agent-templates/SKILL.md"), "\n## Hard Rules\n")
	if !ok {
		t.Fatal("gabo-agent-templates/SKILL.md: no ## Hard Rules section")
	}
	rules, _, _ = strings.Cut(rules, "\n## ")
	mustContainIn(t, "gabo-agent-templates Hard Rules", rules,
		"`.gabo/agents/<id>.md`", "canonical prompt", "No runtime skill fills")
	mustLackIn(t, "gabo-agent-templates Hard Rules", rules, "Fill only the named slots")
}
