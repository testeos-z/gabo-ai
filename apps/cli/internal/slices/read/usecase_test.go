package read

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"testing"
	"time"
)

const specPath = "/repo/docs/product/intents/0049-x/spec.md"
const specText = "# Spec 0049\n\nS17.1 the page\n"

type fakeFiles struct {
	root  string
	real  map[string]string
	files map[string]string
}

func (f fakeFiles) Root(context.Context) (string, error) { return f.root, nil }

func (f fakeFiles) Resolve(p string) (string, error) {
	if r, ok := f.real[p]; ok {
		return r, nil
	}
	if _, ok := f.files[p]; !ok {
		return "", fs.ErrNotExist
	}
	return p, nil
}

func (f fakeFiles) ReadFile(p string) ([]byte, error) {
	t, ok := f.files[p]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return []byte(t), nil
}

type fakeSettings struct {
	reading Reading
	remote  bool
	name    string
}

func (s fakeSettings) Name(context.Context) (string, error) { return s.name, nil }

func (s fakeSettings) Reading(context.Context) (Reading, error) { return s.reading, nil }
func (s fakeSettings) Remote() bool                             { return s.remote }

type servedPage struct {
	page     Page
	document string
	lifetime time.Duration
}

type fakePages struct {
	served     []servedPage
	closed     []string
	closeCount int
	open       map[string][]Version
	recorded   []string
}

func (p *fakePages) OpenVersions(document string) ([]Version, error) { return p.open[document], nil }

func (p *fakePages) RecordChat(document string, version Version) error {
	if p.open == nil {
		p.open = map[string][]Version{}
	}
	p.recorded = append(p.recorded, document)
	p.open[document] = []Version{version}
	return nil
}

func (p *fakePages) Serve(page Page, document string, lifetime time.Duration) (Server, error) {
	p.served = append(p.served, servedPage{page: page, document: document, lifetime: lifetime})
	return &fakeServer{url: "http://127.0.0.1:9/token/"}, nil
}

func (p *fakePages) CloseDocument(document string) (int, error) {
	p.closed = append(p.closed, document)
	return p.closeCount, nil
}

type fakeServer struct {
	url    string
	closed bool
}

func (s *fakeServer) URL() string { return s.url }

func (s *fakeServer) Done() <-chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}

func (s *fakeServer) Close() error { s.closed = true; return nil }

type fakeOpener struct {
	opened []string
	err    error
}

func (o *fakeOpener) Open(url string) error {
	o.opened = append(o.opened, url)
	return o.err
}

func repoWith(files map[string]string) fakeFiles {
	all := map[string]string{specPath: specText}
	for k, v := range files {
		all[k] = v
	}
	return fakeFiles{root: "/repo", files: all}
}

func TestCheckDocumentAcceptsOnlyTheFourDocuments(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"intent.md", "spec.md", "plan.md", "proof.md"} {
		path := "/repo/docs/product/intents/0049-x/" + name
		doc, err := CheckDocument("/repo", path)
		if err != nil || doc.Name != name || doc.Relative != "docs/product/intents/0049-x/"+name {
			t.Fatalf("%s: doc = %+v, err = %v", name, doc, err)
		}
	}
}

func TestCheckDocumentRefusesOtherFiles(t *testing.T) {
	t.Parallel()
	for _, path := range []string{
		"/repo/README.md",
		"/repo/docs/product/intents/0049-x/notes.md",
		"/repo/docs/product/PRD.md",
		"/repo/docs/product/intents/0049-x/extra/spec.md",
		"/elsewhere/docs/product/intents/0049-x/spec.md",
	} {
		if _, err := CheckDocument("/repo", path); !errors.Is(err, ErrRefused) {
			t.Fatalf("%s: err = %v, want ErrRefused", path, err)
		}
	}
}

func TestOpenBrowserPlaceServesAndOpensThePage(t *testing.T) {
	t.Parallel()
	pages, opener := &fakePages{}, &fakeOpener{}
	uc := UseCase{Files: repoWith(nil), Settings: fakeSettings{reading: Reading{Place: "browser"}}, Pages: pages, Opener: opener}
	got, err := uc.Open(context.Background(), Request{Document: specPath})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if len(pages.served) != 1 || pages.served[0].document != specPath {
		t.Fatalf("served = %+v", pages.served)
	}
	if len(opener.opened) != 1 || opener.opened[0] != got.Link || got.Server == nil {
		t.Fatalf("opened = %v, link = %q", opener.opened, got.Link)
	}
	if len(got.Notes) != 0 {
		t.Fatalf("notes = %v, want none", got.Notes)
	}
}

func TestOpenLinkPlaceOnlyGivesTheLink(t *testing.T) {
	t.Parallel()
	pages, opener := &fakePages{}, &fakeOpener{}
	uc := UseCase{Files: repoWith(nil), Settings: fakeSettings{reading: Reading{Place: "link"}}, Pages: pages, Opener: opener}
	got, err := uc.Open(context.Background(), Request{Document: specPath})
	if err != nil || got.Link == "" || len(opener.opened) != 0 {
		t.Fatalf("got = %+v, opened = %v, err = %v", got, opener.opened, err)
	}
}

