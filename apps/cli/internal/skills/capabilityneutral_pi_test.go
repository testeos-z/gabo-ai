package skills

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// productName matches the names of the third-party stack that gabo must not
// name in user-facing text (intent 0045 S7, owner request: gabo does not
// mention the stack; the owner uses it, the idea is not to promote it).
var productName = regexp.MustCompile(`(?i)gentle|engram|pi-web-access`)

// identifiersOfThirdParty are the exact identifiers that exist only because a
// third party defines them: package matching, the launcher, the variables and
// the paths of its source (intent 0045 S4, D2, section 6 question 4). They may
// stay where they are functional; every other occurrence is a product name.
var identifiersOfThirdParty = []string{
	"npm:gentle-pi",
	"npm:gentle-engram",
	"last path segment is `gentle-pi`",
	"`gentle-shell`",
	"~/.gentle-shell/agent",
	"GENTLE_PI_AGENT_HOME",
	"GENTLE_PI_AGENTS_CHILD",
	"extensions/gentle-agents.ts",
	"docs/gentle-shell.md",
	"lib/gentle-shell-launcher.ts",
	"gentleAgents",
	"ENGRAM_TOOLS",
}

// productNamesOutside returns the product names left in line once the
// identifiers of third parties are removed.
func productNamesOutside(line string) []string {
	rest := line
	for _, id := range identifiersOfThirdParty {
		rest = strings.ReplaceAll(rest, id, "")
	}
	return productName.FindAllString(rest, -1)
}

// assertNoProductName fails for each line of the embedded skill file rel that
// names a product outside the identifiers of third parties.
func assertNoProductName(t *testing.T, rel string) {
	t.Helper()
	b, err := content.ReadFile(rel)
	if err != nil {
		t.Fatalf("%s: %v", rel, err)
	}
	for i, line := range strings.Split(string(b), "\n") {
		if hits := productNamesOutside(line); len(hits) > 0 {
			t.Errorf("%s:%d names %q: %s", rel, i+1, hits, strings.TrimSpace(line))
		}
	}
}

func TestCapabilityNeutralPiSkillNamesNoProduct(t *testing.T) {
	assertNoProductName(t, "gabo-runtime-pi/SKILL.md")
}

func TestCapabilityNeutralPiGrantsNamesNoProduct(t *testing.T) {
	assertNoProductName(t, "gabo-runtime-pi/references/grants.md")
}

func TestCapabilityNeutralPiSourcesNamesNoProduct(t *testing.T) {
	assertNoProductName(t, "gabo-runtime-pi/references/sources.md")
}

func TestCapabilityNeutralOpenCodeSkillNamesNoProduct(t *testing.T) {
	assertNoProductName(t, "gabo-runtime-opencode/SKILL.md")
}

// TestCapabilityNeutralCodexCopiesEqualSource pins the Codex copies to the
// source of each changed skill file (the copies are generated from it).
func TestCapabilityNeutralCodexCopiesEqualSource(t *testing.T) {
	for _, rel := range []string{
		"gabo-runtime-pi/SKILL.md",
		"gabo-runtime-pi/references/grants.md",
		"gabo-runtime-pi/references/sources.md",
		"gabo-runtime-opencode/SKILL.md",
	} {
		src, err := content.ReadFile(rel)
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		cp, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "plugins", "codex", "skills", rel))
		if err != nil {
			t.Fatalf("codex copy of %s: %v", rel, err)
		}
		if string(cp) != string(src) {
			t.Errorf("codex copy of %s differs from the source", rel)
		}
	}
}
