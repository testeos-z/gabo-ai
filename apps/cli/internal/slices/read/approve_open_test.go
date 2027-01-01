package read

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

// fixture gives the use case the files both ways: absolute for the reads, relative for the store.
func fixture(rel map[string]string) (fakeFiles, *fakeStore) {
	abs := map[string]string{}
	for k, v := range rel {
		abs["/repo/"+k] = v
	}
	return fakeFiles{root: "/repo", files: abs}, newFakeStore(rel)
}

func fixedNow() time.Time { return time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC) }

func TestStatusOfHasOneButtonCriterion(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, text string
		want       Status
	}{
		{"spec.md", specDraft, StatusWaiting},
		{"plan.md", planDraft, StatusWaiting},
		{"spec.md", specApproved, StatusAccepted},
		{"spec.md", partlySpec, StatusPartial},
		{"spec.md", strings.Replace(specDraft, "| status | Draft |", "| status | Draft: accepted in part |", 1), StatusPartial},
		{"spec.md", strings.Replace(specDraft, "| status | Draft |", "| status | Superseded |", 1), StatusReadOnly},
		{"intent.md", specDraft, StatusReadOnly},
		{"spec.md", "# Spec with no status row\n", StatusReadOnly},
	}
	for _, c := range cases {
		if got := StatusOf(c.name, c.text); got != c.want {
			t.Errorf("StatusOf(%s, %q) = %v, want %v", c.name, c.text[:20], got, c.want)
		}
	}
}

func TestPartlyAcceptedWordingIsRefusedOnThePage(t *testing.T) {
	t.Parallel()
	for _, status := range []string{"Draft (partly accepted: S14)", "Draft: accepted in part", "Draft, partially accepted"} {
		text := strings.Replace(specDraft, "| status | Draft |", "| status | "+status+" |", 1)
		store := newFakeStore(map[string]string{approveSpec: text})
		_, err := Approve(store, ApproveRequest{Documents: []OpenedVersion{seen(store, approveSpec)}, Name: "Ana", Date: "2026-12-31", Channel: ChannelPage})
		if !errors.Is(err, ErrNotWaiting) || len(store.saves) != 0 {
			t.Errorf("%q on the page: err = %v, saves = %v; want ErrNotWaiting and no save", status, err, store.saves)
		}
	}
}

