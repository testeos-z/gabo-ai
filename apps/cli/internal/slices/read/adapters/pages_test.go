package adapters

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/read"
)

func TestPagesCloseEndsOnlyThePagesOfTheDocument(t *testing.T) {
	t.Parallel()
	pages := Pages{ScratchRoot: t.TempDir(), Clock: newFakeClock()}
	page := read.NewPage("docs/product/intents/0049-x/spec.md", original, nil, read.StatusWaiting)
	a, err := pages.Serve(page, "/repo/a/spec.md", 0)
	if err != nil {
		t.Fatalf("Serve a: %v", err)
	}
	b, err := pages.Serve(page, "/repo/b/spec.md", 0)
	if err != nil {
		t.Fatalf("Serve b: %v", err)
	}
	t.Cleanup(func() { _ = a.Close(); _ = b.Close() })
	n, err := pages.CloseDocument("/repo/a/spec.md")
	if err != nil || n != 1 {
		t.Fatalf("CloseDocument = %d, %v; want 1", n, err)
	}
	select {
	case <-a.Done():
	default:
		t.Fatal("page a is still open")
	}
	select {
	case <-b.Done():
		t.Fatal("page b closed with page a")
	default:
	}
}

func TestCloseEndpointEndsThePageOnPost(t *testing.T) {
	t.Parallel()
	srv := serveForTest(t, pageWithTranslation, t.TempDir(), newFakeClock())
	req, err := http.NewRequest(http.MethodPost, srv.URL()+"close", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := newClient().Do(req)
	if err != nil {
		t.Fatalf("POST close: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", resp.StatusCode)
	}
	select {
	case <-srv.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("the page did not close")
	}
}

func TestCloseEndpointRefusesGetAndKeepsThePage(t *testing.T) {
	t.Parallel()
	srv := serveForTest(t, pageWithTranslation, t.TempDir(), newFakeClock())
	status, _, _ := fetch(t, srv.URL()+"close", srv.Addr(), nil)
	if status != http.StatusMethodNotAllowed {
		t.Fatalf("GET close: status = %d, want 405", status)
	}
	select {
	case <-srv.Done():
		t.Fatal("GET closed the page")
	default:
	}
}

func TestOpenerCommandPerSystem(t *testing.T) {
	t.Parallel()
	for goos, want := range map[string]string{"linux": "xdg-open", "darwin": "open", "windows": "rundll32"} {
		name, _, err := openerCommand(goos)
		if err != nil || name != want {
			t.Fatalf("openerCommand(%s) = %q, %v; want %q", goos, name, err, want)
		}
		if strings.Contains(name, "orca") {
			t.Fatalf("the browser place calls %q", name)
		}
	}
	if _, _, err := openerCommand("plan9"); err == nil {
		t.Fatal("an unknown system has an opener")
	}
}

func TestSettingsReadsThePlaceFromTheUserFile(t *testing.T) {
	t.Parallel()
	home, project := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "gabo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "gabo.yaml"), []byte(settingsMinimalProject), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "gabo", "config.yaml"), []byte("reading:\n  place: link\n  languages: [es-MX]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := Settings{
		Getenv: func(k string) string {
			if k == "XDG_CONFIG_HOME" {
				return home
			}
			return ""
		},
		Getwd: func() (string, error) { return project, nil },
	}
	got, err := s.Reading(context.Background())
	if err != nil || got.Place != "link" || len(got.Languages) != 1 || got.Languages[0] != "es-MX" {
		t.Fatalf("Reading = %+v, %v", got, err)
	}
}

func TestSettingsRemoteIsASshSession(t *testing.T) {
	t.Parallel()
	remote := Settings{Getenv: func(k string) string {
		if k == "SSH_CONNECTION" {
			return "10.0.0.2 50000 10.0.0.1 22"
		}
		return ""
	}}
	local := Settings{Getenv: func(string) string { return "" }}
	if !remote.Remote() || local.Remote() {
		t.Fatal("Remote does not follow SSH_CONNECTION")
	}
}

func TestFilesResolveFollowsSymbolicLinksOutOfTheRepository(t *testing.T) {
	t.Parallel()
	root, outside := t.TempDir(), t.TempDir()
	target := filepath.Join(outside, "spec.md")
	if err := os.WriteFile(target, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	docs := filepath.Join(root, "docs", "product", "intents", "0049-x")
	if err := os.MkdirAll(docs, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(docs, "spec.md")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	f := Files{Getwd: func() (string, error) { return root, nil }}
	got, err := f.Resolve(link)
	want, _ := filepath.EvalSymlinks(target)
	if err != nil || got != want {
		t.Fatalf("Resolve = %q, %v; want %q", got, err, want)
	}
}

// settingsMinimalProject sets every required key of gabo.yaml, as the config tests' minimal set does.
const settingsMinimalProject = `
repo:
  name: cappy-lab/vulcam
  integration_branch: dev
runtimes:
  coder: claude
  reviewer: claude
  assistant: claude
parallelism: 3
review:
  checks: [go test ./...]
  human_only_paths: [.github/]
`
