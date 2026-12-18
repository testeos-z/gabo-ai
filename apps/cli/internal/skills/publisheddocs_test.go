package skills

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Intent 0045 S6 and S9 (plan T6, D2): the four documents that leave the
// company state the Pi subagent and memory requirements as capabilities and
// name no third-party product, vendor or install command. Only identifiers
// that a third party defines and that gabo writes or matches may stay; each
// one is listed below with its reason. No sentence may explain or recommend
// a product.

var publishedDocs = []string{"README.md", "docs/compatibility.md", "docs/setup-prompt.md", "packages/pi/README.md"}

var thirdPartyTerm = regexp.MustCompile(`(?i)gentle|engram`)

var thirdPartyIdentifiers = []struct{ identifier, reason string }{
	{".pi/gentle-ai/runtime-guardrails.json", "file gabo writes; its path is defined by the Pi subagent package"},
	{"GENTLE_PI_AUTONOMOUS_MODE", "environment variable the Pi subagent package reads"},
	{"/gentle:mode", "permission-mode command of the Pi subagent package"},
}

func publishedDoc(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestPublishedDocsNameNoThirdPartyStack(t *testing.T) {
	t.Parallel()
	for _, rel := range publishedDocs {
		for n, line := range strings.Split(publishedDoc(t, rel), "\n") {
			rest := line
			for _, id := range thirdPartyIdentifiers {
				rest = strings.ReplaceAll(rest, id.identifier, "")
			}
			if thirdPartyTerm.MatchString(rest) {
				t.Errorf("%s:%d names a third-party product outside the identifier allowlist (S6, S9): %s", rel, n+1, strings.TrimSpace(line))
			}
		}
	}
}

func TestPublishedDocsStatePiRequirementAsCapability(t *testing.T) {
	t.Parallel()
	for _, rel := range publishedDocs {
		if !strings.Contains(publishedDoc(t, rel), "a package that provides subagents") {
			t.Errorf("%s: the Pi requirement is not stated as \"a package that provides subagents\" (S6)", rel)
		}
	}
}

func TestSetupPromptStatesMemoryAsRecommendation(t *testing.T) {
	t.Parallel()
	body := publishedDoc(t, "docs/setup-prompt.md")
	for _, s := range []string{"a memory tool or server", "as a recommendation, not a requirement"} {
		if !strings.Contains(body, s) {
			t.Errorf("docs/setup-prompt.md: missing %q (S2, D4)", s)
		}
	}
}

func TestCompatibilityTestedSubagentPackageRowHasNoPromotion(t *testing.T) {
	t.Parallel()
	body := publishedDoc(t, "docs/compatibility.md")
	if !strings.Contains(body, "| subagent package tested | 4.7.0 | 2026-11-13 |") {
		t.Error("docs/compatibility.md: the tested row does not read \"subagent package tested\" with its version, date and no link (S6)")
	}
}
