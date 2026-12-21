package initcmd

import (
	"context"
	"testing"
)

const (
	pmPrompt    = root + "/.gabo/agents/gabo-pm.md"
	stalePrompt = root + "/.gabo/agents/gabo-old.md"
)

var prompts = []File{{Path: "gabo-pm.md", Data: []byte("You plan.\n")}}

func runWithPrompts(t *testing.T, s *memStore, version string, p []File) {
	t.Helper()
	if _, err := NewUseCase(s, catalog, Settings{ProjectDir: root, Version: version, Prompts: p}).Run(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// TestCatalogCopyInstallsCanonicalPrompts: the canonical prompts travel with
// the catalog copy into .gabo/agents/ (intent 0047 S1, D11), a stale prompt
// is removed with the rest of the old copy, and the content stamp covers them.
func TestCatalogCopyInstallsCanonicalPrompts(t *testing.T) {
	t.Parallel()
	s := newStore(map[string]string{stalePrompt: "old"})
	runWithPrompts(t, s, "1.2.3", prompts)
	if got := s.Files[pmPrompt]; got != "You plan.\n" {
		t.Fatalf("%s = %q", pmPrompt, got)
	}
	if _, ok := s.Files[stalePrompt]; ok {
		t.Fatal("stale canonical prompt kept")
	}
	with := NewUseCase(nil, catalog, Settings{Prompts: prompts}).contentHash()
	without := NewUseCase(nil, catalog, Settings{}).contentHash()
	if with == without {
		t.Fatal("content hash ignores the canonical prompts")
	}
}

// TestChangedPromptRefreshesTheSameVersion: equal stamps with a changed
// prompt differ in content, so init refreshes the copy.
func TestChangedPromptRefreshesTheSameVersion(t *testing.T) {
	t.Parallel()
	s := newStore(nil)
	runWithPrompts(t, s, "1.2.3", prompts)
	runWithPrompts(t, s, "1.2.3", []File{{Path: "gabo-pm.md", Data: []byte("You plan more.\n")}})
	if got := s.Files[pmPrompt]; got != "You plan more.\n" {
		t.Fatalf("%s = %q after a same-version refresh", pmPrompt, got)
	}
}

// TestCurrentCatalogRestoresChangedPrompts: with the catalog current, a
// deleted, edited or extra canonical prompt still makes init restore
// .gabo/agents, as gabo check advises; untouched prompts change nothing.
func TestCurrentCatalogRestoresChangedPrompts(t *testing.T) {
	t.Parallel()
	for name, edit := range map[string]func(map[string]string){
		"deleted": func(f map[string]string) { delete(f, pmPrompt) },
		"slot":    func(f map[string]string) { f[pmPrompt] = "You are {{id}}.\n" },
		"extra":   func(f map[string]string) { f[stalePrompt] = "old" },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := newStore(nil)
			runWithPrompts(t, s, "1.2.3", prompts)
			edit(s.Files)
			out, err := NewUseCase(s, catalog, Settings{ProjectDir: root, Version: "1.2.3", Prompts: prompts}).Run(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if got := s.Files[pmPrompt]; got != "You plan.\n" {
				t.Fatalf("%s = %q", pmPrompt, got)
			}
			if _, ok := s.Files[stalePrompt]; ok {
				t.Fatal("extra prompt kept")
			}
			if got := joined(out); got != PromptsRestoredLine {
				t.Fatalf("output = %q", got)
			}
		})
	}
	s := newStore(nil)
	runWithPrompts(t, s, "1.2.3", prompts)
	out, err := NewUseCase(s, catalog, Settings{ProjectDir: root, Version: "1.2.3", Prompts: prompts}).Run(context.Background())
	if err != nil || joined(out) != "catalog is current (1.2.3); nothing changed" {
		t.Fatalf("untouched: %q, %v", joined(out), err)
	}
}
