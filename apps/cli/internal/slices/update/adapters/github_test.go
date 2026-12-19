package adapters

import (
	"context"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/selfupdate"
)

type fakeReleases struct {
	body string
	err  error
	got  []string
}

func (f *fakeReleases) Get(_ context.Context, url string) ([]byte, error) {
	f.got = append(f.got, url)
	return []byte(f.body), f.err
}

const listing = `[
 {"tag_name":"apps/cli/v0.21.0","draft":true,"prerelease":false},
 {"tag_name":"apps/cli/v0.22.0-rc1","draft":false,"prerelease":true},
 {"tag_name":"apps/cli/v0.20.0","draft":false,"prerelease":false},
 {"tag_name":"v9.9.9","draft":false,"prerelease":false}
]`

func TestGitHubLatestReadsPublishedCLIReleases(t *testing.T) {
	t.Parallel()
	rel := &fakeReleases{body: listing}
	got, err := GitHubLatest{Releases: rel, URL: ReleasesURL}.Latest(context.Background())
	if err != nil || got != "0.20.0" {
		t.Fatalf("Latest() = %q, %v; want 0.20.0", got, err)
	}
	if len(rel.got) != 1 || rel.got[0] != ReleasesURL {
		t.Fatalf("requested %v, want %s", rel.got, ReleasesURL)
	}
}

func TestGitHubLatestReturnsDownloadError(t *testing.T) {
	t.Parallel()
	rel := &fakeReleases{err: selfupdate.ErrNotFound}
	if _, err := (GitHubLatest{Releases: rel, URL: ReleasesURL}).Latest(context.Background()); err == nil {
		t.Fatal("Latest() error = nil, want the download error")
	}
}

func TestGitHubLatestRejectsBadJSON(t *testing.T) {
	t.Parallel()
	rel := &fakeReleases{body: "<html>"}
	if _, err := (GitHubLatest{Releases: rel, URL: ReleasesURL}).Latest(context.Background()); err == nil {
		t.Fatal("Latest() error = nil for a non-JSON body")
	}
}

func TestGitHubLatestNoCLIReleaseIsAnError(t *testing.T) {
	t.Parallel()
	rel := &fakeReleases{body: `[{"tag_name":"v9.9.9","draft":false,"prerelease":false}]`}
	_, err := (GitHubLatest{Releases: rel, URL: ReleasesURL}).Latest(context.Background())
	if err == nil || !strings.Contains(err.Error(), "no published") {
		t.Fatalf("err = %v, want no published CLI release", err)
	}
}
