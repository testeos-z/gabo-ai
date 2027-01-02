package reviewerchecks

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// runBase runs one catalog script with sh in dir and returns its output and exit code.
func runBase(t *testing.T, dir, name string, args ...string) (string, int) {
	t.Helper()
	return runBaseEnv(t, dir, nil, name, args...)
}

// runBaseEnv runs one catalog script like runBase, with env added to the environment.
func runBaseEnv(t *testing.T, dir string, env []string, name string, args ...string) (string, int) {
	t.Helper()
	var data []byte
	for _, b := range Catalog() {
		if b.Name == name {
			data = b.Data
		}
	}
	script := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(script, data, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", append([]string{script}, args...)...)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = append(os.Environ(), env...)
	}
	out, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return string(out), exitErr.ExitCode()
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(out), 0
}

func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-C", dir, "-c", "user.name=test", "-c", "user.email=test@example.com"}, args...)
	if out, err := exec.Command("git", full...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

// assertEmpty fails when dir still holds an entry.
func assertEmpty(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("%s holds %d entries after the check", dir, len(entries))
	}
}

// helperRun selects TestBaseHelperServer in the test binary.
const helperRun = "-test.run=^TestBaseHelperServer$"

// TestBaseHelperServer is the server that the api-smoke tests start with the test
// binary. It runs only when a test starts it with GABO_BASE_HELPER set.
func TestBaseHelperServer(t *testing.T) {
	if os.Getenv("GABO_BASE_HELPER") != "1" {
		t.Skip("started only by the api-smoke tests")
	}
	l, err := net.Listen("tcp", "127.0.0.1:"+os.Getenv("GABO_BASE_PORT"))
	if err != nil {
		t.Fatal(err)
	}
	_ = http.Serve(l, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, os.Getenv("GABO_BASE_BODY"))
	}))
}

// apiCase returns a free port, the server command and the environment of one api-smoke run.
func apiCase(t *testing.T, body, tmp string) (string, []string, []string) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	env := []string{"GABO_BASE_HELPER=1", "GABO_BASE_PORT=" + port, "GABO_BASE_BODY=" + body, "TMPDIR=" + tmp}
	return port, []string{exe, helperRun}, env
}

// answers reports whether something accepts connections on port.
func answers(port string) bool {
	c, err := net.DialTimeout("tcp", "127.0.0.1:"+port, 200*time.Millisecond)
	if err != nil {
		return false
	}
	_ = c.Close()
	return true
}

// stopped reports whether port stops answering within two seconds.
func stopped(port string) bool {
	for i := 0; i < 20; i++ {
		if !answers(port) {
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return false
}

func TestCatalogShipsTheFiveBases(t *testing.T) {
	t.Parallel()
	var names []string
	for _, b := range Catalog() {
		names = append(names, b.Name)
		if len(b.Data) == 0 {
			t.Errorf("%s is empty", b.Name)
		}
	}
	if got := strings.Join(names, " "); got != "markdown-links affected-command throwaway-db temp-project-command api-smoke" {
		t.Fatalf("bases = %q", got)
	}
}

func TestMarkdownLinksPassesWhenEveryRelativeLinkResolves(t *testing.T) {
	t.Parallel()
	dir := writeTree(t, map[string]string{
		"docs/a.md": "[b](b.md) [web](https://example.com) [top](#top) [sec](b.md#x) [t](b.md \"title\")\n",
		"docs/b.md": "# b\n",
	})
	if out, code := runBase(t, dir, "markdown-links", "."); code != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
}

func TestMarkdownLinksFailsOnABrokenRelativeLink(t *testing.T) {
	t.Parallel()
	dir := writeTree(t, map[string]string{"docs/c.md": "[m](missing.md)\n"})
	out, code := runBase(t, dir, "markdown-links", ".")
	if code != 1 || !strings.Contains(out, "missing.md") {
		t.Fatalf("exit %d: %s", code, out)
	}
}

func TestAffectedCommandSkipsWhenNoChangeIsUnderThePrefix(t *testing.T) {
	t.Parallel()
	dir := writeTree(t, map[string]string{"README.md": "x\n"})
	git(t, dir, "init", "-q")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "init")
	out, code := runBase(t, dir, "affected-command", "HEAD", "docs", "--", "sh", "-c", "exit 3")
	if code != 0 || !strings.Contains(out, "skipped") {
		t.Fatalf("exit %d: %s", code, out)
	}
}

func TestAffectedCommandRunsTheCommandWhenAPrefixChanged(t *testing.T) {
	t.Parallel()
	dir := writeTree(t, map[string]string{"README.md": "x\n"})
	git(t, dir, "init", "-q")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "init")
	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs", "a.md"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "docs")
	out, code := runBase(t, dir, "affected-command", "HEAD~1", "docs", "--", "sh", "-c", "exit 3")
	if code != 3 {
		t.Fatalf("exit %d: %s", code, out)
	}
}

