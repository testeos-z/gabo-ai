package reviewplan

import (
	"slices"
	"strings"
	"testing"
)

const intentDir = "docs/product/intents/0001-demo/"

// intentPolicy is the gabo.yaml the intent plan reads at the base commit.
const intentPolicy = `version: 1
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
    - git status
  human_only_paths: [gabo.yaml]
  profiles:
    - name: docs
      paths: ["docs/**"]
      checks:
        - script: markdown-links README.md
    - name: tests
      paths: ["tests/**"]
      checks:
        - script: go-row-tests I0048V6
`

const intentSpec = "| id | requirement | acceptance criteria |\n|---|---|---|\n| S1 | Links | Given a link Then ok. Given a second link Then ok. |\n"

const intentHeader = "| id | requirement | kind | tool | services | steps | should see | who | when | check |\n|---|---|---|---|---|---|---|---|---|---|\n"

const intentProof = "# Proof 0001 Demo\n\n" + intentHeader +
	"| V1 | S1.1 | code | — | — | Run the links. | ok | script | pr | script: markdown-links README.md |\n" +
	"| V2 | S1.2 | command | terminal | — | Run the tests. | ok | script | close | script: go-row-tests I0048V6 (new) |\n" +
	"| V3 | S1.1 | command | terminal | — | Run it. | hello | agent | close | — |\n" +
	"| V4 | S1.2 | command | terminal | — | Run git. | ok | script | pr | git status |\n"

// closeAgent is the agent close row that a valid proof needs for S1 (intent 0049 S5).
// The row tests of this file count their own rows, so withoutAgent drops it.
const closeAgent = "| V0 | S1.1, S1.2 | command | terminal | — | Run it. | hello | agent | close | — |\n"

func withoutAgent(rows []IntentRow) []IntentRow {
	var out []IntentRow
	for _, r := range rows {
		if r.ID != "V0" {
			out = append(out, r)
		}
	}
	return out
}

// intentRepo has the policy and the proof at the base commit b1, the scripts
// named under .gabo/review/checks there, and the head h1.
func intentRepo(policy, proof string, scripts ...string) *fakeRepo {
	files := map[string]string{
		"b1:gabo.yaml":                 policy,
		"b1:" + intentDir + "proof.md": proof,
		"b1:" + intentDir + "spec.md":  intentSpec,
	}
	for _, s := range scripts {
		files["b1:.gabo/review/checks/"+s] = "#!/bin/sh\n"
	}
	return &fakeRepo{
		commits: map[string]string{"main": "b1", "feat": "h1"},
		files:   files,
		changes: map[string][]Change{},
	}
}

// I0048V11: the plan names what runs each scripted row of the base proof.md.
func TestI0048V11IntentRowsNameWhatRunsThem(t *testing.T) {
	t.Parallel()
	repo := intentRepo(intentPolicy, intentProof, "markdown-links", "go-row-tests")
	res, err := Reader{Repo: repo}.ReadIntent("main", "feat", "0001-demo")
	if err != nil {
		t.Fatalf("ReadIntent: %v", err)
	}
	want := []IntentRow{
		{ID: "V1", When: "pr", Check: "markdown-links README.md", Script: true, Status: StatusRuns, Runs: "profile docs"},
		{ID: "V2", When: "close", Check: "go-row-tests I0048V6", Script: true, New: true, Status: StatusRuns, Runs: "profile tests"},
		{ID: "V3", When: "close", Check: "—", Status: StatusAgent, Who: "agent"},
		{ID: "V4", When: "pr", Check: "git status", Status: StatusRuns, Runs: "review.checks"},
	}
	if !slices.Equal(res.Rows, want) {
		t.Fatalf("rows = %+v\nwant %+v", res.Rows, want)
	}
	if res.Failing() != 0 {
		t.Fatalf("failing = %d, want 0", res.Failing())
	}
	if res.Intent != "0001-demo" || res.BaseCommit != "b1" || res.HeadCommit != "h1" {
		t.Fatalf("result = %+v", res)
	}
}

