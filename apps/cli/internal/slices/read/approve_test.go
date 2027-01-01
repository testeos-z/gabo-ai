package read

import (
	"errors"
	"strings"
	"testing"
)

const (
	approveSpec  = "docs/product/intents/0049-x/spec.md"
	approvePlan  = "docs/product/intents/0049-x/plan.md"
	approveProof = "docs/product/intents/0049-x/proof.md"
)

const specDraft = "# Spec 0049 Test\n\n" +
	"| field | value |\n|---|---|\n| intent | [x](intent.md) |\n| status | Draft |\n\n" +
	"## 1. Requirements\n\n| id | requirement |\n|---|---|\n| S1 | the page |\n\n" +
	"## 7. Acceptance\n\nFilled by a human only.\n\n" +
	"| accepted by | date | notes |\n|---|---|---|\n| Dimas (owner) | 2026-12-31 | Accepted earlier. |\n"

const specApproved = "# Spec 0049 Test\n\n" +
	"| field | value |\n|---|---|\n| intent | [x](intent.md) |\n| status | Accepted |\n\n" +
	"## 1. Requirements\n\n| id | requirement |\n|---|---|\n| S1 | the page |\n\n" +
	"## 7. Acceptance\n\nFilled by a human only.\n\n" +
	"| accepted by | date | notes |\n|---|---|---|\n| Dimas (owner) | 2026-12-31 | Accepted earlier. |\n" +
	"| Ana | 2026-12-31 | channel: page |\n"

const planDraft = "# Plan 0049 Test\n\n| field | value |\n|---|---|\n| status | Draft |\n\n" +
	"## Steps\n\n1. The page.\n\n## Tasks\n\n| id | title |\n|---|---|\n| T1 | the page |\n\n" +
	"## Acceptance\n\nFilled by a human only.\n\n| accepted by | date | notes |\n|---|---|---|\n"

const proofDraft = "# Proof 0049 Test\n\n| field | value |\n|---|---|\n| status | Approved by the owner |\n\n" +
	"## 7. Acceptance\n\n| accepted by | date | notes |\n|---|---|---|\n"

// templateRow is the example row that the spec and plan templates ship in their record.
const templateRow = "| <name> | <YYYY-MM-DD> | <conditions or \"—\"> |\n"

// partlySpec is a spec accepted only in part: the status says what is left.
var partlySpec = strings.Replace(specDraft, "| status | Draft |", "| status | Draft (partly accepted: S14 to S19) |", 1)

// approvedRow is the plan text after an approval by "Ana" on the page.
func approvedRow(draft string) string {
	return strings.Replace(strings.Replace(draft, "| status | Draft |", "| status | Accepted |", 1),
		"| accepted by | date | notes |\n|---|---|---|\n", "| accepted by | date | notes |\n|---|---|---|\n| Ana | 2026-12-31 | channel: page |\n", 1)
}

type fakeStore struct {
	files  map[string]string
	saves  []string
	calls  map[string]int // Save calls per path
	failAt map[string]int // the Save call number of a path that fails
}

func newFakeStore(files map[string]string) *fakeStore {
	return &fakeStore{files: files, calls: map[string]int{}, failAt: map[string]int{}}
}

func (f *fakeStore) Load(path string) (DocFile, error) {
	text, ok := f.files[path]
	if !ok {
		return DocFile{}, errors.New("no such document: " + path)
	}
	return DocFile{Path: path, Text: text, Version: VersionOf(text)}, nil
}

func (f *fakeStore) Save(path string, expected Version, text string) error {
	f.saves = append(f.saves, path)
	f.calls[path]++
	if f.failAt[path] == f.calls[path] {
		return errors.New("disk full")
	}
	if VersionOf(f.files[path]) != expected {
		return ErrChanged
	}
	f.files[path] = text
	return nil
}

// seen is the version of path as it is in the store now: what the person opened.
func seen(store *fakeStore, path string) OpenedVersion {
	return OpenedVersion{Path: path, Version: VersionOf(store.files[path])}
}

