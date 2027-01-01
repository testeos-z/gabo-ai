package reviewplan

import (
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// productQAPolicy is the base policy with review.product_qa (intent 0048 S14, I0048V17).
const productQAPolicy = policyDocs + `  product_qa:
    paths: ["src/**"]
    exclude: ["src/gen/**"]
    build: git --version
    program: git
`

// TestProductQAApplies reads whether a change is product behavior by the same matcher
// as review.profiles: paths minus exclude, a rename counts both paths (I0048V17).
func TestProductQAApplies(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		changes []Change
		want    bool
	}{
		"a path in paths":     {[]Change{{Kind: Modified, Path: "src/app.txt"}}, true},
		"an excluded path":    {[]Change{{Kind: Modified, Path: "src/gen/x.go"}}, false},
		"a path outside":      {[]Change{{Kind: Modified, Path: "docs/a.md"}}, false},
		"a rename from paths": {[]Change{{Kind: Renamed, Path: "docs/b.md", OldPath: "src/a.txt"}}, true},
		"a non-ASCII path":    {[]Change{{Kind: Added, Path: "src/é.txt"}}, true},
		"a deleted path":      {[]Change{{Kind: Deleted, Path: "src/old.txt"}}, true},
		"no changes at all":   {nil, false},
	}
	for name, tc := range cases {
		repo := &fakeRepo{
			commits: map[string]string{"main": "b1", "feat": "h1"},
			files:   map[string]string{"b1:gabo.yaml": productQAPolicy},
			changes: map[string][]Change{"b1..h1": tc.changes},
		}
		res, err := Reader{Repo: repo}.Read("main", "feat")
		if err != nil {
			t.Fatalf("%s: Read: %v", name, err)
		}
		if !res.ProductQA.Configured {
			t.Errorf("%s: Configured = false, want true", name)
		}
		if res.ProductQA.Applies != tc.want {
			t.Errorf("%s: Applies = %v, want %v", name, res.ProductQA.Applies, tc.want)
		}
		if res.ProductQA.Program != "git" || res.ProductQA.Build.Command != "git --version" {
			t.Errorf("%s: build %q program %q, want git --version and git", name, res.ProductQA.Build.Command, res.ProductQA.Program)
		}
	}
}

// TestProductQAAbsent: without the key the plan reports it as not configured (I0048V17).
func TestProductQAAbsent(t *testing.T) {
	t.Parallel()
	repo := &fakeRepo{
		commits: map[string]string{"main": "b1", "feat": "h1"},
		files:   map[string]string{"b1:gabo.yaml": policyDocs},
		changes: map[string][]Change{"b1..h1": {{Kind: Modified, Path: "src/app.txt"}}},
	}
	res, err := Reader{Repo: repo}.Read("main", "feat")
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if res.ProductQA.Configured || res.ProductQA.Applies {
		t.Errorf("ProductQA = %+v, want not configured and not applicable", res.ProductQA)
	}
}

// TestGlobTable holds one table for the globs of review.profiles and review.product_qa:
// both call profileMatches, so one table covers both (I0048V17).
func TestGlobTable(t *testing.T) {
	t.Parallel()
	cases := []struct {
		glob, file string
		want       bool
	}{
		{"src/**", "src/app.txt", true},
		{"src/**", "src", true},
		{"src/**", "src/é.txt", true},
		{"src/**/app.txt", "src/app.txt", true},
		{"src/**/app.txt", "src/a/b/app.txt", true},
		{"src/*", "src/a/b", false},
		{"*.txt", "src/app.txt", false},
		{"src/[a]pp.txt", "src/app.txt", true},
		{"src/[!x]pp.txt", "src/app.txt", false},
		{"src/[!x]pp.txt", "src/!pp.txt", true},
		{"src/?pp.txt", "src/app.txt", true},
		{"docs/**", "src/app.txt", false},
	}
	for _, tc := range cases {
		got, err := profileMatches(config.Profile{Paths: []string{tc.glob}}, tc.file)
		if err != nil {
			t.Fatalf("%s on %s: %v", tc.glob, tc.file, err)
		}
		if got != tc.want {
			t.Errorf("%s on %s = %v, want %v", tc.glob, tc.file, got, tc.want)
		}
	}
	if _, err := profileMatches(config.Profile{Paths: []string{"src/[ab"}}, "src/a"); err == nil {
		t.Error("src/[ab: error = nil, want a malformed glob refused")
	}
}
