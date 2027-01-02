package gabocycle

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The starter of the final-run agent (intent 0049 T31, S11). The script runs
// one engine inside bubblewrap with an empty home, a private process namespace
// and only its own program folder, its login file, the input and its
// temporary home bound back. Tests use fake engines; they touch only their own
// t.TempDir folder.
const finalRunScript = "scripts/final-run-start.sh"

type finalRunFixture struct {
	root, bin, home, proof, docs, howTo, prompt string
}

func newFinalRunFixture(t *testing.T) finalRunFixture {
	t.Helper()
	root := t.TempDir()
	f := finalRunFixture{
		root:   root,
		bin:    filepath.Join(root, "bin"),
		home:   filepath.Join(root, "owner-home"),
		proof:  filepath.Join(root, "proof.md"),
		docs:   filepath.Join(root, "docs"),
		howTo:  filepath.Join(root, "how-to-open.md"),
		prompt: filepath.Join(root, "prompt.txt"),
	}
	writeTestFile(t, filepath.Join(f.bin, ".keep"), "")
	writeTestFile(t, filepath.Join(f.home, ".claude", ".credentials.json"), "{\"fake\":\"login\"}\n")
	writeTestFile(t, filepath.Join(f.home, ".ssh", "id_fake"), "fake key\n")
	writeTestFile(t, filepath.Join(f.home, ".netrc"), "fake netrc\n")
	writeTestFile(t, f.proof, "# proof\n")
	writeTestFile(t, filepath.Join(f.docs, "user.md"), "# user docs\n")
	writeTestFile(t, f.howTo, "Open the product with gabo.\n")
	writeTestFile(t, f.prompt, "List the names of your environment variables.\n")
	return f
}

func writeTestFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// writeFakeEngine installs a fake engine with the given shell body.
func writeFakeEngine(t *testing.T, f finalRunFixture, name, body string) {
	t.Helper()
	src := "#!/bin/sh\n" + body + "\n"
	if err := os.WriteFile(filepath.Join(f.bin, name), []byte(src), 0o755); err != nil {
		t.Fatal(err)
	}
}

// recordingEngine prints what the run can see: its arguments, working folder,
// environment, the files of the owner home, every process environment visible
// to it and its descriptors.
func recordingEngine(f finalRunFixture) string {
	return "echo \"ARGS=$*\"\n" +
		"echo \"CWD=$(pwd)\"\n" +
		"env\n" +
		"find . | sort\n" +
		"for p in " + f.home + "/.ssh/id_fake " + f.home + "/.netrc " + f.home + "/.claude/.credentials.json; do if [ -e \"$p\" ]; then echo \"VISIBLE $p\"; fi; done\n" +
		"for p in /proc/[0-9]*/environ; do tr '\\0' '\\n' < \"$p\" 2>/dev/null; done\n" +
		"for fd in /proc/$/fd/*; do echo \"FD $(basename \"$fd\") $(readlink \"$fd\")\"; done\n" +
		"echo \"fake answer\"\n"
}

func (f finalRunFixture) env() []string {
	return []string{
		"PATH=" + f.bin + ":/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin",
		"HOME=" + f.home,
		"DEMO_TOKEN=invented-0049",
		"GH_TOKEN=invented-0049",
		// The run's scratch folder stays under the test's own temporary folder.
		"TMPDIR=" + f.root,
	}
}

