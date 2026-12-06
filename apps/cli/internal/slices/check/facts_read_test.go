package check

import (
	"errors"
	"strings"
	"testing"
)

// piToolCall is a Pi tool_call facts object for one target; operation is the
// optional gabo_facts operation field (I0038 S5, D7), omitted when empty.
func piToolCall(operation, path string) string {
	field := ""
	if operation != "" {
		field = `"operation":"` + operation + `",`
	}
	return `{"gabo_facts":1,"event":"tool_call","engine":"pi","tools":["read","bash","edit","write"],` + field + `"target_paths":["` + path + `"]}`
}

// factsExitCode is the exit code of a command run; 0 when it returned no error.
func factsExitCode(err error) int {
	var exit *ExitError
	if errors.As(err, &exit) {
		return exit.Code
	}
	if err != nil {
		return -1
	}
	return 0
}

// I0038 S5: a Pi read of a credential path is refused by the credentials lock
// before it runs, relative or absolute, with the lock on (the default).
func TestJudgeFactsReadCredentialBlocked(t *testing.T) {
	t.Parallel()
	for _, path := range []string{".env", "a/b/.env.local", "x.pem", preRoot + "/.env"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			out := &fakeOutcomes{}
			got, err := runWriteHook(t, project(), configFiles{projectFile: validConfig}, "pi", out, piToolCall("read", path), "--pre-write")
			if factsExitCode(err) != ExitFailed {
				t.Fatalf("err = %v, want exit %d", err, ExitFailed)
			}
			if !strings.Contains(got, "✗ credentials: a coder read of the credential path ") || !strings.Contains(got, "is blocked") {
				t.Fatalf("output = %q, want a credentials block naming the read", got)
			}
			if len(out.lines) != 1 || !strings.Contains(out.lines[0], `"outcome":"blocked"`) || !strings.Contains(out.lines[0], `"lock":"credentials"`) {
				t.Fatalf("records = %q, want one blocked credentials record", out.lines)
			}
		})
	}
}

// I0038 S5, D7: a read never triggers the write-only locks. A read of gabo.yaml,
// of a human-only path and of a test file, and of an unrelated path, is allowed.
func TestJudgeFactsReadAllowed(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"README.md", "apps/cli/main.go", "gabo.yaml", ".github/workflows/ci.yml", "apps/cli/internal/x_test.go", ".pi/agents/gabo-coder.md"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			out := &fakeOutcomes{}
			got, err := runWriteHook(t, project(), configFiles{projectFile: validConfig}, "pi", out, piToolCall("read", path), "--pre-write")
			if err != nil || got != `{"notify":[],"block":null}`+"\n" {
				t.Fatalf("err = %v, output = %q; want the read allowed", err, got)
			}
			if len(out.lines) != 0 {
				t.Fatalf("records = %q, want none", out.lines)
			}
		})
	}
}

// I0038 S5, D7: the same paths as writes keep the write-only verdicts: a write,
// an edit or a payload without the field to a human-only path is still blocked,
// and a credential path is blocked whatever the operation.
func TestJudgeFactsWritesKeepTheirVerdicts(t *testing.T) {
	t.Parallel()
	for _, op := range []string{"", "write", "edit"} {
		for _, path := range []string{".github/workflows/ci.yml", ".env"} {
			t.Run(op+" "+path, func(t *testing.T) {
				t.Parallel()
				out := &fakeOutcomes{}
				got, err := runWriteHook(t, project(), configFiles{projectFile: validConfig}, "pi", out, piToolCall(op, path), "--pre-write")
				if factsExitCode(err) != ExitFailed || !strings.Contains(got, "✗ ") {
					t.Fatalf("err = %v, output = %q; want the write blocked", err, got)
				}
			})
		}
	}
}

// I0038 S5: the credentials lock off lets a Pi read of a credential path run.
func TestJudgeFactsReadCredentialLockOff(t *testing.T) {
	t.Parallel()
	cfg := validConfig + "locks:\n  credentials: off\n"
	out := &fakeOutcomes{}
	got, err := runWriteHook(t, project(), configFiles{projectFile: cfg}, "pi", out, piToolCall("read", ".env"), "--pre-write")
	if err != nil || got != `{"notify":[],"block":null}`+"\n" || len(out.lines) != 0 {
		t.Fatalf("err = %v, output = %q, records = %q; want the read allowed", err, got, out.lines)
	}
}

// I0038 S5, D7: an operation other than read, write or edit, or one that is not
// a string, is a usage error (exit 2), never a silent pass.
func TestJudgeFactsOperationValues(t *testing.T) {
	t.Parallel()
	for _, field := range []string{`"operation":"delete",`, `"operation":1,`, `"operation":null,`} {
		t.Run(field, func(t *testing.T) {
			t.Parallel()
			stdin := `{"gabo_facts":1,"event":"tool_call","engine":"pi","tools":["read"],` + field + `"target_paths":["README.md"]}`
			_, err := runWriteHook(t, project(), configFiles{projectFile: validConfig}, "pi", &fakeOutcomes{}, stdin, "--pre-write")
			if factsExitCode(err) != ExitUsage {
				t.Fatalf("err = %v, want exit %d", err, ExitUsage)
			}
		})
	}
}

// I0038 S5, D7: a read of an existing tracked test file is not judged by the
// test_files warning, so it appends no record; the same path as an edit is
// recorded as warned (the control that shows the lock is live).
func TestJudgeFactsReadTestFileNotWarned(t *testing.T) {
	t.Parallel()
	allowed := `{"notify":[],"block":null}` + "\n"
	base := &fakeBase{tracked: map[string]bool{"foo_test.go": true}}
	read := &fakeOutcomes{}
	got, err := runTestWriteHook(t, configFiles{projectFile: validConfig}, base, read, "pi", piToolCall("read", "foo_test.go"))
	if err != nil || got != allowed || len(read.lines) != 0 {
		t.Fatalf("read: err = %v, output = %q, records = %q; want the read allowed with no record", err, got, read.lines)
	}
	edit := &fakeOutcomes{}
	got, err = runTestWriteHook(t, configFiles{projectFile: validConfig}, base, edit, "pi", piToolCall("edit", "foo_test.go"))
	if err != nil || got != allowed || len(edit.lines) != 1 || !strings.Contains(edit.lines[0], `"outcome":"warned"`) || !strings.Contains(edit.lines[0], `"lock":"test_files"`) {
		t.Fatalf("edit: err = %v, output = %q, records = %q; want one warned test_files record", err, got, edit.lines)
	}
}