func TestOpenFailedBrowserKeepsTheLinkAndGivesTheReason(t *testing.T) {
	t.Parallel()
	pages := &fakePages{}
	opener := &fakeOpener{err: errors.New("xdg-open is not on PATH")}
	uc := UseCase{Files: repoWith(nil), Settings: fakeSettings{reading: Reading{Place: "browser"}}, Pages: pages, Opener: opener}
	got, err := uc.Open(context.Background(), Request{Document: specPath})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got.Server == nil || got.Server.(*fakeServer).closed {
		t.Fatal("the page must stay open when the browser fails")
	}
	if len(got.Notes) != 1 || !strings.Contains(got.Notes[0], "xdg-open is not on PATH") || !strings.Contains(got.Notes[0], got.Link) {
		t.Fatalf("notes = %v, want the reason and the link", got.Notes)
	}
}

func TestOpenChatPlaceServesNoPage(t *testing.T) {
	t.Parallel()
	pages, opener := &fakePages{}, &fakeOpener{}
	uc := UseCase{Files: repoWith(nil), Settings: fakeSettings{reading: Reading{Place: "chat"}}, Pages: pages, Opener: opener}
	got, err := uc.Open(context.Background(), Request{Document: specPath})
	if err != nil || got.Chat != specText || got.Server != nil || len(pages.served) != 0 || len(opener.opened) != 0 {
		t.Fatalf("got = %+v, served = %d, err = %v", got, len(pages.served), err)
	}
}

func TestOpenChatFlagWinsOverThePlace(t *testing.T) {
	t.Parallel()
	pages, opener := &fakePages{}, &fakeOpener{}
	uc := UseCase{Files: repoWith(nil), Settings: fakeSettings{reading: Reading{Place: "browser"}}, Pages: pages, Opener: opener}
	got, err := uc.Open(context.Background(), Request{Document: specPath, Chat: true})
	if err != nil || got.Chat != specText || len(pages.served) != 0 || len(opener.opened) != 0 {
		t.Fatalf("got = %+v, err = %v", got, err)
	}
}

func TestOpenRemoteSessionGoesToTheChatAndListensOnNothing(t *testing.T) {
	t.Parallel()
	pages, opener := &fakePages{}, &fakeOpener{}
	uc := UseCase{Files: repoWith(nil), Settings: fakeSettings{reading: Reading{Place: "browser"}, remote: true}, Pages: pages, Opener: opener}
	got, err := uc.Open(context.Background(), Request{Document: specPath})
	if err != nil || got.Chat != specText || len(pages.served) != 0 || len(opener.opened) != 0 {
		t.Fatalf("got = %+v, served = %d, err = %v", got, len(pages.served), err)
	}
	if len(got.Notes) != 1 || !strings.Contains(got.Notes[0], "remote") {
		t.Fatalf("notes = %v, want the remote reason", got.Notes)
	}
}

func TestOpenToolPlaceGivesTheLinkAndNeverCallsTheBrowser(t *testing.T) {
	t.Parallel()
	pages, opener := &fakePages{}, &fakeOpener{}
	uc := UseCase{Files: repoWith(nil), Settings: fakeSettings{reading: Reading{Place: "orca"}}, Pages: pages, Opener: opener}
	got, err := uc.Open(context.Background(), Request{Document: specPath})
	if err != nil || got.Link == "" || len(opener.opened) != 0 {
		t.Fatalf("got = %+v, opened = %v, err = %v", got, opener.opened, err)
	}
	if len(got.Notes) != 1 || !strings.Contains(got.Notes[0], "orca") {
		t.Fatalf("notes = %v, want the tool named", got.Notes)
	}
}

func TestOpenUnsetPlaceGivesTheLinkAndSaysSo(t *testing.T) {
	t.Parallel()
	pages, opener := &fakePages{}, &fakeOpener{}
	uc := UseCase{Files: repoWith(nil), Settings: fakeSettings{}, Pages: pages, Opener: opener}
	got, err := uc.Open(context.Background(), Request{Document: specPath})
	if err != nil || got.Link == "" || len(opener.opened) != 0 {
		t.Fatalf("got = %+v, err = %v", got, err)
	}
	if len(got.Notes) != 1 || !strings.Contains(got.Notes[0], "not set") {
		t.Fatalf("notes = %v, want the unset place", got.Notes)
	}
}

func TestOpenRefusedFileServesNothing(t *testing.T) {
	t.Parallel()
	pages, opener := &fakePages{}, &fakeOpener{}
	files := repoWith(map[string]string{"/repo/README.md": "# Readme\n"})
	uc := UseCase{Files: files, Settings: fakeSettings{reading: Reading{Place: "browser"}}, Pages: pages, Opener: opener}
	if _, err := uc.Open(context.Background(), Request{Document: "/repo/README.md"}); !errors.Is(err, ErrRefused) {
		t.Fatalf("err = %v, want ErrRefused", err)
	}
	if len(pages.served) != 0 || len(opener.opened) != 0 {
		t.Fatal("a refused file must serve and open nothing")
	}
}