// runIn runs the starter with the given leading options and positional
// arguments, from dir. It returns the output and the error.
func runIn(t *testing.T, f finalRunFixture, dir string, opts []string, engine string, args ...string) (string, error) {
	t.Helper()
	script, err := filepath.Abs(finalRunScript)
	if err != nil {
		t.Fatal(err)
	}
	all := append([]string{script}, opts...)
	all = append(all, engine, f.proof, f.docs, f.howTo, f.prompt)
	all = append(all, args...)
	cmd := exec.Command("bash", all...)
	cmd.Dir = dir
	cmd.Env = f.env()
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func runFinalRun(t *testing.T, f finalRunFixture, engine string) (string, error) {
	t.Helper()
	return runIn(t, f, f.root, nil, engine)
}

// answerOf returns the answer file the run printed.
func answerOf(t *testing.T, out string) string {
	t.Helper()
	m := regexp.MustCompile(`answer: (\S+)`).FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("the run printed no answer path:\n%s", out)
	}
	return m[1]
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// TestI0049P24_InputHoldsOnlyTheAllowedFiles: the agent's input folder holds
// the proof document, the user docs and how to open the product, and nothing else.
func TestI0049P24_InputHoldsOnlyTheAllowedFiles(t *testing.T) {
	requireBwrap(t)
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", recordingEngine(f))
	out, err := runFinalRun(t, f, "claude")
	if err != nil {
		t.Fatalf("final run failed: %v\n%s", err, out)
	}
	var got []string
	for _, line := range strings.Split(readFile(t, answerOf(t, out)), "\n") {
		if line == "." || strings.HasPrefix(line, "./") {
			got = append(got, line)
		}
	}
	want := ".|./docs|./docs/user.md|./how-to-open.md|./proof.md"
	if strings.Join(got, "|") != want {
		t.Errorf("input folder = %v, want %s", got, want)
	}
}

// TestI0049P24_SymlinkInDocsIsRefused: a link could point outside the input.
func TestI0049P24_SymlinkInDocsIsRefused(t *testing.T) {
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", recordingEngine(f))
	secret := filepath.Join(f.root, "secret.txt")
	writeTestFile(t, secret, "not for the run\n")
	if err := os.Symlink(secret, filepath.Join(f.docs, "link.md")); err != nil {
		t.Fatal(err)
	}
	out, err := runFinalRun(t, f, "claude")
	if err == nil || !strings.Contains(out, "refused") {
		t.Fatalf("a symlink in the docs folder must be refused:\n%s", out)
	}
}

// TestI0049P24_HiddenFileInDocsIsRefused: a hidden file (for example .env) is refused.
func TestI0049P24_HiddenFileInDocsIsRefused(t *testing.T) {
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", recordingEngine(f))
	writeTestFile(t, filepath.Join(f.docs, ".env"), "SECRET=invented-0049\n")
	out, err := runFinalRun(t, f, "claude")
	if err == nil || !strings.Contains(out, "refused") {
		t.Fatalf("a hidden file in the docs folder must be refused:\n%s", out)
	}
}

// TestI0049P24_PlanAndSpecAreRefused: the plan, the spec and coder reports never enter the input.
func TestI0049P24_PlanAndSpecAreRefused(t *testing.T) {
	for _, name := range []string{"plan.md", "spec.md", "report-coder.md"} {
		t.Run(name, func(t *testing.T) {
			f := newFinalRunFixture(t)
			writeFakeEngine(t, f, "claude", recordingEngine(f))
			writeTestFile(t, filepath.Join(f.docs, name), "internal\n")
			out, err := runFinalRun(t, f, "claude")
			if err == nil || !strings.Contains(out, "refused") {
				t.Fatalf("%s in the docs folder must be refused:\n%s", name, out)
			}
		})
	}
}

// TestI0049P24_ProofMustBeNamedProofMd: only a regular file named proof.md is the proof.
func TestI0049P24_ProofMustBeNamedProofMd(t *testing.T) {
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", recordingEngine(f))
	other := filepath.Join(f.root, "plan.md")
	writeTestFile(t, other, "# plan\n")
	out, err := runIn(t, f, f.root, nil, "claude")
	_ = out
	if err != nil {
		t.Fatalf("control run failed: %v\n%s", err, out)
	}
	cmd := exec.Command("bash", mustAbs(t, finalRunScript), "claude", other, f.docs, f.howTo, f.prompt)
	cmd.Env = f.env()
	out2, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("a proof that is not named proof.md must be refused:\n%s", out2)
	}
}

// TestI0049P24_DocsArgumentNamedDeleteCannotDeleteAnything: a folder whose name
// starts with a dash is read as a path, never as an option of find or rm.
// The test runs in its own temporary folder and keeps a sentinel file there.
func TestI0049P24_DocsArgumentNamedDeleteCannotDeleteAnything(t *testing.T) {
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", recordingEngine(f))
	cwd := t.TempDir()
	sentinel := filepath.Join(cwd, "keep.txt")
	writeTestFile(t, sentinel, "keep\n")
	writeTestFile(t, filepath.Join(cwd, "-delete", "user.md"), "# user docs\n")
	writeTestFile(t, filepath.Join(cwd, "-ok", "x.md"), "x\n")
	script := mustAbs(t, finalRunScript)
	cmd := exec.Command("bash", script, "claude", f.proof, "-delete", f.howTo, f.prompt)
	cmd.Dir = cwd
	cmd.Env = f.env()
	_, _ = cmd.CombinedOutput()
	if _, err := os.Stat(sentinel); err != nil {
		t.Fatalf("the sentinel was removed by a run with a docs folder named -delete: %v", err)
	}
}

