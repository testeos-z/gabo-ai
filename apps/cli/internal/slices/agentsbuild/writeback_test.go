package agentsbuild_test

import (
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild/agentsbuildtest"
)

// forgetfulLock is a lock store that counts its saves and reads back nothing,
// as a store that loses its write would.
type forgetfulLock struct{ saves int }

func (f *forgetfulLock) Load() ([]agentslock.Row, error) { return nil, nil }

func (f *forgetfulLock) Save([]agentslock.Row) error {
	f.saves++
	return nil
}

// linkRow is the lock row of a link at path to target, in the shape the
// build writes (intent 0047 S12): agent "-" and the hash of the target.
func linkRow(path, engine, target string) agentslock.Row {
	return agentslock.Row{
		Path: path, Engine: engine, Agent: "-", GaboVersion: "0.22.2",
		RecipeHash: agentslock.Hash(nil), SHA256: agentslock.Hash([]byte(target)),
	}
}

// seedLock writes the lock file of p with rows.
func seedLock(t *testing.T, p *agentsbuildtest.Project, rows ...agentslock.Row) {
	t.Helper()
	data, err := agentslock.Encode(rows)
	if err != nil {
		t.Fatal(err)
	}
	p.Tree[agentslock.Path] = &fstest.MapFile{Data: data, Mode: 0o644}
}

// S12: a written file that reads back differently fails the build, naming the
// path, and the lock is not saved.
func TestApplyReadsBackWrites(t *testing.T) {
	t.Parallel()
	const path = ".claude/agents/gabo-worker-coder.md"
	p := project(nil)
	p.Mangle = map[string][]byte{path: []byte("not what was written")}
	lock := &forgetfulLock{}
	_, err := agentsbuild.NewUseCase(p.Tree, p, lock, fakes(), "1").Run("")
	if err == nil || !strings.Contains(err.Error(), path) {
		t.Fatalf("Run error = %v, want a read-back failure naming %s", err, path)
	}
	if lock.saves != 0 {
		t.Fatalf("the lock was saved %d time(s) after a read-back mismatch", lock.saves)
	}
}

// S12: a link that reads back as a file, not as its target, fails the build
// naming the link.
func TestApplyReadsBackLinks(t *testing.T) {
	t.Parallel()
	const link = ".claude/skills/gabo-coder"
	p := project(nil)
	p.Mangle = map[string][]byte{link: []byte("../../.gabo/skills/gabo-coder")}
	lock := &forgetfulLock{}
	_, err := agentsbuild.NewUseCase(p.Tree, p, lock, fakes(), "1").Run("")
	if err == nil || !strings.Contains(err.Error(), link) {
		t.Fatalf("Run error = %v, want a read-back failure naming %s", err, link)
	}
	if lock.saves != 0 {
		t.Fatalf("the lock was saved %d time(s) after a link read-back mismatch", lock.saves)
	}
}

// S12: the lock reads back what it wrote; a store that returns other rows
// fails the build, naming the lock.
func TestApplyFailsWhenALockReadBackDiffers(t *testing.T) {
	t.Parallel()
	p := project(nil)
	lock := &forgetfulLock{}
	_, err := agentsbuild.NewUseCase(p.Tree, p, lock, fakes(), "1").Run("")
	if err == nil || !strings.Contains(err.Error(), agentslock.Path) {
		t.Fatalf("Run error = %v, want a lock read-back failure", err)
	}
	if lock.saves != 1 {
		t.Fatalf("the lock was saved %d time(s), want 1", lock.saves)
	}
}

// S12: a link row written in another shape (another engine, another hash) is
// rewritten by the next build to the shape of intent 0047: agent "-", engine
// shared for .agents/skills, and the hash of the link target.
func TestLinkRowsAreRewrittenToTheSharedShape(t *testing.T) {
	t.Parallel()
	const link, target = ".agents/skills/gabo-coder", "../../.gabo/skills/gabo-coder"
	p := project(nil)
	build(t, p, "")
	list, err := agentslock.Parse([]byte(content(p, agentslock.Path)))
	if err != nil {
		t.Fatal(err)
	}
	for i := range list {
		if list[i].Path == link && list[i].Agent == "-" {
			list[i].Engine, list[i].SHA256 = "opencode", agentslock.Hash([]byte("elsewhere"))
		}
	}
	seedLock(t, p, list...)
	build(t, p, "")
	row := rows(t, p)[link+"#-"]
	if row.Engine != "shared" || row.Agent != "-" || row.SHA256 != agentslock.Hash([]byte(target)) {
		t.Fatalf("link row after the build = %+v", row)
	}
}

// S23: a build deletes a gabo link only when its lock row and its bytes prove
// gabo owns it. An edited link, a link to a target outside the project, a link
// with no lock row and a directory are kept and reported, and keep their rows
// when they have one.
func TestRemovesOnlyOwnedPieces(t *testing.T) {
	t.Parallel()
	const (
		target      = "../../.gabo/skills/gabo-coder"
		outside     = "../../../../outside/gabo-outside"
		owned       = ".pi/skills/gabo-owned"
		edited      = ".pi/skills/gabo-edited"
		escapes     = ".pi/skills/gabo-escapes"
		unlisted    = ".pi/skills/gabo-unlisted"
		dir         = ".pi/skills/gabo-dir"
		unlistedDir = ".pi/skills/gabo-unlisted-dir"
	)
	p := project(nil)
	link(p, owned, target)
	link(p, edited, "../../.gabo/skills/gabo-cycle")
	link(p, escapes, outside)
	link(p, unlisted, target)
	p.Tree[dir] = &fstest.MapFile{Mode: fs.ModeDir | 0o755}
	p.Tree[unlistedDir] = &fstest.MapFile{Mode: fs.ModeDir | 0o755}
	seedLock(t, p,
		linkRow(owned, "pi", target),
		linkRow(edited, "pi", target),
		linkRow(escapes, "pi", outside),
		linkRow(dir, "pi", target),
	)

	set := build(t, p, "")
	if p.Tree[owned] != nil || !slices.Contains(set.Removals, owned) || !slices.Contains(p.Removals, owned) {
		t.Fatalf("owned link not removed: removals = %v / %v", set.Removals, p.Removals)
	}
	for _, kept := range []string{edited, escapes, unlisted, dir, unlistedDir} {
		if slices.Contains(set.Removals, kept) || p.Tree[kept] == nil {
			t.Errorf("%s was removed; removals = %v", kept, set.Removals)
		}
	}
	for _, note := range []string{
		edited + " edited since the last build; left unchanged",
		escapes + " leaves the project; left unchanged",
		dir + " is not a link; left unchanged",
		unlisted + " is not in agents.lock; left unchanged",
		unlistedDir + " is not in agents.lock; left unchanged",
	} {
		if !hasNote(set, note) {
			t.Errorf("notes = %v, want %q", set.Notes, note)
		}
	}
	for _, kept := range []string{edited, escapes} {
		if _, ok := rows(t, p)[kept+"#-"]; !ok {
			t.Errorf("kept %s lost its lock row", kept)
		}
	}
}
