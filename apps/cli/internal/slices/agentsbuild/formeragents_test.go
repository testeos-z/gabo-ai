package agentsbuild_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
)

// Intent 0047 S23 e: the agent files two former runtime skills wrote, gabo-cycle
// and gabo-reviewer under .claude/agents and .opencode/agents, are removed only
// while untouched; the rest of S15 decides the others.
const (
	formerCycle    = ".claude/agents/gabo-cycle.md"
	formerReviewer = ".opencode/agents/gabo-reviewer.md"
	formerBody     = "old former body\n"
	formerStamped  = "---\nname: gabo-cycle\ngabo-version: 0.22.0\n---\nold former body\n"
)

// An untouched former agent file with its lock row is removed, and its row is
// dropped from the lock the build writes.
func TestFormerAgentFileWithLockRowIsRemovedWhenUntouched(t *testing.T) {
	t.Parallel()
	row := migRow(formerCycle, "gabo-cycle", formerBody)
	p := project(map[string]string{formerCycle: formerBody, agentslock.Path: migLock(t, row)})
	m := migrate(t, p, agentsbuild.MigrateOptions{Stamp: migStamp})
	if !slices.Equal(m.Set.Removals, []string{formerCycle}) {
		t.Fatalf("removals = %v, want [%s]", m.Set.Removals, formerCycle)
	}
	if len(m.Kept) != 0 || len(m.Blocking) != 0 {
		t.Errorf("kept = %v, blocking = %v; want none", m.Kept, m.Blocking)
	}
	for _, r := range m.Set.Rows() {
		if r.Path == formerCycle {
			t.Errorf("the lock still holds a row for the removed %s", formerCycle)
		}
	}
}

// An edited former agent file is kept, reported and blocks the run (D16).
func TestFormerAgentFileEditedIsKeptAndBlocks(t *testing.T) {
	t.Parallel()
	row := migRow(formerReviewer, "gabo-reviewer", formerBody)
	p := project(map[string]string{formerReviewer: "edited by hand\n", agentslock.Path: migLock(t, row)})
	m := migrate(t, p, agentsbuild.MigrateOptions{Stamp: migStamp, ReplacePrelock: true})
	if slices.Contains(m.Set.Removals, formerReviewer) {
		t.Fatal("an edited former agent file was removed")
	}
	if !slices.Contains(m.Blocking, formerReviewer) {
		t.Fatalf("blocking = %v, want %s", m.Blocking, formerReviewer)
	}
	if want := formerReviewer + " edited since the last build; left unchanged"; !slices.Contains(m.Set.Notes, want) {
		t.Fatalf("notes = %v, want %q", m.Set.Notes, want)
	}
}

// A stamped former agent file with no lock row is pre-lock (S15): kept and
// blocking without the flag; with the flag it is copied to the backup folder
// and removed.
func TestFormerPrelockAgentFileNeedsReplacePrelock(t *testing.T) {
	t.Parallel()
	p := project(map[string]string{formerCycle: formerStamped})
	kept := migrate(t, p, agentsbuild.MigrateOptions{Stamp: migStamp})
	if slices.Contains(kept.Set.Removals, formerCycle) || !slices.Contains(kept.Blocking, formerCycle) {
		t.Fatalf("without the flag: removals = %v, blocking = %v; want kept and blocking", kept.Set.Removals, kept.Blocking)
	}
	if _, ok := kept.Backup[formerCycle]; ok {
		t.Errorf("without the flag a backup was made")
	}
	replaced := migrate(t, p, agentsbuild.MigrateOptions{Stamp: migStamp, ReplacePrelock: true})
	if !slices.Contains(replaced.Set.Removals, formerCycle) {
		t.Fatalf("with the flag: removals = %v, want %s", replaced.Set.Removals, formerCycle)
	}
	if got := string(replaced.Backup[formerCycle]); got != formerStamped {
		t.Errorf("backup = %q, want the old bytes", got)
	}
}

// A former name with no lock row and no gabo-version stamp is not gabo's: it is
// left unchanged with a warning and does not block.
func TestFormerAgentFileWithoutStampIsLeft(t *testing.T) {
	t.Parallel()
	p := project(map[string]string{formerCycle: migUnstamp})
	m := migrate(t, p, agentsbuild.MigrateOptions{Stamp: migStamp, ReplacePrelock: true})
	if slices.Contains(m.Set.Removals, formerCycle) || len(m.Blocking) != 0 {
		t.Fatalf("removals = %v, blocking = %v; want the unstamped file left", m.Set.Removals, m.Blocking)
	}
	if !slices.ContainsFunc(m.Set.Notes, func(n string) bool {
		return strings.HasPrefix(n, formerCycle+" is not in agents.lock and has no gabo-version stamp")
	}) {
		t.Errorf("notes = %v, want the unstamped warning", m.Set.Notes)
	}
}

// A former name that is a link is never followed or removed by this step.
func TestFormerAgentFileSymlinkIsLeft(t *testing.T) {
	t.Parallel()
	p := project(nil)
	if err := p.Link(formerCycle, "/etc/passwd"); err != nil {
		t.Fatal(err)
	}
	m := migrate(t, p, agentsbuild.MigrateOptions{Stamp: migStamp, ReplacePrelock: true})
	if slices.Contains(m.Set.Removals, formerCycle) {
		t.Fatalf("a link %s was removed", formerCycle)
	}
}