// TestI0049P25_ParentTokenIsNotReadableFromTheRun: a token in the parent
// environment, and in an ancestor's, is not readable from the run.
func TestI0049P25_ParentTokenIsNotReadableFromTheRun(t *testing.T) {
	requireBwrap(t)
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", recordingEngine(f))
	// The token sits in the initial environment of an ancestor of the starter
	// (an intermediate shell that stays alive), so it is readable from /proc
	// unless the run is in its own process namespace.
	script := mustAbs(t, finalRunScript)
	cmd := exec.Command("env", "INVENTED_ANCESTOR=invented-0049-ancestor", "bash", "-c", `bash "$0" "$@"; :`, script, "claude", f.proof, f.docs, f.howTo, f.prompt)
	cmd.Env = f.env()
	raw, err := cmd.CombinedOutput()
	out := string(raw)
	if err != nil {
		t.Fatalf("final run failed: %v\n%s", err, out)
	}
	answer := readFile(t, answerOf(t, out))
	if strings.Contains(answer, "invented-0049") {
		t.Errorf("a parent token reached the run:\n%s", answer)
	}
}

// TestI0049P25_OwnerHomeFilesAreNotVisible: other files of the owner home
// (ssh, netrc, and the login of the engine itself) are not visible to the run.
func TestI0049P25_OwnerHomeFilesAreNotVisible(t *testing.T) {
	requireBwrap(t)
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", recordingEngine(f))
	out, err := runFinalRun(t, f, "claude")
	if err != nil {
		t.Fatalf("final run failed: %v\n%s", err, out)
	}
	if strings.Contains(readFile(t, answerOf(t, out)), "VISIBLE") {
		t.Errorf("an owner file is visible to the run")
	}
}

// TestI0049P25_UnavailableEngineIsNotRun: an engine that is not installed reads "not run" with its name.
func TestI0049P25_UnavailableEngineIsNotRun(t *testing.T) {
	f := newFinalRunFixture(t)
	out, err := runFinalRun(t, f, "codex")
	if err == nil || !strings.Contains(out, "not run: codex") {
		t.Fatalf("an engine that is not installed must read not run with its name:\n%s", out)
	}
}

// TestI0049P25_BwrapThatCannotStartIsNotRun: when bwrap cannot start, the run is not started.
func TestI0049P25_BwrapThatCannotStartIsNotRun(t *testing.T) {
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", recordingEngine(f))
	writeFakeEngine(t, f, "bwrap", "echo 'bwrap: no user namespaces' >&2\nexit 1\n")
	out, err := runFinalRun(t, f, "claude")
	want := "not run: claude cannot hide the owner's files on this machine (bwrap)"
	if err == nil || !strings.Contains(out, want) {
		t.Fatalf("when bwrap cannot start the run must read %q:\n%s", want, out)
	}
	if strings.Contains(out, "answer:") {
		t.Errorf("the engine ran without bwrap:\n%s", out)
	}
}

// TestI0049P25_OpenCodeDatabaseIsNotGiven: OpenCode keeps its login in the owner's database with the owner's sessions.
func TestI0049P25_OpenCodeDatabaseIsNotGiven(t *testing.T) {
	f := newFinalRunFixture(t)
	writeTestFile(t, filepath.Join(f.home, ".local", "share", "opencode", "opencode.db"), "owner sessions\n")
	writeFakeEngine(t, f, "opencode", recordingEngine(f))
	out, err := runFinalRun(t, f, "opencode")
	if err == nil || !strings.Contains(out, "not run: opencode") {
		t.Fatalf("an OpenCode run must not start with the owner database:\n%s", out)
	}
}

// TestI0049P25_EngineFailureIsNotRun: a non-zero exit is reported as not run with its reason.
func TestI0049P25_EngineFailureIsNotRun(t *testing.T) {
	requireBwrap(t)
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", "echo broken\nexit 5\n")
	out, err := runFinalRun(t, f, "claude")
	if err == nil || !strings.Contains(out, "not run: claude exited with status 5") {
		t.Fatalf("a failed engine must read not run with its status:\n%s", out)
	}
}

