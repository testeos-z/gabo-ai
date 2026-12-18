package skills

import (
	"strings"
	"testing"
)

// Intent 0039 S7, D7 (plan T7): the Codex coder waits for a verifier pass on
// its exact candidate SHA before it opens the PR. A missing, failed or stale
// result, or a pass on a different SHA, never unblocks the PR; a new SHA
// needs a fresh pass; the relayed result names the SHA the coder compares.
func TestCodexCoderWaitsForAVerifierPassOnItsSHA(t *testing.T) {
	t.Parallel()
	body := codexCoderBody(t)
	for _, tc := range []struct{ name, phrase string }{
		{"no verifier result", "You open the PR only when the relayed result is a pass on your exact candidate SHA"},
		{"failed result", "with no verifier result, a failed result, or a pass on a different SHA, you do not open it"},
		{"pass on a different SHA", "a pass on a different SHA, you do not open it"},
		{"new SHA needs a fresh pass", "A new SHA needs a fresh pass from the assistant."},
		{"relayed result names the SHA", "The relayed result names the SHA it verified; compare that SHA with the candidate SHA you hold."},
	} {
		if !strings.Contains(body, tc.phrase) {
			t.Errorf("Codex coder body: %s: missing %q", tc.name, tc.phrase)
		}
	}
}
