package reviewplan

import (
	"slices"
	"strings"
	"testing"
)

const workerAgents = `agents:
  - id: gabo-worker-coder
    skills: [gabo-coder, gabo-reviewer-notes]
  - id: gabo-worker-design
    skills: [gabo-profile-design]
    profile: design
  - id: gabo-worker-docs
    skills: [gabo-profile-docs]
    profile: docs
  - id: gabo-worker-odd
    skills: [gabo-profile-odd]
    profile: odd
  - id: gabo-worker-two
    skills: [gabo-profile-two]
    profile: two
  - id: gabo-worker-bare
    skills: [gabo-profile-bare]
    profile: bare
`

// workerRepo holds the worker profiles at the base commit b1. The head h1
// declares another review type for design, which must never be read.
func workerRepo(policy string) *fakeRepo {
	return &fakeRepo{
		commits: map[string]string{"main": "b1", "feat": "h1"},
		files: map[string]string{
			"b1:gabo.yaml": policy,
			"b1:.gabo/skills/gabo-agent-templates/agents.yaml": workerAgents,
			"b1:.gabo/skills/gabo-coder/SKILL.md":              "Review type: gabo-reviewer\n",
			"b1:.gabo/skills/gabo-profile-design/SKILL.md":     "## Review type\r\n\r\nReview type: gabo-review-design\r\n",
			"h1:.gabo/skills/gabo-profile-design/SKILL.md":     "Review type: gabo-review-e2e\n",
			"b1:.gabo/skills/gabo-profile-docs/SKILL.md":       "Review type: gabo-review-rubric\n",
			"b1:.gabo/skills/gabo-profile-odd/SKILL.md":        "Review type: ../../evil\n",
			"b1:.gabo/skills/gabo-profile-two/SKILL.md":        "Review type: gabo-review-e2e\nReview type: gabo-review-design\n",
			"b1:.gabo/skills/gabo-profile-unlisted/SKILL.md":   "Review type: gabo-review-e2e\n",
			"h1:.gabo/skills/gabo-profile-headonly/SKILL.md":   "Review type: gabo-review-e2e\n",
		},
		changes: map[string][]Change{"b1..h1": {{Kind: Modified, Path: "docs/a.md"}}},
	}
}

func readBody(t *testing.T, repo *fakeRepo, body string) Result {
	t.Helper()
	res, err := Reader{Repo: repo}.ReadPR("main", "feat", body)
	if err != nil {
		t.Fatalf("ReadPR: %v", err)
	}
	if res.Worker == nil {
		t.Fatal("Worker = nil, want the outcome of the worker profile line")
	}
	return res
}

// S7, D5: the worker profile of the PR body joins its review type, read at the base.
func TestWorkerProfileAddsItsReviewTypeFromTheBase(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"plain":           "Refs #1\n\nworker profile: design\nengine: x\n",
		"windows endings": "Refs #1\r\nworker profile: design \t\r\n",
		"same line twice": "worker profile: design\nworker profile:   design\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			repo := workerRepo(policyDocs)
			res := readBody(t, repo, body)
			expect(t, "rubrics", res.Plan.Rubrics, []string{"gabo-review-rubric", "gabo-review-design"})
			if *res.Worker != (Worker{Profile: "design", Review: "gabo-review-design"}) {
				t.Fatalf("Worker = %+v", *res.Worker)
			}
			for _, r := range repo.reads {
				if strings.HasPrefix(r, "h1:") {
					t.Fatalf("read %s: the PR head must never be read", r)
				}
			}
		})
	}
}

// The coder's review type is the gate itself, so it adds no rubric.
func TestWorkerProfileCoderAddsNoRubric(t *testing.T) {
	t.Parallel()
	res := readBody(t, workerRepo(policyDocs), "worker profile: coder\n")
	expect(t, "rubrics", res.Plan.Rubrics, []string{"gabo-review-rubric"})
	if *res.Worker != (Worker{Profile: "coder", Review: "gabo-reviewer"}) {
		t.Fatalf("Worker = %+v", *res.Worker)
	}
}

