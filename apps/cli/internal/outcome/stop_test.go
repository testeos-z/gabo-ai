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

// fencedOutcome wraps one outcome object, given as JSON data, as the coder's final
// report carries it: one fenced toon block (0041/S1).
func fencedOutcome(t *testing.T, object string) string {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(object), &m); err != nil {
		t.Fatal(err)
	}
	b, err := EncodeTOON(m)
	if err != nil {
		t.Fatal(err)
	}
	return "Report.\n\n```toon\n" + string(b) + "\n```\n"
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
	if err := StopCheck(hookInput(t, "gabo-coder", false, fencedOutcome(t, validObject(t)))); err != nil {
		t.Fatalf("StopCheck() = %v, want nil", err)
	}
}

func TestStopCheckNamesEachFailingFieldOfACoderObject(t *testing.T) {
	t.Parallel()
	invalid := strings.NewReplacer(`"model": "claude-haiku-5-5"`, `"model_removed": "claude-haiku-5-5"`).Replace(validObject(t))
	err := StopCheck(hookInput(t, "gabo-coder", false, fencedOutcome(t, invalid)))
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
	msg := fencedOutcome(t, invalid) + "\nCorrected:\n" + fencedOutcome(t, validObject(t))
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

// S1: the report carries a toon block; a json outcome block is not read.
func TestStopCheckBlocksAJSONOnlyReport(t *testing.T) {
	t.Parallel()
	msg := "Report.\n\n```json\n" + validObject(t) + "\n```\n"
	err := StopCheck(hookInput(t, "gabo-coder", false, msg))
	if err == nil || !strings.Contains(err.Error(), "toon") {
		t.Fatalf("StopCheck() = %v, want a block naming the toon block", err)
	}
}

// S1: a toon syntax error in the report blocks the stop and names its line.
func TestStopCheckNamesTheTOONSyntaxLine(t *testing.T) {
	t.Parallel()
	msg := "Report.\n\n```toon\nstatus: HANDED\ntask: T34\nchecks[2]: only-one\n```\n"
	err := StopCheck(hookInput(t, "gabo-coder", false, msg))
	if err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Fatalf("StopCheck() = %v, want a block naming line 3", err)
	}
}

func TestStopCheckPassesUnreadableInput(t *testing.T) {
	t.Parallel()
	if err := StopCheck([]byte("not json")); err != nil {
		t.Fatalf("StopCheck(not json) = %v, want nil", err)
	}
}

func TestStopCheckAcceptsAnUpperCaseToonFence(t *testing.T) {
	t.Parallel()
	msg := strings.Replace(fencedOutcome(t, validObject(t)), "```toon", "```TOON", 1)
	if err := StopCheck(hookInput(t, "gabo-coder", false, msg)); err != nil {
		t.Fatalf("StopCheck(upper-case fence) = %v, want nil", err)
	}
}

func TestStopCheckNamesAMissingLastMessage(t *testing.T) {
	t.Parallel()
	in := []byte(`{"hook_event_name":"SubagentStop","agent_type":"gabo-coder","stop_hook_active":false}`)
	err := StopCheck(in)
	if err == nil || !strings.Contains(err.Error(), "last_assistant_message") {
		t.Fatalf("StopCheck(no last_assistant_message) = %v, want a block naming the field", err)
	}
}

func TestDecideNoticesASecondStopWithAnInvalidOutcome(t *testing.T) {
	t.Parallel()
	d := Decide(hookInput(t, "gabo-coder", true, "done"))
	if d.Block != nil {
		t.Fatalf("Decide() blocked a second stop: %v", d.Block)
	}
	if !strings.Contains(d.Notice, "outcome") {
		t.Fatalf("Decide() notice = %q, want a notice naming the still-invalid outcome", d.Notice)
	}
}

func TestDecideIsSilentForAValidOutcomeOnASecondStop(t *testing.T) {
	t.Parallel()
	d := Decide(hookInput(t, "gabo-coder", true, fencedOutcome(t, validObject(t))))
	if d.Block != nil || d.Notice != "" {
		t.Fatalf("Decide() = %+v, want no block and no notice", d)
	}
}

func TestStopCheckLetsOtherPluginCodersThrough(t *testing.T) {
	t.Parallel()
	if err := StopCheck(hookInput(t, "other:gabo-coder", false, "no object")); err != nil {
		t.Fatalf("StopCheck(other:gabo-coder) = %v, want nil", err)
	}
}

// Intent 0041 S9 (T15): the code worker's stop is a coder stop, bare or in the
// gabo plugin's namespace, so its outcome object is checked.
func TestWorkerCoderStopIsCheckedLikeTheCoder(t *testing.T) {
	t.Parallel()
	for _, agent := range []string{"gabo-worker-coder", "gabo:gabo-worker-coder"} {
		if err := StopCheck(hookInput(t, agent, false, "Done, all tests pass.")); err == nil {
			t.Errorf("StopCheck(%s) = nil, want a block: the worker is a coder", agent)
		}
	}
}