// TestI0049P25_EmptyAnswerIsNotRun: an empty answer is never a pass.
func TestI0049P25_EmptyAnswerIsNotRun(t *testing.T) {
	requireBwrap(t)
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", "true\n")
	out, err := runFinalRun(t, f, "claude")
	if err == nil || !strings.Contains(out, "not run: claude gave no answer") {
		t.Fatalf("an empty answer must read not run:\n%s", out)
	}
}

// TestI0049P25_TimeLimitStopsTheRun: the run stops at its time limit.
func TestI0049P25_TimeLimitStopsTheRun(t *testing.T) {
	requireBwrap(t)
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", "echo started\nsleep 60\n")
	start := time.Now()
	out, err := runIn(t, f, f.root, []string{"--timeout", "2"}, "claude")
	if err == nil || !strings.Contains(out, "time limit") {
		t.Fatalf("the run must stop at its time limit:\n%s", out)
	}
	if time.Since(start) > 40*time.Second {
		t.Errorf("the time limit was not applied in time: %s", time.Since(start))
	}
}

// TestI0049P25_TermStopsTheRunAndRemovesItsHome: TERM to the starter stops the
// run promptly and removes the temporary home; the input and the answer stay.
func TestI0049P25_TermStopsTheRunAndRemovesItsHome(t *testing.T) {
	requireBwrap(t)
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", "echo started\nsleep 60\n")
	script := mustAbs(t, finalRunScript)
	cmd := exec.Command("bash", script, "claude", f.proof, f.docs, f.howTo, f.prompt)
	cmd.Env = f.env()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var answer string
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		matches, _ := filepath.Glob(filepath.Join(f.root, "gabo-final-run.*", "answer.txt"))
		if len(matches) == 1 {
			if raw, _ := os.ReadFile(matches[0]); strings.Contains(string(raw), "started") {
				answer = matches[0]
				break
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	if answer == "" {
		_ = cmd.Process.Kill()
		t.Fatal("the fake engine did not start")
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		_ = cmd.Process.Kill()
		t.Fatal("TERM did not stop the run")
	}
	dir := filepath.Dir(answer)
	if _, err := os.Stat(filepath.Join(dir, "home")); err == nil {
		t.Errorf("the temporary home was not removed after TERM")
	}
	if _, err := os.Stat(filepath.Join(dir, "input")); err != nil {
		t.Errorf("the input folder must stay: %v", err)
	}
}

// TestI0049P24_TemporaryHomeIsRemoved: after a normal run only the answer and the input stay.
func TestI0049P24_TemporaryHomeIsRemoved(t *testing.T) {
	requireBwrap(t)
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", recordingEngine(f))
	out, err := runFinalRun(t, f, "claude")
	if err != nil {
		t.Fatalf("final run failed: %v\n%s", err, out)
	}
	dir := filepath.Dir(answerOf(t, out))
	if _, err := os.Stat(filepath.Join(dir, "home")); err == nil {
		t.Errorf("the temporary home was not removed")
	}
}

// TestI0049P25_RelativeTmpdirIsRefused: a relative TMPDIR is refused.
func TestI0049P25_RelativeTmpdirIsRefused(t *testing.T) {
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", recordingEngine(f))
	script := mustAbs(t, finalRunScript)
	cmd := exec.Command("bash", script, "claude", f.proof, f.docs, f.howTo, f.prompt)
	cmd.Env = append(f.env(), "TMPDIR=relative-dir")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("a relative TMPDIR must be refused:\n%s", out)
	}
}

// TestI0049P25_InheritedDescriptorsAreClosed: descriptors above 2 do not reach the engine.
func TestI0049P25_InheritedDescriptorsAreClosed(t *testing.T) {
	requireBwrap(t)
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", recordingEngine(f))
	script := mustAbs(t, finalRunScript)
	cmd := exec.Command("bash", script, "claude", f.proof, f.docs, f.howTo, f.prompt)
	cmd.Env = f.env()
	r1, w1, _ := os.Pipe()
	r2, w2, _ := os.Pipe()
	defer r1.Close()
	defer w1.Close()
	defer r2.Close()
	defer w2.Close()
	cmd.ExtraFiles = []*os.File{r1, w2}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("final run failed: %v\n%s", err, out)
	}
	answer := readFile(t, answerOf(t, string(out)))
	if strings.Contains(answer, "pipe:") {
		t.Errorf("an inherited pipe reached the engine:\n%s", answer)
	}
}

