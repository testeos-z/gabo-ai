package adapters

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/read"
)

// approvablePage is a spec that waits, with an approval that counts its calls.
func approvablePage(calls *int, err error) read.Page {
	page := read.NewPage("docs/product/intents/0049-x/spec.md", original, nil, read.StatusWaiting)
	page.Approval = &read.PageApproval{Name: "Ana", Ready: func() string { return "" }, Approve: func(v read.Version) (read.Approved, error) {
		*calls++
		if err != nil {
			return read.Approved{}, err
		}
		return read.Approved{Name: "Ana", Date: "2026-12-31", Channel: read.ChannelPage, Files: []read.ApprovedFile{{Path: "spec.md", Version: v}}}, nil
	}}
	return page
}

func post(t *testing.T, target string, form url.Values, header map[string]string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, target, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := newClient().Do(req)
	if err != nil {
		t.Fatalf("POST %s: %v", target, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

func TestApprovePageGETNeverApproves(t *testing.T) {
	t.Parallel()
	calls := 0
	page := approvablePage(&calls, nil)
	srv := serveForTest(t, page, t.TempDir(), nil)
	status, _, body := fetch(t, srv.URL()+"approve", "", nil)
	if status != http.StatusOK || !strings.Contains(body, "You approve as Ana") || !strings.Contains(body, "name=\"version\"") {
		t.Fatalf("GET approve = %d, body:\n%s", status, body)
	}
	if calls != 0 {
		t.Fatalf("a GET approved: %d calls", calls)
	}
}

func TestApprovePagePostWritesOnceAndCloses(t *testing.T) {
	t.Parallel()
	calls := 0
	page := approvablePage(&calls, nil)
	srv := serveForTest(t, page, t.TempDir(), nil)
	form := url.Values{"version": {string(page.Version)}, "confirm": {"yes"}}
	status, body := post(t, srv.URL()+"approve", form, map[string]string{"Origin": "http://" + srv.host, "Sec-Fetch-Site": "same-origin"})
	if status != http.StatusOK || !strings.Contains(body, "Accepted by Ana") || calls != 1 {
		t.Fatalf("POST = %d, calls = %d, body:\n%s", status, calls, body)
	}
	select {
	case <-srv.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("the page is still open after the approval")
	}
}

func TestApproveRefusesAndWritesNothing(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		target func(*Server) string
		form   url.Values
		header map[string]string
		want   int
	}{
		{"no origin", func(s *Server) string { return s.URL() + "approve" }, url.Values{"version": {"v"}, "confirm": {"yes"}}, nil, http.StatusForbidden},
		{"other origin", func(s *Server) string { return s.URL() + "approve" }, url.Values{"version": {"v"}, "confirm": {"yes"}}, map[string]string{"Origin": "http://evil.example"}, http.StatusForbidden},
		{"cross site", func(s *Server) string { return s.URL() + "approve" }, url.Values{"version": {"v"}, "confirm": {"yes"}}, map[string]string{"Origin": "http://PLACEHOLDER", "Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
		{"wrong address", func(s *Server) string { return "http://" + s.host + "/0000/approve" }, url.Values{"version": {"v"}, "confirm": {"yes"}}, map[string]string{"Origin": "http://PLACEHOLDER"}, http.StatusNotFound},
		{"no confirmation", func(s *Server) string { return s.URL() + "approve" }, url.Values{"version": {"v"}}, map[string]string{"Origin": "http://PLACEHOLDER"}, http.StatusBadRequest},
	}
	for _, c := range cases {
		calls := 0
		page := approvablePage(&calls, nil)
		srv := serveForTest(t, page, t.TempDir(), nil)
		header := map[string]string{}
		for k, v := range c.header {
			header[k] = strings.ReplaceAll(v, "PLACEHOLDER", srv.host)
		}
		if _, ok := header["Origin"]; !ok && c.name != "no origin" && c.header != nil {
			header["Origin"] = "http://" + srv.host
		}
		status, _ := post(t, c.target(srv), c.form, header)
		if status != c.want || calls != 0 {
			t.Errorf("%s: status = %d, calls = %d; want %d and no approval", c.name, status, calls, c.want)
		}
	}
}

func TestApproveRefusesAVersionThatWasNotShown(t *testing.T) {
	t.Parallel()
	calls := 0
	page := approvablePage(&calls, nil)
	srv := serveForTest(t, page, t.TempDir(), nil)
	form := url.Values{"version": {"0000"}, "confirm": {"yes"}}
	status, _ := post(t, srv.URL()+"approve", form, map[string]string{"Origin": "http://" + srv.host})
	if status != http.StatusConflict || calls != 0 {
		t.Fatalf("status = %d, calls = %d; want 409 and no approval", status, calls)
	}
}

func TestApproveSaysWhenTheDocumentChanged(t *testing.T) {
	t.Parallel()
	calls := 0
	page := approvablePage(&calls, read.ErrChanged)
	srv := serveForTest(t, page, t.TempDir(), nil)
	form := url.Values{"version": {string(page.Version)}, "confirm": {"yes"}}
	status, body := post(t, srv.URL()+"approve", form, map[string]string{"Origin": "http://" + srv.host})
	if status != http.StatusConflict || !strings.Contains(body, "changed after you opened it") || !strings.Contains(body, "open it again") {
		t.Fatalf("status = %d, body:\n%s", status, body)
	}
}

func TestApproveRefusedWhenNothingWaits(t *testing.T) {
	t.Parallel()
	page := read.NewPage("docs/product/intents/0049-x/intent.md", original, nil, read.StatusReadOnly)
	srv := serveForTest(t, page, t.TempDir(), nil)
	if status, _, _ := fetch(t, srv.URL()+"approve", "", nil); status != http.StatusConflict {
		t.Fatalf("GET approve on an intent = %d, want 409", status)
	}
	status, _ := post(t, srv.URL()+"approve", url.Values{"version": {"v"}, "confirm": {"yes"}}, map[string]string{"Origin": "http://" + srv.host})
	if status != http.StatusConflict {
		t.Fatalf("POST approve on an intent = %d, want 409", status)
	}
}

func TestServeRefusesARelativeScratchFolder(t *testing.T) {
	t.Parallel()
	page := read.NewPage("docs/product/intents/0049-x/spec.md", original, nil, read.StatusWaiting)
	if _, err := Serve(page, Options{ScratchRoot: "relative/folder"}); err == nil {
		t.Fatal("a relative scratch folder was accepted")
	}
	_ = errors.New
}

func TestApproveRefusesWhileTheProofIsNotOpen(t *testing.T) {
	t.Parallel()
	calls := 0
	page := approvablePage(&calls, nil)
	page.Approval.Ready = func() string { return "Open the proof document too, then approve: ask gabo to open it." }
	srv := serveForTest(t, page, t.TempDir(), nil)
	if status, _, body := fetch(t, srv.URL()+"approve", "", nil); status != http.StatusConflict || !strings.Contains(body, "Open the proof document too") {
		t.Fatalf("GET approve = %d, body:\n%s", status, body)
	}
	status, _ := post(t, srv.URL()+"approve", url.Values{"version": {string(page.Version)}, "confirm": {"yes"}}, map[string]string{"Origin": "http://" + srv.host})
	if status != http.StatusConflict || calls != 0 {
		t.Fatalf("POST approve = %d, calls = %d; want 409 and no approval", status, calls)
	}
}

func TestPageHasAClosePageButton(t *testing.T) {
	t.Parallel()
	calls := 0
	srv := serveForTest(t, approvablePage(&calls, nil), t.TempDir(), nil)
	_, _, body := fetch(t, srv.URL(), "", nil)
	if !strings.Contains(body, "action=\"close\"") || !strings.Contains(body, "Close page") {
		t.Fatalf("the page has no close button:\n%s", body)
	}
}
