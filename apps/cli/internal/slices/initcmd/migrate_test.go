package initcmd

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild/agentsbuildtest"
)

const (
	migGabo = "runtimes:\n  coder: claude\n  reviewer: session\n  assistant: claude\n" +
		"repo:\n  name: acme/app\n  integration_branch: dev\n" +
		"review:\n  checks: [\"true\"]\n  human_only_paths: [gabo.yaml]\ncoder:\n  login: bot\nparallelism: 1\n" +
		"slots:\n  tasks:\n    adapter: .gabo/skills/tasks/SKILL.md\n"
	migSpec = `agents:
  - id: gabo-worker-coder
    role: Codes one task.
    skills: [gabo-coder]
    tools: [read, shell]
    launched_by: main-session
    template: agents/gabo-worker-coder.md
main_session:
  id: gabo-assistant
  role: Talks to the owner.
  skills: [gabo-cycle]
  template: agents/gabo-assistant.md
  block: agents/block.md
`
	migWorkerRel = ".claude/agents/gabo-worker-coder.md"
	migStampedV  = "---\nname: gabo-worker-coder\ngabo-version: 0.22.0\n---\nold body\n"
	migStampAt   = "20261222T100000Z"
	migBackupDir = ".gabo/backup/agents-" + migStampAt
)

// migTree is a project's recipe and gabo.yaml, plus extra files, as the build reads it.
func migTree(extra map[string]string) fstest.MapFS {
	files := map[string]string{
		"gabo.yaml": migGabo,
		".gabo/skills/gabo-agent-templates/agents.yaml":                 migSpec,
		".gabo/skills/gabo-agent-templates/agents/gabo-worker-coder.md": "x",
		".gabo/skills/gabo-agent-templates/agents/gabo-assistant.md":    "x",
		".gabo/skills/gabo-agent-templates/agents/block.md":             "x",
		".gabo/skills/gabo-coder/SKILL.md":                              "x",
		".gabo/skills/gabo-cycle/SKILL.md":                              "x",
		".gabo/agents/gabo-worker-coder.md":                             "RULE coder.\n",
		".gabo/agents/gabo-assistant.md":                                "RULE assistant.\n",
	}
	for k, v := range extra {
		files[k] = v
	}
	tree := fstest.MapFS{}
	for k, v := range files {
		tree[k] = &fstest.MapFile{Data: []byte(v), Mode: 0o644}
	}
	return tree
}

// migLockBytes is the lock file of the given rows.
func migLockBytes(t *testing.T, rows ...agentslock.Row) []byte {
	t.Helper()
	data, err := agentslock.Encode(rows)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// migWorkerRow is the lock row init wrote for the worker file with the bytes "old body".
func migWorkerRow() agentslock.Row {
	return agentslock.Row{
		Path: migWorkerRel, Engine: "claude", Agent: "gabo-worker-coder", GaboVersion: "0.22.0",
		RecipeHash: agentslock.Hash([]byte("recipe")), SHA256: agentslock.Hash([]byte("old body")),
		BodyMode: agentslock.Pointer,
	}
}

// migUseCase is the init use case with the agent step over tree; the store
// holds the project's gabo.yaml and every other file init writes.
func migUseCase(t *testing.T, tree fstest.MapFS, s *memStore, replacePrelock bool) *UseCase {
	t.Helper()
	u, _ := migUseCaseLock(t, tree, s, replacePrelock)
	return u
}

// migUseCaseLock is migUseCase and the lock store it writes, so a test reads the rows init wrote.
func migUseCaseLock(t *testing.T, tree fstest.MapFS, s *memStore, replacePrelock bool) (*UseCase, *kerneltest.AgentsLock) {
	t.Helper()
	lock := tree[agentslock.Path]
	var data []byte
	if lock != nil {
		data = lock.Data
	}
	store := &kerneltest.AgentsLock{Data: data}
	return NewUseCase(s, catalog, Settings{
		ProjectDir: root, Version: "0.23.0",
		Agents: &Agents{
			Tree:           tree,
			Out:            &agentsbuildtest.Project{Tree: tree},
			Lock:           store,
			Renderers:      []agentsbuild.Renderer{agentsbuildtest.NewRenderer("claude")},
			ReplacePrelock: replacePrelock,
			Now:            func() time.Time { return time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC) },
		},
	}), store
}

func TestAgentStepKeepsEditedFileWithWarning(t *testing.T) {
	t.Parallel()
	tree := migTree(map[string]string{
		migWorkerRel:    "hand edited\n",
		agentslock.Path: string(migLockBytes(t, migWorkerRow())),
	})
	st := migUseCase(t, tree, newStore(map[string]string{}), false).agentStep("0.23.0")
	if st.Failed || !st.Blocked || st.Kept != 1 {
		t.Fatalf("step = %+v, want one kept edited file that blocks the run (D16)", st)
	}
	want := "! " + migWorkerRel + " edited since the last build; left unchanged"
	if !slices.Contains(st.Lines, want) {
		t.Fatalf("lines = %v, want %q", st.Lines, want)
	}
	if got := string(tree[migWorkerRel].Data); got != "hand edited\n" {
		t.Fatalf("edited file was overwritten: %q", got)
	}
}

