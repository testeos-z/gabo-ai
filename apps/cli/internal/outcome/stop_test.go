package outcome

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// stopInput is one Claude Code SubagentStop hook input with the fields the hook reads.
func hookInput(t *testing.T, agent string, active bool, message string) []byte {
	t.Helper()
	b, err := json.Marshal(map[string]any{
		"hook_event_name":        "SubagentStop",
		"agent_type":             agent,
		"stop_hook_active":       active,
		"last_assistant_message": message,
	})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// fencedOutcome wraps one outcome object as the coder's final report carries it.
func fencedOutcome(object string) string {
	return "Report.\n\n```json\n" + object + "\n```\n"
}

func validObject(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("testdata/valid.json")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// S27 point 4: a gabo coder cannot stop with an invalid outcome; other agents and
// hook loops pass through.
func TestStopCheckLetsNonCoderStopsThrough(t *testing.T) {
	t.Parallel()
	for _, agent := range []string{"", "Explore", "general-purpose", "gabo-reviewer"} {
		if err := StopCheck(hookInput(t, agent, false, "no object at all")); err != nil {
			t.Fatalf("agent %q: StopCheck() = %v, want nil", agent, err)
		}
	}
}

func TestStopCheckLetsAHookLoopStopThrough(t *testing.T) {
	t.Parallel()
	if err := StopCheck(hookInput(t, "gabo-coder", true, "no object")); err != nil {
		t.Fatalf("stop_hook_active: StopCheck() = %v, want nil", err)
	}
}

func TestStopCheckBlocksACoderReportWithoutAnObject(t *testing.T) {
	t.Parallel()
	err := StopCheck(hookInput(t, "gabo-coder", false, "Done, all tests pass."))
	if err == nil {
		t.Fatal("StopCheck() = nil, want a block")
	}
	if !strings.Contains(err.Error(), "outcome") {
		t.Fatalf("block %q does not name the outcome", err)
	}
}

func TestStopCheckAcceptsAValidFencedObject(t *testing.T) {
	t.Parallel()
	if err := StopCheck(hookInput(t, "gabo-coder", false, fencedOutcome(validObject(t)))); err != nil {
		t.Fatalf("StopCheck() = %v, want nil", err)
	}
}

func TestStopCheckNamesEachFailingFieldOfACoderObject(t *testing.T) {
	t.Parallel()
	invalid := strings.NewReplacer(`"model": "claude-haiku-5-5"`, `"model_removed": "claude-haiku-5-5"`).Replace(validObject(t))
	err := StopCheck(hookInput(t, "gabo-coder", false, fencedOutcome(invalid)))
	if err == nil {
		t.Fatal("StopCheck() = nil for an object without odd")
	}
	if !strings.Contains(err.Error(), "model") {
		t.Fatalf("block %q does not name the model field", err)
	}
}

func TestStopCheckUsesTheLastFencedObject(t *testing.T) {
	t.Parallel()
	invalid := strings.NewReplacer(`"model": "claude-haiku-5-5"`, `"model_removed": "claude-haiku-5-5"`).Replace(validObject(t))
	msg := fencedOutcome(invalid) + "\nCorrected:\n" + fencedOutcome(validObject(t))
	if err := StopCheck(hookInput(t, "gabo-coder", false, msg)); err != nil {
		t.Fatalf("StopCheck() = %v, want the last object checked", err)
	}
}

func TestStopCheckChecksAPluginNamespacedCoder(t *testing.T) {
	t.Parallel()
	if err := StopCheck(hookInput(t, "gabo:gabo-coder", false, "no object")); err == nil {
		t.Fatal("namespaced coder passed without an object")
	}
}

func TestStopCheckPassesUnreadableInput(t *testing.T) {
	t.Parallel()
	if err := StopCheck([]byte("not json")); err != nil {
		t.Fatalf("StopCheck(not json) = %v, want nil", err)
	}
}