func TestThrowawayDBRunsTheCommandWithADatabaseRemovedAfterwards(t *testing.T) {
	t.Parallel()
	out, code := runBase(t, t.TempDir(), "throwaway-db", "sh", "-c", `printf %s "$DATABASE_URL"`)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
	url, ok := strings.CutPrefix(out, "sqlite://")
	if !ok {
		t.Fatalf("DATABASE_URL = %q", out)
	}
	if _, err := os.Stat(filepath.Dir(url)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("throwaway directory %s still exists", filepath.Dir(url))
	}
}

// TestI0048V9TempProjectCommandPassesOnRightResult is the passing case of temp-project-command.
func TestI0048V9TempProjectCommandPassesOnRightResult(t *testing.T) {
	t.Parallel()
	want := writeTree(t, map[string]string{"want.txt": "hello\n"})
	out, code := runBase(t, t.TempDir(), "temp-project-command", "exact", "0", filepath.Join(want, "want.txt"), "sh", "-c", "echo hello")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
}

// TestI0048V9TempProjectCommandFailsOnWrongResultWithDifference is the failing case.
func TestI0048V9TempProjectCommandFailsOnWrongResultWithDifference(t *testing.T) {
	t.Parallel()
	want := writeTree(t, map[string]string{"want.txt": "hello\n"})
	out, code := runBase(t, t.TempDir(), "temp-project-command", "exact", "0", filepath.Join(want, "want.txt"), "sh", "-c", "echo bye; exit 3")
	if code != 1 || !strings.Contains(out, "expected exit 0, got 3") || !strings.Contains(out, "-hello") || !strings.Contains(out, "+bye") {
		t.Fatalf("exit %d: %s", code, out)
	}
}

// TestI0048V9TempProjectCommandRemovesItsFolders is the cleanup case, for a pass and a fail.
func TestI0048V9TempProjectCommandRemovesItsFolders(t *testing.T) {
	t.Parallel()
	want := writeTree(t, map[string]string{"want.txt": "hello\n"})
	for _, c := range []struct {
		command []string
		code    int
	}{{[]string{"sh", "-c", "echo hello"}, 0}, {[]string{"sh", "-c", "echo bye"}, 1}} {
		tmp := t.TempDir()
		args := append([]string{"exact", "0", filepath.Join(want, "want.txt")}, c.command...)
		out, code := runBaseEnv(t, t.TempDir(), []string{"TMPDIR=" + tmp}, "temp-project-command", args...)
		if code != c.code {
			t.Fatalf("exit %d, want %d: %s", code, c.code, out)
		}
		assertEmpty(t, tmp)
	}
}

// TestI0048V9APISmokePassesOnRightAnswer is the passing case of api-smoke.
func TestI0048V9APISmokePassesOnRightAnswer(t *testing.T) {
	t.Parallel()
	want := writeTree(t, map[string]string{"want.txt": "hello\n"})
	port, server, env := apiCase(t, "hello\n", t.TempDir())
	args := append([]string{port, "/", filepath.Join(want, "want.txt")}, server...)
	out, code := runBaseEnv(t, t.TempDir(), env, "api-smoke", args...)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
}

// TestI0048V9APISmokeFailsOnWrongAnswerWithDifference is the failing case of api-smoke.
func TestI0048V9APISmokeFailsOnWrongAnswerWithDifference(t *testing.T) {
	t.Parallel()
	want := writeTree(t, map[string]string{"want.txt": "hello\n"})
	port, server, env := apiCase(t, "bye\n", t.TempDir())
	args := append([]string{port, "/", filepath.Join(want, "want.txt")}, server...)
	out, code := runBaseEnv(t, t.TempDir(), env, "api-smoke", args...)
	if code != 1 || !strings.Contains(out, "-hello") || !strings.Contains(out, "+bye") {
		t.Fatalf("exit %d: %s", code, out)
	}
}

// TestI0048V9APISmokeStopsTheServerAndRemovesItsFolder is the cleanup case, for a pass and a fail.
func TestI0048V9APISmokeStopsTheServerAndRemovesItsFolder(t *testing.T) {
	t.Parallel()
	want := writeTree(t, map[string]string{"want.txt": "hello\n"})
	for _, c := range []struct{ body, code string }{{"hello\n", "0"}, {"bye\n", "1"}} {
		tmp := t.TempDir()
		port, server, env := apiCase(t, c.body, tmp)
		args := append([]string{port, "/", filepath.Join(want, "want.txt")}, server...)
		out, code := runBaseEnv(t, t.TempDir(), env, "api-smoke", args...)
		if code != map[string]int{"0": 0, "1": 1}[c.code] {
			t.Fatalf("exit %d, want %s: %s", code, c.code, out)
		}
		if !stopped(port) {
			t.Fatalf("the server still answers on port %s after body %q", port, c.body)
		}
		assertEmpty(t, tmp)
	}
}

