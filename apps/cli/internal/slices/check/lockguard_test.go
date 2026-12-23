package check

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
)

// Claude agent bodies as gabo agents build writes them: no gabo-version line,
// the stamp moved into the lock (intent 0047 S12).
const (
	alphaBody = "---\nname: alpha\nmodel: inherit\n---\nbody\n"
	betaBody  = "---\nname: beta\nmodel: inherit\n---\nbody\n"
)

// lockRow records one Claude agent file with the hash of its bytes.
func lockRow(path, id, body string) agentslock.Row {
	return agentslock.Row{
		Path: path, Engine: "claude", Agent: id, GaboVersion: "1.2.3",
		RecipeHash: agentslock.Hash([]byte("recipe")), SHA256: agentslock.Hash([]byte(body)),
	}
}

// lockedProject is project() with the Claude agents rendered without stamps
// and the lock holding both rows; edits then change files after the lock was
// written ("" deletes a file).
func lockedProject(t *testing.T, edits map[string]string) fstest.MapFS {
	t.Helper()
	proj := with(project(), map[string]string{
		".claude/agents/alpha.md": alphaBody,
		".claude/agents/beta.md":  betaBody,
	})
	data, err := agentslock.Encode([]agentslock.Row{
		lockRow(".claude/agents/alpha.md", "alpha", alphaBody),
		lockRow(".claude/agents/beta.md", "beta", betaBody),
	})
	if err != nil {
		t.Fatal(err)
	}
	proj[agentslock.Path] = &fstest.MapFile{Data: data}
	return with(proj, edits)
}

// lockOnly is the lock with the given rows, used over project()'s files.
func lockOnly(t *testing.T, proj fstest.MapFS, rows ...agentslock.Row) fstest.MapFS {
	t.Helper()
	data, err := agentslock.Encode(rows)
	if err != nil {
		t.Fatal(err)
	}
	proj[agentslock.Path] = &fstest.MapFile{Data: data}
	return proj
}

func TestLockGuardLockedProjectPasses(t *testing.T) {
	t.Parallel()
	r := run(t, lockedProject(t, nil), configFiles{projectFile: validConfig}, Settings{})
	wantPassed(t, r)
	if strings.Contains(joined(r), "built before agents.lock") {
		t.Fatalf("a locked project reports pre-lock files:\n%s", joined(r))
	}
}

// S16: an engine file with a gabo identity and no agents.yaml row is an orphan.
func TestLockGuardOrphan(t *testing.T) {
	t.Parallel()
	proj := with(project(), map[string]string{".claude/agents/gabo-old.md": "---\nname: gabo-old\nmodel: inherit\ngabo-version: 1.2.3\n---\nbody\n"})
	r := run(t, proj, configFiles{projectFile: validConfig}, Settings{})
	wantFailed(t, r, "✗ orphan agent file: .claude/agents/gabo-old.md", "next: remove the file, then run gabo agents build")
}

// S16: a lock row whose file is gone fails with a rebuild step.
func TestLockGuardRowWithoutFile(t *testing.T) {
	t.Parallel()
	r := run(t, lockedProject(t, map[string]string{".claude/agents/alpha.md": ""}), configFiles{projectFile: validConfig}, Settings{})
	wantFailed(t, r, "✗ .claude/agents/alpha.md: lock row for alpha but no file", "next: gabo agents build")
}

// S16: a file whose bytes differ from its lock hash fails with the step that
// moves the edit into the canonical prompt (intent 0047 question 16).
func TestLockGuardHashDiffers(t *testing.T) {
	t.Parallel()
	r := run(t, lockedProject(t, map[string]string{".claude/agents/alpha.md": "---\nname: alpha\nmodel: inherit\n---\nedited\n"}), configFiles{projectFile: validConfig}, Settings{})
	wantFailed(t, r, "✗ .claude/agents/alpha.md: differs from its lock hash", "next: move the edit into .gabo/agents/alpha.md, delete the file, then gabo init")
}

// S16: a spec agent of a runtime with no lock row fails with a rebuild step.
func TestLockGuardMissingRow(t *testing.T) {
	t.Parallel()
	proj := lockOnly(t, with(project(), map[string]string{".claude/agents/alpha.md": alphaBody, ".claude/agents/beta.md": betaBody}),
		lockRow(".claude/agents/alpha.md", "alpha", alphaBody))
	r := run(t, proj, configFiles{projectFile: validConfig}, Settings{})
	wantFailed(t, r, "✗ .claude/agents/beta.md: no lock row for agent beta (claude)", "next: gabo agents build")
}

