package reviewplan

import (
	"errors"
	"slices"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

var reviewChecks = []string{"go test ./...", "check:links"}

func checks(cmds ...string) *[]config.CheckEntry {
	out := make([]config.CheckEntry, 0, len(cmds))
	for _, c := range cmds {
		out = append(out, config.CheckEntry{Command: c})
	}
	return &out
}

func profile(name string, paths []string, cs *[]config.CheckEntry) config.Profile {
	return config.Profile{Name: name, Paths: paths, Checks: cs}
}

func mods(paths ...string) []Change {
	out := make([]Change, 0, len(paths))
	for _, p := range paths {
		out = append(out, Change{Kind: Modified, Path: p})
	}
	return out
}

func commandsOf(cs []config.CheckEntry) []string {
	out := []string{}
	for _, c := range cs {
		if c.Script != nil {
			out = append(out, "script:"+*c.Script)
			continue
		}
		out = append(out, c.Command)
	}
	return out
}

func skipsOf(skips []Skip) []string {
	out := []string{}
	for _, s := range skips {
		out = append(out, s.Check+" = "+s.Reason)
	}
	return out
}

func mustBuild(t *testing.T, in Input) Plan {
	t.Helper()
	plan, err := Build(in)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return plan
}

func expect(t *testing.T, what string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s = %q, want %q", what, got, want)
	}
}

// S2, D6: a rename counts both paths.
func TestRenameCountsBothPaths(t *testing.T) {
	t.Parallel()
	plan := mustBuild(t, Input{
		Checks: reviewChecks,
		Profiles: []config.Profile{
			profile("docs", []string{"docs/**"}, checks("check:links")),
			profile("backend", []string{"apps/cli/**"}, checks("go test ./...")),
		},
		Changes: []Change{{Kind: Renamed, Path: "apps/cli/a.md", OldPath: "docs/a.md"}},
	})
	expect(t, "profiles", plan.Profiles, []string{"docs", "backend"})
	if plan.Full {
		t.Fatalf("a rename between two matched paths is not full: %q", plan.FullReason)
	}
	expect(t, "checks", commandsOf(plan.Checks), []string{"go test ./...", "check:links"})
}

// S2, D6: a deletion matches its old path.
func TestDeletionMatchesOldPath(t *testing.T) {
	t.Parallel()
	plan := mustBuild(t, Input{
		Checks:   reviewChecks,
		Profiles: []config.Profile{profile("docs", []string{"docs/**"}, checks("check:links"))},
		Changes:  []Change{{Kind: Deleted, Path: "docs/gone.md"}},
	})
	expect(t, "profiles", plan.Profiles, []string{"docs"})
	if plan.Full {
		t.Fatalf("a deleted docs path is matched, not full: %q", plan.FullReason)
	}
	expect(t, "checks", commandsOf(plan.Checks), []string{"check:links"})
}

// S3: review.checks order first, then profile order, each command once.
func TestUnionOrderAndDedupe(t *testing.T) {
	t.Parallel()
	plan := mustBuild(t, Input{
		Checks: []string{"check:links", "go test ./..."},
		Profiles: []config.Profile{
			profile("docs", []string{"docs/**"}, checks("check:links")),
			profile("backend", []string{"apps/cli/**"}, checks("go test ./...", "go vet ./...", "go test ./...")),
		},
		Changes: mods("docs/a.md", "apps/cli/x.go"),
	})
	expect(t, "checks", commandsOf(plan.Checks), []string{"check:links", "go test ./...", "go vet ./..."})
}

// S3, S17: a review.checks entry no matched profile needs is named as skipped.
func TestSkippedChecksAreNamed(t *testing.T) {
	t.Parallel()
	plan := mustBuild(t, Input{
		Checks:   []string{"go test ./...", "check:links"},
		Profiles: []config.Profile{profile("docs", []string{"docs/**"}, checks("check:links"))},
		Changes:  mods("docs/a.md"),
	})
	expect(t, "checks", commandsOf(plan.Checks), []string{"check:links"})
	expect(t, "skipped", skipsOf(plan.Skipped), []string{"go test ./... = " + SkipReason})
}

// S17: a check of a profile that matched nothing is never planned.
func TestProfileChecksOutsideTheMatchAreNotPlanned(t *testing.T) {
	t.Parallel()
	plan := mustBuild(t, Input{
		Checks: []string{"go test ./..."},
		Profiles: []config.Profile{
			profile("docs", []string{"docs/**"}, checks("check:links")),
			profile("frontend", []string{"apps/web/**"}, checks("npm run e2e")),
		},
		Changes: mods("docs/a.md"),
	})
	expect(t, "profiles", plan.Profiles, []string{"docs"})
	expect(t, "checks", commandsOf(plan.Checks), []string{"check:links"})
}

