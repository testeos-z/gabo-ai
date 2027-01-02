package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The OpenCode plugin declares its main session with GABO_SESSION=main
// (issue #1514). This runs the real command wiring with the environment set:
// the composition root must pass GABO_SESSION to the check, or a main session
// is judged as a coder's.
func TestCheckSessionFromTheEnvironment(t *testing.T) {
	const target = ".claude/agents/x.md"
	const shell = `{"tool_input":{"command":"rm .claude/agents/x.md"}}`
	tests := []struct {
		name    string
		engine  string
		session string
		block   bool
	}{
		{name: "opencode main passes", engine: "opencode", session: "main"},
		{name: "opencode child blocks", engine: "opencode", session: "child", block: true},
		{name: "opencode unset blocks", engine: "opencode", session: "", block: true},
		{name: "pi main passes", engine: "pi", session: "main"},
		{name: "pi child blocks", engine: "pi", session: "child", block: true},
		{name: "pi unset blocks", engine: "pi", session: "", block: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("GABO_ENGINE", tt.engine)
			t.Setenv("GABO_SESSION", tt.session)
			// The project lists the agent files as human-only; the rest of the
			// config is the minimal one the outcome tests use.
			project := t.TempDir()
			cfg := strings.Replace(newOutcomeGaboYAML, "human_only_paths: [gabo.yaml]", "human_only_paths: [.claude/agents/]", 1)
			if err := os.WriteFile(filepath.Join(project, "gabo.yaml"), []byte(cfg), 0o600); err != nil {
				t.Fatal(err)
			}
			for _, c := range []struct {
				mode  string
				args  []string
				stdin string
			}{
				{mode: "--pre-command", args: []string{"--pre-command"}, stdin: shell},
				{mode: "--pre-write", args: []string{"--pre-write", target}},
			} {
				out, err := runCheckStdin(t, project, "1.2.3", c.stdin, c.args...)
				msg := out
				if err != nil {
					msg += err.Error()
				}
				code := exitOf(err)
				if tt.block {
					if code != 1 || !strings.Contains(msg, target) {
						t.Errorf("%s: exit %d, output %q; want exit 1 naming %s", c.mode, code, msg, target)
					}
					continue
				}
				if code != 0 || msg != "" {
					t.Errorf("%s: exit %d, output %q; want exit 0 and no output", c.mode, code, msg)
				}
			}
		})
	}
}

// The Pi relay sends its session facts on stdin (gabo_facts, tool_call) and
// GABO_SESSION in the environment: a write to gabo.yaml from a Pi main session
// passes, and a child or an unset session is blocked (issue #1744).
func TestCheckFactsSessionFromTheEnvironment(t *testing.T) {
	tests := []struct {
		name    string
		session string
		block   bool
	}{
		{name: "pi main passes", session: "main"},
		{name: "pi child blocks", session: "child", block: true},
		{name: "pi unset blocks", session: "", block: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("GABO_ENGINE", "pi")
			t.Setenv("GABO_SESSION", tt.session)
			project := t.TempDir()
			if err := os.WriteFile(filepath.Join(project, "gabo.yaml"), []byte(newOutcomeGaboYAML), 0o600); err != nil {
				t.Fatal(err)
			}
			facts := hookJSON(t, map[string]any{
				"gabo_facts": 1, "event": "tool_call", "engine": "pi",
				"tools": []string{"write", "edit", "bash"}, "package_version": "1.2.3",
				"target_paths": []string{"gabo.yaml"},
			})
			out, code := runPreWriteStdinIn(t, project, facts)
			if tt.block {
				if code != 1 || !strings.Contains(out, "gabo.yaml") {
					t.Fatalf("exit %d, output %q; want exit 1 naming gabo.yaml", code, out)
				}
				return
			}
			if code != 0 || strings.Contains(out, "human_only_paths") {
				t.Fatalf("exit %d, output %q; want exit 0 with no human_only_paths block", code, out)
			}
		})
	}
}

// A Pi main session lifts the coder-only rules of the write and shell calls,
// but a read of a credential path stays blocked: judgeRead builds its call
// without the session (issue #1744, verification of 9d20058b).
func TestCheckFactsReadCredentialBlocksMainSession(t *testing.T) {
	t.Setenv("GABO_ENGINE", "pi")
	t.Setenv("GABO_SESSION", "main")
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "gabo.yaml"), []byte(newOutcomeGaboYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	facts := hookJSON(t, map[string]any{
		"gabo_facts": 1, "event": "tool_call", "engine": "pi",
		"tools": []string{"read", "bash"}, "package_version": "1.2.3",
		"target_paths": []string{".env"}, "operation": "read",
	})
	out, code := runPreWriteStdinIn(t, project, facts)
	if code != 1 || !strings.Contains(out, ".env") {
		t.Fatalf("read of .env from a Pi main session: exit %d, output %q; want exit 1 naming .env", code, out)
	}
}