// TestI0048V9APISmokeStopsAServerStartedByAWrapper is the case of a server that a wrapper
// shell starts and does not pass the signal on: the check must stop the server too.
func TestI0048V9APISmokeStopsAServerStartedByAWrapper(t *testing.T) {
	t.Parallel()
	want := writeTree(t, map[string]string{"want.txt": "hello\n"})
	tmp := t.TempDir()
	port, server, env := apiCase(t, "hello\n", tmp)
	wrapped := []string{"sh", "-c", `"$0" "$@"; true`, server[0], server[1]}
	args := append([]string{port, "/", filepath.Join(want, "want.txt")}, wrapped...)
	out, code := runBaseEnv(t, t.TempDir(), env, "api-smoke", args...)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
	if !stopped(port) {
		t.Fatalf("the wrapped server still answers on port %s", port)
	}
	assertEmpty(t, tmp)
}

// TestI0048V9APISmokeRemovesItsFolderOnSignal sends TERM to a run that waits for a server
// that never answers: the check must still remove its folder and stop the waiting command.
func TestI0048V9APISmokeRemovesItsFolderOnSignal(t *testing.T) {
	t.Parallel()
	want := writeTree(t, map[string]string{"want.txt": "hello\n"})
	var data []byte
	for _, b := range Catalog() {
		if b.Name == "api-smoke" {
			data = b.Data
		}
	}
	script := filepath.Join(t.TempDir(), "api-smoke")
	if err := os.WriteFile(script, data, 0o755); err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	port, _, _ := apiCase(t, "", tmp)
	cmd := exec.Command("sh", script, port, "/", filepath.Join(want, "want.txt"), "sh", "-c", "sleep 30; true")
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), "TMPDIR="+tmp)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	// The signal is sent once the server log exists: the traps are set before it is created.
	deadline := time.Now().Add(10 * time.Second)
	for !serverLogExists(tmp) {
		if time.Now().After(deadline) {
			_ = cmd.Process.Kill()
			t.Fatal("the check did not start its server")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	assertEmpty(t, tmp)
}

// serverLogExists reports whether a run folder under tmp holds the server log.
func serverLogExists(tmp string) bool {
	entries, err := os.ReadDir(tmp)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if _, err := os.Stat(filepath.Join(tmp, e.Name(), "server.log")); err == nil {
			return true
		}
	}
	return false
}

// busyServer starts an HTTP server on a free port that answers body, and returns the port.
// The server stays up until the test ends.
func busyServer(t *testing.T, body string) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		_ = http.Serve(l, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, body)
		}))
	}()
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
}

// wantOutput writes an expected output file holding content and returns its path.
func wantOutput(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "want.txt")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestI0049P22APISmokeStopsWhenThePortAlreadyAnswers: the body of the busy server matches, so
// a check that starts nothing of its own would pass. It must fail, say so, start no server and
// leave the running one alone.
func TestI0049P22APISmokeStopsWhenThePortAlreadyAnswers(t *testing.T) {
	t.Parallel()
	want := writeTree(t, map[string]string{"want.txt": "hello\n"})
	port := busyServer(t, "hello\n")
	tmp := t.TempDir()
	marker := filepath.Join(t.TempDir(), "started")
	args := []string{port, "/", filepath.Join(want, "want.txt"), "touch", marker}
	out, code := runBaseEnv(t, t.TempDir(), []string{"TMPDIR=" + tmp}, "api-smoke", args...)
	if code == 0 || !strings.Contains(out, "already answers") {
		t.Fatalf("exit %d, want a failure that says the port answers: %s", code, out)
	}
	if !answers(port) {
		t.Fatalf("the server on port %s was stopped", port)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatalf("the server command ran: %s exists", marker)
	}
	assertEmpty(t, tmp)
}

// TestI0049P22APISmokeRefusesAPortItCannotProbe: a port that curl rejects is not a busy port.
func TestI0049P22APISmokeRefusesAPortItCannotProbe(t *testing.T) {
	t.Parallel()
	want := writeTree(t, map[string]string{"want.txt": "hello\n"})
	tmp := t.TempDir()
	args := []string{"70000", "/", filepath.Join(want, "want.txt"), "sh", "-c", "exit 0"}
	out, code := runBaseEnv(t, t.TempDir(), []string{"TMPDIR=" + tmp}, "api-smoke", args...)
	if code != 2 || !strings.Contains(out, "cannot probe") || strings.Contains(out, "already answers") {
		t.Fatalf("exit %d: %s", code, out)
	}
	assertEmpty(t, tmp)
}

