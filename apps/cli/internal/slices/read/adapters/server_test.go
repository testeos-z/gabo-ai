package adapters

import (
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/read"
)

const original = "# Spec 0049\n\nSee S17.1 and \"quoted\" text.\n\n| id | requirement |\n|---|---|\n| S17.1 | the page |\n\n```text\nS17.1 code\n```\n"
const spanish = "# Especificación 0049\n\nVer S17.1 y \"quoted\" texto.\n\n| id | requirement |\n|---|---|\n| S17.1 | la página |\n\n```text\nS17.1 code\n```\n"

// fakeClock is an invented clock: its time moves only when Advance is called.
type fakeClock struct {
	mu      sync.Mutex
	now     time.Time
	waiters []fakeWaiter
}

type fakeWaiter struct {
	at time.Time
	ch chan time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) After(d time.Duration) <-chan time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	ch := make(chan time.Time, 1)
	c.waiters = append(c.waiters, fakeWaiter{at: c.now.Add(d), ch: ch})
	return ch
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	kept := c.waiters[:0]
	for _, w := range c.waiters {
		if w.at.After(c.now) {
			kept = append(kept, w)
			continue
		}
		w.ch <- c.now
	}
	c.waiters = kept
}

var pageWithTranslation = read.NewPage("spec.md", original, []read.Translation{{Tag: "es", Text: spanish}}, read.StatusWaiting)

func serveForTest(t *testing.T, page read.Page, root string, clock Clock) *Server {
	t.Helper()
	srv, err := Serve(page, Options{ScratchRoot: root, Clock: clock})
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(func() { _ = srv.Close() })
	return srv
}

func newClient() *http.Client {
	return &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
}

func fetch(t *testing.T, target, host string, header map[string]string) (int, http.Header, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		t.Fatal(err)
	}
	if host != "" {
		req.Host = host
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := newClient().Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", target, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, resp.Header, string(body)
}

func fetchErr(target string) error {
	resp, err := newClient().Get(target)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func runDirs(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	var runs []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "run-") {
			runs = append(runs, e.Name())
		}
	}
	return runs
}

func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			out[path+"/"] = ""
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		out[path] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func checkHeaders(t *testing.T, label string, h http.Header) {
	t.Helper()
	if !strings.Contains(h.Get("Content-Security-Policy"), "default-src 'none'") {
		t.Errorf("%s: no Content-Security-Policy header that blocks every load", label)
	}
	if h.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("%s: X-Content-Type-Options is %q; want nosniff", label, h.Get("X-Content-Type-Options"))
	}
	if h.Get("Referrer-Policy") != "same-origin" {
		t.Errorf("%s: Referrer-Policy is %q; want same-origin (a no-referrer POST would carry Origin: null)", label, h.Get("Referrer-Policy"))
	}
}

func TestServeShowsOriginalAndTranslation(t *testing.T) {
	srv := serveForTest(t, pageWithTranslation, t.TempDir(), newFakeClock())
	code, _, body := fetch(t, srv.URL(), "", nil)
	if code != http.StatusOK {
		t.Fatalf("status %d; want 200", code)
	}
	if !strings.Contains(body, "<h1>Spec 0049</h1>") {
		t.Errorf("the original is not served")
	}
	code, _, body = fetch(t, srv.URL()+"?lang=es", "", nil)
	if code != http.StatusOK {
		t.Fatalf("translation status %d; want 200", code)
	}
	for _, want := range []string{"<h1>Especificación 0049</h1>", "Translation into Spanish"} {
		if !strings.Contains(body, want) {
			t.Errorf("the translation view lacks %q", want)
		}
	}
}

func TestServeHTMLIsText(t *testing.T) {
	page := read.NewPage("plan.md", "# Plan\n\n<script>alert(1)</script>\n", nil, read.StatusReadOnly)
	srv := serveForTest(t, page, t.TempDir(), newFakeClock())
	code, _, body := fetch(t, srv.URL(), "", nil)
	if code != http.StatusOK {
		t.Fatalf("status %d; want 200", code)
	}
	if strings.Contains(body, "<script>alert") {
		t.Errorf("the HTML of the document is served as markup")
	}
	if !strings.Contains(body, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Errorf("the HTML of the document is not shown as text")
	}
}