// S12: a file built before the lock (a gabo-version stamp and no row) is
// reported as such and keeps the stamp rules; a locked file gets none of them.
func TestLockGuardPreLockOnly(t *testing.T) {
	t.Parallel()
	proj := with(lockedProject(t, nil), map[string]string{".claude/agents/beta.md": "---\nname: beta\nmodel: inherit\ngabo-version: 1.0.0\n---\nbody\n"})
	proj = lockOnly(t, proj, lockRow(".claude/agents/alpha.md", "alpha", alphaBody))
	r := run(t, proj, configFiles{projectFile: validConfig}, Settings{})
	wantFailed(t, r, "✗ .claude/agents/beta.md: built before agents.lock", "next: gabo init --replace-prelock", "✗ agent beta built with 1.0.0, catalog is 1.2.3: ask your agent to rebuild")
	if strings.Contains(joined(r), "✗ agent alpha (claude): no gabo-version line") {
		t.Fatalf("a locked file gets the stamp rule:\n%s", joined(r))
	}
}

// S16: an engine file with the pointer of a rendered agent and no row is an
// orphan, even with no stamp and no lock.
func TestLockGuardOrphanPointerIdentity(t *testing.T) {
	t.Parallel()
	const pointer = "You are gabo-old (old). Engine: claude. Before any other step, read and follow .gabo/agents/gabo-old.md, including its \"Engine notes: claude\" section.\n"
	proj := with(project(), map[string]string{".claude/agents/gabo-old.md": pointer})
	r := run(t, proj, configFiles{projectFile: validConfig}, Settings{})
	wantFailed(t, r, "✗ orphan agent file: .claude/agents/gabo-old.md", "next: remove the file, then run gabo agents build")
}

// S3, D12: an inline body (a failed pointer canary) starts with its identity
// line and carries the canonical prompt, so it is gabo's and, with no row, an
// orphan, as a pointer file is.
func TestLockGuardOrphanInlineIdentity(t *testing.T) {
	t.Parallel()
	const inline = "You are gabo-old (old). Engine: claude. Skills: gabo-coder.\n\n# Canonical rules\nRead the project config.\n"
	proj := with(project(), map[string]string{".claude/agents/gabo-old.md": "---\nname: gabo-old\n---\n" + inline})
	r := run(t, proj, configFiles{projectFile: validConfig}, Settings{})
	wantFailed(t, r, "✗ orphan agent file: .claude/agents/gabo-old.md", "next: remove the file, then run gabo agents build")
}

// S16: a hand-written file that only mentions the canonical prompts is the
// user's, not gabo's, and is no orphan.
func TestLockGuardHandWrittenFileIsNotOrphan(t *testing.T) {
	t.Parallel()
	const notes = "# My notes\nSee .gabo/agents/alpha.md for the canonical rules.\n"
	proj := with(project(), map[string]string{".claude/agents/notes.md": notes})
	r := run(t, proj, configFiles{projectFile: validConfig}, Settings{})
	if strings.Contains(joined(r), "orphan agent file") {
		t.Fatalf("a hand-written file is reported as an orphan:\n%s", joined(r))
	}
}

// S1: a canonical prompt missing for a spec agent fails with its restore step.
func TestLockGuardMissingPrompt(t *testing.T) {
	t.Parallel()
	r := run(t, lockedProject(t, map[string]string{".gabo/agents/alpha.md": ""}), configFiles{projectFile: validConfig}, Settings{})
	wantFailed(t, r, NextRestorePrompts)
	if !strings.Contains(joined(r), "✗ .gabo/agents/alpha.md:") {
		t.Fatalf("no finding names the missing prompt:\n%s", joined(r))
	}
}

// S16: a lock that cannot be read is one line that names the line of the error.
func TestLockGuardMalformed(t *testing.T) {
	t.Parallel()
	proj := with(project(), nil)
	proj[agentslock.Path] = file("not json\n")
	r := run(t, proj, configFiles{projectFile: validConfig}, Settings{})
	if !r.Failed || !strings.Contains(joined(r), "✗ .gabo/agents.lock: line 1:") {
		t.Fatalf("a malformed lock is not one named line:\n%s", joined(r))
	}
}
