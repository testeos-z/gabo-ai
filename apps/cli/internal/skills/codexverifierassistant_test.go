package skills

import (
	"strings"
	"testing"
)

// Intent 0039 S6, S8, D4 (plan T6): on Codex the assistant alone launches the
// read-only fresh-context verifier as a direct child and relays its result to
// the coder. The five surfaces (the Codex coder template variant, the coder
// skill, the assistant skill, the wave instructions and the Codex runtime
// skill) say so the same way, and the assistant closes the verifier thread or
// names the runtime limitation in the wave report.
const (
	verifierAloneLaunch = "the assistant alone launches the read-only fresh-context verifier"
	verifierDirectChild = "as a direct child of the assistant"
	verifierLimitLine   = "runtime limitation: verifier thread not closable"
)

func TestCodexCoderVariantSaysTheAssistantLaunchesTheVerifier(t *testing.T) {
	t.Parallel()
	body := codexCoderBody(t)
	for _, s := range []string{"the assistant alone starts the read-only fresh-context verifier", verifierDirectChild, "relays its result to you"} {
		if !strings.Contains(body, s) {
			t.Errorf("Codex coder template variant: missing %q", s)
		}
	}
}

func TestCodexVerifierRuleSurfacesAgree(t *testing.T) {
	t.Parallel()
	surfaces := map[string]struct {
		doc     string
		phrases []string
	}{
		"gabo-coder/references/fresh-context-verifier.md": {
			readCatalog(t, "gabo-coder/references/fresh-context-verifier.md"),
			[]string{"On Codex", verifierAloneLaunch, verifierDirectChild, "relays its result to you"},
		},
		"gabo-assistant/SKILL.md": {
			readCatalog(t, "gabo-assistant/SKILL.md"),
			[]string{verifierAloneLaunch, verifierDirectChild, "relays its result to the coder", verifierLimitLine, "close its thread"},
		},
		"gabo-cycle/SKILL.md": {
			readCatalog(t, "gabo-cycle/SKILL.md"),
			[]string{verifierAloneLaunch, verifierDirectChild, "relays its result to the coder", verifierLimitLine},
		},
		"gabo-runtime-codex/SKILL.md": {
			runtimeCodexDoc(t),
			[]string{verifierAloneLaunch, verifierDirectChild, "relays its result to the coder", verifierLimitLine},
		},
	}
	for name, s := range surfaces {
		requireIn(t, name, s.doc, s.phrases)
	}
}