// TestI0049P23TempProjectCommandExactPassesWhenOnlyTheFolderDiffers: the expected output names
// another temporary folder, and the command prints its own; only the folder differs.
func TestI0049P23TempProjectCommandExactPassesWhenOnlyTheFolderDiffers(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	want := wantOutput(t, tmp+"/tmp.OLDRUN/project\n")
	out, code := runBaseEnv(t, t.TempDir(), []string{"TMPDIR=" + tmp}, "temp-project-command", "exact", "0", want, "sh", "-c", "pwd")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
	assertEmpty(t, tmp)
}

// TestI0049P23TempProjectCommandExactFailsOnAnyOtherDifference: the folder differs and so does a line.
func TestI0049P23TempProjectCommandExactFailsOnAnyOtherDifference(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	want := wantOutput(t, tmp+"/tmp.OLDRUN/project\nhello\n")
	out, code := runBaseEnv(t, t.TempDir(), []string{"TMPDIR=" + tmp}, "temp-project-command", "exact", "0", want, "sh", "-c", "pwd; echo bye")
	if code != 1 || !strings.Contains(out, "-hello") || !strings.Contains(out, "+bye") {
		t.Fatalf("exit %d: %s", code, out)
	}
	assertEmpty(t, tmp)
}

// TestI0049P23TempProjectCommandPartialPassesWhenTheLinesAppearInOrder: partial accepts other
// lines between the expected ones, in the same order; exact and a reversed order do not pass.
func TestI0049P23TempProjectCommandPartialPassesWhenTheLinesAppearInOrder(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	env := []string{"TMPDIR=" + tmp}
	command := []string{"sh", "-c", "echo start; echo hello; echo extra; echo end"}
	inOrder := wantOutput(t, "hello\nend\n")
	reversed := wantOutput(t, "end\nhello\n")
	cases := []struct {
		mode, want string
		code       int
	}{{"partial", inOrder, 0}, {"partial", reversed, 1}, {"exact", inOrder, 1}}
	for _, c := range cases {
		args := append([]string{c.mode, "0", c.want}, command...)
		out, code := runBaseEnv(t, t.TempDir(), env, "temp-project-command", args...)
		if code != c.code {
			t.Fatalf("%s with %s: exit %d, want %d: %s", c.mode, c.want, code, c.code, out)
		}
	}
	assertEmpty(t, tmp)
}

// TestI0049P23TempProjectCommandRefusesAnUnknownComparison: the comparison is the first argument.
func TestI0049P23TempProjectCommandRefusesAnUnknownComparison(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	want := wantOutput(t, "hello\n")
	out, code := runBaseEnv(t, t.TempDir(), []string{"TMPDIR=" + tmp}, "temp-project-command", "loose", "0", want, "sh", "-c", "echo hello")
	if code != 2 || !strings.Contains(out, "exact or partial") {
		t.Fatalf("exit %d: %s", code, out)
	}
	assertEmpty(t, tmp)
}

// TestI0049P23TempProjectCommandPartialComparesTextNotNumbers: awk compares two numeric-looking
// fields as numbers, so 1.10 and 1.1 would match unless the comparison is on text.
func TestI0049P23TempProjectCommandPartialComparesTextNotNumbers(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	env := []string{"TMPDIR=" + tmp}
	want := wantOutput(t, "1.10\n")
	out, code := runBaseEnv(t, t.TempDir(), env, "temp-project-command", "partial", "0", want, "sh", "-c", "echo 1.1")
	if code != 1 {
		t.Fatalf("exit %d, want 1 for 1.1 against 1.10: %s", code, out)
	}
	out, code = runBaseEnv(t, t.TempDir(), env, "temp-project-command", "partial", "0", want, "sh", "-c", "echo 1.10")
	if code != 0 {
		t.Fatalf("exit %d, want 0 for 1.10 against 1.10: %s", code, out)
	}
	assertEmpty(t, tmp)
}

// TestI0049P23TempProjectCommandPartialNeedsAnExpectedLine: an empty expected file would pass
// any output, so partial refuses it before the command runs.
func TestI0049P23TempProjectCommandPartialNeedsAnExpectedLine(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	want := wantOutput(t, "")
	out, code := runBaseEnv(t, t.TempDir(), []string{"TMPDIR=" + tmp}, "temp-project-command", "partial", "0", want, "sh", "-c", "echo anything")
	if code != 2 || !strings.Contains(out, "at least one line") {
		t.Fatalf("exit %d: %s", code, out)
	}
	assertEmpty(t, tmp)
}
