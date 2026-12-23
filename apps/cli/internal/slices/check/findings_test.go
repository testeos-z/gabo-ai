package check

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// wantFinding fails unless the report holds exactly the finding want.
func wantFinding(t *testing.T, r Report, want Finding) {
	t.Helper()
	for _, got := range r.Findings {
		if got == want {
			return
		}
	}
	t.Fatalf("no finding %+v; findings:\n%+v\noutput:\n%s", want, r.Findings, joined(r))
}

// S16: each finding of the lock guard names its engine, piece, result, text
// and next step; an edited file's next step moves the edit into the canonical
// prompt (intent 0047 question 16).
func TestLockGuardFindingsCarryEnginePieceResultTextNext(t *testing.T) {
	t.Parallel()

	edited := run(t, lockedProject(t, map[string]string{".claude/agents/alpha.md": "---\nname: alpha\nmodel: inherit\n---\nedited\n"}), configFiles{projectFile: validConfig}, Settings{})
	wantFinding(t, edited, Finding{
		Engine: "claude", Piece: ".claude/agents/alpha.md", Class: "edited", Result: "fail",
		Text: "✗ .claude/agents/alpha.md: differs from its lock hash",
		Next: "next: move the edit into .gabo/agents/alpha.md, delete the file, then gabo init",
	})

	orphan := run(t, with(project(), map[string]string{".claude/agents/gabo-old.md": "---\nname: gabo-old\nmodel: inherit\ngabo-version: 1.2.3\n---\nbody\n"}), configFiles{projectFile: validConfig}, Settings{})
	wantFinding(t, orphan, Finding{
		Engine: "claude", Piece: ".claude/agents/gabo-old.md", Class: "orphan", Result: "fail",
		Text: "✗ orphan agent file: .claude/agents/gabo-old.md",
		Next: "next: remove the file, then run gabo agents build",
	})

	noFile := run(t, lockedProject(t, map[string]string{".claude/agents/alpha.md": ""}), configFiles{projectFile: validConfig}, Settings{})
	wantFinding(t, noFile, Finding{
		Engine: "claude", Piece: ".claude/agents/alpha.md", Class: "missing", Result: "fail",
		Text: "✗ .claude/agents/alpha.md: lock row for alpha but no file",
		Next: "next: gabo agents build",
	})

	noRow := run(t, lockOnly(t, with(project(), map[string]string{".claude/agents/alpha.md": alphaBody, ".claude/agents/beta.md": betaBody}),
		lockRow(".claude/agents/alpha.md", "alpha", alphaBody)), configFiles{projectFile: validConfig}, Settings{})
	wantFinding(t, noRow, Finding{
		Engine: "claude", Piece: ".claude/agents/beta.md", Class: "no-row", Result: "fail",
		Text: "✗ .claude/agents/beta.md: no lock row for agent beta (claude)",
		Next: "next: gabo agents build",
	})
}

// S20: check judges the agents, links and settings only with a valid project
// config; the report says so, so gabo status never reads an unjudged cell as ok.
func TestReportJudgedFollowsProjectConfig(t *testing.T) {
	t.Parallel()
	if rep := run(t, project(), configFiles{}, Settings{}); rep.Judged {
		t.Fatalf("no project config, yet the report says judged:\n%s", joined(rep))
	}
	if rep := run(t, project(), configFiles{projectFile: validConfig}, Settings{}); !rep.Judged {
		t.Fatalf("valid project config, yet the report says not judged:\n%s", joined(rep))
	}
}