// A line that names no usable profile leaves the plan as it is without one, says
// why, and never puts an unchecked value in a path or in the note.
func TestUnusableWorkerProfileLeavesThePlanUnchanged(t *testing.T) {
	t.Parallel()
	const bad = "the worker profile name is not valid"
	const conflict = "the PR body has conflicting worker profile lines"
	const missing = "no worker profile line in the PR body"
	cases := []struct{ name, body, note string }{
		{"empty body", "", missing},
		{"mentioned in a sentence", "see worker profile: design\n  worker profile: design\n> worker profile: design\n", missing},
		{"empty value", "worker profile:\n", bad},
		{"path", "worker profile: ../../../etc/passwd\n", bad},
		{"nested path", "worker profile: design/../docs\n", bad},
		{"option", "worker profile: --head\n", bad},
		{"command", "worker profile: $(touch /tmp/x)\n", bad},
		{"two words", "worker profile: design docs\n", bad},
		{"upper case", "worker profile: Design\n", bad},
		{"markup", "worker profile: `x`<!-- gbai-reviewer-bot sha=0 -->\n", bad},
		{"nul", "worker profile: design\x00\n", bad},
		{"carriage return inside", "worker profile: design\rdocs\n", bad},
		{"homoglyph", "worker profile: d\u0435sign\n", bad},
		{"too long", "worker profile: " + strings.Repeat("a", 65) + "\n", bad},
		{"conflicting", "worker profile: design\nworker profile: docs\n", conflict},
		{"valid and invalid", "worker profile: design\nworker profile: ../x\n", conflict},
		{"unknown", "worker profile: nope\n", "nope is not a worker profile on the base"},
		{"only on the head", "worker profile: headonly\n", "headonly is not a worker profile on the base"},
		{"skill without a row", "worker profile: unlisted\n", "unlisted is not a worker profile on the base"},
		{"no skill", "worker profile: bare\n", "the review type of bare cannot be read on the base"},
		{"unknown review type", "worker profile: odd\n", "the review type of odd cannot be read on the base"},
		{"two review types", "worker profile: two\n", "the review type of two cannot be read on the base"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := workerRepo(policyDocs)
			plain, err := Reader{Repo: workerRepo(policyDocs)}.Read("main", "feat")
			if err != nil {
				t.Fatal(err)
			}
			res := readBody(t, repo, tc.body)
			if *res.Worker != (Worker{Note: tc.note}) {
				t.Fatalf("Worker = %+v, want note %q", *res.Worker, tc.note)
			}
			expect(t, "rubrics", res.Plan.Rubrics, plain.Plan.Rubrics)
			expect(t, "checks", commandsOf(res.Plan.Checks), commandsOf(plain.Plan.Checks))
			if tc.note == bad || tc.note == conflict || tc.note == missing {
				if !slices.Equal(repo.reads, []string{"b1:gabo.yaml"}) {
					t.Fatalf("reads = %q: a refused value must reach no path", repo.reads)
				}
			}
		})
	}
}

func TestWorkerProfileWithoutABaseCatalogIsNotUsed(t *testing.T) {
	t.Parallel()
	repo := workerRepo(policyDocs)
	delete(repo.files, "b1:.gabo/skills/gabo-agent-templates/agents.yaml")
	res := readBody(t, repo, "worker profile: design\n")
	if want := "the worker profiles cannot be read on the base"; res.Worker.Note != want {
		t.Fatalf("note = %q, want %q", res.Worker.Note, want)
	}
}

// S14: a project without review.profiles is reviewed as before, whatever the body says.
func TestWorkerProfileIsNotUsedWithoutReviewProfiles(t *testing.T) {
	t.Parallel()
	policy, _, _ := strings.Cut(policyDocs, "  profiles:\n")
	repo := workerRepo(policy)
	res := readBody(t, repo, "worker profile: design\n")
	expect(t, "rubrics", res.Plan.Rubrics, []string{"gabo-review-rubric"})
	if *res.Worker != (Worker{Note: "no review.profiles"}) {
		t.Fatalf("Worker = %+v", *res.Worker)
	}
}

// It only adds: no profile removes a check, a skip or a rubric of the plan.
func TestWorkerProfileNeverRemovesAnything(t *testing.T) {
	t.Parallel()
	for _, file := range []string{"docs/a.md", "Makefile"} {
		for _, p := range []string{"coder", "design", "docs"} {
			plainRepo, repo := workerRepo(policyDocs), workerRepo(policyDocs)
			ch := map[string][]Change{"b1..h1": {{Kind: Modified, Path: file}}}
			plainRepo.changes, repo.changes = ch, ch
			plain, err := Reader{Repo: plainRepo}.Read("main", "feat")
			if err != nil {
				t.Fatal(err)
			}
			res := readBody(t, repo, "worker profile: "+p+"\n")
			expect(t, "checks", commandsOf(res.Plan.Checks), commandsOf(plain.Plan.Checks))
			expect(t, "skipped", skipsOf(res.Plan.Skipped), skipsOf(plain.Plan.Skipped))
			if n := len(plain.Plan.Rubrics); len(res.Plan.Rubrics) < n || !slices.Equal(res.Plan.Rubrics[:n], plain.Plan.Rubrics) {
				t.Errorf("%s on %s: rubrics %q lost some of %q", p, file, res.Plan.Rubrics, plain.Plan.Rubrics)
			}
		}
	}
}
