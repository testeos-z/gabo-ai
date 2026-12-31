package read

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func runCommand(t *testing.T, uc UseCase, args ...string) (string, error) {
	t.Helper()
	cmd := NewCommand(uc)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestCommandHelpListsTheForms(t *testing.T) {
	t.Parallel()
	out, err := runCommand(t, UseCase{}, "--help")
	if err != nil {
		t.Fatalf("--help: %v", err)
	}
	for _, want := range []string{"--chat", "--translation", "--close-after", "--close"} {
		if !strings.Contains(out, want) {
			t.Fatalf("help lacks %s:\n%s", want, out)
		}
	}
	if strings.Contains(out, "--approve") {
		t.Fatalf("help lists --approve, which is built later (T17, T18):\n%s", out)
	}
}

func TestCommandRefusesOtherFilesAndServesNothing(t *testing.T) {
	t.Parallel()
	pages := &fakePages{}
	uc := UseCase{Files: repoWith(map[string]string{"/repo/README.md": "x"}), Settings: fakeSettings{reading: Reading{Place: "browser"}}, Pages: pages, Opener: &fakeOpener{}}
	_, err := runCommand(t, uc, "/repo/README.md")
	if !errors.Is(err, ErrRefused) {
		t.Fatalf("err = %v, want ErrRefused", err)
	}
	if len(pages.served) != 0 {
		t.Fatal("a refused file serves nothing")
	}
}

func TestCommandRejectsBadFlags(t *testing.T) {
	t.Parallel()
	uc := UseCase{Files: repoWith(nil), Settings: fakeSettings{reading: Reading{Place: "link"}}, Pages: &fakePages{}}
	for _, args := range [][]string{
		{specPath, "--translation", "fr"},
		{specPath, "--translation", "=/scratch/fr.md"},
		{specPath, "--close-after", "0s"},
		{specPath, "--close-after", "soon"},
		{specPath, "--close", "--chat"},
	} {
		if _, err := runCommand(t, uc, args...); err == nil {
			t.Fatalf("%v: no error", args)
		}
	}
}

func TestCommandChatPrintsTheDocument(t *testing.T) {
	t.Parallel()
	pages, opener := &fakePages{}, &fakeOpener{}
	uc := UseCase{Files: repoWith(nil), Settings: fakeSettings{reading: Reading{Place: "browser"}}, Pages: pages, Opener: opener}
	out, err := runCommand(t, uc, specPath, "--chat")
	if err != nil || out != specText {
		t.Fatalf("out = %q, err = %v", out, err)
	}
	if len(pages.served) != 0 || len(opener.opened) != 0 {
		t.Fatal("--chat serves and opens nothing")
	}
}

func TestCommandPrintsTheLinkAndWaitsForTheClose(t *testing.T) {
	t.Parallel()
	pages := &fakePages{closeCount: 1}
	uc := UseCase{Files: repoWith(nil), Settings: fakeSettings{reading: Reading{Place: "link"}}, Pages: pages}
	out, err := runCommand(t, uc, specPath)
	if err != nil || !strings.Contains(out, "link: http://127.0.0.1:9/token/") {
		t.Fatalf("out = %q, err = %v", out, err)
	}
	out, err = runCommand(t, uc, specPath, "--close")
	if err != nil || !strings.Contains(out, "closed 1 page(s)") || len(pages.closed) != 1 {
		t.Fatalf("close: out = %q, closed = %v, err = %v", out, pages.closed, err)
	}
}
func TestCommandRejectsChatWithPageOptions(t *testing.T) {
	t.Parallel()
	uc := UseCase{Files: repoWith(nil), Settings: fakeSettings{reading: Reading{Place: "link"}}, Pages: &fakePages{}}
	for _, args := range [][]string{
		{specPath, "--chat", "--translation", "fr=/scratch/fr.md"},
		{specPath, "--chat", "--close-after", "1h"},
	} {
		if _, err := runCommand(t, uc, args...); err == nil {
			t.Fatalf("%v: no error for a page option with --chat", args)
		}
	}
}
