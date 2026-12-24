package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
)

// Intent 0047 S27, Part A: a project of the previous release (0.22.2, the
// fixture under testdata/upgrade/v0.22.2) is upgraded with this binary once per
// launching engine. The fixture's agent files were built by an agent before
// agents.lock existed, so no binary can produce them again.

// upgradeVersion is the release the upgrade ends on.
const upgradeVersion = "0.32.0"

// fixtureDir is the 0.22.2 project committed as test data. It is made absolute
// when the package loads, because a test changes its working directory into
// the project copy before it reads the fixture again.
var fixtureDir = absPath("../../testdata/upgrade/v0.22.2")

func absPath(rel string) string {
	abs, err := filepath.Abs(rel)
	if err != nil {
		panic(err)
	}
	return abs
}

// upgradeEngines are the launchers of S27; each one runs gabo init as its main session.
var upgradeEngines = []string{"claude", "codex", "opencode", "pi"}

// upgradeProject copies the fixture into a new project of an isolated sandbox
// (HOME and XDG dirs), launched by engine, makes it the working directory and
// returns its path.
func upgradeProject(t *testing.T, engine string) string {
	t.Helper()
	sandbox := t.TempDir()
	project := filepath.Join(sandbox, "project")
	copyTree(t, fixtureDir, project)
	isolateHome(t, sandbox)
	t.Setenv("GABO_ENGINE", engine)
	t.Chdir(project)
	return project
}

// isolateHome points HOME and the XDG dirs into sandbox.
func isolateHome(t *testing.T, sandbox string) {
	t.Helper()
	home := filepath.Join(sandbox, "home")
	if err := os.Mkdir(home, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	for _, name := range []string{"XDG_DATA_HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME"} {
		t.Setenv(name, filepath.Join(home, name))
	}
}

// freshProject is a new project with only the fixture's project config: no
// agent files and no catalog copy, so init builds everything.
func freshProject(t *testing.T) string {
	t.Helper()
	sandbox := t.TempDir()
	project := filepath.Join(sandbox, "project")
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}
	config, err := os.ReadFile(filepath.Join(fixtureDir, "gabo.yaml"+fixtureSuffix))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "gabo.yaml"), config, 0o644); err != nil {
		t.Fatal(err)
	}
	isolateHome(t, sandbox)
	t.Setenv("GABO_ENGINE", "claude")
	t.Chdir(project)
	return project
}

// Intent 0047 S1 and S3 (amended, question 22): a freshly built project passes the
// agent skill check on all four engines. Each engine's file names the skills of
// the gabo-pm agent in the place its runtime skill declares. A negative control
// edits one file and expects the check to name the dropped skill, so a silent
// check cannot pass the test.
func TestFreshBuildPassesTheSkillCheckOnEveryEngine(t *testing.T) {
	project := freshProject(t)
	// init exits 1 here: the slot adapter folders the config names are absent from this
	// fresh project (the owner's files, not built by init). This test judges only the
	// agent files init must have built.
	_, _ = runUpgrade(t, "", "init")
	files := map[string]string{
		"claude":   ".claude/agents/gabo-pm.md",
		"codex":    ".codex/agents/gabo-pm.toml",
		"opencode": ".opencode/agents/gabo-pm.md",
		"pi":       ".pi/agents/gabo-pm.md",
	}
	// The dropped skill: the Claude file lists skills in its header, the other
	// three name them on the pointer line.
	drops := map[string]string{
		"claude":   "\n  - gabo-memory",
		"codex":    ", gabo-memory",
		"opencode": ", gabo-memory",
		"pi":       ", gabo-memory",
	}
	for _, engine := range []string{"claude", "codex", "opencode", "pi"} {
		rel := files[engine]
		b, err := os.ReadFile(filepath.Join(project, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("%s: init built no agent file %s: %v", engine, rel, err)
		}
		if !strings.Contains(string(b), "gabo-memory") {
			t.Fatalf("%s: %s names no gabo-memory skill to drop", engine, rel)
		}
	}
	out, _ := runUpgrade(t, "", "check")
	for _, engine := range []string{"claude", "codex", "opencode", "pi"} {
		for _, l := range findingLines(out) {
			if strings.Contains(l, "("+engine+"): skill ") {
				t.Errorf("fresh build, %s: %s", engine, l)
			}
		}
	}
	for engine, rel := range files {
		path := filepath.Join(project, filepath.FromSlash(rel))
		b, _ := os.ReadFile(path)
		edited := strings.Replace(string(b), drops[engine], "", 1)
		if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
			t.Fatal(err)
		}
		out, _ := runUpgrade(t, "", "check")
		if want := "✗ agent gabo-pm (" + engine + "): skill gabo-memory missing"; !strings.Contains(out, want) {
			t.Errorf("negative control, %s: check did not name the dropped skill (want %q)\n%s", engine, want, out)
		}
		if err := os.WriteFile(path, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// fixtureSuffix marks a fixture file whose real name the reviewer treats as
// human-only (the project config, AGENTS.md and the OpenCode config). The copy
// drops the suffix, so the project gets the real name and the bytes are unchanged.
const fixtureSuffix = ".fixture"

// copyTree copies the tree at from to to, links included, byte for byte.
func copyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, p)
		if err != nil {
			return err
		}
		dst := filepath.Join(to, strings.TrimSuffix(rel, fixtureSuffix))
		switch {
		case d.IsDir():
			return os.MkdirAll(dst, 0o755)
		case d.Type()&fs.ModeSymlink != 0:
			target, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(target, dst)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o644)
	})
	if err != nil {
		t.Fatalf("copy %s: %v", from, err)
	}
}

