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
	for _, want := range []string{"--chat", "--translation", "--close-after", "--close", "--approve"} {
		if !strings.Contains(out, want) {
			t.Fatalf("help lacks %s:\n%s", want, out)
		}
	}
}

func TestCommandApproveWritesTheChatRow(t *testing.T) {
	t.Parallel()
	files, store := fixture(map[string]string{approveSpec: specDraft})
	specAbs := "/repo/" + approveSpec
	pages := &fakePages{open: map[string][]Version{specAbs: {VersionOf(specDraft)}}}
	uc := UseCase{Files: files, Settings: fakeSettings{name: "Ana"}, Pages: pages, Store: store, Now: fixedNow}
	out, err := runCommand(t, uc, "--approve", specAbs)
	if err != nil {
		t.Fatalf("--approve: %v", err)
	}
	if !strings.Contains(out, "as Ana on 2026-12-31, channel chat") || !strings.Contains(store.files[approveSpec], "| Ana | 2026-12-31 | channel: chat |") {
		t.Errorf("output %q, spec:\n%s", out, store.files[approveSpec])
	}
}

func TestCommandApproveSaysWhyItRefuses(t *testing.T) {
	t.Parallel()
	files, store := fixture(map[string]string{approveSpec: specDraft})
	specAbs := "/repo/" + approveSpec
	pages := &fakePages{open: map[string][]Version{specAbs: {VersionOf("# an older text\n")}}}
	uc := UseCase{Files: files, Settings: fakeSettings{name: "Ana"}, Pages: pages, Store: store, Now: fixedNow}
	_, err := runCommand(t, uc, "--approve", specAbs)
	if err == nil || !strings.Contains(err.Error(), "changed after you opened it") || !strings.Contains(err.Error(), "gabo read") || len(store.saves) != 0 {
		t.Fatalf("err = %v, saves = %v; want the change message and no save", err, store.saves)
	}
}

func TestCommandApproveTakesNoOtherFlag(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"--approve", "--chat", "/repo/x"}, {"--approve", "--close", "/repo/x"}, {"--approve", "--translation", "es=/tmp/x.md", "/repo/x"}} {
		if _, err := runCommand(t, UseCase{}, args...); err == nil {
			t.Errorf("%v: accepted, want a refusal", args)
		}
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

func TestCommandApproveNamesTheProofDocument(t *testing.T) {
	t.Parallel()
	planAbs := "/repo/" + approvePlan
	files, store := fixture(map[string]string{approvePlan: planDraft, approveProof: proofDraft})
	pages := &fakePages{open: map[string][]Version{planAbs: {VersionOf(planDraft)}}}
	uc := UseCase{Files: files, Settings: fakeSettings{name: "Ana"}, Pages: pages, Store: store, Now: fixedNow}
	_, err := runCommand(t, uc, "--approve", planAbs)
	if err == nil || !strings.Contains(err.Error(), "proof.md") || len(store.saves) != 0 {
		t.Fatalf("err = %v, saves = %v; want a message that names proof.md and no save", err, store.saves)
	}
}