func TestApproveSpecWritesOneRowAndAccepts(t *testing.T) {
	store := newFakeStore(map[string]string{approveSpec: specDraft})
	got, err := Approve(store, ApproveRequest{Documents: []OpenedVersion{seen(store, approveSpec)}, Name: "Ana", Date: "2026-12-31", Channel: ChannelPage})
	if err != nil {
		t.Fatalf("Approve: %v", err)
	}
	if store.files[approveSpec] != specApproved {
		t.Errorf("spec text:\n%s\nwant:\n%s", store.files[approveSpec], specApproved)
	}
	if len(got) != 1 || got[0].Path != approveSpec || got[0].Version != VersionOf(specApproved) {
		t.Errorf("written = %+v", got)
	}
}

func TestApproveChatChannelRecordsChat(t *testing.T) {
	store := newFakeStore(map[string]string{approveSpec: specDraft})
	if _, err := Approve(store, ApproveRequest{Documents: []OpenedVersion{seen(store, approveSpec)}, Name: "Ana", Date: "2026-12-31", Channel: ChannelChat}); err != nil {
		t.Fatalf("Approve: %v", err)
	}
	want := strings.Replace(specApproved, "channel: page", "channel: chat", 1)
	if store.files[approveSpec] != want {
		t.Errorf("spec text:\n%s\nwant:\n%s", store.files[approveSpec], want)
	}
}

func TestApproveKeepsLineEndingsAndMissingFinalNewline(t *testing.T) {
	const draft = "| field | value |\r\n|---|---|\r\n| status | Draft |\r\n\r\n## 7. Acceptance\r\n\r\n| accepted by | date | notes |\r\n|---|---|---|\r\n| Dimas | 2026-12-31 | ok |"
	const want = "| field | value |\r\n|---|---|\r\n| status | Accepted |\r\n\r\n## 7. Acceptance\r\n\r\n| accepted by | date | notes |\r\n|---|---|---|\r\n| Dimas | 2026-12-31 | ok |\r\n| Ana | 2026-12-31 | channel: page |"
	store := newFakeStore(map[string]string{approveSpec: draft})
	if _, err := Approve(store, ApproveRequest{Documents: []OpenedVersion{seen(store, approveSpec)}, Name: "Ana", Date: "2026-12-31", Channel: ChannelPage}); err != nil {
		t.Fatalf("Approve: %v", err)
	}
	if store.files[approveSpec] != want {
		t.Errorf("spec text = %q\nwant %q", store.files[approveSpec], want)
	}
}

func TestApproveAddsRowToEmptyTable(t *testing.T) {
	const draft = "| field | value |\n|---|---|\n| status | Draft |\n\n## 7. Acceptance\n\n| accepted by | date | notes |\n|---|---|---|\n\nNotes after the table.\n"
	const want = "| field | value |\n|---|---|\n| status | Accepted |\n\n## 7. Acceptance\n\n| accepted by | date | notes |\n|---|---|---|\n| Ana | 2026-12-31 | channel: page |\n\nNotes after the table.\n"
	store := newFakeStore(map[string]string{approveSpec: draft})
	if _, err := Approve(store, ApproveRequest{Documents: []OpenedVersion{seen(store, approveSpec)}, Name: "Ana", Date: "2026-12-31", Channel: ChannelPage}); err != nil {
		t.Fatalf("Approve: %v", err)
	}
	if store.files[approveSpec] != want {
		t.Errorf("spec text = %q\nwant %q", store.files[approveSpec], want)
	}
}