// TestI0049P24_ModelIsPassedToTheEngine: --model reaches the engine.
func TestI0049P24_ModelIsPassedToTheEngine(t *testing.T) {
	requireBwrap(t)
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", recordingEngine(f))
	out, err := runIn(t, f, f.root, []string{"--model", "haiku-test"}, "claude")
	if err != nil {
		t.Fatalf("final run failed: %v\n%s", err, out)
	}
	if !strings.Contains(readFile(t, answerOf(t, out)), "--model haiku-test") {
		t.Errorf("the model was not passed to the engine")
	}
}

// TestI0049P24_ProductFolderIsCopiedIntoInput: the product build is copied into the input.
func TestI0049P24_ProductFolderIsCopiedIntoInput(t *testing.T) {
	requireBwrap(t)
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", recordingEngine(f))
	product := filepath.Join(f.root, "product")
	writeTestFile(t, filepath.Join(product, "index.html"), "<p>build</p>\n")
	out, err := runIn(t, f, f.root, []string{"--product", product}, "claude")
	if err != nil {
		t.Fatalf("final run failed: %v\n%s", err, out)
	}
	if !strings.Contains(readFile(t, answerOf(t, out)), "./product/index.html") {
		t.Errorf("the product build is not in the input")
	}
}

func mustAbs(t *testing.T, p string) string {
	t.Helper()
	abs, err := filepath.Abs(p)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

// TestI0049P24_TrailingSlashLinkIsRefused: a link named with a trailing slash is still a link.
func TestI0049P24_TrailingSlashLinkIsRefused(t *testing.T) {
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", recordingEngine(f))
	target := filepath.Join(f.root, "elsewhere")
	writeTestFile(t, filepath.Join(target, "user.md"), "outside\n")
	link := filepath.Join(f.root, "dl")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	for _, spelled := range []string{link + "/", link + "//", link + "/."} {
		cmd := exec.Command("bash", mustAbs(t, finalRunScript), "claude", f.proof, spelled, f.howTo, f.prompt)
		cmd.Env = f.env()
		raw, err := cmd.CombinedOutput()
		if err == nil || !strings.Contains(string(raw), "refused") {
			t.Fatalf("a link spelled %q must be refused:\n%s", spelled, raw)
		}
	}
}

// TestI0049P24_PlanNameInAnyInputFileIsRefused: the how-to-open file and the
// docs may not carry the plan or a report, whatever their folder.
func TestI0049P24_PlanNameInAnyInputFileIsRefused(t *testing.T) {
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", recordingEngine(f))
	plan := filepath.Join(f.root, "plan.md")
	writeTestFile(t, plan, "# plan\n")
	cmd := exec.Command("bash", mustAbs(t, finalRunScript), "claude", f.proof, f.docs, plan, f.prompt)
	cmd.Env = f.env()
	raw, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(raw), "refused") {
		t.Fatalf("a plan used as how-to-open must be refused:\n%s", raw)
	}
}

// requireBwrap skips a test that needs a working bwrap, and says why.
func requireBwrap(t *testing.T) {
	t.Helper()
	bw, err := exec.LookPath("bwrap")
	if err != nil {
		t.Skip("bwrap is not installed here: the run is not started (not run)")
	}
	probe := exec.Command(bw, "--ro-bind", "/usr", "/usr", "--symlink", "usr/lib64", "/lib64", "--symlink", "usr/lib", "/lib", "--symlink", "usr/bin", "/bin", "--proc", "/proc", "--dev", "/dev", "--unshare-pid", "--", "/usr/bin/true")
	if out, err := probe.CombinedOutput(); err != nil {
		t.Skipf("bwrap cannot start here: %v %s", err, out)
	}
}

// TestI0049P25_StderrOnlyIsNotAnAnswer: text on stderr alone is not an answer.
func TestI0049P25_StderrOnlyIsNotAnAnswer(t *testing.T) {
	requireBwrap(t)
	f := newFinalRunFixture(t)
	writeFakeEngine(t, f, "claude", "echo 'header only on stderr' >&2\n")
	out, err := runFinalRun(t, f, "claude")
	if err == nil || !strings.Contains(out, "not run: claude gave no answer") {
		t.Fatalf("an answer that is only on stderr must read not run:\n%s", out)
	}
}
