package check

import (
	"fmt"
	"path"
	"testing"
	"testing/fstest"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/read"
)

// approveStore keeps the documents of one approval in memory; Save writes only at the expected version.
type approveStore struct{ files map[string]string }

func (s *approveStore) Load(p string) (read.DocFile, error) {
	text, ok := s.files[p]
	if !ok {
		return read.DocFile{}, fmt.Errorf("no document %s", p)
	}
	return read.DocFile{Path: p, Text: text, Version: read.VersionOf(text)}, nil
}

func (s *approveStore) Save(p string, expected read.Version, text string) error {
	if read.VersionOf(s.files[p]) != expected {
		return read.ErrChanged
	}
	s.files[p] = text
	return nil
}

func TestApproveOutputPassesTheSpecGate(t *testing.T) {
	t.Parallel()
	const specPath = "docs/product/intents/0049-x/spec.md"
	dir := path.Dir(specPath)
	draft := "# Spec 0049\n\n| field | value |\n|---|---|\n| intent | [x](intent.md) |\n| status | Draft |\n\n" +
		"## 1. Requirements\n\n| id | requirement |\n|---|---|\n| S1 | the page |\n\n" +
		"## 7. Acceptance\n\nFilled by a human only.\n\n| accepted by | date | notes |\n|---|---|---|\n| — | — | — |\n"

	if reason, err := (&UseCase{project: fstest.MapFS{specPath: {Data: []byte(draft)}}}).specGate(dir); err != nil || reason == "" {
		t.Fatalf("a draft spec passed the gate: %q, %v", reason, err)
	}

	store := &approveStore{files: map[string]string{specPath: draft}}
	_, err := read.Approve(store, read.ApproveRequest{
		Documents: []read.OpenedVersion{{Path: specPath, Version: read.VersionOf(draft)}},
		Name:      "Ana",
		Date:      "2027-01-01",
		Channel:   read.ChannelPage,
	})
	if err != nil {
		t.Fatalf("Approve: %v", err)
	}
	accepted := fstest.MapFS{specPath: {Data: []byte(store.files[specPath])}}
	if reason, err := (&UseCase{project: accepted}).specGate(dir); err != nil || reason != "" {
		t.Fatalf("the spec that Approve wrote is refused by the gate: %q, %v", reason, err)
	}
}