func TestApproveReplacesTemplateRowInPlace(t *testing.T) {
	text := strings.Replace(specDraft, "| Dimas (owner) | 2026-12-31 | Accepted earlier. |\n", templateRow, 1)
	store := newFakeStore(map[string]string{approveSpec: text})
	if _, err := Approve(store, ApproveRequest{Documents: []OpenedVersion{seen(store, approveSpec)}, Name: "Ana", Date: "2026-12-31", Channel: ChannelPage}); err != nil {
		t.Fatalf("Approve: %v", err)
	}
	want := strings.Replace(strings.Replace(text, "| status | Draft |", "| status | Accepted |", 1), templateRow, "| Ana | 2026-12-31 | channel: page |\n", 1)
	if store.files[approveSpec] != want {
		t.Errorf("spec text:\n%s\nwant:\n%s", store.files[approveSpec], want)
	}
}

func TestApproveKeepsARealRowThatLooksLikeMarkup(t *testing.T) {
	text := strings.Replace(specDraft, "| Dimas (owner) | 2026-12-31 | Accepted earlier. |\n", "| Dimas (owner) | 2026-12-31 | Accepted earlier. |\n| <b>Rosa</b> | 2026-12-30 | ok |\n", 1)
	store := newFakeStore(map[string]string{approveSpec: text})
	if _, err := Approve(store, ApproveRequest{Documents: []OpenedVersion{seen(store, approveSpec)}, Name: "Ana", Date: "2026-12-31", Channel: ChannelPage}); err != nil {
		t.Fatalf("Approve: %v", err)
	}
	want := strings.Replace(strings.Replace(text, "| status | Draft |", "| status | Accepted |", 1), "| <b>Rosa</b> | 2026-12-30 | ok |\n", "| <b>Rosa</b> | 2026-12-30 | ok |\n| Ana | 2026-12-31 | channel: page |\n", 1)
	if store.files[approveSpec] != want {
		t.Errorf("spec text:\n%s\nwant:\n%s", store.files[approveSpec], want)
	}
}

func TestApproveRefusesChangedDocument(t *testing.T) {
	store := newFakeStore(map[string]string{approveSpec: specDraft})
	opened := seen(store, approveSpec)
	changed := specDraft + "\nA line added after the reading.\n"
	store.files[approveSpec] = changed
	_, err := Approve(store, ApproveRequest{Documents: []OpenedVersion{opened}, Name: "Ana", Date: "2026-12-31", Channel: ChannelPage})
	if !errors.Is(err, ErrChanged) {
		t.Fatalf("err = %v, want ErrChanged", err)
	}
	if len(store.saves) != 0 {
		t.Errorf("saves = %v, want none", store.saves)
	}
	if store.files[approveSpec] != changed {
		t.Errorf("the changed document was touched")
	}
}

func TestApproveRefusesUnknownTable(t *testing.T) {
	cases := map[string]string{
		"other header":    strings.Replace(specDraft, "| accepted by | date | notes |", "| who | when | remarks |", 1),
		"no acceptance":   strings.Replace(specDraft, "## 7. Acceptance", "## 7. Decision", 1),
		"heading in code": "| field | value |\n|---|---|\n| status | Draft |\n\n\x60\x60\x60\n## 7. Acceptance\n\n| accepted by | date | notes |\n|---|---|---|\n\x60\x60\x60\n",
		"no status field": "# Spec\n\n## 7. Acceptance\n\n| accepted by | date | notes |\n|---|---|---|\n",
	}
	for name, text := range cases {
		store := newFakeStore(map[string]string{approveSpec: text})
		_, err := Approve(store, ApproveRequest{Documents: []OpenedVersion{seen(store, approveSpec)}, Name: "Ana", Date: "2026-12-31", Channel: ChannelPage})
		if !errors.Is(err, ErrUnknownTable) {
			t.Errorf("%s: err = %v, want ErrUnknownTable", name, err)
		}
		if len(store.saves) != 0 {
			t.Errorf("%s: saves = %v, want none", name, store.saves)
		}
	}
}

