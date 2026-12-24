// Package reviewplan builds the review plan of a PR head (intent 0046 S2-S4,
// S7, S17): which configured checks run, which are skipped and why, the full
// list when the plan cannot narrow safely, and the review skills in effect.
// It is pure: it reads the policy and the changes it is given and runs nothing.
package reviewplan

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// SkipReason is the reason a review.checks entry no matched profile needs is skipped (S6).
const SkipReason = "no matched profile needs it"

// ErrUnknownRubric is returned when a matched profile names a rubric that is not in config.ReviewRubrics.
var ErrUnknownRubric = errors.New("review profile rubric is unknown")

// rubricSkills maps each rubric to the review skill the model review loads (S7).
var rubricSkills = map[string]string{
	"code":   "gabo-review-rubric",
	"docs":   "gabo-review-rubric",
	"design": "gabo-review-design",
	"e2e":    "gabo-review-e2e",
}

// ChangeKind is how a path changed between the merge base and the head.
type ChangeKind string

const (
	Added    ChangeKind = "added"
	Modified ChangeKind = "modified"
	Deleted  ChangeKind = "deleted"
	Renamed  ChangeKind = "renamed"
)

// Change is one changed file (S2, D6). For a rename Path is the new path and
// OldPath the old one; for a deletion Path is the removed path.
type Change struct {
	Kind    ChangeKind
	Path    string
	OldPath string
}

// Input is what the plan is built from: the policy the reviewer read at the
// integration branch (review.checks and review.profiles), the changes of the
// PR, and the review skill its worker profile declares ("" when none, D5).
type Input struct {
	Checks       []string
	Profiles     []config.Profile
	Changes      []Change
	WorkerReview string
}

// Skip is a review.checks entry the plan does not run, with its reason.
type Skip struct {
	Check  string
	Reason string
}

// Plan is the review plan. Checks are the only executions the reviewer runs.
type Plan struct {
	// Profiles are the matched profile names, in profile order.
	Profiles []string
	// Checks run in order, each once.
	Checks []config.CheckEntry
	// Skipped are the review.checks entries the plan does not run.
	Skipped []Skip
	// Full is true when the whole review.checks list runs (fail closed), and
	// FullReason names the reason.
	Full       bool
	FullReason string
	// Rubrics are the review skills in effect, deduplicated, in order.
	Rubrics []string
}

// Build returns the review plan for the input. It fails only when a glob is
// malformed or a matched profile names an unknown rubric.
func Build(in Input) (Plan, error) {
	for _, p := range in.Profiles {
		for _, g := range append(append([]string{}, p.Paths...), p.Exclude...) {
			if err := validateGlob(g); err != nil {
				return Plan{}, fmt.Errorf("review.profiles %q: %w", p.Name, err)
			}
		}
	}
	paths := changedPaths(in.Changes)
	matched := make([]bool, len(in.Profiles))
	var unmatched []string
	for _, file := range paths {
		hit := false
		for i, p := range in.Profiles {
			ok, err := profileMatches(p, file)
			if err != nil {
				return Plan{}, err
			}
			if ok {
				matched[i] = true
				hit = true
			}
		}
		if !hit {
			unmatched = append(unmatched, file)
		}
	}

	var plan Plan
	var active []config.Profile
	for i, p := range in.Profiles {
		if matched[i] {
			plan.Profiles = append(plan.Profiles, p.Name)
			active = append(active, p)
		}
	}
	plan.FullReason = fullReason(in.Profiles, paths, unmatched, active)
	plan.Full = plan.FullReason != ""

	rubrics, err := rubricsOf(active, in.WorkerReview, plan.Full || len(active) == 0)
	if err != nil {
		return Plan{}, err
	}
	plan.Rubrics = rubrics

	var profileChecks []config.CheckEntry
	for _, p := range active {
		if p.Checks != nil {
			profileChecks = append(profileChecks, *p.Checks...)
		}
	}
	seen := map[string]bool{}
	add := func(e config.CheckEntry) {
		k := checkKey(e)
		if k == "" || seen[k] {
			return
		}
		seen[k] = true
		plan.Checks = append(plan.Checks, e)
	}
	if plan.Full {
		// Fail closed: the whole review.checks list, plus any check of a
		// matched profile that review.checks does not list (user-configured).
		for _, c := range in.Checks {
			add(config.CheckEntry{Command: c})
		}
		for _, e := range profileChecks {
			add(e)
		}
		return plan, nil
	}
	inProfiles := map[string]bool{}
	for _, e := range profileChecks {
		inProfiles[checkKey(e)] = true
	}
	for _, c := range in.Checks {
		if e := (config.CheckEntry{Command: c}); inProfiles[checkKey(e)] {
			add(e)
		}
	}
	for _, e := range profileChecks {
		add(e)
	}
	for _, c := range in.Checks {
		if !seen[checkKey(config.CheckEntry{Command: c})] {
			plan.Skipped = append(plan.Skipped, Skip{Check: c, Reason: SkipReason})
		}
	}
	return plan, nil
}