func TestApproveConcurrentAnswersWriteOneRow(t *testing.T) {
	t.Parallel()
	store := newFakeStore(map[string]string{approveSpec: specDraft})
	open := seen(store, approveSpec)
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok := 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := Approve(store, ApproveRequest{Documents: []OpenedVersion{open}, Name: "Ana", Date: "2026-12-31", Channel: ChannelPage})
			if err == nil {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if ok != 1 || len(store.saves) != 1 {
		t.Fatalf("approvals that wrote = %d, saves = %d; want 1 and 1", ok, len(store.saves))
	}
	if n := strings.Count(store.files[approveSpec], "| Ana | 2026-12-31 | channel: page |"); n != 1 {
		t.Errorf("rows written = %d, want 1", n)
	}
}

// proofChangedOnSecondLoad changes the proof document after the first read: the plan must be
// refused at the check right before it is saved.
type proofChangedOnSecondLoad struct {
	*fakeStore
	loads int
}

func (s *proofChangedOnSecondLoad) Load(path string) (DocFile, error) {
	if path == approveProof {
		s.loads++
		if s.loads == 2 {
			s.files[approveProof] += "\nA line added after it was read.\n"
		}
	}
	return s.fakeStore.Load(path)
}

func TestApproveRechecksTheProofBeforeSavingThePlan(t *testing.T) {
	t.Parallel()
	base := newFakeStore(map[string]string{approvePlan: planDraft, approveProof: proofDraft})
	store := &proofChangedOnSecondLoad{fakeStore: base}
	req := ApproveRequest{
		Documents: []OpenedVersion{seen(base, approvePlan), seen(base, approveProof)},
		Name:      "Ana", Date: "2026-12-31", Channel: ChannelChat,
	}
	_, err := Approve(store, req)
	if !errors.Is(err, ErrChanged) || len(base.saves) != 0 {
		t.Fatalf("err = %v, saves = %v; want ErrChanged and no save", err, base.saves)
	}
}

func TestChatApproveWritesChatOnlyWhileOpen(t *testing.T) {
	t.Parallel()
	files, store := fixture(map[string]string{approveSpec: specDraft})
	specAbs := "/repo/" + approveSpec
	pages := &fakePages{open: map[string][]Version{specAbs: {VersionOf(specDraft)}}}
	u := UseCase{Files: files, Settings: fakeSettings{name: "Ana"}, Pages: pages, Store: store, Now: fixedNow}
	got, err := u.ApproveChat(context.Background(), specAbs)
	if err != nil {
		t.Fatalf("ApproveChat: %v", err)
	}
	if got.Channel != ChannelChat || got.Name != "Ana" || got.Date != "2026-12-31" {
		t.Errorf("approved = %+v", got)
	}
	if !strings.Contains(store.files[approveSpec], "| Ana | 2026-12-31 | channel: chat |") {
		t.Errorf("no chat row:\n%s", store.files[approveSpec])
	}
}

func TestChatApproveRefusedWhenNotOpenOrChanged(t *testing.T) {
	t.Parallel()
	specAbs := "/repo/" + approveSpec
	cases := map[string]struct {
		open map[string][]Version
		want error
	}{
		"never opened":    {open: map[string][]Version{}, want: ErrNotOpen},
		"opened, changed": {open: map[string][]Version{specAbs: {VersionOf("# an older text\n")}}, want: ErrChanged},
	}
	for name, c := range cases {
		files, store := fixture(map[string]string{approveSpec: specDraft})
		u := UseCase{Files: files, Settings: fakeSettings{name: "Ana"}, Pages: &fakePages{open: c.open}, Store: store, Now: fixedNow}
		_, err := u.ApproveChat(context.Background(), specAbs)
		if !errors.Is(err, c.want) || len(store.saves) != 0 || store.files[approveSpec] != specDraft {
			t.Errorf("%s: err = %v, saves = %v; want %v and nothing written", name, err, store.saves, c.want)
		}
	}
}

func TestChatApproveOfAPlanNeedsProofOpen(t *testing.T) {
	t.Parallel()
	planAbs, proofAbs := "/repo/"+approvePlan, "/repo/"+approveProof
	files, store := fixture(map[string]string{approvePlan: planDraft, approveProof: proofDraft})
	pages := &fakePages{open: map[string][]Version{planAbs: {VersionOf(planDraft)}}}
	u := UseCase{Files: files, Settings: fakeSettings{name: "Ana"}, Pages: pages, Store: store, Now: fixedNow}
	if _, err := u.ApproveChat(context.Background(), planAbs); !errors.Is(err, ErrNotOpen) || len(store.saves) != 0 {
		t.Fatalf("plan without its proof open: err = %v, saves = %v", err, store.saves)
	}
	pages.open[proofAbs] = []Version{VersionOf(proofDraft)}
	if _, err := u.ApproveChat(context.Background(), planAbs); err != nil {
		t.Fatalf("plan with its proof open: %v", err)
	}
	if !strings.Contains(store.files[approvePlan], "| Ana | 2026-12-31 | channel: chat |") || store.files[approveProof] != proofDraft {
		t.Errorf("plan row or proof unchanged: plan\n%s", store.files[approvePlan])
	}
}

func TestChatApproveOfAnIntentWritesNothing(t *testing.T) {
	t.Parallel()
	intentAbs := "/repo/docs/product/intents/0049-x/intent.md"
	files, store := fixture(map[string]string{"docs/product/intents/0049-x/intent.md": "# Intent\n"})
	pages := &fakePages{open: map[string][]Version{intentAbs: {VersionOf("# Intent\n")}}}
	u := UseCase{Files: files, Settings: fakeSettings{name: "Ana"}, Pages: pages, Store: store, Now: fixedNow}
	if _, err := u.ApproveChat(context.Background(), intentAbs); !errors.Is(err, ErrNotWaiting) || len(store.saves) != 0 {
		t.Fatalf("intent: err = %v, saves = %v; want ErrNotWaiting and no save", err, store.saves)
	}
}

func TestOpenChatRecordsTheVersionShown(t *testing.T) {
	t.Parallel()
	files, _ := fixture(map[string]string{approveSpec: specDraft})
	pages := &fakePages{}
	u := UseCase{Files: files, Settings: fakeSettings{reading: Reading{Place: "chat"}}, Pages: pages}
	if _, err := u.Open(context.Background(), Request{Document: "/repo/" + approveSpec, Chat: true}); err != nil {
		t.Fatalf("Open: %v", err)
	}
	if len(pages.recorded) != 1 || pages.recorded[0] != "/repo/"+approveSpec || pages.open["/repo/"+approveSpec][0] != VersionOf(specDraft) {
		t.Errorf("recorded = %v, open = %v", pages.recorded, pages.open)
	}
}

func TestOpenPageHasAButtonOnlyWhereTheDocumentWaits(t *testing.T) {
	t.Parallel()
	planAbs, proofAbs := "/repo/"+approvePlan, "/repo/"+approveProof
	cases := []struct {
		name   string
		rel    map[string]string
		doc    string
		open   map[string][]Version
		button bool
	}{
		{"draft spec", map[string]string{approveSpec: specDraft}, "/repo/" + approveSpec, nil, true},
		{"accepted spec", map[string]string{approveSpec: specApproved}, "/repo/" + approveSpec, nil, false},
		{"partly accepted spec", map[string]string{approveSpec: partlySpec}, "/repo/" + approveSpec, nil, false},
		{"intent", map[string]string{"docs/product/intents/0049-x/intent.md": "# Intent\n"}, "/repo/docs/product/intents/0049-x/intent.md", nil, false},
		{"plan without its proof open", map[string]string{approvePlan: planDraft, approveProof: proofDraft}, planAbs, map[string][]Version{planAbs: {VersionOf(planDraft)}}, false},
		{"plan with its proof open", map[string]string{approvePlan: planDraft, approveProof: proofDraft}, planAbs, map[string][]Version{planAbs: {VersionOf(planDraft)}, proofAbs: {VersionOf(proofDraft)}}, true},
	}
	for _, c := range cases {
		files, _ := fixture(c.rel)
		pages := &fakePages{open: c.open}
		u := UseCase{Files: files, Settings: fakeSettings{name: "Ana", reading: Reading{Place: "link"}}, Pages: pages}
		if _, err := u.Open(context.Background(), Request{Document: c.doc}); err != nil {
			t.Fatalf("%s: Open: %v", c.name, err)
		}
		got := pages.served[0].page
		enabled := got.Approval != nil && got.Approval.Ready() == ""
		if enabled != c.button {
			t.Errorf("%s: button enabled = %v, want %v", c.name, enabled, c.button)
		}
	}
}

func TestPlanWithoutItsProofShowsADisabledButton(t *testing.T) {
	t.Parallel()
	files, _ := fixture(map[string]string{approvePlan: planDraft, approveProof: proofDraft})
	pages := &fakePages{}
	u := UseCase{Files: files, Settings: fakeSettings{name: "Ana", reading: Reading{Place: "link"}}, Pages: pages}
	if _, err := u.Open(context.Background(), Request{Document: "/repo/" + approvePlan}); err != nil {
		t.Fatalf("Open: %v", err)
	}
	got := pages.served[0].page
	if got.Approval == nil || got.Approval.Ready() != "Open the proof document too, then approve: ask gabo to open it." {
		t.Errorf("approval = %v; want a disabled button with the proof message", got.Approval)
	}
}

func TestOpenPageWithoutANameHasNoButton(t *testing.T) {
	t.Parallel()
	files, _ := fixture(map[string]string{approveSpec: specDraft})
	pages := &fakePages{}
	u := UseCase{Files: files, Settings: fakeSettings{reading: Reading{Place: "link"}}, Pages: pages}
	if _, err := u.Open(context.Background(), Request{Document: "/repo/" + approveSpec}); err != nil {
		t.Fatalf("Open: %v", err)
	}
	got := pages.served[0].page
	if got.Approval == nil || !strings.Contains(got.Approval.Ready(), "alias") {
		t.Errorf("approval = %v; want a button that is not ready, naming alias", got.Approval)
	}
}

func TestPageButtonWritesThePageRowWithTheVersionShown(t *testing.T) {
	t.Parallel()
	files, store := fixture(map[string]string{approveSpec: specDraft})
	pages := &fakePages{}
	u := UseCase{Files: files, Settings: fakeSettings{name: "Ana", reading: Reading{Place: "link"}}, Pages: pages, Store: store, Now: fixedNow}
	if _, err := u.Open(context.Background(), Request{Document: "/repo/" + approveSpec}); err != nil {
		t.Fatalf("Open: %v", err)
	}
	pages.open = map[string][]Version{"/repo/" + approveSpec: {VersionOf(specDraft)}}
	page := pages.served[0].page
	got, err := page.Approval.Approve(page.Version)
	if err != nil || got.Channel != ChannelPage || got.Name != "Ana" {
		t.Fatalf("Approve = %+v, %v", got, err)
	}
	if !strings.Contains(store.files[approveSpec], "| Ana | 2026-12-31 | channel: page |") {
		t.Errorf("no page row:\n%s", store.files[approveSpec])
	}
}

func TestPlanButtonEnablesWhenItsProofIsOpenedLater(t *testing.T) {
	t.Parallel()
	planAbs, proofAbs := "/repo/"+approvePlan, "/repo/"+approveProof
	files, _ := fixture(map[string]string{approvePlan: planDraft, approveProof: proofDraft})
	pages := &fakePages{}
	u := UseCase{Files: files, Settings: fakeSettings{name: "Ana", reading: Reading{Place: "link"}}, Pages: pages}
	if _, err := u.Open(context.Background(), Request{Document: planAbs}); err != nil {
		t.Fatalf("Open: %v", err)
	}
	page := pages.served[0].page
	if page.Approval == nil || page.Approval.Ready() == "" {
		t.Fatalf("the plan opened before its proof is not ready")
	}
	pages.open = map[string][]Version{planAbs: {VersionOf(planDraft)}, proofAbs: {VersionOf(proofDraft)}}
	if note := page.Approval.Ready(); note != "" {
		t.Fatalf("after the proof is opened the approval is still not ready: %q", note)
	}
}

// Intent 0049 S18: the date of an approval is the date of the person's own machine, not the UTC date.
// It is not parallel: it sets the process clock zone and restores it before the parallel tests resume.
func TestApproveDateIsMachineDay(t *testing.T) {
	old := time.Local
	time.Local = time.FixedZone("UTC-3", -3*3600)
	t.Cleanup(func() { time.Local = old })
	files, store := fixture(map[string]string{approveSpec: specDraft})
	specAbs := "/repo/" + approveSpec
	pages := &fakePages{open: map[string][]Version{specAbs: {VersionOf(specDraft)}}}
	now := time.Date(2027, 1, 1, 1, 18, 0, 0, time.UTC) // 2026-12-31 22:18 on the machine
	u := UseCase{Files: files, Settings: fakeSettings{name: "Ana"}, Pages: pages, Store: store, Now: func() time.Time { return now }}
	got, err := u.ApproveChat(context.Background(), specAbs)
	if err != nil {
		t.Fatalf("ApproveChat: %v", err)
	}
	if got.Date != "2026-12-31" {
		t.Errorf("date = %q, want the machine day 2026-12-31", got.Date)
	}
	if !strings.Contains(store.files[approveSpec], "| Ana | 2026-12-31 | channel: chat |") {
		t.Errorf("row does not carry the machine day:\n%s", store.files[approveSpec])
	}
}