func TestServeRemovesTranslatedCopiesOnClose(t *testing.T) {
	root := t.TempDir()
	srv, err := Serve(pageWithTranslation, Options{ScratchRoot: root, Clock: newFakeClock()})
	if err != nil {
		t.Fatal(err)
	}
	runs := runDirs(t, root)
	if len(runs) != 1 {
		t.Fatalf("runs %v; want one run directory", runs)
	}
	all, err := os.ReadDir(filepath.Join(root, runs[0]))
	if err != nil {
		t.Fatal(err)
	}
	var copies []os.DirEntry
	for _, e := range all {
		if strings.HasPrefix(e.Name(), "translation-") {
			copies = append(copies, e)
		}
	}
	if len(copies) != 1 {
		t.Fatalf("%d copies while open; want the one translation", len(copies))
	}
	text, err := os.ReadFile(filepath.Join(root, runs[0], copies[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	if string(text) != spanish {
		t.Errorf("the copy does not hold the translation")
	}
	if err := srv.Close(); err != nil {
		t.Fatal(err)
	}
	if left := runDirs(t, root); len(left) != 0 {
		t.Errorf("runs left after Close: %v", left)
	}
	if err := fetchErr(srv.URL()); err == nil {
		t.Errorf("the page still answers after Close")
	}
}

func TestServeRefusesWrongToken(t *testing.T) {
	srv := serveForTest(t, pageWithTranslation, t.TempDir(), newFakeClock())
	u, err := url.Parse(srv.URL())
	if err != nil {
		t.Fatal(err)
	}
	token := strings.Trim(u.Path, "/")
	base := "http://" + u.Host
	cases := map[string]string{
		"missing address":   base + "/",
		"same length":       base + "/x" + token[1:] + "/",
		"shorter":           base + "/" + token[:len(token)-1] + "/",
		"longer":            base + "/" + token + "0/",
		"without the slash": base + "/" + token,
		"query only":        base + "/?lang=es",
	}
	for name, target := range cases {
		code, _, body := fetch(t, target, "", nil)
		if code != http.StatusNotFound {
			t.Errorf("%s: status %d; want 404", name, code)
		}
		if strings.Contains(body, "Spec 0049") || strings.Contains(body, "Especificación") {
			t.Errorf("%s: the page was served", name)
		}
	}
	if code, _, _ := fetch(t, srv.URL(), "", nil); code != http.StatusOK {
		t.Errorf("the right address is refused: status %d", code)
	}
}

func TestServeRefusesOtherOrigin(t *testing.T) {
	srv := serveForTest(t, pageWithTranslation, t.TempDir(), newFakeClock())
	u, err := url.Parse(srv.URL())
	if err != nil {
		t.Fatal(err)
	}
	refused := map[string]map[string]string{
		"foreign origin":        {"Origin": "http://example.com"},
		"same host, other port": {"Origin": "http://127.0.0.1:1"},
		"null origin":           {"Origin": "null"},
		"cross-site fetch":      {"Sec-Fetch-Site": "cross-site"},
		"same-site fetch":       {"Sec-Fetch-Site": "same-site"},
	}
	for name, header := range refused {
		code, _, body := fetch(t, srv.URL(), "", header)
		if code != http.StatusForbidden {
			t.Errorf("%s: status %d; want 403", name, code)
		}
		if strings.Contains(body, "Spec 0049") {
			t.Errorf("%s: the page was served", name)
		}
	}
	allowed := []map[string]string{
		{"Origin": "http://" + u.Host},
		{"Sec-Fetch-Site": "same-origin"},
		{"Sec-Fetch-Site": "none"},
	}
	for _, header := range allowed {
		if code, _, _ := fetch(t, srv.URL(), "", header); code != http.StatusOK {
			t.Errorf("the page's own request %v is refused: status %d", header, code)
		}
	}
}

func TestServeRefusesOtherHost(t *testing.T) {
	srv := serveForTest(t, pageWithTranslation, t.TempDir(), newFakeClock())
	u, err := url.Parse(srv.URL())
	if err != nil {
		t.Fatal(err)
	}
	for _, host := range []string{"example.com", "example.com:" + u.Port(), "localhost:" + u.Port(), "127.0.0.1", "[::1]:" + u.Port()} {
		code, _, body := fetch(t, srv.URL(), host, nil)
		if code != http.StatusForbidden {
			t.Errorf("Host %q: status %d; want 403", host, code)
		}
		if strings.Contains(body, "Spec 0049") {
			t.Errorf("Host %q: the page was served", host)
		}
	}
	if code, _, _ := fetch(t, srv.URL(), "", nil); code != http.StatusOK {
		t.Errorf("the page's own host is refused: status %d", code)
	}
}

func TestServeListensOnLoopbackOnly(t *testing.T) {
	srv := serveForTest(t, pageWithTranslation, t.TempDir(), newFakeClock())
	host, _, err := net.SplitHostPort(srv.Addr())
	if err != nil {
		t.Fatal(err)
	}
	if host != "127.0.0.1" {
		t.Errorf("the page listens on %s; want 127.0.0.1 only", host)
	}
	u, err := url.Parse(srv.URL())
	if err != nil {
		t.Fatal(err)
	}
	if u.Hostname() != "127.0.0.1" {
		t.Errorf("the link names %s; want 127.0.0.1", u.Hostname())
	}
}

func TestServeRefusalWritesNothing(t *testing.T) {
	root := t.TempDir()
	srv := serveForTest(t, pageWithTranslation, root, newFakeClock())
	u, err := url.Parse(srv.URL())
	if err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, root)
	fetch(t, "http://"+u.Host+"/wrong/?lang=es", "", nil)
	fetch(t, srv.URL(), "example.com", nil)
	fetch(t, srv.URL(), "", map[string]string{"Origin": "http://example.com"})
	fetch(t, srv.URL(), "", map[string]string{"Sec-Fetch-Site": "cross-site"})
	resp, err := newClient().Post(srv.URL(), "text/plain", strings.NewReader("approve"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST: status %d; want 405", resp.StatusCode)
	}
	if after := snapshot(t, root); !reflect.DeepEqual(before, after) {
		t.Errorf("refused requests changed the scratch tree")
	}
}

func TestServeSetsHeaders(t *testing.T) {
	srv := serveForTest(t, pageWithTranslation, t.TempDir(), newFakeClock())
	code, h, _ := fetch(t, srv.URL(), "", nil)
	if code != http.StatusOK {
		t.Fatalf("status %d; want 200", code)
	}
	checkHeaders(t, "the page", h)
	_, h, _ = fetch(t, srv.URL(), "example.com", nil)
	checkHeaders(t, "a refusal", h)
}

func TestServeClosesAfterTwelveHours(t *testing.T) {
	root := t.TempDir()
	clock := newFakeClock()
	srv, err := Serve(pageWithTranslation, Options{ScratchRoot: root, Clock: clock})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	clock.Advance(12*time.Hour - time.Minute)
	if code, _, _ := fetch(t, srv.URL(), "", nil); code != http.StatusOK {
		t.Fatalf("the page closed before 12 hours: status %d", code)
	}
	select {
	case <-srv.Done():
		t.Fatal("the page closed before 12 hours")
	default:
	}
	clock.Advance(time.Minute)
	select {
	case <-srv.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("the page is still open at 12 hours")
	}
	if err := fetchErr(srv.URL()); err == nil {
		t.Errorf("the page still answers after 12 hours")
	}
	if left := runDirs(t, root); len(left) != 0 {
		t.Errorf("copies left after the close: %v", left)
	}
}

func TestServeCleansKilledRunAtStart(t *testing.T) {
	root := t.TempDir()
	stale := filepath.Join(root, "run-2147483646-stale")
	if err := os.Mkdir(stale, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stale, "translation-0.md"), []byte(spanish), 0o600); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(root, "keep.txt")
	if err := os.WriteFile(keep, []byte("not a run"), 0o600); err != nil {
		t.Fatal(err)
	}
	serveForTest(t, pageWithTranslation, root, newFakeClock())
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("the copies of a killed run are still there")
	}
	if _, err := os.Stat(keep); err != nil {
		t.Errorf("a file that is not a run was removed")
	}
	if got := len(runDirs(t, root)); got != 1 {
		t.Errorf("%d run directories; want the new one only", got)
	}
}

func TestServeKeepsRunOfLivePid(t *testing.T) {
	root := t.TempDir()
	first := serveForTest(t, pageWithTranslation, root, newFakeClock())
	serveForTest(t, pageWithTranslation, root, newFakeClock())
	if got := len(runDirs(t, root)); got != 2 {
		t.Errorf("%d run directories while two pages are open; want 2", got)
	}
	if code, _, _ := fetch(t, first.URL(), "", nil); code != http.StatusOK {
		t.Errorf("the first page was closed by the second start: status %d", code)
	}
}

// The reviewer of T15 asked that --close-after never lengthens the 12 hours.
func TestServeNeverLengthensTheLifetime(t *testing.T) {
	t.Parallel()
	clock := newFakeClock()
	srv, err := Serve(pageWithTranslation, Options{ScratchRoot: t.TempDir(), Clock: clock, Lifetime: 24 * time.Hour})
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	t.Cleanup(func() { _ = srv.Close() })
	clock.mu.Lock()
	defer clock.mu.Unlock()
	if len(clock.waiters) != 1 {
		t.Fatalf("waiters = %d, want 1", len(clock.waiters))
	}
	if got := clock.waiters[0].at.Sub(clock.now); got != Lifetime {
		t.Fatalf("lifetime = %v, want %v", got, Lifetime)
	}
}

// The reviewer of T15 asked for the charset in the page's content type.
func TestServeSetsHTMLContentTypeWithCharset(t *testing.T) {
	t.Parallel()
	srv := serveForTest(t, pageWithTranslation, t.TempDir(), newFakeClock())
	status, header, _ := fetch(t, srv.URL(), srv.Addr(), nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	if got := header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want text/html; charset=utf-8", got)
	}
}

func TestServeRefusesToBeFramed(t *testing.T) {
	srv := serveForTest(t, pageWithTranslation, t.TempDir(), newFakeClock())
	_, h, _ := fetch(t, srv.URL(), "", nil)
	if !strings.Contains(h.Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Errorf("no frame-ancestors 'none' in the policy: %q", h.Get("Content-Security-Policy"))
	}
}

func TestClosePageFormSaysNothingWasApproved(t *testing.T) {
	t.Parallel()
	srv := serveForTest(t, pageWithTranslation, t.TempDir(), newFakeClock())
	status, body := post(t, srv.URL()+"close", url.Values{}, map[string]string{"Origin": "http://" + srv.host})
	if status != http.StatusOK || !strings.Contains(body, "This page is closed. Nothing was approved.") {
		t.Fatalf("close form = %d, body:\n%s", status, body)
	}
}
