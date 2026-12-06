package check

import (
	"errors"
	"strings"
	"testing"
)

// I0038 S4, D8: with the default config (credentials unset, so block) a coder
// write to a credential path, relative or absolute, is refused before it runs.
func TestWriteCredentialPathBlockedForCoder(t *testing.T) {
	t.Parallel()
	paths := []string{".env", "a/b/.env.local", "x.pem", "x.key", "secrets/y", "~/.ssh/id_ed25519",
		preRoot + "/.env", preRoot + "/a/b/.env.local", preRoot + "/secrets/y"}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			out := &fakeOutcomes{}
			got, err := runWriteHook(t, project(), configFiles{projectFile: validConfig}, "claude", out, coderWriteJSON(path), "--pre-write")
			var exit *ExitError
			if !errors.As(err, &exit) || exit.Code != ExitFailed {
				t.Fatalf("err = %v, want exit %d", err, ExitFailed)
			}
			if !strings.HasPrefix(got, "✗ credentials: ") || !strings.Contains(got, "\nnext: "+credentialRoute+"\n") {
				t.Fatalf("output = %q, want a credentials block with route %q", got, credentialRoute)
			}
			if len(out.lines) != 1 || !strings.Contains(out.lines[0], `"outcome":"blocked"`) || !strings.Contains(out.lines[0], `"lock":"credentials"`) {
				t.Fatalf("records = %q, want one blocked credentials record", out.lines)
			}
		})
	}
}

// I0038 S4, D8: .env.example at any depth, relative or absolute, is not a
// credential path, so a coder write to it is allowed and prints nothing.
func TestWriteEnvExampleAllowedForCoder(t *testing.T) {
	t.Parallel()
	paths := []string{".env.example", "a/.env.example", "a/b/c/.env.example", preRoot + "/.env.example", "README.md", "apps/cli/main.go"}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			out := &fakeOutcomes{}
			got, err := runWriteHook(t, project(), configFiles{projectFile: validConfig}, "claude", out, coderWriteJSON(path), "--pre-write")
			if err != nil || got != "" {
				t.Fatalf("err = %v, output = %q; want the write allowed silently", err, got)
			}
			if len(out.lines) != 0 {
				t.Fatalf("records = %q, want none", out.lines)
			}
		})
	}
}

// I0038 S4: credentials off, or the all-off switch, allows a credential path;
// warn records the violation and lets the write run (the mode decides as for
// the other locks).
func TestWriteCredentialLockStates(t *testing.T) {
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
			got, err := runWriteHook(t, project(), configFiles{projectFile: tt.cfg}, "claude", out, coderWriteJSON(".env"), "--pre-write")
			if err != nil || got != "" {
				t.Fatalf("err = %v, output = %q; want the write to run", err, got)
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

// I0038 S4: an absolute path under the user's home directory is judged with the
// home-relative patterns, so ~/.aws/credentials is refused whatever spelling.
func TestWriteCredentialUnderHomeBlockedForCoder(t *testing.T) {
	t.Setenv("HOME", "/home/owner")
	out := &fakeOutcomes{}
	got, err := runWriteHook(t, project(), configFiles{projectFile: validConfig}, "claude", out, coderWriteJSON("/home/owner/.aws/credentials"), "--pre-write")
	var exit *ExitError
	if !errors.As(err, &exit) || exit.Code != ExitFailed {
		t.Fatalf("err = %v, want exit %d; output %q", err, ExitFailed, got)
	}
	if !strings.HasPrefix(got, "✗ credentials: ") {
		t.Fatalf("output = %q, want a credentials block", got)
	}
}