// upgradeAgentFiles lists the agent files of the fixture: every engine's copy
// of every agent, relative to the project.
func upgradeAgentFiles(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, dir := range []string{".claude/agents", ".codex/agents", ".opencode/agents", ".pi/agents"} {
		entries, err := os.ReadDir(filepath.Join(fixtureDir, filepath.FromSlash(dir)))
		if err != nil {
			t.Fatalf("read fixture %s: %v", dir, err)
		}
		for _, e := range entries {
			out = append(out, dir+"/"+e.Name())
		}
	}
	return out
}

// runUpgrade runs the wired binary at upgradeVersion in the working directory,
// with stdin as its standard input. Only git answers; every other command
// fails as if it were not installed, as in runHere.
func runUpgrade(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	runner := &kerneltest.Runner{Handle: func(cmd kernel.Command) (kernel.Result, error) {
		if cmd.Name == "git" && slices.Contains(cmd.Args, "--show-toplevel") {
			wd, err := os.Getwd()
			return kernel.Result{Stdout: []byte(wd + "\n")}, err
		}
		return kernel.Result{}, errors.New("not installed in the test")
	}}
	root := newRootCommand(deps{version: upgradeVersion, runner: runner})
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetIn(strings.NewReader(stdin))
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

// findingLines returns the failure lines (those with ✗) of out, each with the
// engine or piece it names, for a failure message.
func findingLines(out string) []string {
	var lines []string
	for l := range strings.SplitSeq(out, "\n") {
		if strings.Contains(l, "✗") {
			lines = append(lines, strings.TrimSpace(l))
		}
	}
	return lines
}

// Intent 0047 S27: the first gabo init of the 0.22.2 project keeps every
// pre-lock agent file, names it, leaves its bytes and exits 1, for each launcher.
func TestUpgradeFirstInitKeepsPrelockFilesAndExitsOne(t *testing.T) {
	for _, engine := range upgradeEngines {
		t.Run(engine, func(t *testing.T) {
			project := upgradeProject(t, engine)
			files := upgradeAgentFiles(t)
			before := map[string]string{}
			for _, rel := range files {
				before[rel] = readHere(t, project, rel)
			}
			out, err := runUpgrade(t, "", "init")
			if exitOf(err) != 1 {
				t.Fatalf("init exit = %d, want 1: pre-lock files block the run (D16)\n%s", exitOf(err), out)
			}
			for _, rel := range files {
				if !strings.Contains(out, "! "+rel+" built before agents.lock") {
					t.Errorf("output does not name the pre-lock file %s", rel)
				}
				if got := readHere(t, project, rel); got != before[rel] {
					t.Errorf("pre-lock file %s changed without --replace-prelock", rel)
				}
			}
		})
	}
}

// Intent 0047 S27: init --replace-prelock ends with every manifest piece present
// and exit 0, for each launcher. Each failure line names its engine and piece,
// and each replaced file keeps its old bytes in the backup folder.
func TestUpgradeReplacePrelockEndsWithEveryPieceAndExitZero(t *testing.T) {
	for _, engine := range upgradeEngines {
		t.Run(engine, func(t *testing.T) {
			_ = upgradeProject(t, engine)
			out, err := runUpgrade(t, "", "init", "--replace-prelock")
			if err != nil {
				t.Fatalf("init --replace-prelock: exit %d; the failing pieces:\n%s", exitOf(err), strings.Join(findingLines(out), "\n"))
			}
			status, serr := runUpgrade(t, "", "status")
			if serr != nil {
				t.Fatalf("status: exit %d; the failing pieces:\n%s", exitOf(serr), strings.Join(findingLines(status), "\n"))
			}
		})
	}
}

// Intent 0047 S27: the backup of each replaced agent file holds the bytes of
// the fixture, so the old copy is recoverable.
func TestUpgradeBackupsHoldTheFixtureBytes(t *testing.T) {
	for _, engine := range upgradeEngines {
		t.Run(engine, func(t *testing.T) {
			project := upgradeProject(t, engine)
			if out, err := runUpgrade(t, "", "init", "--replace-prelock"); err != nil && len(findingLines(out)) == 0 {
				t.Fatalf("init --replace-prelock: exit %d with no failure line:\n%s", exitOf(err), out)
			}
			for _, rel := range upgradeAgentFiles(t) {
				backups, _ := filepath.Glob(filepath.Join(project, ".gabo", "backup", "agents-*", filepath.FromSlash(rel)))
				if len(backups) != 1 {
					t.Errorf("backups of %s = %v, want one", rel, backups)
					continue
				}
				want, err := os.ReadFile(filepath.Join(fixtureDir, filepath.FromSlash(rel)))
				if err != nil {
					t.Fatal(err)
				}
				if got, _ := os.ReadFile(backups[0]); string(got) != string(want) {
					t.Errorf("backup of %s does not hold the fixture bytes", rel)
				}
			}
		})
	}
}

// Intent 0047 S27, Part B: the owner's record is a table with one row per engine
// in the intent's probes file. The rows stay blank until the owner runs the
// steps; the release workflow reads this table and blocks a release without a
// pass for each engine (question 20).
func TestUpgradePartBRecordHasARowPerEngine(t *testing.T) {
	file := absPath("../../../../docs/product/intents/0047-one-agent-list-for-every-engine/probes.md")
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	const heading = "## Part B:"
	text := string(b)
	i := strings.Index(text, heading)
	if i < 0 {
		t.Fatalf("%s has no %q section", file, heading)
	}
	rows := strings.Split(text[i:], "\n")
	for _, engine := range []string{"Claude Code", "OpenCode", "Pi", "Codex"} {
		if !slices.ContainsFunc(rows, func(l string) bool { return strings.HasPrefix(l, "| "+engine+" |") }) {
			t.Errorf("Part B record has no row for %s", engine)
		}
	}
}

// Intent 0047 S27: the guard judges the upgrade command as the launching engine's
// main session. A shell call with no agent id is not a coder session, so
// gabo check --pre-command lets gabo init --replace-prelock run. This shows the
// pass only: on this head a coder-session call of the update command is not
// refused either (S32 is a later release), so no refusal is proven here.
func TestUpgradeCommandPassesTheGuardAsMainSession(t *testing.T) {
	for _, engine := range upgradeEngines {
		t.Run(engine, func(t *testing.T) {
			project := upgradeProject(t, engine)
			call := `{"tool_input":{"command":"gabo init --replace-prelock"}}`
			out, err := runCheckStdin(t, project, upgradeVersion, call, "--pre-command")
			if exitOf(err) != 0 {
				t.Fatalf("guard exit %d for the main session of %s:\n%s", exitOf(err), engine, out)
			}
		})
	}
}
