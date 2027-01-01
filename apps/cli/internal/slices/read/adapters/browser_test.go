package adapters

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeOpener writes a script named name in dir that exits with code.
func fakeOpener(t *testing.T, dir, name, code string) {
	t.Helper()
	script := "#!/bin/sh\necho 'no display' >&2\nexit " + code + "\n"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
}

// The verifier of T16 found that a failing opener gave no reason: the browser place must report it.
func TestBrowserReportsAnOpenerThatFails(t *testing.T) {
	dir := t.TempDir()
	fakeOpener(t, dir, "xdg-open", "3")
	t.Setenv("PATH", dir)
	err := Browser{GOOS: "linux"}.Open("http://127.0.0.1:9/token/")
	if err == nil || !strings.Contains(err.Error(), "exit status 3") {
		t.Fatalf("Open = %v; want the opener's failure", err)
	}
}

func TestBrowserAcceptsAnOpenerThatWorks(t *testing.T) {
	dir := t.TempDir()
	fakeOpener(t, dir, "xdg-open", "0")
	t.Setenv("PATH", dir)
	if err := (Browser{GOOS: "linux"}).Open("http://127.0.0.1:9/token/"); err != nil {
		t.Fatalf("Open: %v", err)
	}
}