func TestOpenSymlinkLeavingTheRepositoryIsRefused(t *testing.T) {
	t.Parallel()
	pages := &fakePages{}
	files := repoWith(map[string]string{"/outside/spec.md": specText})
	files.real = map[string]string{specPath: "/outside/spec.md"}
	uc := UseCase{Files: files, Settings: fakeSettings{reading: Reading{Place: "link"}}, Pages: pages}
	if _, err := uc.Open(context.Background(), Request{Document: specPath}); !errors.Is(err, ErrRefused) {
		t.Fatalf("err = %v, want ErrRefused", err)
	}
	if len(pages.served) != 0 {
		t.Fatal("a symbolic link out of the repository must serve nothing")
	}
}

func TestOpenOffersAcceptedTranslationsAndSaysWhyOthersAreNot(t *testing.T) {
	t.Parallel()
	pages := &fakePages{}
	files := repoWith(map[string]string{
		"/scratch/fr.md": "# Spécification 0049\n\nS17.1 la page\n",
		"/scratch/es.md": "Texto sin encabezado S17.1 la página\n",
	})
	uc := UseCase{Files: files, Settings: fakeSettings{reading: Reading{Place: "link"}}, Pages: pages}
	got, err := uc.Open(context.Background(), Request{
		Document:     specPath,
		Translations: []TranslationFile{{Tag: "fr", Path: "/scratch/fr.md"}, {Tag: "es", Path: "/scratch/es.md"}},
	})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	page := pages.served[0].page
	if len(page.Offered) != 1 || page.Offered[0].Tag != "fr" {
		t.Fatalf("offered = %+v, want only fr", page.Offered)
	}
	if len(got.Notes) != 1 || !strings.Contains(got.Notes[0], "es") {
		t.Fatalf("notes = %v, want the refused es", got.Notes)
	}
}

func TestOpenPassesTheCloseAfterDuration(t *testing.T) {
	t.Parallel()
	pages := &fakePages{}
	uc := UseCase{Files: repoWith(nil), Settings: fakeSettings{reading: Reading{Place: "link"}}, Pages: pages}
	if _, err := uc.Open(context.Background(), Request{Document: specPath, CloseAfter: 2 * time.Hour}); err != nil {
		t.Fatalf("Open: %v", err)
	}
	if pages.served[0].lifetime != 2*time.Hour {
		t.Fatalf("lifetime = %v, want 2h", pages.served[0].lifetime)
	}
}

func TestCloseEndsThePagesOfTheDocument(t *testing.T) {
	t.Parallel()
	pages := &fakePages{closeCount: 1}
	uc := UseCase{Files: repoWith(nil), Pages: pages}
	n, err := uc.Close(context.Background(), specPath)
	if err != nil || n != 1 || len(pages.closed) != 1 || pages.closed[0] != specPath {
		t.Fatalf("n = %d, closed = %v, err = %v", n, pages.closed, err)
	}
}

func TestCloseRefusesOtherFiles(t *testing.T) {
	t.Parallel()
	pages := &fakePages{}
	uc := UseCase{Files: repoWith(map[string]string{"/repo/README.md": "x"}), Pages: pages}
	if _, err := uc.Close(context.Background(), "/repo/README.md"); !errors.Is(err, ErrRefused) {
		t.Fatalf("err = %v, want ErrRefused", err)
	}
	if len(pages.closed) != 0 {
		t.Fatal("a refused file closes nothing")
	}
}
func TestOpenChatNamesThePageOptionsItCannotUse(t *testing.T) {
	t.Parallel()
	for _, settings := range []fakeSettings{
		{reading: Reading{Place: "chat"}},
		{reading: Reading{Place: "browser"}, remote: true},
	} {
		pages := &fakePages{}
		files := repoWith(map[string]string{"/scratch/fr.md": "# Spécification 0049\n\nS17.1 la page\n"})
		uc := UseCase{Files: files, Settings: settings, Pages: pages, Opener: &fakeOpener{}}
		got, err := uc.Open(context.Background(), Request{
			Document:     specPath,
			Translations: []TranslationFile{{Tag: "fr", Path: "/scratch/fr.md"}},
			CloseAfter:   time.Hour,
		})
		if err != nil || got.Chat != specText || len(pages.served) != 0 {
			t.Fatalf("%+v: got = %+v, served = %d, err = %v", settings, got, len(pages.served), err)
		}
		joined := strings.Join(got.Notes, "\n")
		if !strings.Contains(joined, "translation fr is not offered") || !strings.Contains(joined, "--close-after does not apply") {
			t.Fatalf("%+v: the dropped page options are not named in the notes: %v", settings, got.Notes)
		}
	}
}
