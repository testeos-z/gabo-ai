package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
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
	run := func(t *testing.T, in string) error {
		t.Helper()
		root := newRootCommand(deps{version: "1.2.3"})
		root.SetOut(&bytes.Buffer{})
		root.SetErr(&bytes.Buffer{})
		root.SetIn(strings.NewReader(in))
		root.SetArgs([]string{"outcome", "stop"})
		return root.Execute()
	}

	t.Run("a non-coder stop exits 0", func(t *testing.T) {
		t.Parallel()
		if err := run(t, input("Explore", "no object")); err != nil {
			t.Fatalf("Execute() = %v", err)
		}
	})
	t.Run("a coder report with a valid toon object exits 0", func(t *testing.T) {
		t.Parallel()
		if err := run(t, input("gabo-coder", "```toon\n"+string(toonOf(t, valid))+"\n```")); err != nil {
			t.Fatalf("Execute() = %v", err)
		}
	})
	t.Run("a coder report with only a json object exits 2", func(t *testing.T) {
		t.Parallel()
		err := run(t, input("gabo-coder", "```json\n"+string(valid)+"\n```"))
		if err == nil {
			t.Fatal("Execute() = nil, want a block")
		}
		if code := exitCode(&bytes.Buffer{}, err); code != 2 {
			t.Fatalf("exit code = %d, want 2", code)
		}
	})
	t.Run("a coder report without an object exits 2", func(t *testing.T) {
		t.Parallel()
		err := run(t, input("gabo-coder", "done"))
		if err == nil {
			t.Fatal("Execute() = nil, want a block")
		}
		if code := exitCode(&bytes.Buffer{}, err); code != 2 {
			t.Fatalf("exit code = %d, want 2", code)
		}
	})
}
