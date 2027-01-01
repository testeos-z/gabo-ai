package adapters

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/read"
)

// Lifetime is how long a page answers when nothing closes it first.
const Lifetime = 12 * time.Hour

// Clock gives the page its lifetime timer; tests give an invented one.
type Clock interface {
	After(d time.Duration) <-chan time.Time
}

type systemClock struct{}

func (systemClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

// Options configures one page server.
type Options struct {
	// ScratchRoot holds the temporary translation copies; it must be outside the repository.
	ScratchRoot string
	// Clock gives the lifetime timer; nil is the system clock.
	Clock Clock
	// Lifetime is how long the page answers; zero is 12 hours, and a longer one is capped.
	Lifetime time.Duration
	// Document is the real path of the document the page shows; CloseDocument finds the page by it.
	Document string
}

// Server serves one reading page on this machine only.
type Server struct {
	page      read.Page
	listener  net.Listener
	httpSrv   *http.Server
	dir       string
	host      string            // "127.0.0.1:<port>", the only Host header accepted
	origin    string            // "http://127.0.0.1:<port>", the only Origin accepted
	path      string            // "/<token>/", the only address that serves the page
	copies    map[string]string // translation tag -> copy file name in dir
	done      chan struct{}
	closeReq  chan struct{} // a POST to the close address asks for a close
	closeOnce sync.Once
	closeErr  error
}

// Serve starts the page on 127.0.0.1 at a random port, under a random address.
// It writes the translations as temporary copies in its own run directory and
// closes after the lifetime, or when Close is called.
func Serve(page read.Page, opts Options) (*Server, error) {
	if !filepath.IsAbs(opts.ScratchRoot) {
		return nil, errors.New("read: the scratch folder of the page must be an absolute path")
	}
	clock := opts.Clock
	if clock == nil {
		clock = systemClock{}
	}
	lifetime := opts.Lifetime
	if lifetime <= 0 || lifetime > Lifetime {
		// A longer lifetime is capped: --close-after never lengthens the 12 hours.
		lifetime = Lifetime
	}
	if err := os.MkdirAll(opts.ScratchRoot, 0o700); err != nil {
		return nil, err
	}
	if err := CleanStaleRuns(opts.ScratchRoot); err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp(opts.ScratchRoot, fmt.Sprintf("run-%d-", os.Getpid()))
	if err != nil {
		return nil, err
	}
	s := &Server{page: page, dir: dir, copies: map[string]string{}, done: make(chan struct{}), closeReq: make(chan struct{}, 1)}
	if err := s.writeCopies(); err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	token, err := newToken()
	if err != nil {
		_ = ln.Close()
		_ = os.RemoveAll(dir)
		return nil, err
	}
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	s.listener = ln
	s.host = net.JoinHostPort("127.0.0.1", port)
	s.origin = "http://" + s.host
	s.path = "/" + token + "/"
	if err := writeRunInfo(dir, runInfo{Document: opts.Document, URL: s.URL(), Version: page.Version}); err != nil {
		_ = ln.Close()
		_ = os.RemoveAll(dir)
		return nil, err
	}
	s.httpSrv = &http.Server{Handler: http.HandlerFunc(s.handle), ReadHeaderTimeout: 10 * time.Second}

	// The timer is taken before the server runs, so a fake clock sees it at once.
	timeout := clock.After(lifetime)
	go func() { _ = s.httpSrv.Serve(ln) }()
	go func() {
		select {
		case <-timeout:
		case <-s.closeReq:
		case <-s.done:
			return
		}
		_ = s.Close()
	}()
	return s, nil
}

// URL is the link to the page, with its random address.
func (s *Server) URL() string { return "http://" + s.host + s.path }

// Addr is the address the page listens on.
func (s *Server) Addr() string { return s.listener.Addr().String() }

// Done is closed when the page has closed.
func (s *Server) Done() <-chan struct{} { return s.done }

// Close stops the page and removes its run directory, with its translation copies.
func (s *Server) Close() error {
	s.closeOnce.Do(func() {
		// Shutdown lets the answer to a close request leave before the connections end.
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		if err := s.httpSrv.Shutdown(ctx); err != nil {
			s.closeErr = s.httpSrv.Close()
		}
		cancel()
		if err := os.RemoveAll(s.dir); err != nil && s.closeErr == nil {
			s.closeErr = err
		}
		close(s.done)
	})
	return s.closeErr
}

func (s *Server) writeCopies() error {
	for i, t := range s.page.Offered {
		name := fmt.Sprintf("translation-%d.md", i)
		if err := os.WriteFile(filepath.Join(s.dir, name), []byte(t.Text), 0o600); err != nil {
			return err
		}
		s.copies[t.Tag] = name
	}
	return nil
}

// pageWithCopies renders from the copies on disk, so the copies are what the page shows.
func (s *Server) pageWithCopies() (read.Page, error) {
	page := s.page
	page.Offered = make([]read.Translation, len(s.page.Offered))
	for i, t := range s.page.Offered {
		text, err := os.ReadFile(filepath.Join(s.dir, s.copies[t.Tag]))
		if err != nil {
			return read.Page{}, err
		}
		page.Offered[i] = read.Translation{Tag: t.Tag, Text: string(text)}
	}
	return page, nil
}

// handle checks the host, the origin, the fetch site and the address, in that order,
// and writes nothing.
func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", read.ContentSecurityPolicy)
	h.Set("X-Content-Type-Options", "nosniff")
	// same-origin, not no-referrer: a form POST from a no-referrer page carries "Origin: null" in a browser,
	// which the approval refuses. The page loads nothing from another site, so no referrer leaves it.
	h.Set("Referrer-Policy", "same-origin")
	h.Set("Cache-Control", "no-store")
	if r.Host != s.host {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if origin := r.Header.Get("Origin"); origin != "" && origin != s.origin {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if tokenMatches(r.URL.Path, s.path+"close") {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		// The page's own Close button submits a form: it gets the closed page, which says that nothing was
		// approved. A close request without a form (gabo read --close) keeps its 204.
		if strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(read.RenderNotice("Closed", "This page is closed. Nothing was approved.")))
		} else {
			w.WriteHeader(http.StatusNoContent)
		}
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		s.requestClose()
		return
	}
	if tokenMatches(r.URL.Path, s.path+"approve") {
		s.handleApprove(w, r)
		return
	}
	if !tokenMatches(r.URL.Path, s.path) {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	page, err := s.pageWithCopies()
	if err != nil {
		http.Error(w, "the translated copy cannot be read", http.StatusInternalServerError)
		return
	}
	_, _ = io.WriteString(w, page.Render(r.URL.Query().Get("lang")))
}

// tokenMatches compares in constant time, so a refusal does not reveal a prefix of the address.
func tokenMatches(got, want string) bool {
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// CleanStaleRuns removes the run directories whose process has ended, which a run
// killed before its close leaves behind. Anything else in root is left alone.
func CleanStaleRuns(root string) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, e := range entries {
		pid, ok := runPID(e.Name())
		if !e.IsDir() || !ok || processAlive(pid) {
			continue
		}
		if err := os.RemoveAll(filepath.Join(root, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

// runPID reads the pid from a run directory name "run-<pid>-<random>".
func runPID(name string) (int, bool) {
	rest, ok := strings.CutPrefix(name, "run-")
	if !ok {
		return 0, false
	}
	pidText, _, ok := strings.Cut(rest, "-")
	if !ok {
		return 0, false
	}
	pid, err := strconv.Atoi(pidText)
	if err != nil || pid <= 0 {
		return 0, false
	}
	return pid, true
}

// processAlive reports whether the process exists. When the system cannot tell,
// the run counts as alive, so its copies are kept.
func processAlive(pid int) bool {
	if pid == os.Getpid() {
		return true
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	defer p.Release()
	err = p.Signal(syscall.Signal(0))
	return err == nil || !(errors.Is(err, os.ErrProcessDone) || errors.Is(err, syscall.ESRCH))
}