// S4: every fail-closed reason plans the whole review.checks list.
func TestFailClosedReasons(t *testing.T) {
	t.Parallel()
	docs := profile("docs", []string{"docs/**"}, checks("check:links"))
	all := profile("all", []string{"**"}, checks("check:links"))
	cases := []struct {
		name   string
		in     Input
		reason string
	}{
		{"unmatched path", Input{Checks: reviewChecks, Profiles: []config.Profile{docs}, Changes: mods("docs/x.md", "Makefile")}, "unmatched path: Makefile"},
		{"full profile", Input{Checks: reviewChecks, Profiles: []config.Profile{{Name: "docs", Paths: []string{"docs/**"}, Full: true}}, Changes: mods("docs/x.md")}, "profile docs runs the full list"},
		{"gabo.yaml", Input{Checks: reviewChecks, Profiles: []config.Profile{docs}, Changes: mods("docs/x.md", "gabo.yaml")}, "policy change: gabo.yaml"},
		{"review directory", Input{Checks: reviewChecks, Profiles: []config.Profile{all}, Changes: mods(".gabo/review/checks/links")}, "policy change: .gabo/review/checks/links"},
		{"built-in stamp", Input{Checks: reviewChecks, Profiles: []config.Profile{all}, Changes: mods(".gabo/VERSION")}, "human-only path: .gabo/VERSION"},
		{"built-in catalog", Input{Checks: reviewChecks, Profiles: []config.Profile{all}, Changes: mods(".gabo/skills/gabo-profile-x/SKILL.md")}, "human-only path: .gabo/skills/gabo-profile-x/SKILL.md"},
		{"built-in reviewer", Input{Checks: reviewChecks, Profiles: []config.Profile{all}, Changes: mods("apps/cli/internal/skills/gabo-reviewer/scripts/review-head.sh")}, "human-only path: apps/cli/internal/skills/gabo-reviewer/scripts/review-head.sh"},
		{"excluded path", Input{Checks: reviewChecks, Profiles: []config.Profile{{Name: "docs", Paths: []string{"docs/**"}, Exclude: []string{"docs/private/**"}, Checks: checks("check:links")}}, Changes: mods("docs/private/x.md")}, "unmatched path: docs/private/x.md"},
		{"no profiles", Input{Checks: reviewChecks, Changes: mods("docs/x.md")}, "no review.profiles"},
		{"no changes", Input{Checks: reviewChecks, Profiles: []config.Profile{docs}}, "no changed paths"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			plan := mustBuild(t, tc.in)
			if !plan.Full || plan.FullReason != tc.reason {
				t.Fatalf("Full=%v reason=%q, want full with reason %q", plan.Full, plan.FullReason, tc.reason)
			}
			expect(t, "checks", commandsOf(plan.Checks), reviewChecks)
		})
	}
}

// S4: a full plan keeps the checks of the matched profiles that review.checks lacks.
func TestFullKeepsProfileChecksOutsideReviewChecks(t *testing.T) {
	t.Parallel()
	plan := mustBuild(t, Input{
		Checks:   []string{"check:links"},
		Profiles: []config.Profile{profile("docs", []string{"docs/**"}, checks("check:links", "npm run lint"))},
		Changes:  mods("docs/x.md", "Makefile"),
	})
	expect(t, "checks", commandsOf(plan.Checks), []string{"check:links", "npm run lint"})
}

// D5, S7: rubrics of the matched profiles join the worker review type.
func TestRubricsJoinWorkerReview(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		in      Input
		rubrics []string
	}{
		{"profiles and worker", Input{
			Checks: reviewChecks, WorkerReview: "gabo-review-rubric",
			Profiles: []config.Profile{
				{Name: "docs", Paths: []string{"docs/**"}, Rubric: "docs", Checks: checks("check:links")},
				{Name: "frontend", Paths: []string{"apps/web/**"}, Rubric: "design", Checks: checks()},
			},
			Changes: mods("docs/a.md", "apps/web/x.tsx"),
		}, []string{"gabo-review-rubric", "gabo-review-design"}},
		{"no rubric is code", Input{
			Checks: reviewChecks, WorkerReview: "gabo-review-e2e",
			Profiles: []config.Profile{profile("docs", []string{"docs/**"}, checks("check:links"))},
			Changes:  mods("docs/a.md"),
		}, []string{"gabo-review-rubric", "gabo-review-e2e"}},
		{"unmatched path keeps code", Input{
			Checks:   reviewChecks,
			Profiles: []config.Profile{{Name: "e2e", Paths: []string{"apps/web/**"}, Rubric: "e2e", Checks: checks()}},
			Changes:  mods("apps/web/x.tsx", "Makefile"),
		}, []string{"gabo-review-rubric", "gabo-review-e2e"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			plan := mustBuild(t, tc.in)
			expect(t, "rubrics", plan.Rubrics, tc.rubrics)
		})
	}
	if _, err := Build(Input{Checks: reviewChecks, Profiles: []config.Profile{{Name: "x", Paths: []string{"x/**"}, Rubric: "nope", Checks: checks()}}, Changes: mods("x/a")}); !errors.Is(err, ErrUnknownRubric) {
		t.Fatalf("unknown rubric: err = %v, want ErrUnknownRubric", err)
	}
}

// S2: glob matching with ** over path segments.
func TestMatchGlob(t *testing.T) {
	t.Parallel()
	cases := []struct {
		glob, file string
		want       bool
	}{
		{"docs/**", "docs/a.md", true},
		{"docs/**", "docs/x/y/z.md", true},
		{"docs/**", "apps/docs.md", false},
		{"**/*.md", "a.md", true},
		{"**/*.md", "docs/a.md", true},
		{"apps/*.go", "apps/a.go", true},
		{"apps/*.go", "apps/x/a.go", false},
	}
	for _, tc := range cases {
		got, err := matchGlob(tc.glob, tc.file)
		if err != nil || got != tc.want {
			t.Errorf("matchGlob(%q, %q) = %v, %v; want %v", tc.glob, tc.file, got, err, tc.want)
		}
	}
}

// S8: a malformed glob fails the build instead of planning a guess.
func TestMalformedGlobFailsTheBuild(t *testing.T) {
	t.Parallel()
	_, err := Build(Input{Checks: reviewChecks, Profiles: []config.Profile{profile("docs", []string{"docs/[**"}, checks("check:links"))}, Changes: mods("docs/a.md")})
	if !errors.Is(err, ErrBadGlob) {
		t.Fatalf("err = %v, want ErrBadGlob", err)
	}
}
