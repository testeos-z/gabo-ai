package check

import (
	"strings"
	"testing"
)

// I0038 S4 (T3): a coder shell command that reads or writes a credential path is
// refused with the credentials lock on; the message names the lock and prints the
// route of the write path.
func TestJudgeShellCredentialPathBlockedForCoder(t *testing.T) {
	t.Parallel()
	commands := []string{"cat .env", "cp x.pem /tmp/", "echo k > secrets/y", "cat secrets/y", "cat ~/.ssh/id_ed25519", "cat $HOME/.aws/credentials", "cat \"$D/x.pem\"", "cat " + preRoot + "/.env"}
	for _, command := range commands {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			out := &fakeOutcomes{}
			v, err := judgeShell(t, configFiles{projectFile: validConfig}, "claude", "a1", command, out)
			if err != nil {
				t.Fatalf("JudgeShell() error = %v", err)
			}
			if v.Exit != ExitFailed || !strings.HasPrefix(v.Out, "✗ credentials: ") || !strings.Contains(v.Out, "\nnext: "+credentialRoute+"\n") {
				t.Fatalf("verdict = %+v, want a blocked credentials message with route %q", v, credentialRoute)
			}
			if len(out.lines) != 1 || !strings.Contains(out.lines[0], `"outcome":"blocked"`) || !strings.Contains(out.lines[0], `"lock":"credentials"`) {
				t.Fatalf("records = %q, want one blocked credentials record", out.lines)
			}
		})
	}
}

// I0038 S4, D8: .env.example is not a credential path, so a coder shell command
// that reads it runs and prints nothing.
func TestJudgeShellEnvExampleAllowed(t *testing.T) {
	t.Parallel()
	commands := []string{"cat .env.example", "cat a/b/.env.example", "cp " + preRoot + "/.env.example out.txt"}
	for _, command := range commands {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			out := &fakeOutcomes{}
			v, err := judgeShell(t, configFiles{projectFile: validConfig}, "claude", "a1", command, out)
			if err != nil || v.Exit != 0 || v.Out != "" {
				t.Fatalf("verdict = %+v, err = %v; want the call to run silently", v, err)
			}
			if len(out.lines) != 0 {
				t.Fatalf("records = %q, want none", out.lines)
			}
		})
	}
}

// I0038 S4: credentials off, or the all-off switch, runs a credential read; warn
// records the violation and lets the call run (the mode decides as for the other locks).
func TestJudgeShellCredentialLockStates(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		cfg     string
		outcome string
	}{
		{name: "credentials off", cfg: validConfig + "locks:\n  credentials: off\n"},
		{name: "all locks disabled", cfg: validConfig + "locks:\n  enabled: false\n"},
		{name: "credentials warn", cfg: validConfig + "locks:\n  credentials: warn\n", outcome: `"outcome":"warned"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			out := &fakeOutcomes{}
			v, err := judgeShell(t, configFiles{projectFile: tt.cfg}, "claude", "a1", "cat .env", out)
			if err != nil || v.Exit != 0 || v.Out != "" {
				t.Fatalf("verdict = %+v, err = %v; want the call to run", v, err)
			}
			if tt.outcome == "" {
				if len(out.lines) != 0 {
					t.Fatalf("records = %q, want none", out.lines)
				}
				return
			}
			if len(out.lines) != 1 || !strings.Contains(out.lines[0], tt.outcome) || !strings.Contains(out.lines[0], `"lock":"credentials"`) {
				t.Fatalf("records = %q, want one %s credentials record", out.lines, tt.outcome)
			}
		})
	}
}

// I0038 S4: the credentials judgment keeps the coder-only gate of the shell
// judgment: a subagent call is judged, a main session of claude or codex is not.
func TestJudgeShellCredentialSessionKind(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		engine  string
		agentID string
		blocked bool
	}{
		{name: "claude subagent", engine: "claude", agentID: "a1", blocked: true},
		{name: "claude main session", engine: "claude", blocked: false},
		{name: "codex subagent", engine: "codex", agentID: "a1", blocked: true},
		{name: "codex main session", engine: "codex", blocked: false},
		{name: "opencode main session", engine: "opencode", blocked: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			out := &fakeOutcomes{}
			v, err := judgeShell(t, configFiles{projectFile: validConfig}, tt.engine, tt.agentID, "cat .env", out)
			if err != nil {
				t.Fatalf("JudgeShell() error = %v", err)
			}
			if got := v.Exit == ExitFailed; got != tt.blocked {
				t.Fatalf("verdict = %+v, want blocked = %v", v, tt.blocked)
			}
		})
	}
}

// I0038 S4, differential: an unrelated command gives the same verdict under Claude
// Code, Codex and OpenCode with the credentials lock on as with it off, the base
// commit's result, and records no credentials decision.
func TestJudgeShellUnrelatedCommandsMatchBase(t *testing.T) {
	t.Parallel()
	commands := []string{"go -C apps/cli test ./...", "ls -la", "git status", "cat README.md", "echo hi > out.txt", "grep -n func main.go", "cat .env.example", "git push origin main", "rm -rf build"}
	off := validConfig + "locks:\n  credentials: off\n"
	for _, engine := range []string{"claude", "codex", "opencode"} {
		for _, agentID := range []string{"", "a1"} {
			for _, command := range commands {
				base := &fakeOutcomes{}
				baseV, err := judgeShell(t, configFiles{projectFile: off}, engine, agentID, command, base)
				if err != nil {
					t.Fatalf("base JudgeShell(%q) error = %v", command, err)
				}
				now := &fakeOutcomes{}
				nowV, err := judgeShell(t, configFiles{projectFile: validConfig}, engine, agentID, command, now)
				if err != nil {
					t.Fatalf("JudgeShell(%q) error = %v", command, err)
				}
				if nowV != baseV {
					t.Fatalf("%s agent %q %q: verdict = %+v, base = %+v", engine, agentID, command, nowV, baseV)
				}
				for _, line := range now.lines {
					if strings.Contains(line, `"lock":"credentials"`) {
						t.Fatalf("%s %q: credentials record %q on an unrelated command", engine, command, line)
					}
				}
			}
		}
	}
}

// I0038 S4, T3 (verifier finding): an echo or printf operand is printed, not read,
// so a coder shell command that prints a credential name runs silently. A
// redirection of the same command still writes the path and is refused.
func TestJudgeShellPrintedCredentialNameIsNotRead(t *testing.T) {
	t.Parallel()
	for _, command := range []string{"echo .env", "printf '%s\\n' secrets/y"} {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			out := &fakeOutcomes{}
			v, err := judgeShell(t, configFiles{projectFile: validConfig}, "claude", "a1", command, out)
			if err != nil || v.Exit != 0 || v.Out != "" || len(out.lines) != 0 {
				t.Fatalf("verdict = %+v, err = %v, records = %q; want the print to run silently", v, err, out.lines)
			}
		})
	}
	out := &fakeOutcomes{}
	v, err := judgeShell(t, configFiles{projectFile: validConfig}, "claude", "a1", "echo k > .env", out)
	if err != nil || v.Exit != ExitFailed || !strings.HasPrefix(v.Out, "✗ credentials: ") {
		t.Fatalf("verdict = %+v, err = %v; want the redirection to .env refused", v, err)
	}
}
