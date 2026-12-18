package skills

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Intent 0045 S7 (plan T5): the user-facing text of these four skills names
// or recommends no product, vendor or install command of a third-party stack.
var capabilityNeutralSkills = []string{
	"gabo-setup/SKILL.md",
	"gabo-assistant/SKILL.md",
	"gabo-reviewer-notes/SKILL.md",
	"gabo-contract-methodology/SKILL.md",
}

// Product names and install commands of a third-party stack.
var productTerms = regexp.MustCompile("(?i)gentle|engram|claude-mem|mem0|npm i -g|pi install ")

func TestCapabilityNeutralSkillsNameNoProduct(t *testing.T) {
	t.Parallel()
	for _, p := range capabilityNeutralSkills {
		b, err := content.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(b), "\n") {
			if m := productTerms.FindString(line); m != "" {
				t.Errorf("%s: names %q: %s", p, m, strings.TrimSpace(line))
			}
		}
	}
}

func TestCapabilityNeutralSetupNamesTheCapabilities(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-setup/SKILL.md", readCatalog(t, "gabo-setup/SKILL.md"), []string{
		"a package that provides subagents", "a memory tool or server",
	})
}

func TestCapabilityNeutralCodexCopiesEqualTheSource(t *testing.T) {
	t.Parallel()
	for _, p := range capabilityNeutralSkills {
		src, err := content.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		cp, err := os.ReadFile(filepath.Join(repoRoot, "plugins/codex/skills", p))
		if err != nil {
			t.Fatal(err)
		}
		if string(cp) != string(src) {
			t.Errorf("plugins/codex/skills/%s: differs from the source", p)
		}
	}
}