func TestAgentStepKeepsPrelockFileWithoutFlag(t *testing.T) {
	t.Parallel()
	tree := migTree(map[string]string{migWorkerRel: migStampedV})
	st := migUseCase(t, tree, newStore(map[string]string{}), false).agentStep("0.23.0")
	if st.Failed || !st.Blocked || st.Kept != 1 {
		t.Fatalf("step = %+v, want one kept pre-lock file that blocks the run (D16)", st)
	}
	if !slices.ContainsFunc(st.Lines, func(l string) bool {
		return strings.HasPrefix(l, "! "+migWorkerRel+" built before agents.lock")
	}) {
		t.Fatalf("lines = %v, want the built-before-agents.lock warning", st.Lines)
	}
	if got := string(tree[migWorkerRel].Data); got != migStampedV {
		t.Fatalf("pre-lock file changed without the flag: %q", got)
	}
}

// A file with no lock row and no stamp is kept with its warning, and the exit
// code does not change (intent 0047 S15, D18 c).
func TestAgentStepUnlockedFileWarnsWithoutExitChange(t *testing.T) {
	t.Parallel()
	tree := migTree(map[string]string{migWorkerRel: "hand written\n"})
	st := migUseCase(t, tree, newStore(map[string]string{}), true).agentStep("0.23.0")
	if st.Failed || st.Blocked || st.Kept != 1 {
		t.Fatalf("step = %+v, want one kept file that only warns", st)
	}
	if !slices.ContainsFunc(st.Lines, func(l string) bool {
		return strings.HasPrefix(l, "! "+migWorkerRel+" is not in agents.lock")
	}) {
		t.Fatalf("lines = %v, want the not-in-agents.lock warning", st.Lines)
	}
}

func TestAgentStepReplacesPrelockFileWithFlagAndBacksItUp(t *testing.T) {
	t.Parallel()
	tree := migTree(map[string]string{migWorkerRel: migStampedV})
	s := newStore(map[string]string{})
	st := migUseCase(t, tree, s, true).agentStep("0.23.0")
	if st.Failed || st.Kept != 0 {
		t.Fatalf("step = %+v, want the pre-lock file replaced", st)
	}
	if got := string(tree[migBackupDir+"/"+migWorkerRel].Data); got != migStampedV {
		t.Fatalf("backup = %q, want the old bytes under %s", got, migBackupDir)
	}
	if got := string(tree[migWorkerRel].Data); got == migStampedV {
		t.Fatal("pre-lock file was not replaced with the flag")
	}
	if !strings.Contains(s.Files[gitignorePath], ".gabo/backup/\n") {
		t.Fatalf(".gitignore = %q, want a .gabo/backup/ line", s.Files[gitignorePath])
	}
}

// The check's "built before agents.lock" finding (next: gabo init --replace-prelock)
// is cleared only by a lock row whose hash is the file's new content.
func TestAgentStepReplacePrelockWritesTheLockRow(t *testing.T) {
	t.Parallel()
	tree := migTree(map[string]string{migWorkerRel: migStampedV})
	u, lock := migUseCaseLock(t, tree, newStore(map[string]string{}), true)
	if st := u.agentStep("0.23.0"); st.Failed {
		t.Fatalf("step = %+v", st)
	}
	rows, err := agentslock.Parse(lock.Data)
	if err != nil {
		t.Fatal(err)
	}
	var row *agentslock.Row
	for i := range rows {
		if rows[i].Path == migWorkerRel {
			row = &rows[i]
		}
	}
	if row == nil {
		t.Fatalf("lock has no row for %s after --replace-prelock", migWorkerRel)
	}
	if want := agentslock.Hash(tree[migWorkerRel].Data); row.SHA256 != want {
		t.Fatalf("row sha256 = %s, want the hash of the new file %s", row.SHA256, want)
	}
}

func TestAgentStepReplacesUntouchedLockedFile(t *testing.T) {
	t.Parallel()
	tree := migTree(map[string]string{
		migWorkerRel:    "old body",
		agentslock.Path: string(migLockBytes(t, migWorkerRow())),
	})
	st := migUseCase(t, tree, newStore(map[string]string{}), false).agentStep("0.23.0")
	if st.Failed || st.Kept != 0 {
		t.Fatalf("step = %+v, want the untouched locked file replaced and none kept", st)
	}
	if got := string(tree[migWorkerRel].Data); got == "old body" {
		t.Fatal("untouched locked file was not replaced")
	}
}

func TestAgentStepSkipsWithoutAgents(t *testing.T) {
	t.Parallel()
	st := NewUseCase(newStore(map[string]string{}), catalog, Settings{ProjectDir: root}).agentStep("0.23.0")
	if st.Failed || st.Kept != 0 || len(st.Lines) != 0 {
		t.Fatalf("step without Agents = %+v, want nothing", st)
	}
}

