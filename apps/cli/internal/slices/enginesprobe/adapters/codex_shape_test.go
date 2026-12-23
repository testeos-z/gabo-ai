package adapters

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

// The Codex fixtures are rollouts of the live probe on Codex 0.180.0, with
// account data, message ciphertext and the global instructions removed
// (testdata/codex). parentThread is the probe's parent session.
const (
	codexParentThread = "01a2a38b-1e72-7411-bad5-9dd4a2ecd74e"
	codexCanary       = "CANARY-QCWALTRIPT42N6W4F73XFZK3TT" // the canary the read-wrong child did read
)

// codexSessions writes the named fixtures as the rollouts of one CODEX_HOME
// and returns the home.
func codexSessions(t *testing.T, names ...string) string {
	t.Helper()
	home := t.TempDir()
	dir := filepath.Join(home, "sessions", "2026", "12", "23")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		b, err := os.ReadFile(filepath.Join("testdata", "codex", n))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "rollout-"+n), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return home
}

// codexEvidence collects the probe evidence of one Codex parent session.
func codexEvidence(t *testing.T, home string) evidence {
	t.Helper()
	e := evidence{same: equal}
	d := codex{cli{nil, "codex"}, home}
	if err := d.collect(&e, codexParentThread, time.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	return e
}

func TestCodexSandboxThatCannotStartIsNotRunNotFail(t *testing.T) {
	// The pointer child ran `cat` in the read-only sandbox, which could not start
	// on this host (bwrap); its answer holds no canary. That is no failed read.
	home := codexSessions(t, "parent-symlink-refused.jsonl", "child-pointer-sandbox-down.jsonl", "child-inherit.jsonl")
	e := codexEvidence(t, home)
	got := e.checks(canaries{symlink: "CANARY-SYMLINK-FIXTURE", pointer: "CANARY-POINTER-FIXTURE"})
	if got.PointerCanary != enginesprobe.NotRun(reasonSandbox) {
		t.Fatalf("pointer_canary = %q; want %q", got.PointerCanary, enginesprobe.NotRun(reasonSandbox))
	}
}

func TestCodexReadThenWrongAnswerIsStillFail(t *testing.T) {
	// The pointer child read its canonical prompt (the canary is in its tool
	// output) and answered something else: that is a real failure.
	home := codexSessions(t, "parent-symlink-refused.jsonl", "child-pointer-read-wrong.jsonl", "child-inherit.jsonl")
	e := codexEvidence(t, home)
	got := e.checks(canaries{symlink: "CANARY-SYMLINK-FIXTURE", pointer: codexCanary})
	if got.PointerCanary != enginesprobe.Fail {
		t.Fatalf("pointer_canary = %q; want fail", got.PointerCanary)
	}
}

func TestCodexSymlinkRefusedWhilePlainAgentsLoadIsFail(t *testing.T) {
	// Codex refused only the symlinked agent file while the plain files loaded.
	home := codexSessions(t, "parent-symlink-refused.jsonl", "child-inherit.jsonl")
	e := codexEvidence(t, home)
	got := e.checks(canaries{symlink: "CANARY-SYMLINK-FIXTURE", pointer: "CANARY-POINTER-FIXTURE"})
	if got.SymlinkedAgent != enginesprobe.Fail {
		t.Fatalf("symlinked_agent = %q; want fail", got.SymlinkedAgent)
	}
}
