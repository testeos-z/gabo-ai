package check

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
)

// piReviewerLink is the user-level reviewer link of Pi (intent 0047 S23 c):
// its default holds a second default, so the expansion must match the inner
// closing brace, not the first one.
const piReviewerLink = "${GENTLE_PI_AGENT_HOME:-${PI_CODING_AGENT_DIR:-$HOME/.pi/agent}}/skills/gabo-reviewer"

// piAgentLink is that link resolved for the test home (no GENTLE_PI_AGENT_HOME
// or PI_CODING_AGENT_DIR set).
const piAgentLink = home + "/.pi/agent/skills/gabo-reviewer"

// TestExpandNestsDefaults: a ${NAME:-default} whose default holds its own
// ${...} resolves the inner default too, with an empty variable counting as
// unset (the same rule as the single-level form).
func TestExpandNestsDefaults(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		env  []string
		want string
		ok   bool
	}{
		{"home default", []string{"HOME", "/h"}, "/h/.pi/agent/skills/gabo-reviewer", true},
		{"pi agent dir", []string{"HOME", "/h", "PI_CODING_AGENT_DIR", "/p"}, "/p/skills/gabo-reviewer", true},
		{"gentle home wins", []string{"HOME", "/h", "PI_CODING_AGENT_DIR", "/p", "GENTLE_PI_AGENT_HOME", "/g"}, "/g/skills/gabo-reviewer", true},
		{"empty counts as unset", []string{"HOME", "/h", "PI_CODING_AGENT_DIR", "", "GENTLE_PI_AGENT_HOME", ""}, "/h/.pi/agent/skills/gabo-reviewer", true},
		{"no home is not ok", nil, "/.pi/agent/skills/gabo-reviewer", false},
	}
	for _, c := range cases {
		got, ok := expand(piReviewerLink, env(c.env...))
		if got != c.want || ok != c.ok {
			t.Errorf("%s: expand = %q, %v; want %q, %v", c.name, got, ok, c.want, c.ok)
		}
	}
}

// piDeclaredReviewerLink reads metadata.reviewer_link of the catalog's Pi
// runtime skill.
func piDeclaredReviewerLink(t *testing.T) string {
	t.Helper()
	b, err := fs.ReadFile(skills.Catalog(), "gabo-runtime-pi/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^  reviewer_link: (.+)$`).FindSubmatch(b)
	if m == nil {
		t.Fatal("gabo-runtime-pi/SKILL.md declares no metadata.reviewer_link")
	}
	return strings.TrimSpace(string(m[1]))
}

// TestPiReviewerLinkIsJudged: the catalog's Pi skill declares the reviewer
// link gabo init writes, and check judges it when Pi is the reviewer engine:
// a missing link fails at the agent home, and the link to the user-level copy
// passes.
func TestPiReviewerLinkIsJudged(t *testing.T) {
	t.Parallel()
	declared := piDeclaredReviewerLink(t)
	if declared != piReviewerLink {
		t.Fatalf("metadata.reviewer_link = %q, want %q", declared, piReviewerLink)
	}
	piLink := piAgentLink
	p := linkedProject()
	p[".gabo/skills/gabo-runtime-pi/SKILL.md"] = file("---\nname: gabo-runtime-pi\nmetadata:\n  agent_dir: .claude/agents\n  agent_skills: \"line:Skills:\"\n  reviewer_link: " + declared + "\n---\n")
	p[".pi/settings.json"] = file(piKeysJSON)
	cfg := strings.Replace(linkedConfig, "  reviewer: claude", "  reviewer: pi", 1)
	s := Settings{Version: "1.2.3", Layers: layers(), Getenv: env("HOME", home), ReviewerDir: reviewerDir}

	u := goodUser().clone()
	delete(u.links, piAgentLink)
	rep, err := NewUseCase(p, configFiles{projectFile: cfg}, u, s).Run()
	if err != nil {
		t.Fatal(err)
	}
	wantFailed(t, rep, "✗ reviewer link "+piLink+" missing", NextReviewerLink)

	u.links[piAgentLink] = reviewerDir
	rep, err = NewUseCase(p, configFiles{projectFile: cfg}, u, s).Run()
	if err != nil {
		t.Fatal(err)
	}
	wantPassed(t, rep, PassedLine)
}