func TestApproveRefusesDocumentThatDoesNotWait(t *testing.T) {
	for name, status := range map[string]string{
		"accepted":   "Accepted",
		"superseded": "Superseded",
		"unclosed":   "Draft (partly accepted: S14 to S19",
	} {
		text := strings.Replace(specDraft, "| status | Draft |", "| status | "+status+" |", 1)
		store := newFakeStore(map[string]string{approveSpec: text})
		_, err := Approve(store, ApproveRequest{Documents: []OpenedVersion{seen(store, approveSpec)}, Name: "Ana", Date: "2026-12-31", Channel: ChannelPage})
		if !errors.Is(err, ErrNotWaiting) {
			t.Errorf("%s: err = %v, want ErrNotWaiting", name, err)
		}
		if len(store.saves) != 0 {
			t.Errorf("%s: saves = %v, want none", name, store.saves)
		}
	}
}

func TestApproveWaitingStatusesShareTheCriterion(t *testing.T) {
	text := strings.Replace(planDraft, "| status | Draft |", "| status | Draft: plan written, awaiting review |", 1)
	store := newFakeStore(map[string]string{approvePlan: text, approveProof: proofDraft})
	if _, err := Approve(store, ApproveRequest{Documents: []OpenedVersion{seen(store, approvePlan), seen(store, approveProof)}, Name: "Ana", Date: "2026-12-31", Channel: ChannelPage}); err != nil {
		t.Fatalf("a waiting plan is refused: %v", err)
	}
}

func TestApproveRefusesBadRequests(t *testing.T) {
	cases := map[string]struct {
		paths  []string
		mutate func(*ApproveRequest)
	}{
		"name with a pipe":       {[]string{approveSpec}, func(r *ApproveRequest) { r.Name = "Ana | x" }},
		"name with a line break": {[]string{approveSpec}, func(r *ApproveRequest) { r.Name = "Ana\nx" }},
		"empty name":             {[]string{approveSpec}, func(r *ApproveRequest) { r.Name = "  " }},
		"dash name":              {[]string{approveSpec}, func(r *ApproveRequest) { r.Name = "—" }},
		"placeholder name":       {[]string{approveSpec}, func(r *ApproveRequest) { r.Name = "<name>" }},
		"impossible date":        {[]string{approveSpec}, func(r *ApproveRequest) { r.Date = "2026-02-30" }},
		"date not ISO":           {[]string{approveSpec}, func(r *ApproveRequest) { r.Date = "31/12/2026" }},
		"unknown channel":        {[]string{approveSpec}, func(r *ApproveRequest) { r.Channel = "email" }},
		"plan alone":             {[]string{approvePlan}, func(r *ApproveRequest) {}},
		"proof alone":            {[]string{approveProof}, func(r *ApproveRequest) {}},
		"spec with plan":         {[]string{approveSpec, approvePlan}, func(r *ApproveRequest) {}},
		"same document twice":    {[]string{approveSpec, approveSpec}, func(r *ApproveRequest) {}},
		"plan and proof apart":   {[]string{approvePlan, "docs/product/intents/0050-y/proof.md"}, func(r *ApproveRequest) {}},
		"outside the intents":    {[]string{"docs/other/spec.md"}, func(r *ApproveRequest) {}},
		"a file that is not one": {[]string{"docs/product/intents/0049-x/intent.md"}, func(r *ApproveRequest) {}},
	}
	for name, c := range cases {
		store := newFakeStore(map[string]string{approveSpec: specDraft, approvePlan: planDraft, approveProof: proofDraft,
			"docs/product/intents/0050-y/proof.md": proofDraft})
		var docs []OpenedVersion
		for _, p := range c.paths {
			docs = append(docs, seen(store, p))
		}
		req := ApproveRequest{Documents: docs, Name: "Ana", Date: "2026-12-31", Channel: ChannelPage}
		c.mutate(&req)
		_, err := Approve(store, req)
		if !errors.Is(err, ErrRequest) {
			t.Errorf("%s: err = %v, want ErrRequest", name, err)
		}
		if len(store.saves) != 0 {
			t.Errorf("%s: saves = %v, want none", name, store.saves)
		}
	}
}

