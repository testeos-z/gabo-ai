package gabocycle

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// The starter of the final-run agent (intent 0049 T31, S11). The script runs
// one engine in a clean environment, with a temporary home that holds only the
// login of that engine and an input folder that holds only the proof document,
// the user docs and how to open the product.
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

// writeFakeEngine installs a fake engine that records its environment, its
// working folder and its arguments in record, then answers.
func writeFakeEngine(t *testing.T, f finalRunFixture, name, record string) {
	t.Helper()
	body := "#!/bin/sh\n" +
		"{ env; echo \"CWD=$(pwd)\"; find . | sort; cat /proc/$PPID/environ 2>/dev/null | tr '\\0' '\\n' | sed 's/^/PARENT /'; } > '" + record + "'\n" +
		"echo 'fake answer'\n"
	if err := os.WriteFile(filepath.Join(f.bin, name), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func (f finalRunFixture) env() []string {
	return []string{
		"PATH=" + f.bin + ":/usr/bin:/bin",
		"HOME=" + f.home,
		"DEMO_TOKEN=invented-0049",
		"FINAL_RUN_CLEAN=",
		"GH_TOKEN=invented-0049",
		// The run's scratch folder stays under the test's own temporary folder.
		"TMPDIR=" + f.root,
	}
}

func runFinalRun(t *testing.T, f finalRunFixture, engine string) (string, error) {
	t.Helper()
	script, err := filepath.Abs(finalRunScript)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", script, engine, f.proof, f.docs, f.howTo, f.prompt)
	cmd.Env = f.env()
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// TestI0049P24_InputHoldsOnlyTheAllowedFiles: the agent's input folder holds
// the proof document, the user docs and how to open the product, and nothing else.
func TestI0049P24_InputHoldsOnlyTheAllowedFiles(t *testing.T) {
	f := newFinalRunFixture(t)
	record := filepath.Join(f.root, "child.txt")
	writeFakeEngine(t, f, "claude", record)

	out, err := runFinalRun(t, f, "claude")
	if err != nil {
		t.Fatalf("final run failed: %v\n%s", err, out)
	}
	raw, err := os.ReadFile(record)
	if err != nil {
		t.Fatalf("the engine did not run: %v", err)
	}
	var got []string
	for _, line := range strings.Split(string(raw), "\n") {
		if line == "." || strings.HasPrefix(line, "./") {
			got = append(got, line)
		}
	}
	sort.Strings(got)
	want := []string{".", "./docs", "./docs/user.md", "./how-to-open.md", "./proof.md"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("input folder = %v, want %v", got, want)
	}
}

// TestI0049P25_ParentTokenIsNotInTheRun: the parent's token does not reach the
// run, and the run's home is not the owner's home.
func TestI0049P25_ParentTokenIsNotInTheRun(t *testing.T) {
	f := newFinalRunFixture(t)
	record := filepath.Join(f.root, "child.txt")
	writeFakeEngine(t, f, "claude", record)

	if out, err := runFinalRun(t, f, "claude"); err != nil {
		t.Fatalf("final run failed: %v\n%s", err, out)
	}
	raw, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	env := string(raw)
	if strings.Contains(env, "DEMO_TOKEN") || strings.Contains(env, "invented-0049") {
		t.Errorf("the parent token reached the run:\n%s", env)
	}
	if strings.Contains(env, "\nHOME="+f.home+"\n") {
		t.Errorf("the run uses the owner's home")
	}
}

// TestI0049P25_UnavailableEngineIsNotRun: an engine that is not installed
// reads "not run" with its name and starts nothing.
func TestI0049P25_UnavailableEngineIsNotRun(t *testing.T) {
	f := newFinalRunFixture(t)
	out, err := runFinalRun(t, f, "codex")
	if err == nil {
		t.Fatalf("an engine that is not installed must not succeed:\n%s", out)
	}
	if !strings.Contains(out, "not run: codex") {
		t.Errorf("output = %q, want a line naming the engine with not run", out)
	}
}

// TestI0049P24_SymlinkInDocsIsRefused: a link in the docs folder could point
// outside the input folder, so the run is refused before any engine starts.
func TestI0049P24_SymlinkInDocsIsRefused(t *testing.T) {
	f := newFinalRunFixture(t)
	record := filepath.Join(f.root, "child.txt")
	writeFakeEngine(t, f, "claude", record)
	secret := filepath.Join(f.root, "secret.txt")
	writeTestFile(t, secret, "not for the run\n")
	if err := os.Symlink(secret, filepath.Join(f.docs, "link.md")); err != nil {
		t.Fatal(err)
	}

	out, err := runFinalRun(t, f, "claude")
	if err == nil {
		t.Fatalf("a symlink in the docs folder must be refused:\n%s", out)
	}
	if _, statErr := os.Stat(record); statErr == nil {
		t.Errorf("the engine started although the run was refused")
	}
}

// TestI0049P25_ParentEnvironmentIsNotReadableFromTheRun: the engine's parent
// process holds no variable of the parent environment either.
func TestI0049P25_ParentEnvironmentIsNotReadableFromTheRun(t *testing.T) {
	f := newFinalRunFixture(t)
	record := filepath.Join(f.root, "child.txt")
	writeFakeEngine(t, f, "claude", record)
	if out, err := runFinalRun(t, f, "claude"); err != nil {
		t.Fatalf("final run failed: %v\n%s", err, out)
	}
	raw, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "invented-0049") {
		t.Errorf("a parent variable is readable from the run:\n%s", raw)
	}
}

// TestI0049P24_HiddenFileInDocsIsRefused: a hidden file (for example .env)
// in the docs folder is refused before any engine starts.
func TestI0049P24_HiddenFileInDocsIsRefused(t *testing.T) {
	f := newFinalRunFixture(t)
	record := filepath.Join(f.root, "child.txt")
	writeFakeEngine(t, f, "claude", record)
	writeTestFile(t, filepath.Join(f.docs, ".env"), "SECRET=invented-0049\n")

	out, err := runFinalRun(t, f, "claude")
	if err == nil {
		t.Fatalf("a hidden file in the docs folder must be refused:\n%s", out)
	}
	if _, statErr := os.Stat(record); statErr == nil {
		t.Errorf("the engine started although the run was refused")
	}
}

// TestI0049P25_OpenCodeDatabaseIsNotGiven: OpenCode keeps its login in the
// owner's database with the owner's sessions, so its run is not started.
func TestI0049P25_OpenCodeDatabaseIsNotGiven(t *testing.T) {
	f := newFinalRunFixture(t)
	writeTestFile(t, filepath.Join(f.home, ".local", "share", "opencode", "opencode.db"), "owner sessions\n")
	record := filepath.Join(f.root, "child.txt")
	writeFakeEngine(t, f, "opencode", record)

	out, err := runFinalRun(t, f, "opencode")
	if err == nil {
		t.Fatalf("an OpenCode run must not start with the owner database:\n%s", out)
	}
	if !strings.Contains(out, "not run: opencode") {
		t.Errorf("output = %q, want a line naming opencode with not run", out)
	}
	if _, statErr := os.Stat(record); statErr == nil {
		t.Errorf("the OpenCode engine started")
	}
}
