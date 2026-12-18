package skills

import (
	"strings"
	"testing"
)

// Spec 0036 S2 and S3: a person convention after 3 repeats, a company convention
// after 3 repeats across at least 2 distinct intents or people, and v1 watches
// four observable actions only; tone and style stay preferences.
func TestConventionThresholdsAndWatchedActions(t *testing.T) {
	t.Parallel()
	b, err := content.ReadFile("gabo-assistant/references/personalization.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := strings.Cut(string(b), "## Personalization (D22)")
	if !ok {
		t.Fatal("no Personalization section")
	}
	section, _, _ := strings.Cut(rest, "\n## ")
	for _, s := range []string{
		"**Thresholds (intent 0036 S2):**",
		"a person-level convention is proposed after 3 repeats",
		"A company-level convention is proposed after 3 repeats only when they span at least 2 distinct intents or people",
		"3 repeats inside one intent by one person make no company-level proposal",
		"fewer than 3 repeats make no proposal at all",
		"**Watched actions (intent 0036 S3):**",
		"branch naming",
		"manual cleanups by the owner",
		"merge order",
		"repeated answers to the same question",
		"tone or style pattern is recorded as a `preference` under D22, not as a `convention`",
		"Any other pattern is not counted in v1",
	} {
		if !strings.Contains(section, s) {
			t.Errorf("gabo-assistant Personalization: missing %q", s)
		}
	}
}
