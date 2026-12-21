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
}

// Read resolves both refs, reads the policy at base, lists the changes of the
// range and builds the plan. An unknown ref, a missing or invalid policy at
// base, or an unreadable change list is an error.
func (r Reader) Read(base, head string) (Result, error) {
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
	plan, err := Build(Input{Checks: cfg.Review.Checks, Profiles: cfg.Review.Profiles, Changes: changes})
	if err != nil {
		return Result{}, err
	}
	return Result{Base: base, Head: head, BaseCommit: baseCommit, HeadCommit: headCommit, Plan: plan}, nil
}
