package reviewplan

import (
	"slices"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

func TestExplainReportsTheFirstMatchingGlobPerProfile(t *testing.T) {
	t.Parallel()
	profiles := []config.Profile{
		{Name: "docs", Paths: []string{"README.md", "docs/**"}},
		{Name: "backend", Paths: []string{"apps/cli/**"}, Exclude: []string{"apps/cli/vendor/**"}},
	}
	hits, err := Explain(profiles, "docs/a/b.md")
	if err != nil {
		t.Fatalf("Explain() error = %v", err)
	}
	if want := []Hit{{Profile: "docs", Glob: "docs/**"}}; !slices.Equal(hits, want) {
		t.Fatalf("Explain() = %+v, want %+v", hits, want)
	}
}

func TestExplainLeavesOutExcludedPaths(t *testing.T) {
	t.Parallel()
	profiles := []config.Profile{{Name: "backend", Paths: []string{"apps/cli/**"}, Exclude: []string{"apps/cli/vendor/**"}}}
	hits, err := Explain(profiles, "apps/cli/vendor/x.go")
	if err != nil {
		t.Fatalf("Explain() error = %v", err)
	}
	if len(hits) != 0 {
		t.Fatalf("Explain() = %+v, want no hit for an excluded path", hits)
	}
}

func TestExplainRefusesAMalformedGlob(t *testing.T) {
	t.Parallel()
	profiles := []config.Profile{{Name: "bad", Paths: []string{"docs/[**"}}}
	if _, err := Explain(profiles, "docs/a.md"); err == nil {
		t.Fatal("Explain() error = nil, want a malformed glob refusal")
	}
}