// A gabo.yaml or recipe that cannot build is a warning, as the engine step
// is lenient about a partial config: init keeps its exit code (intent 0047 S15).
func TestAgentStepMissingRecipeIsAWarningNotAFailure(t *testing.T) {
	t.Parallel()
	tree := fstest.MapFS{"gabo.yaml": {Data: []byte(migGabo)}}
	st := migUseCase(t, tree, newStore(map[string]string{}), false).agentStep("0.23.0")
	if st.Failed || len(st.Lines) != 1 || !strings.HasPrefix(st.Lines[0], "! agents: not built: ") {
		t.Fatalf("step = %+v, want one ! agents line and no failure", st)
	}
}

func TestAgentStepSummaryCountsKeptFilesAtTheEnd(t *testing.T) {
	t.Parallel()
	tree := migTree(map[string]string{
		migWorkerRel:    "hand edited\n",
		agentslock.Path: string(migLockBytes(t, migWorkerRow())),
	})
	s := newStore(map[string]string{root + "/gabo.yaml": migGabo})
	out, err := migUseCase(t, tree, s, false).withEngines(nil, true, version{0, 23, 0})
	if !errors.Is(err, ErrEngineFailures) {
		t.Fatalf("withEngines error = %v, want ErrEngineFailures: an edited file blocks the run (D16)", err)
	}
	if len(out.Lines) == 0 || out.Lines[len(out.Lines)-1] != keptLine(1) {
		t.Fatalf("last line = %q, want %q", out.Lines[len(out.Lines)-1], keptLine(1))
	}
}

func TestGitignoreBackupLineIsAddedOnce(t *testing.T) {
	t.Parallel()
	s := newStore(map[string]string{})
	u := NewUseCase(s, catalog, Settings{ProjectDir: root})
	for range 2 {
		if _, err := u.addGitignoreLine(".gabo/backup/"); err != nil {
			t.Fatal(err)
		}
	}
	if got := s.Files[gitignorePath]; got != ".gabo/backup/\n" {
		t.Fatalf(".gitignore = %q, want one .gabo/backup/ line", got)
	}
}

// failingWriter lets the first left writes through and fails the next one, as a
// run stopped midway does.
type failingWriter struct {
	agentsbuild.Writer
	left int
}

func (f *failingWriter) Write(path string, data []byte) error {
	if f.left == 0 {
		return errors.New("run stopped (test)")
	}
	f.left--
	return f.Writer.Write(path, data)
}

// claudeWithMainSession renders the worker and the main session, two files.
func claudeWithMainSession() []agentsbuild.Renderer {
	r := agentsbuildtest.NewRenderer("claude")
	r.Traits.MainSessionFile, r.Traits.SkillsInHeader = true, true
	return []agentsbuild.Renderer{r}
}

// Intent 0047 S22: a run stopped before its end (the lock is written last) is
// completed by the next init: the files match a clean run and the lock is written.
func TestStoppedRunIsCompletedByTheNextInit(t *testing.T) {
	clean := migTree(nil)
	cleanLock := &kerneltest.AgentsLock{}
	cu := NewUseCase(newStore(map[string]string{}), catalog, Settings{ProjectDir: root, Version: "0.23.0",
		Agents: &Agents{Tree: clean, Out: &agentsbuildtest.Project{Tree: clean}, Lock: cleanLock,
			Renderers: claudeWithMainSession()}})
	if st := cu.agentStep("0.23.0"); st.Failed {
		t.Fatalf("clean run: %+v", st)
	}

	tree := migTree(nil)
	lock := &kerneltest.AgentsLock{}
	stopped := NewUseCase(newStore(map[string]string{}), catalog, Settings{ProjectDir: root, Version: "0.23.0",
		Agents: &Agents{Tree: tree, Out: &failingWriter{Writer: &agentsbuildtest.Project{Tree: tree}, left: 1}, Lock: lock,
			Renderers: claudeWithMainSession()}})
	if st := stopped.agentStep("0.23.0"); !st.Failed {
		t.Fatalf("the stopped run did not stop: %+v", st)
	}
	if lock.Saves != 0 {
		t.Fatal("the lock was written by the stopped run; it must be written last")
	}

	again := &kerneltest.AgentsLock{}
	next := NewUseCase(newStore(map[string]string{}), catalog, Settings{ProjectDir: root, Version: "0.23.0",
		Agents: &Agents{Tree: tree, Out: &agentsbuildtest.Project{Tree: tree}, Lock: again,
			Renderers: claudeWithMainSession()}})
	if st := next.agentStep("0.23.0"); st.Failed || st.Blocked {
		t.Fatalf("the next init did not complete the project: %+v", st)
	}
	if !bytes.Equal(again.Data, cleanLock.Data) {
		t.Fatalf("lock after the next init differs from a clean run:\n%s\n--- clean:\n%s", again.Data, cleanLock.Data)
	}
	for p, f := range clean {
		if p == agentslock.Path {
			continue
		}
		if got := tree[p]; got == nil || !bytes.Equal(got.Data, f.Data) {
			t.Fatalf("%s after the next init differs from a clean run", p)
		}
	}
}
