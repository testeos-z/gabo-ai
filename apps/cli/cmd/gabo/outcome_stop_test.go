package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/outcome"
)

// S27 point 4 and 0041/S1: gabo outcome stop reads a SubagentStop hook input and exits 2
// only when a gabo coder's final report carries no valid toon outcome.
func TestOutcomeStop(t *testing.T) {
	t.Parallel()
	valid, err := os.ReadFile(fixturePath("valid.json"))
	if err != nil {
		t.Fatal(err)
	}
	input := func(agent, message string) string {
		b, _ := json.Marshal(map[string]any{"agent_type": agent, "stop_hook_active": false, "last_assistant_message": message})
		return string(b)
	}
	secondStop := func(agent, message string) string {
		b, _ := json.Marshal(map[string]any{"agent_type": agent, "stop_hook_active": true, "last_assistant_message": message})
		return string(b)
	}
	// run returns the stderr output and the error of one gabo outcome stop.
	run := func(t *testing.T, in string) (string, error) {
		t.Helper()
		root := newRootCommand(deps{version: "1.2.3"})
		var stderr bytes.Buffer
		root.SetOut(&bytes.Buffer{})
		root.SetErr(&stderr)
		root.SetIn(strings.NewReader(in))
		root.SetArgs([]string{"outcome", "stop"})
		err := root.Execute()
		return stderr.String(), err
	}

	t.Run("a non-coder stop exits 0", func(t *testing.T) {
		t.Parallel()
		if _, err := run(t, input("Explore", "no object")); err != nil {
			t.Fatalf("Execute() = %v", err)
		}
	})
	t.Run("a coder report with a valid toon object exits 0", func(t *testing.T) {
		t.Parallel()
		if _, err := run(t, input("gabo-coder", "```toon\n"+string(toonOf(t, valid))+"\n```")); err != nil {
			t.Fatalf("Execute() = %v", err)
		}
	})
	t.Run("a coder report with only a json object exits 2 and names the reason on stderr", func(t *testing.T) {
		t.Parallel()
		_, err := run(t, input("gabo-coder", "```json\n"+string(valid)+"\n```"))
		assertBlock(t, err, "no outcome object")
	})
	t.Run("a coder report without an object exits 2 and names the reason on stderr", func(t *testing.T) {
		t.Parallel()
		_, err := run(t, input("gabo-coder", "done"))
		assertBlock(t, err, "no outcome object")
	})
	t.Run("a second stop with no valid object exits 0 and names the still-invalid outcome on stderr", func(t *testing.T) {
		t.Parallel()
		stderr, err := run(t, secondStop("gabo-coder", "done"))
		if err != nil {
			t.Fatalf("Execute() = %v, want the second stop to go on", err)
		}
		if !strings.Contains(stderr, "outcome") {
			t.Fatalf("stderr = %q, want a notice naming the still-invalid outcome", stderr)
		}
	})
}

// assertBlock checks that err blocks the stop with exit 2 and that the reason, with
// gabo's prefix, reaches stderr and names want.
func assertBlock(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatal("Execute() = nil, want a block")
	}
	var stderr bytes.Buffer
	if code := exitCode(&stderr, err); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.HasPrefix(stderr.String(), "gabo: ") || !strings.Contains(stderr.String(), want) {
		t.Fatalf("stderr = %q, want the reason naming %q", stderr.String(), want)
	}
}

// A panic inside the check is a crash, not a block: it exits 1 so the hook reports
// not run instead of refusing the stop (0041/T44, F4).
func TestOutcomeStopPanicIsNotABlock(t *testing.T) {
	saved := stopDecide
	stopDecide = func([]byte) outcome.Decision { panic("boom") }
	t.Cleanup(func() { stopDecide = saved })

	root := newRootCommand(deps{version: "1.2.3"})
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	root.SetIn(strings.NewReader(`{"agent_type":"gabo-coder","stop_hook_active":false,"last_assistant_message":"done"}`))
	root.SetArgs([]string{"outcome", "stop"})
	err := root.Execute()
	if err == nil {
		t.Fatal("Execute() = nil, want the panic as an error")
	}
	if code := exitCode(&bytes.Buffer{}, err); code != 1 {
		t.Fatalf("exit code = %d, want 1 (a panic is not a block)", code)
	}
}
