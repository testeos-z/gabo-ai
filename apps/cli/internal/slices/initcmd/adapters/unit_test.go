package adapters_test

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agents"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/osfs"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
	buildadapters "github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild/adapters"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/initcmd"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/initcmd/adapters"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/stage/stagetest"
)

const (
	config = `runtimes:
  coder: session
  reviewer: session
  assistant: [claude, codex, opencode, pi]
repo:
  name: acme/app
  integration_branch: dev
review:
  checks: ["true"]
  human_only_paths: [gabo.yaml]
coder:
  login: bot
parallelism: 1
slots:
  tasks:
    adapter: .gabo/skills/tasks/SKILL.md
`
	prelock = ".claude/agents/gabo-pm.md"
	workDir = ".gabo/backup/init-20261224T010203Z"
)

// project is an older project on disk: an old catalog, an agent file from
// before the lock, an own setting, an ignore file and an extra skill file.
func project(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, data := range map[string]string{
		"gabo.yaml":                    config,
		".gitignore":                   "node_modules\n",
		".gabo/VERSION":                "1.0.0\n",
		".gabo/skills/old/SKILL.md":    "a skill of the old catalog\n",
		".claude/settings.json":        "{\n  \"model\": \"opus\"\n}\n",
		prelock:                        "---\nname: gabo-pm\n---\n<!-- gabo-version: 1.0.0 -->\nold\n",
		"src/main.txt":                 "the code of the project\n",
		".opencode/opencode.json.save": "{}\n",
	} {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// options are the flags of one run; show is called when the lists print.
type options struct {
	dryRun, replacePrelock bool
	show                   func(home string)
}

// run is one `gabo init --replace-prelock` over disk.
func run(t *testing.T, dir string, disk *stagetest.Disk) (string, error) {
	t.Helper()
	return start(t, dir, disk, options{replacePrelock: true})
}

// start is one `gabo init` over disk; it returns everything the run printed.
func start(t *testing.T, dir string, disk *stagetest.Disk, o options) (string, error) {
	t.Helper()
	catalog, err := skills.Files()
	if err != nil {
		t.Fatal(err)
	}
	prompts, err := agents.Files()
	if err != nil {
		t.Fatal(err)
	}
	var files []initcmd.File
	for _, f := range catalog {
		files = append(files, initcmd.File{Path: f.Path, Data: f.Data})
	}
	home := t.TempDir()
	var printed []string
	in := &initcmd.Init{
		DryRun: o.dryRun,
		Show: func(lines []string) error {
			if o.show != nil {
				o.show(home)
			}
			printed = append(printed, lines...)
			return nil
		},
		Reviewer: initcmd.NewReviewer(osfs.FS{}, nil, initcmd.ReviewerSettings{
			Dir: filepath.Join(home, "reviewer"), ProjectDir: dir, Version: "2.0.0",
		}),
		Catalog: initcmd.NewUseCase(osfs.FS{}, files, initcmd.Settings{
			ProjectDir: dir, Version: "2.0.0", Prompts: prompts,
			Begin: func() initcmd.Unit { return adapters.NewUnit(dir, disk) },
			Agents: &initcmd.Agents{
				Tree: disk.FS(), Out: buildadapters.Disk{Root: dir}, Lock: buildadapters.NewLock(dir),
				Renderers: buildadapters.Renderers(), ReplacePrelock: o.replacePrelock,
				Now: func() time.Time { return time.Date(2026, 12, 24, 1, 2, 3, 0, time.UTC) },
			},
		}),
	}
	out, err := in.Run(context.Background())
	return strings.Join(append(printed, out.Lines...), "\n"), err
}

func finished(err error) bool { return err == nil || errors.Is(err, initcmd.ErrEngineFailures) }

// Intent 0047 S28: a run that ends leaves the new project and no prepared file.
func TestInitWritesTheWholeProject(t *testing.T) {
	t.Parallel()
	dir := project(t)
	out, err := run(t, dir, stagetest.Open(t, dir))
	if !finished(err) {
		t.Fatalf("init: %v\n%s", err, out)
	}
	after := stagetest.Snapshot(t, dir)
	for _, want := range []string{".gabo/agents.lock", ".gabo/CATALOG_HASH", ".codex/agents/gabo-pm.toml", ".gabo/skills/gabo-pm/SKILL.md"} {
		if after[want] == "" {
			t.Errorf("%s is missing", want)
		}
	}
	if !strings.HasSuffix(after[".gabo/VERSION"], "2.0.0\n") || after["gabo.yaml"] != "-rw-r--r-- "+config {
		t.Errorf("VERSION = %q, gabo.yaml = %q", after[".gabo/VERSION"], after["gabo.yaml"])
	}
	backups := 0
	for name := range after {
		if strings.HasPrefix(name, workDir) || strings.HasPrefix(name, ".gabo/skills/old") {
			t.Errorf("%s is left", name)
		}
		if strings.HasPrefix(name, ".gabo/backup/") && strings.HasSuffix(name, "gabo-pm.md") {
			backups++
		}
	}
	if backups != 1 {
		t.Errorf("%d copies of the pre-lock file, want the one of --replace-prelock", backups)
	}
}

// Intent 0047 S28: whichever write fails, every project file is as it was.
// internal/stage fails each write in turn; this samples them over a real run.
func TestInitThatFailsChangesNoProjectFile(t *testing.T) {
	t.Parallel()
	dir := project(t)
	before := stagetest.Snapshot(t, dir)
	other := project(t)
	count := stagetest.Open(t, other)
	if _, err := run(t, other, count); !finished(err) {
		t.Fatal(err)
	}
	last := count.Writes - 1 // the removal of the work folder comes last
	points := []int{1, 2, last - 1}
	for at := 3; at < last-1; at += max(1, last/20) {
		points = append(points, at)
	}
	for _, at := range points {
		disk := stagetest.Open(t, dir)
		disk.Fail = func(n int, _, _ string) bool { return n == at }
		out, err := run(t, dir, disk)
		if err == nil || errors.Is(err, initcmd.ErrEngineFailures) || !errors.Is(err, stagetest.ErrInjected) {
			t.Fatalf("write %d of %d failed and init returned %v\n%s", at, last, err, out)
		}
		if !strings.Contains(err.Error(), "changed no project file") {
			t.Fatalf("write %d: the message does not say what happened: %v", at, err)
		}
		if after := stagetest.Snapshot(t, dir); !maps.Equal(before, after) {
			for name := range after {
				if before[name] != after[name] {
					t.Errorf("%s changed", name)
				}
			}
			t.Fatalf("write %d of %d (%v) changed the project", at, last, err)
		}
	}
}

// Intent 0047 S28: a file that cannot be restored is named with its backup.
func TestInitNamesTheFileItCannotRestore(t *testing.T) {
	t.Parallel()
	dir := project(t)
	disk := stagetest.Open(t, dir)
	broken := false
	disk.Fail = func(_ int, op, name string) bool {
		if op == "Rename" && name == ".gabo/VERSION" {
			broken = true
			return true
		}
		return broken && op == "Rename" && name == ".gitignore"
	}
	out, err := run(t, dir, disk)
	if err == nil || finished(err) {
		t.Fatalf("err = %v", err)
	}
	backup := workDir + "/old/.gitignore"
	if !slices.Contains(strings.Split(out, "\n"), ".gitignore was not restored (injected failure); its old copy is in "+backup) {
		t.Fatalf("output does not name the file and its backup:\n%s", out)
	}
	if strings.Contains(err.Error(), "changed no project file") {
		t.Fatalf("the message is false: %v", err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(backup))); err != nil || string(b) != "node_modules\n" {
		t.Fatalf("backup = %q, %v", b, err)
	}
}
