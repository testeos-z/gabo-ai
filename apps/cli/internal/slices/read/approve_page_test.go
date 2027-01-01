package read

import (
	"context"
	"strings"
	"testing"
)

func TestConfirmNamesTheApproverAndTheTwoButtons(t *testing.T) {
	t.Parallel()
	page := Page{Document: "docs/product/intents/0049-x/spec.md", Version: "v1", Approval: &PageApproval{Name: "Ana"}}
	out := page.RenderConfirm()
	for _, want := range []string{
		"<h1>Approve this document?</h1>",
		"<p>You approve as Ana.</p>",
		"You approve the English original of docs/product/intents/0049-x/spec.md as it is now.",
		"Nothing is committed, pushed or merged.",
		"autofocus>Cancel</button>",
		">Approve</button>",
		"action=\"./\"",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("confirmation lacks %q:\n%s", want, out)
		}
	}
	if strings.Index(out, "Cancel") > strings.Index(out, ">Approve<") {
		t.Errorf("Cancel must come before Approve")
	}
	if strings.Contains(out, "proof document") {
		t.Errorf("a spec confirmation names no proof document")
	}
}

func TestConfirmOfAPlanSaysItsProofIsOpenedToo(t *testing.T) {
	t.Parallel()
	page := Page{Document: "docs/product/intents/0049-x/plan.md", Version: "v1", Approval: &PageApproval{Name: "Ana"}}
	if out := page.RenderConfirm(); !strings.Contains(out, "The approval covers the plan and its proof document, and both must be opened first.") {
		t.Errorf("a plan confirmation lacks the proof line:\n%s", out)
	}
}

func TestDonePageSaysAcceptedByAndEnded(t *testing.T) {
	t.Parallel()
	out := Page{Document: "x/spec.md"}.RenderDone(Approved{Name: "Ana", Date: "2027-01-01", Channel: ChannelPage})
	if !strings.Contains(out, "Accepted by Ana on 2027-01-01 with page. This page has ended.") {
		t.Errorf("done page lacks the acceptance line:\n%s", out)
	}
}

func TestAcceptedSpecReadsReadOnlyWithNoButton(t *testing.T) {
	t.Parallel()
	files, _ := fixture(map[string]string{approveSpec: specApproved})
	pages := &fakePages{}
	u := UseCase{Files: files, Settings: fakeSettings{name: "Ana", reading: Reading{Place: "link"}}, Pages: pages}
	if _, err := u.Open(context.Background(), Request{Document: "/repo/" + approveSpec}); err != nil {
		t.Fatalf("Open: %v", err)
	}
	out := pages.served[0].page.Render("")
	if !strings.Contains(out, "Read only. This document does not wait for approval.") || strings.Contains(out, "href=\"approve\"") {
		t.Errorf("accepted spec is not read only:\n%s", out)
	}
}

func TestChangedDocumentShowsTheNoticeInThePanel(t *testing.T) {
	t.Parallel()
	files, _ := fixture(map[string]string{approveSpec: specDraft})
	pages := &fakePages{}
	u := UseCase{Files: files, Settings: fakeSettings{name: "Ana", reading: Reading{Place: "link"}}, Pages: pages}
	if _, err := u.Open(context.Background(), Request{Document: "/repo/" + approveSpec}); err != nil {
		t.Fatalf("Open: %v", err)
	}
	files.files["/repo/"+approveSpec] = specDraft + "\nchanged after the reading\n"
	out := pages.served[0].page.Render("")
	if !strings.Contains(out, "The document changed after you opened it. Ask gabo to open it again: gabo opens the current text.") || strings.Contains(out, "href=\"approve\"") {
		t.Errorf("changed document has no notice in the approval panel:\n%s", out)
	}
}

func TestChangedProofSaysItChangedAndNamesIt(t *testing.T) {
	t.Parallel()
	planAbs, proofAbs := "/repo/"+approvePlan, "/repo/"+approveProof
	files, _ := fixture(map[string]string{approvePlan: planDraft, approveProof: proofDraft})
	pages := &fakePages{open: map[string][]Version{planAbs: {VersionOf(planDraft)}, proofAbs: {VersionOf(proofDraft)}}}
	u := UseCase{Files: files, Settings: fakeSettings{name: "Ana", reading: Reading{Place: "link"}}, Pages: pages}
	if _, err := u.Open(context.Background(), Request{Document: planAbs}); err != nil {
		t.Fatalf("Open: %v", err)
	}
	files.files[proofAbs] = proofDraft + "\nchanged after the reading\n"
	note := pages.served[0].page.Approval.Ready()
	if !strings.Contains(note, "proof.md changed after you opened it") || !strings.Contains(note, "Ask gabo to open it again") {
		t.Errorf("a changed proof gives the wrong note: %q", note)
	}
	if strings.Contains(note, "Open the proof document too") {
		t.Errorf("a proof that was opened is told to be opened: %q", note)
	}
}
