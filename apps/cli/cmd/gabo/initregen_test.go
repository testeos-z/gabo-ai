package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/initcmd"
)

// runHere runs one command of the wired binary in the working directory and
// returns its output. HOME and XDG dirs are isolated by agentsProject. Only
// git answers (the project root is the working directory); every other
// command, such as an engine's version, fails as if it were not installed.
func runHere(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	runner := &kerneltest.Runner{Handle: func(cmd kernel.Command) (kernel.Result, error) {
		if cmd.Name == "git" && slices.Contains(cmd.Args, "--show-toplevel") {
			wd, err := os.Getwd()
			return kernel.Result{Stdout: []byte(wd + "\n")}, err
		}
		return kernel.Result{}, errors.New("not installed in the test")
	}}
	root := newRootCommand(deps{version: "1.2.3", runner: runner})
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

// engineFailureOnly reports whether err is only the engine failures a sandbox
// without the engines installed reports: the files are still written.
func engineFailureOnly(err error) bool {
	return err == nil || errors.Is(err, initcmd.ErrEngineFailures)
}

// writeHere replaces one file of the project with data.
func writeHere(t *testing.T, project, rel, data string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(project, filepath.FromSlash(rel)), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

// readHere returns one file of the project.
func readHere(t *testing.T, project, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(project, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

const assistantFile = ".claude/agents/gabo-assistant.md"

// Intent 0047 D18, S15: agents build never reads or writes through a link that
// leads out of the project; the file outside stays as it was.
func TestAgentsBuildDoesNotFollowASymlinkedParent(t *testing.T) {
	sandbox, project := agentsProject(t)
	outside := filepath.Join(sandbox, "outside", "claude")
	if err := os.MkdirAll(filepath.Join(outside, "agents"), 0o755); err != nil {
		t.Fatal(err)
	}
	const bytesOutside = "outside bytes\n"
	if err := os.WriteFile(filepath.Join(outside, "agents", "gabo-assistant.md"), []byte(bytesOutside), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(project, ".claude")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	_, err := runHere(t, "agents", "build")
	if got, rerr := os.ReadFile(filepath.Join(outside, "agents", "gabo-assistant.md")); rerr != nil || string(got) != bytesOutside {
		t.Fatalf("file outside the project changed or vanished: %q, %v", got, rerr)
	}
	// The refusal must come from reading the project, before any write: the
	// write of the original tree failed with mkdirat after it had read through the link.
	if err == nil || !strings.Contains(err.Error(), "path escapes from parent") || strings.HasPrefix(err.Error(), "write ") || strings.Contains(err.Error(), "mkdirat") {
		t.Fatalf("build error = %v, want the refusal of the link while reading the project (D18, S15)", err)
	}
}

// Intent 0047 S15, D18 a: an edited agent file is kept, named, and the command exits 1.
func TestAgentsBuildKeepsEditedFileAndExitsOne(t *testing.T) {
	_, project := agentsProject(t)
	if out, err := runHere(t, "agents", "build"); err != nil {
		t.Fatalf("first build: %v\n%s", err, out)
	}
	writeHere(t, project, assistantFile, "hand edited\n")
	out, err := runHere(t, "agents", "build")
	if err == nil {
		t.Fatalf("an edited file must exit 1; output:\n%s", out)
	}
	if got := readHere(t, project, assistantFile); got != "hand edited\n" {
		t.Fatalf("edited file was overwritten: %q", got)
	}
	if !strings.Contains(out, "! "+assistantFile+" edited since the last build; left unchanged") {
		t.Fatalf("output does not name the edited file:\n%s", out)
	}
}

// Intent 0047 D18 b, S15: a pre-lock file is kept and exits 1 until
// --replace-prelock replaces it; the old copy is in the backup folder, which
// is gitignored.
func TestAgentsBuildReplacePrelockBacksUpAndIgnoresTheFolder(t *testing.T) {
	_, project := agentsProject(t)
	if out, err := runHere(t, "agents", "build"); err != nil {
		t.Fatalf("first build: %v\n%s", err, out)
	}
	// Without a lock every rendered file is unlocked: the rendered ones are
	// adopted, the stamped one is pre-lock.
	if err := os.Remove(filepath.Join(project, filepath.FromSlash(agentslock.Path))); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	const stamped = "---\nname: gabo-assistant\ngabo-version: 0.22.0\n---\nold body\n"
	writeHere(t, project, assistantFile, stamped)
	if out, err := runHere(t, "agents", "build"); err == nil {
		t.Fatalf("a pre-lock file without the flag must exit 1; output:\n%s", out)
	}
	if got := readHere(t, project, assistantFile); got != stamped {
		t.Fatalf("pre-lock file changed without the flag: %q", got)
	}
	if out, err := runHere(t, "agents", "build", "--replace-prelock"); err != nil {
		t.Fatalf("--replace-prelock: %v\n%s", err, out)
	}
	if got := readHere(t, project, assistantFile); got == stamped {
		t.Fatal("pre-lock file was not replaced with the flag")
	}
	backups, _ := filepath.Glob(filepath.Join(project, ".gabo", "backup", "agents-*", filepath.FromSlash(assistantFile)))
	if len(backups) != 1 {
		t.Fatalf("backups of %s = %v, want one", assistantFile, backups)
	}
	if got, _ := os.ReadFile(backups[0]); string(got) != stamped {
		t.Fatalf("backup = %q, want the old bytes", got)
	}
	if ig := readHere(t, project, ".gitignore"); !slices.Contains(strings.Split(ig, "\n"), ".gabo/backup/") {
		t.Fatalf(".gitignore = %q, want a .gabo/backup/ line", ig)
	}
}

// Intent 0047 S22: init ends with the gabo status table; its failure is the exit code.
func TestInitEndsWithStatusTableAndExitCode(t *testing.T) {
	_, _ = agentsProject(t)
	out, initErr := runHere(t, "init")
	status, statusErr := runHere(t, "status")
	if status == "" {
		t.Fatalf("status printed nothing")
	}
	if !strings.HasSuffix(out, status) {
		t.Fatalf("init does not end with the status table.\ninit:\n%s\nstatus:\n%s", out, status)
	}
	if (initErr != nil) != (statusErr != nil) {
		t.Fatalf("init exit = %v, status exit = %v; they must agree", initErr, statusErr)
	}
	// The text is gone from init's own lines; the table is gabo check's wording (T24).
	if own := strings.TrimSuffix(out, status); strings.Contains(own, "ask your agent to rebuild the agents") {
		t.Fatalf("init still tells the owner to ask the agent to rebuild:\n%s", own)
	}
}

// Intent 0047 S22: a second run changes no byte of the project, and gabo.yaml is
// byte-identical after every run.
func TestInitSecondRunChangesNoByte(t *testing.T) {
	_, project := agentsProject(t)
	config := readHere(t, project, "gabo.yaml")
	if _, err := runHere(t, "init"); !engineFailureOnly(err) {
		t.Fatalf("first init: %v", err)
	}
	// The first run writes the gabo-assistant file and the main-session key (S22).
	if _, err := os.Stat(filepath.Join(project, filepath.FromSlash(assistantFile))); err != nil {
		t.Fatalf("first run did not write the gabo-assistant file: %v", err)
	}
	if got := readHere(t, project, ".claude/settings.json"); !strings.Contains(got, `"agent": "gabo-assistant"`) {
		t.Fatalf(".claude/settings.json holds no main-session key:\n%s", got)
	}
	first := fileTree(t, project)
	if _, err := runHere(t, "init"); !engineFailureOnly(err) {
		t.Fatalf("second init: %v", err)
	}
	if second := fileTree(t, project); !sameTree(first, second) {
		t.Fatalf("a second init changed bytes:\n%s", diffTrees(first, second))
	}
	if got := readHere(t, project, "gabo.yaml"); got != config {
		t.Fatalf("gabo.yaml changed:\n%s", got)
	}
}

// Intent 0047 S22: the files are byte-identical whichever engine launches init.
func TestInitWritesTheSameBytesWhicheverEngineLaunches(t *testing.T) {
	var want map[string]string
	for _, launcher := range []string{"claude", "codex", "opencode", "pi"} {
		_, project := agentsProject(t)
		t.Setenv("GABO_ENGINE", launcher)
		if _, err := runHere(t, "init"); !engineFailureOnly(err) {
			t.Fatalf("init launched by %s: %v", launcher, err)
		}
		got := fileTree(t, project)
		if want == nil {
			want = got
			continue
		}
		if !sameTree(want, got) {
			t.Fatalf("init launched by %s wrote other bytes:\n%s", launcher, diffTrees(want, got))
		}
	}
}

// sameTree reports whether two trees hold the same entries and bytes.
func sameTree(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

// diffTrees names the entries that differ between two trees, for a failure.
func diffTrees(a, b map[string]string) string {
	var lines []string
	for k := range a {
		if a[k] != b[k] {
			lines = append(lines, "changed: "+k)
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			lines = append(lines, "added: "+k)
		}
	}
	slices.Sort(lines)
	return strings.Join(lines, "\n")
}

// Intent 0047 S23 c: init writes the user-level reviewer link of Claude Code
// and Codex (their runtime skills declare it) and none for OpenCode.
func TestInitWritesTheReviewerLinksOfClaudeAndCodex(t *testing.T) {
	_, _ = agentsProject(t)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	home := os.Getenv("HOME")
	dir := filepath.Join(os.Getenv("XDG_DATA_HOME"), "gabo", "skills", "gabo-reviewer")
	if _, err := runHere(t, "init"); !engineFailureOnly(err) {
		t.Fatalf("init: %v", err)
	}
	for _, link := range []string{
		filepath.Join(home, ".claude", "skills", "gabo-reviewer"),
		filepath.Join(home, ".agents", "skills", "gabo-reviewer"),
	} {
		if got, err := os.Readlink(link); err != nil || got != dir {
			t.Fatalf("reviewer link %s -> %q, %v; want %s", link, got, err, dir)
		}
	}
	if _, err := os.Lstat(filepath.Join(home, ".config", "opencode", "skills", "gabo-reviewer")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("OpenCode got a reviewer link: %v", err)
	}
}

// Intent 0047 S23 c: an entry with another target is left as it is and the
// status table names it, so the run exits 1.
func TestInitLeavesAForeignReviewerLinkAndReportsIt(t *testing.T) {
	_, _ = agentsProject(t)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	home := os.Getenv("HOME")
	link := filepath.Join(home, ".claude", "skills", "gabo-reviewer")
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/elsewhere", link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	out, err := runHere(t, "init")
	if got, _ := os.Readlink(link); got != "/elsewhere" {
		t.Fatalf("foreign reviewer link changed to %q", got)
	}
	if !strings.Contains(out, "! reviewer link "+link+" points to /elsewhere") {
		t.Fatalf("output does not report the foreign link:\n%s", out)
	}
	if err == nil {
		t.Fatalf("a foreign reviewer link must make the run fail through the table; output:\n%s", out)
	}
}

// Intent 0047 S23 c and P3: init writes Pi's user-level reviewer link in the
// active agent home, here the plain ~/.pi/agent of the isolated HOME.
func TestInitWritesThePiReviewerLink(t *testing.T) {
	_, _ = agentsProject(t)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("PI_CODING_AGENT_DIR", "")
	t.Setenv("GENTLE_PI_AGENT_HOME", "")
	home := os.Getenv("HOME")
	dir := filepath.Join(os.Getenv("XDG_DATA_HOME"), "gabo", "skills", "gabo-reviewer")
	if _, err := runHere(t, "init"); !engineFailureOnly(err) {
		t.Fatalf("init: %v", err)
	}
	link := filepath.Join(home, ".pi", "agent", "skills", "gabo-reviewer")
	if got, err := os.Readlink(link); err != nil || got != dir {
		t.Fatalf("Pi reviewer link %s -> %q, %v; want %s", link, got, err, dir)
	}
}

// Intent 0047 S23 c: a foreign Pi entry is left untouched and reported.
func TestInitLeavesAForeignPiReviewerLink(t *testing.T) {
	_, _ = agentsProject(t)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("PI_CODING_AGENT_DIR", "")
	t.Setenv("GENTLE_PI_AGENT_HOME", "")
	home := os.Getenv("HOME")
	link := filepath.Join(home, ".pi", "agent", "skills", "gabo-reviewer")
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/elsewhere", link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	out, _ := runHere(t, "init")
	if got, _ := os.Readlink(link); got != "/elsewhere" {
		t.Fatalf("foreign Pi link changed to %q", got)
	}
	if !strings.Contains(out, "! reviewer link "+link+" points to /elsewhere") {
		t.Fatalf("output does not report the foreign Pi link:\n%s", out)
	}
}

// Intent 0047 S22: the run ends with the status table, and the process prints
// nothing after it: a failed run exits 1 with no trailing error line.
func TestInitFailureEndsWithTheTableAndNoTrailingLine(t *testing.T) {
	_, _ = agentsProject(t)
	out, err := runHere(t, "init")
	if !errors.Is(err, initcmd.ErrEngineFailures) {
		t.Fatalf("init error = %v; this fixture must fail its table", err)
	}
	status, _ := runHere(t, "status")
	if !strings.HasSuffix(out, status) {
		t.Fatalf("output does not end with the status table:\n%s", out)
	}
	var tail bytes.Buffer
	if code := exitCode(&tail, err); code != 1 || tail.Len() != 0 {
		t.Fatalf("exit code %d with trailing output %q; want 1 and none", code, tail.String())
	}
}

// Intent 0047 S29: --dry-run of the wired command writes no file, neither in
// the project nor in the user's folders, asks nothing and exits 0.
func TestInitDryRunWritesNothing(t *testing.T) {
	sandbox, _ := agentsProject(t)
	before := fileTree(t, sandbox)
	out, err := runHere(t, "init", "--dry-run")
	if err != nil {
		t.Fatalf("init --dry-run: %v\n%s", err, out)
	}
	if after := fileTree(t, sandbox); !sameTree(before, after) {
		t.Fatalf("the dry run changed files:\n%s", diffTrees(before, after))
	}
	if !strings.HasPrefix(out, "regenerates (") || !strings.Contains(out, "create "+assistantFile) || !strings.HasSuffix(out, "dry run: no file changed\n") {
		t.Fatalf("output:\n%s", out)
	}
}

// Intent 0047 S30: gabo init records its project in the user's list.
func TestInitRecordsTheProject(t *testing.T) {
	sandbox, project := agentsProject(t)
	if out, err := runHere(t, "init"); !engineFailureOnly(err) {
		t.Fatalf("init: %v\n%s", err, out)
	}
	list := filepath.Join(sandbox, "home", "XDG_STATE_HOME", "gabo", "projects.json")
	b, err := os.ReadFile(list)
	if err != nil || strings.Count(string(b), `"path": "`+project+`"`) != 1 {
		t.Fatalf("list = %s, %v", b, err)
	}
	// A list that cannot be read is a warning and stays as it is.
	if err := os.WriteFile(list, []byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := runHere(t, "init")
	if !engineFailureOnly(err) || strings.Count(out, "! this project is not in the list that gabo update shows") != 1 {
		t.Fatalf("init with a broken list: %v\n%s", err, out)
	}
	if b, _ := os.ReadFile(list); string(b) != "broken" {
		t.Fatalf("the broken list was overwritten: %s", b)
	}
}