func TestApprovePlanWritesOnlyThePlan(t *testing.T) {
	store := newFakeStore(map[string]string{approvePlan: planDraft, approveProof: proofDraft})
	got, err := Approve(store, ApproveRequest{Documents: []OpenedVersion{seen(store, approvePlan), seen(store, approveProof)}, Name: "Ana", Date: "2026-12-31", Channel: ChannelPage})
	if err != nil {
		t.Fatalf("Approve: %v", err)
	}
	if store.files[approvePlan] != approvedRow(planDraft) {
		t.Errorf("plan text:\n%s", store.files[approvePlan])
	}
	if store.files[approveProof] != proofDraft {
		t.Errorf("the proof document changed; it is only checked")
	}
	if len(store.saves) != 1 || store.saves[0] != approvePlan {
		t.Errorf("saves = %v, want the plan only", store.saves)
	}
	if len(got) != 1 || got[0].Path != approvePlan {
		t.Errorf("written = %+v, want the plan", got)
	}
}

func TestApprovePlanRefusesWhenProofChanged(t *testing.T) {
	store := newFakeStore(map[string]string{approvePlan: planDraft, approveProof: proofDraft})
	plan, proof := seen(store, approvePlan), seen(store, approveProof)
	store.files[approveProof] = proofDraft + "\nchanged after the reading\n"
	_, err := Approve(store, ApproveRequest{Documents: []OpenedVersion{plan, proof}, Name: "Ana", Date: "2026-12-31", Channel: ChannelPage})
	if !errors.Is(err, ErrChanged) {
		t.Fatalf("err = %v, want ErrChanged", err)
	}
	if len(store.saves) != 0 {
		t.Errorf("saves = %v, want none: the plan must not change either", store.saves)
	}
	if store.files[approvePlan] != planDraft {
		t.Errorf("the plan changed")
	}
}

func TestApprovePlanWriteFailureLeavesTheProofAlone(t *testing.T) {
	store := newFakeStore(map[string]string{approvePlan: planDraft, approveProof: proofDraft})
	store.failAt[approvePlan] = 1
	_, err := Approve(store, ApproveRequest{Documents: []OpenedVersion{seen(store, approvePlan), seen(store, approveProof)}, Name: "Ana", Date: "2026-12-31", Channel: ChannelPage})
	if err == nil {
		t.Fatal("Approve succeeded, want the write error")
	}
	if store.files[approvePlan] != planDraft || store.files[approveProof] != proofDraft {
		t.Errorf("a document changed after the write failed")
	}
}

func TestApprovePartlyAcceptedSpecTakesOnlyTheChat(t *testing.T) {
	store := newFakeStore(map[string]string{approveSpec: partlySpec})
	if _, err := Approve(store, ApproveRequest{Documents: []OpenedVersion{seen(store, approveSpec)}, Name: "Ana", Date: "2026-12-31", Channel: ChannelChat}); err != nil {
		t.Fatalf("chat approval: %v", err)
	}
	want := strings.Replace(partlySpec, "| status | Draft (partly accepted: S14 to S19) |", "| status | Accepted |", 1)
	want = strings.Replace(want, "| Dimas (owner) | 2026-12-31 | Accepted earlier. |\n", "| Dimas (owner) | 2026-12-31 | Accepted earlier. |\n| Ana | 2026-12-31 | channel: chat |\n", 1)
	if store.files[approveSpec] != want {
		t.Errorf("spec text:\n%s\nwant:\n%s", store.files[approveSpec], want)
	}
}

func TestApprovePartlyAcceptedSpecHasNoButton(t *testing.T) {
	store := newFakeStore(map[string]string{approveSpec: partlySpec})
	_, err := Approve(store, ApproveRequest{Documents: []OpenedVersion{seen(store, approveSpec)}, Name: "Ana", Date: "2026-12-31", Channel: ChannelPage})
	if !errors.Is(err, ErrNotWaiting) {
		t.Fatalf("page approval: err = %v, want ErrNotWaiting", err)
	}
	if len(store.saves) != 0 {
		t.Errorf("saves = %v, want none", store.saves)
	}
}