// changedPaths lists every path the change touches, both sides of a rename,
// sorted and without duplicates (S2).
func changedPaths(changes []Change) []string {
	var out []string
	for _, c := range changes {
		if c.Path != "" {
			out = append(out, c.Path)
		}
		if c.Kind == Renamed && c.OldPath != "" {
			out = append(out, c.OldPath)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// fullReason names why the plan runs the whole list, in precedence order;
// "" when the plan may narrow (S4).
func fullReason(profiles []config.Profile, paths, unmatched []string, active []config.Profile) string {
	switch {
	case len(paths) == 0:
		return "no changed paths"
	case len(profiles) == 0:
		return "no review.profiles"
	}
	for _, p := range paths {
		if p == "gabo.yaml" || strings.HasPrefix(p, ".gabo/review/") {
			return "policy change: " + p
		}
	}
	for _, p := range paths {
		if humanOnly(p) {
			return "human-only path: " + p
		}
	}
	if len(unmatched) > 0 {
		return "unmatched path: " + unmatched[0]
	}
	for _, p := range active {
		if p.Full {
			return "profile " + p.Name + " runs the full list"
		}
	}
	return ""
}

// humanOnly reports the built-in human-only paths that apply whatever the
// policy says: the catalog stamp, the catalog copy and the reviewer's own source.
func humanOnly(p string) bool {
	return p == ".gabo/VERSION" ||
		strings.HasPrefix(p, ".gabo/skills/") ||
		strings.HasPrefix(p, "skills/gabo-reviewer/") ||
		strings.Contains(p, "/skills/gabo-reviewer/")
}

// rubricsOf returns the review skills of the matched profiles (a profile with
// no rubric uses code), joined with the worker review type (D5). Code leads
// when the plan is full or no profile matched, so a review always runs.
func rubricsOf(active []config.Profile, worker string, codeFirst bool) ([]string, error) {
	var out []string
	add := func(s string) {
		if s != "" && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	if codeFirst {
		add(rubricSkills["code"])
	}
	for _, p := range active {
		r := p.Rubric
		if r == "" {
			r = "code"
		}
		skill, ok := rubricSkills[r]
		if !ok {
			return nil, fmt.Errorf("%w: %q", ErrUnknownRubric, r)
		}
		add(skill)
	}
	add(worker)
	return out, nil
}

// checkKey identifies a check by its words, so the same command written with
// different spacing is one check; "" for an entry with no command.
func checkKey(e config.CheckEntry) string {
	if e.Script != nil {
		f := strings.Fields(*e.Script)
		if len(f) == 0 {
			return ""
		}
		return "script " + strings.Join(f, " ")
	}
	f := strings.Fields(e.Command)
	if len(f) == 0 {
		return ""
	}
	return "command " + strings.Join(f, " ")
}
