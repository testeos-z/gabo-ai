package adapters

import (
	"testing"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/read"
)

func TestOpenVersionsSeesALivePageAndAChatRecord(t *testing.T) {
	t.Parallel()
	pages := Pages{ScratchRoot: t.TempDir(), Clock: newFakeClock()}
	page := read.NewPage("docs/product/intents/0049-x/spec.md", original, nil, read.StatusWaiting)
	srv, err := pages.Serve(page, "/repo/a/spec.md", 0)
	if err != nil {
		t.Fatalf("Serve: %v", err)
	}
	if got, err := pages.OpenVersions("/repo/a/spec.md"); err != nil || len(got) != 1 || got[0] != page.Version {
		t.Fatalf("page versions = %v, %v; want the page version", got, err)
	}
	if err := pages.RecordChat("/repo/b/spec.md", page.Version); err != nil {
		t.Fatalf("RecordChat: %v", err)
	}
	if got, _ := pages.OpenVersions("/repo/b/spec.md"); len(got) != 1 || got[0] != page.Version {
		t.Fatalf("chat versions = %v", got)
	}
	_ = srv.Close()
	if got, _ := pages.OpenVersions("/repo/a/spec.md"); len(got) != 0 {
		t.Fatalf("a closed page is still open: %v", got)
	}
}

func TestChatRecordEndsAfterTwelveHours(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	pages := Pages{ScratchRoot: t.TempDir(), Now: func() time.Time { return now }}
	if err := pages.RecordChat("/repo/a/spec.md", "v1"); err != nil {
		t.Fatalf("RecordChat: %v", err)
	}
	now = now.Add(11 * time.Hour)
	if got, _ := pages.OpenVersions("/repo/a/spec.md"); len(got) != 1 {
		t.Fatalf("after 11 hours: %v, want the record", got)
	}
	now = now.Add(time.Hour)
	if got, _ := pages.OpenVersions("/repo/a/spec.md"); len(got) != 0 {
		t.Fatalf("after 12 hours: %v, want none", got)
	}
}

func TestCloseDocumentEndsItsChatRecord(t *testing.T) {
	t.Parallel()
	pages := Pages{ScratchRoot: t.TempDir(), Clock: newFakeClock()}
	if err := pages.RecordChat("/repo/a/spec.md", "v1"); err != nil {
		t.Fatalf("RecordChat: %v", err)
	}
	if _, err := pages.CloseDocument("/repo/a/spec.md"); err != nil {
		t.Fatalf("CloseDocument: %v", err)
	}
	if got, _ := pages.OpenVersions("/repo/a/spec.md"); len(got) != 0 {
		t.Fatalf("after --close: %v, want none", got)
	}
}

func TestChatRecordsRefuseARelativeFolder(t *testing.T) {
	t.Parallel()
	pages := Pages{ScratchRoot: "relative/folder"}
	if err := pages.RecordChat("/repo/a/spec.md", "v1"); err == nil {
		t.Fatal("RecordChat wrote into a relative folder")
	}
	if _, err := pages.OpenVersions("/repo/a/spec.md"); err == nil {
		t.Fatal("OpenVersions read a relative folder")
	}
}