// S20: a locked agent with no file is one finding, the lock guard's, so
// gabo status counts one missing file and prints one next step.
func TestLockedMissingAgentIsOneFinding(t *testing.T) {
	t.Parallel()
	r := run(t, lockedProject(t, map[string]string{".claude/agents/beta.md": ""}), configFiles{projectFile: validConfig}, Settings{})
	n := 0
	for _, f := range r.Findings {
		if f.Engine == "claude" && strings.Contains(f.Text, "beta") {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("want one claude finding for beta, got %d:\n%s", n, joined(r))
	}
	wantFinding(t, r, Finding{
		Engine: "claude", Piece: ".claude/agents/beta.md", Class: "missing", Result: "fail",
		Text: "✗ .claude/agents/beta.md: lock row for beta but no file",
		Next: "next: gabo agents build",
	})
}

// S20: an agent file with no gabo-version line is unstamped, not stale: stale
// counts only files built with another version (intent 0047 S20).
func TestNoVersionLineIsUnstampedNotStale(t *testing.T) {
	t.Parallel()
	proj := with(project(), map[string]string{".claude/agents/beta.md": "---\nname: beta\nmodel: inherit\n---\nbody\n"})
	r := run(t, proj, configFiles{projectFile: validConfig}, Settings{})
	wantFinding(t, r, Finding{
		Engine: "claude", Piece: ".claude/agents/beta.md", Class: "unstamped", Result: "fail",
		Text: "✗ agent beta (claude): no gabo-version line",
		Next: NextRebuild,
	})
	for _, f := range r.Findings {
		if f.Class == "stale" {
			t.Fatalf("a file with no version line is counted stale: %+v", f)
		}
	}
}

// S20: without a valid catalog stamp the versions are not compared, and the
// finding says so with its own class, so gabo status reads stale as not judged.
func TestNoStampIsNotComparedClass(t *testing.T) {
	t.Parallel()
	proj := with(project(), nil)
	delete(proj, ".gabo/VERSION")
	r := run(t, proj, configFiles{projectFile: validConfig}, Settings{})
	n := 0
	for _, f := range r.Findings {
		if f.Class == "not-compared" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("want one not-compared finding, got %d:\n%s", n, joined(r))
	}
}

// S16: a project with no agents.lock gets no "built before agents.lock"
// failure, whatever stamp its agent files carry.
func TestLockGuardNoLockNoPreLockFailure(t *testing.T) {
	t.Parallel()
	proj := with(project(), map[string]string{".claude/agents/alpha.md": "---\nname: alpha\nmodel: inherit\ngabo-version: 1.0.0\n---\nbody\n"})
	r := run(t, proj, configFiles{projectFile: validConfig}, Settings{})
	if strings.Contains(joined(r), "built before agents.lock") {
		t.Fatalf("a project with no lock reports a pre-lock failure:\n%s", joined(r))
	}
}

// S20: every finding is one line the report prints, so gabo status reads the
// same findings that gabo check prints.
func TestReportFindingsMirrorLines(t *testing.T) {
	t.Parallel()
	r := run(t, lockedProject(t, map[string]string{".claude/agents/alpha.md": "---\nname: alpha\nmodel: inherit\n---\nedited\n"}), configFiles{projectFile: validConfig}, Settings{})
	if len(r.Findings) == 0 {
		t.Fatalf("no findings for a failing project:\n%s", joined(r))
	}
	for _, f := range r.Findings {
		if !strings.Contains(joined(r), f.Text) {
			t.Fatalf("finding %q is not a printed line:\n%s", f.Text, joined(r))
		}
	}
}

// S16: a hand-edited model is a finding of its engine and file.
func TestCheckModelDriftFindingNamesEngineAndPiece(t *testing.T) {
	t.Parallel()
	edited := claudeBuilt(t, "1.2.3")
	editFile(t, edited, ".claude/agents/gabo-pm.md", "model: inherit", "model: opus")
	rep := runModels(t, edited, goodUser(), validConfig, "")
	wantFinding(t, rep, Finding{
		Engine: "claude", Piece: ".claude/agents/gabo-pm.md", Class: "model", Result: "fail",
		Text: "✗ .claude/agents/gabo-pm.md model differs from gabo.yaml; next: gabo agents build",
		Next: "next: gabo agents build",
	})
}

// D16: a failure records result "fail"; a warning records result "warn".
func TestReportFindingResultFailOrWarn(t *testing.T) {
	t.Parallel()
	var r Report
	r.fail("✗ thing broke", "next: fix it")
	r.warn("thing is odd")
	if len(r.Findings) != 2 {
		t.Fatalf("want 2 findings, got %+v", r.Findings)
	}
	if got := r.Findings[0]; got.Result != "fail" || got.Text != "✗ thing broke" || got.Next != "next: fix it" {
		t.Fatalf("failure finding = %+v", got)
	}
	if got := r.Findings[1]; got.Result != "warn" || got.Text != "! thing is odd" {
		t.Fatalf("warning finding = %+v", got)
	}
}

// S20: every class check emits is listed in Classes, so gabo status can count
// it. The test reads the package sources, so a new literal class fails here
// until it is listed and counted in gabo status.
func TestEveryEmittedClassIsListed(t *testing.T) {
	t.Parallel()
	listed := map[string]bool{}
	for _, c := range Classes {
		if listed[c] {
			t.Fatalf("class %q listed twice", c)
		}
		listed[c] = true
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`Class:\s*"([^"]*)"`)
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			if !listed[m[1]] {
				t.Fatalf("%s emits class %q, which is not in Classes", name, m[1])
			}
		}
	}
}
