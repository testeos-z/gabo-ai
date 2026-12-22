package reviewplan

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// policyDocs is the gabo.yaml the plan reads at the base commit: one docs profile.
const policyDocs = `version: 1
runtimes:
  coder: session
  reviewer: session
  assistant: [claude]
repo:
  name: testeos-z/gabo-ai
  integration_branch: dev
parallelism: 3
review:
  checks:
    - go test ./...
    - check:links
  human_only_paths: [gabo.yaml]
  profiles:
    - name: docs
      paths: ["docs/**"]
      checks: [check:links]
`

// fakeRepo answers the Repo port from maps and records each file it reads.
type fakeRepo struct {
	commits map[string]string
	files   map[string]string
	changes map[string][]Change
	reads   []string
}

func (f *fakeRepo) Commit(ref string) (string, error) {
	sha, ok := f.commits[ref]
	if !ok {
		return "", fmt.Errorf("unknown ref: %s", ref)
	}
	return sha, nil
}

func (f *fakeRepo) File(commit, path string) ([]byte, error) {
	key := commit + ":" + path
	f.reads = append(f.reads, key)
	body, ok := f.files[key]
	if !ok {
		return nil, errors.New("no such file")
	}
	return []byte(body), nil
}

func (f *fakeRepo) Changes(base, head string) ([]Change, error) {
	return f.changes[base+".."+head], nil
}

// S10: a docs-only range lists the matched profile, its checks and the skipped ones.
func TestReadDocsOnlyRangeListsThePlan(t *testing.T) {
	t.Parallel()
	repo := &fakeRepo{
		commits: map[string]string{"main": "b1", "feat": "h1"},
		files:   map[string]string{"b1:gabo.yaml": policyDocs},
		changes: map[string][]Change{"b1..h1": {{Kind: Modified, Path: "docs/a.md"}}},
	}
	res, err := Reader{Repo: repo}.Read("main", "feat")
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	expect(t, "profiles", res.Plan.Profiles, []string{"docs"})
	expect(t, "checks", commandsOf(res.Plan.Checks), []string{"check:links"})
	expect(t, "skipped", skipsOf(res.Plan.Skipped), []string{"go test ./... = " + SkipReason})
	if res.Plan.Full {
		t.Fatalf("Full = true, want false: %s", res.Plan.FullReason)
	}
	if res.BaseCommit != "b1" || res.HeadCommit != "h1" {
		t.Fatalf("commits = %s %s, want b1 h1", res.BaseCommit, res.HeadCommit)
	}
}

// S5: the policy is the base commit's; a profile added in the range does not apply.
func TestReadTakesThePolicyAtTheBaseCommit(t *testing.T) {
	t.Parallel()
	headPolicy := policyDocs +
		"    - name: backend\n      paths: [\"apps/**\"]\n      checks: [\"go test ./...\"]\n"
	repo := &fakeRepo{
		commits: map[string]string{"main": "b1", "feat": "h1"},
		files: map[string]string{
			"b1:gabo.yaml": policyDocs,
			"h1:gabo.yaml": headPolicy,
		},
		changes: map[string][]Change{"b1..h1": {{Kind: Modified, Path: "apps/cli/main.go"}}},
	}
	res, err := Reader{Repo: repo}.Read("main", "feat")
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(res.Plan.Profiles) != 0 {
		t.Fatalf("profiles = %q, want none: the head's backend profile must not apply", res.Plan.Profiles)
	}
	if !res.Plan.Full || res.Plan.FullReason != "unmatched path: apps/cli/main.go" {
		t.Fatalf("Full = %v reason %q, want the full list for the unmatched path", res.Plan.Full, res.Plan.FullReason)
	}
	if slices.Contains(repo.reads, "h1:gabo.yaml") {
		t.Fatalf("read the policy at the head: reads = %q", repo.reads)
	}
}

// S10: an unknown ref is an error that names the ref.
func TestReadFailsOnAnUnknownRef(t *testing.T) {
	t.Parallel()
	repo := &fakeRepo{commits: map[string]string{"main": "b1"}}
	_, err := Reader{Repo: repo}.Read("main", "nope")
	if err == nil || !strings.Contains(err.Error(), "nope") {
		t.Fatalf("Read error = %v, want one that names nope", err)
	}
}

// S5: a base without gabo.yaml has no policy, so the plan fails instead of guessing.
func TestReadFailsWhenTheBaseHasNoPolicy(t *testing.T) {
	t.Parallel()
	repo := &fakeRepo{
		commits: map[string]string{"main": "b1", "feat": "h1"},
		files:   map[string]string{"h1:gabo.yaml": policyDocs},
	}
	_, err := Reader{Repo: repo}.Read("main", "feat")
	if err == nil || !strings.Contains(err.Error(), "gabo.yaml") {
		t.Fatalf("Read error = %v, want one that names gabo.yaml", err)
	}
}