// I0048V11: the status of one scripted row follows its check, its when and its marker.
func TestI0048V11IntentRowStatus(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		row     string
		scripts []string
		status  string
		failing int
	}{
		{"uncovered pr row", "| V9 | S1.1 | code | — | — | x | ok | script | pr | nothing-here |", nil, StatusNotConfigured, 1},
		{"close row marked new", "| V9 | S1.2 | code | — | — | x | ok | script | close | script: go-row-tests I0048V6 (new) |", nil, StatusNew, 0},
		{"close row marked new, script present", "| V9 | S1.2 | code | — | — | x | ok | script | close | script: orphan-check (new) |", []string{"orphan-check"}, StatusNotConfigured, 0},
		{"close row unmarked, script missing", "| V9 | S1.2 | code | — | — | x | ok | script | close | script: go-row-tests I0048V6 |", nil, StatusMissingScript, 1},
		{"pr row with missing script", "| V9 | S1.1 | code | — | — | x | ok | script | pr | script: markdown-links README.md |", nil, StatusMissingScript, 1},
		{"pr row marked new still fails", "| V9 | S1.1 | code | — | — | x | ok | script | pr | script: markdown-links README.md (new) |", nil, StatusMissingScript, 1},
		{"close command row not configured", "| V9 | S1.2 | code | — | — | x | ok | script | close | nothing-here |", nil, StatusNotConfigured, 0},
		{"close command row marked new, not configured", "| V9 | S1.2 | code | — | — | x | ok | script | close | nothing-here (new) |", nil, StatusNotConfigured, 0},
		{"pr script row in backticks with the reused marker", "| V9 | S1.1 | code | — | — | x | ok | script | pr | `script: markdown-links README.md` (reused) |", []string{"markdown-links"}, StatusRuns, 0},
		{"close script row with no name", "| V9 | S1.2 | code | — | — | x | ok | script | close | script: |", nil, StatusMissingScript, 1},
		{"close script row marked new with no name", "| V9 | S1.2 | code | — | — | x | ok | script | close | script: (new) |", nil, StatusMissingScript, 1},
		{"close script row not configured, script present", "| V9 | S1.2 | code | — | — | x | ok | script | close | script: orphan-check |", []string{"orphan-check"}, StatusNotConfigured, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			proof := intentHeader + tc.row + "\n" + closeAgent
			res, err := Reader{Repo: intentRepo(intentPolicy, proof, tc.scripts...)}.ReadIntent("main", "feat", "0001-demo")
			if err != nil {
				t.Fatalf("ReadIntent: %v", err)
			}
			res.Rows = withoutAgent(res.Rows)
			if len(res.Rows) != 1 || res.Rows[0].Status != tc.status || res.Failing() != tc.failing {
				t.Fatalf("rows = %+v, failing = %d; want status %q, failing %d", res.Rows, res.Failing(), tc.status, tc.failing)
			}
		})
	}
}

// I0048V11: the check of the head does not count; the policy at the base decides.
func TestI0048V11IntentReadsThePolicyAtTheBase(t *testing.T) {
	t.Parallel()
	base := strings.Replace(intentPolicy, "    - git status\n", "", 1)
	proof := intentHeader + "| V4 | S1.1 | code | — | — | Run git. | ok | script | pr | git status |\n" + closeAgent
	repo := intentRepo(base, proof)
	repo.files["h1:gabo.yaml"] = intentPolicy
	res, err := Reader{Repo: repo}.ReadIntent("main", "feat", "0001-demo")
	if err != nil {
		t.Fatalf("ReadIntent: %v", err)
	}
	res.Rows = withoutAgent(res.Rows)
	if len(res.Rows) != 1 || res.Rows[0].Status != StatusNotConfigured || res.Failing() != 1 {
		t.Fatalf("rows = %+v, failing = %d; want one row not configured", res.Rows, res.Failing())
	}
}

// I0048V11: an intent without proof.md at the base is an error that names it.
func TestI0048V11IntentNeedsTheProofAtTheBase(t *testing.T) {
	t.Parallel()
	repo := intentRepo(intentPolicy, intentProof)
	delete(repo.files, "b1:"+intentDir+"proof.md")
	_, err := Reader{Repo: repo}.ReadIntent("main", "feat", "0001-demo")
	if err == nil || !strings.Contains(err.Error(), "proof.md") {
		t.Fatalf("error = %v, want one that names proof.md", err)
	}
}

// I0048V11: an intent name that is not NNNN-slug is refused before any read.
func TestI0048V11IntentNameIsChecked(t *testing.T) {
	t.Parallel()
	for _, bad := range []string{"", "demo", "../0001-demo", "0001_demo"} {
		_, err := Reader{Repo: intentRepo(intentPolicy, intentProof)}.ReadIntent("main", "feat", bad)
		if err == nil || !strings.Contains(err.Error(), "intent") {
			t.Fatalf("intent %q: error = %v, want ErrBadIntent", bad, err)
		}
	}
}
