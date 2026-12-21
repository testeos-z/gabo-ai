package reviewerchecks

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// runBase runs one catalog script with sh in dir and returns its output and exit code.
func runBase(t *testing.T, dir, name string, args ...string) (string, int) {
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

func TestCatalogShipsTheThreeBases(t *testing.T) {
	t.Parallel()
	var names []string
	for _, b := range Catalog() {
		names = append(names, b.Name)
		if len(b.Data) == 0 {
			t.Errorf("%s is empty", b.Name)
		}
	}
	if got := strings.Join(names, " "); got != "markdown-links affected-command throwaway-db" {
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
