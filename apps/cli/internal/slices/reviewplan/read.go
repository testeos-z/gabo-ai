package reviewplan

import (
	"fmt"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// Reader builds the plan of a commit range (intent 0046 S5, S10). The policy
// is the gabo.yaml of the base commit, so a profile the range adds does not
// apply to that range. It runs no check.
type Reader struct {
	Repo Repo
}

// Result is the plan of base..head with the commits the refs resolved to.
type Result struct {
	Base       string
	Head       string
	BaseCommit string
	HeadCommit string
	Plan       Plan
	// ProductQA is review.product_qa of the base policy, as the plan reports it.
	ProductQA ProductQA
	// Worker is the worker profile of the PR body; nil when no body was given.
	Worker *Worker
}

// Read resolves both refs, reads the policy at base, lists the changes of the
// range and builds the plan. An unknown ref, a missing or invalid policy at
// base, or an unreadable change list is an error.
func (r Reader) Read(base, head string) (Result, error) {
	return r.read(base, head, nil)
}

// ReadPR is Read for a PR with its body: the review type of the worker profile
// the body names joins the rubrics (S7, D5). It only adds a rubric. A project
// without review.profiles is reviewed as before (S14).
func (r Reader) ReadPR(base, head, body string) (Result, error) {
	return r.read(base, head, &body)
}

func (r Reader) read(base, head string, body *string) (Result, error) {
	baseCommit, err := r.Repo.Commit(base)
	if err != nil {
		return Result{}, err
	}
	headCommit, err := r.Repo.Commit(head)
	if err != nil {
		return Result{}, err
	}
	raw, err := r.Repo.File(baseCommit, "gabo.yaml")
	if err != nil {
		return Result{}, fmt.Errorf("read gabo.yaml at %s: %w", base, err)
	}
	cfg, err := config.Parse(raw)
	if err != nil {
		return Result{}, fmt.Errorf("policy at %s: %w", base, err)
	}
	changes, err := r.Repo.Changes(baseCommit, headCommit)
	if err != nil {
		return Result{}, fmt.Errorf("changes of %s..%s: %w", base, head, err)
	}
	pqa, err := productQAOf(cfg.Review.ProductQA, changes)
	if err != nil {
		return Result{}, fmt.Errorf("review.product_qa: %w", err)
	}
	in := Input{Checks: cfg.Review.Checks, Profiles: cfg.Review.Profiles, Changes: changes}
	var worker *Worker
	if body != nil {
		w := Worker{Note: "no review.profiles"}
		if len(in.Profiles) > 0 {
			w = r.readWorker(baseCommit, *body)
		}
		worker, in.WorkerReview = &w, w.rubric()
	}
	plan, err := Build(in)
	if err != nil {
		return Result{}, err
	}
	return Result{Base: base, Head: head, BaseCommit: baseCommit, HeadCommit: headCommit, Plan: plan, ProductQA: pqa, Worker: worker}, nil
}
