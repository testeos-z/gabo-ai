package docscheck

import (
	"strings"
	"testing"
)

// Intent 0037 S19 (plan T16): docs/releases/v0.8.0.md has a section for each
// of intents 0033 to 0037 and a "How to install" section with both ways.
func TestReleaseNotesCoverIntents0033To0037AndHowToInstall(t *testing.T) {
	t.Parallel()
	const note = "docs/releases/v0.8.0.md"
	body := read(t, note)
	for _, id := range []string{"0033", "0034", "0035", "0036", "0037"} {
		found := false
		for _, line := range strings.Split(body, "\n") {
			if strings.HasPrefix(line, "### ") && strings.HasSuffix(line, "(intent "+id+")") {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s has no ### section ending in (intent %s)", note, id)
		}
	}
	how, ok := section(body, "## How to install")
	if !ok {
		t.Fatalf("%s has no %q section", note, "## How to install")
	}
	for _, want := range []string{
		"go install github.com/testeos-z/gabo-ai/apps/cli/cmd/gabo@v0.8.0",
		"curl -fsSL https://raw.githubusercontent.com/testeos-z/gabo-ai/main/install.sh | sh",
	} {
		if !strings.Contains(how, want) {
			t.Errorf("%s ## How to install is missing %q", note, want)
		}
	}
}

// Intent 0038 S13 (plan T20): the 0.10.0 notes and the CHANGELOG name the
// @gabo-ai/opencode package at 0.10.0, the gabo init plugins entry and the
// file-copy fallback.
func TestReleaseNotes0100CoverTheOpenCodePackage(t *testing.T) {
	t.Parallel()
	const note = "docs/releases/v0.10.0.md"
	body := read(t, note)
	for _, want := range []string{"@gabo-ai/opencode@0.10.0", "`plugins`", "`gabo init`", "fallback", "intent 0038 S13"} {
		if !strings.Contains(body, want) {
			t.Errorf("%s: missing %q", note, want)
		}
	}
	changelog := read(t, "CHANGELOG.md")
	_, rest, ok := strings.Cut(changelog, "## v0.10.0 ")
	if !ok {
		t.Fatal("CHANGELOG.md has no ## v0.10.0 section")
	}
	sec, _, _ := strings.Cut(rest, "\n## ")
	for _, want := range []string{"@gabo-ai/opencode@0.10.0", "`gabo init`", "fallback"} {
		if !strings.Contains(sec, want) {
			t.Errorf("CHANGELOG.md ## v0.10.0: missing %q", want)
		}
	}
}

// Intent 0040 S25 (plan T35): the 0.14.0 notes and the CHANGELOG name the
// @gabo-ai/opencode package at 0.14.0, the gabo init plugins entry and the
// file-copy fallback, and say which tasks were left for the follow-up intent.
func TestReleaseNotes0140CoverTheOpenCodePackageAndTheDeferredTasks(t *testing.T) {
	t.Parallel()
	const note = "docs/releases/v0.14.0.md"
	body := read(t, note)
	for _, want := range []string{"@gabo-ai/opencode@0.14.0", "`plugins`", "`gabo init`", "fallback", "intent 0040", "intent 0041 (follow-up)", "T33", "#1266", "#1274"} {
		if !strings.Contains(body, want) {
			t.Errorf("%s: missing %q", note, want)
		}
	}
	changelog := read(t, "CHANGELOG.md")
	_, rest, ok := strings.Cut(changelog, "## v0.14.0 ")
	if !ok {
		t.Fatal("CHANGELOG.md has no ## v0.14.0 section")
	}
	sec, _, _ := strings.Cut(rest, "\n## ")
	for _, want := range []string{"@gabo-ai/opencode@0.14.0", "`gabo init`", "fallback", "0.11.0 to 0.13.0"} {
		if !strings.Contains(sec, want) {
			t.Errorf("CHANGELOG.md ## v0.14.0: missing %q", want)
		}
	}
}

// Release 0.16.0 (intent 0044 prerequisite, issue #1387): the notes and the
// CHANGELOG section name the @gabo-ai/opencode package at 0.16.0 with the
// gabo init plugins entry and the file-copy fallback, mark the engine proofs as
// not verified, and stay a draft for owner review.
func TestReleaseNotes0160NameThePackageAndStayADraft(t *testing.T) {
	t.Parallel()
	const note = "docs/releases/v0.16.0.md"
	body := read(t, note)
	for _, want := range []string{"@gabo-ai/opencode@0.16.0", "`plugins`", "`gabo init`", "fallback", "not verified", "intent 0044", "draft", "owner review", "0.15.0"} {
		if !strings.Contains(body, want) {
			t.Errorf("%s: missing %q", note, want)
		}
	}
	changelog := read(t, "CHANGELOG.md")
	_, rest, ok := strings.Cut(changelog, "## v0.16.0 ")
	if !ok {
		t.Fatal("CHANGELOG.md has no ## v0.16.0 section")
	}
	sec, _, _ := strings.Cut(rest, "\n## ")
	for _, want := range []string{"@gabo-ai/opencode@0.16.0", "`gabo init`", "fallback", "0.15.0 was skipped", "draft"} {
		if !strings.Contains(sec, want) {
			t.Errorf("CHANGELOG.md ## v0.16.0: missing %q", want)
		}
	}
}

// Release 0.18.0 (issue #1426): the notes and the CHANGELOG section say that
// releases 0.12.0 to 0.16.0 were not published, point users of 0.10.0 to the
// notes that exist, list intent 0045, and state the published facts: the tag,
// the signed GitHub release and the npm packages. No draft wording remains.
func TestReleaseNotes0180SayWhatChangedSince0160AndArePublished(t *testing.T) {
	t.Parallel()
	const note = "docs/releases/v0.18.0.md"
	body := read(t, note)
	for _, want := range []string{"0.12.0", "0.16.0", "not published", "0.10.0", "intent 0045", "apps/cli/v0.18.0", "checksums.txt.minisig", "@gabo-ai/opencode@0.18.0", "@gabo-ai/pi@0.18.0", "published", "not verified"} {
		if !strings.Contains(body, want) {
			t.Errorf("%s: missing %q", note, want)
		}
	}
	for _, banned := range []string{"draft", "Not approved", "not approved", "does not exist yet", "not on npm", "owner creates it", "Owner steps (not run"} {
		if strings.Contains(body, banned) {
			t.Errorf("%s: still says %q; the release is published", note, banned)
		}
	}
	for _, banned := range []string{"tracks it", "T7", "T8", "T9", "T10"} {
		if strings.Contains(body, banned) {
			t.Errorf("%s: claims an intent 0044 tracking task %q; state only that no engine run is recorded", note, banned)
		}
	}
	changelog := read(t, "CHANGELOG.md")
	_, rest, ok := strings.Cut(changelog, "## v0.18.0 ")
	if !ok {
		t.Fatal("CHANGELOG.md has no ## v0.18.0 section")
	}
	sec, _, _ := strings.Cut(rest, "\n## ")
	for _, want := range []string{"0.12.0 to 0.16.0", "not published", "intent 0045", "published", "docs/releases/v0.18.0.md"} {
		if !strings.Contains(sec, want) {
			t.Errorf("CHANGELOG.md ## v0.18.0: missing %q", want)
		}
	}
	for _, banned := range []string{"draft", "not yet approved", "not approved"} {
		if strings.Contains(sec, banned) {
			t.Errorf("CHANGELOG.md ## v0.18.0: still says %q; the release is published", banned)
		}
	}
}

// Release 0.20.0 (issue #1437): the notes and the CHANGELOG section name the three
// fixes merged since 0.18.0 with their PRs, state the two known limits, and stay a
// draft for management review.
func TestReleaseNotes0200NameTheFixesAndStayADraft(t *testing.T) {
	t.Parallel()
	const note = "docs/releases/v0.20.0.md"
	body := read(t, note)
	for _, want := range []string{"0.18.0", "#1431", "PR #1435", "#1432", "PR #1434", "#1433", "PR #1436", "gabo-profile-", "gabo worker list", "gabo check", "draft", "owner review", "management"} {
		if !strings.Contains(body, want) {
			t.Errorf("%s: missing %q", note, want)
		}
	}
	for _, banned := range []string{"AI Act", "low risk"} {
		if strings.Contains(body, banned) {
			t.Errorf("%s: makes a claim %q that management must not see", note, banned)
		}
	}
	changelog := read(t, "CHANGELOG.md")
	// An Unreleased section may sit above the 0.20.0 section (the next changes go there),
	// never below it.
	if i, v := strings.Index(changelog, "## Unreleased"), strings.Index(changelog, "## v0.20.0 "); i >= 0 && v >= 0 && i > v {
		t.Error("CHANGELOG.md ## Unreleased is below the 0.20.0 section")
	}
	_, rest, ok := strings.Cut(changelog, "## v0.20.0 ")
	if !ok {
		t.Fatal("CHANGELOG.md has no ## v0.20.0 section")
	}
	sec, _, _ := strings.Cut(rest, "\n## ")
	for _, want := range []string{"#1431", "#1432", "#1433", "Published 2026-12-18", "docs/releases/v0.20.0.md"} {
		if !strings.Contains(sec, want) {
			t.Errorf("CHANGELOG.md ## v0.20.0: missing %q", want)
		}
	}
}

// Release 0.22.2 (issue #1449): the notes and the CHANGELOG section name the merged
// PRs with their issues, say that gabo update is new in this release, and stay a
// draft for management review.
func TestReleaseNotes0222NameTheMergedPRsAndStayADraft(t *testing.T) {
	t.Parallel()
	const note = "docs/releases/v0.22.2.md"
	body := read(t, note)
	for _, want := range []string{"0.20.0", "#1440", "#1441", "#1443", "#1444", "#1445", "#1446", "#1442", "#1447", "#1448", "gabo update", "gabo reviewer model", "compatible", "OPENCODE_DB", "OPENCODE_API_KEY", "go install github.com/testeos-z/gabo-ai/apps/cli/cmd/gabo@v0.22.2", "draft", "owner review", "management"} {
		if !strings.Contains(body, want) {
			t.Errorf("%s: missing %q", note, want)
		}
	}
	for _, banned := range []string{"AI Act", "low risk"} {
		if strings.Contains(body, banned) {
			t.Errorf("%s: makes a claim %q that management must not see", note, banned)
		}
	}
	changelog := read(t, "CHANGELOG.md")
	_, rest, ok := strings.Cut(changelog, "## v0.22.2 ")
	if !ok {
		t.Fatal("CHANGELOG.md has no ## v0.22.2 section")
	}
	sec, _, _ := strings.Cut(rest, "\n## ")
	for _, want := range []string{"#1441", "#1444", "#1446", "#1448", "#1447", "Published 2026-12-19", "docs/releases/v0.22.2.md"} {
		if !strings.Contains(sec, want) {
			t.Errorf("CHANGELOG.md ## v0.22.2: missing %q", want)
		}
	}
}

// Release 0.30.0: the notes and the CHANGELOG section name both intents and the
// upgrade step, and state that the release is published.
func TestReleaseNotes0300NameBothIntentsAndArePublished(t *testing.T) {
	t.Parallel()
	const note = "docs/releases/v0.30.0.md"
	body := read(t, note)
	for _, want := range []string{"0.22.2", "intent 0046", "intent 0047", "gabo init --replace-prelock", ".gabo/agents.lock", "gabo status", "## Rollback", "#1516", "#1517", "#1534", "#1564", "Published 2026-12-24", "@gabo-ai/pi@0.30.0"} {
		if !strings.Contains(body, want) {
			t.Errorf("%s: missing %q", note, want)
		}
	}
	for _, banned := range []string{"AI Act", "low risk"} {
		if strings.Contains(body, banned) {
			t.Errorf("%s: makes a claim %q that management must not see", note, banned)
		}
	}
	_, rest, ok := strings.Cut(read(t, "CHANGELOG.md"), "## v0.30.0 ")
	if !ok {
		t.Fatal("CHANGELOG.md has no ## v0.30.0 section")
	}
	sec, _, _ := strings.Cut(rest, "\n## ")
	for _, want := range []string{"intent 0046", "intent 0047", "gabo init --replace-prelock", "Published 2026-12-24", "docs/releases/v0.30.0.md"} {
		if !strings.Contains(sec, want) {
			t.Errorf("CHANGELOG.md ## v0.30.0: missing %q", want)
		}
	}
}

// Release 0.32.0: the notes and the CHANGELOG section name the five tasks of
// intent 0047 that 0.30.0 left out, and state that the release is published.
func TestReleaseNotes0320NameTheFiveTasksAndArePublished(t *testing.T) {
	t.Parallel()
	const note = "docs/releases/v0.32.0.md"
	body := read(t, note)
	tasks := []string{"#1553", "#1554", "#1555", "#1556", "#1557"}
	for _, want := range append([]string{"0.30.0", "0.31.0 was skipped", "gabo init --dry-run", "projects.json", "gabo update --yes", "/hooks", "## Rollback", "Published 2026-12-24", "@gabo-ai/pi@0.32.0"}, tasks...) {
		if !strings.Contains(body, want) {
			t.Errorf("%s: missing %q", note, want)
		}
	}
	for _, banned := range []string{"AI Act", "low risk"} {
		if strings.Contains(body, banned) {
			t.Errorf("%s: makes a claim %q that management must not see", note, banned)
		}
	}
	_, rest, ok := strings.Cut(read(t, "CHANGELOG.md"), "## v0.32.0 ")
	if !ok {
		t.Fatal("CHANGELOG.md has no ## v0.32.0 section")
	}
	sec, _, _ := strings.Cut(rest, "\n## ")
	for _, want := range append([]string{"intent 0047", "Published 2026-12-24", "docs/releases/v0.32.0.md"}, tasks...) {
		if !strings.Contains(sec, want) {
			t.Errorf("CHANGELOG.md ## v0.32.0: missing %q", want)
		}
	}
}

// Release 0.32.2: the notes and the CHANGELOG section name both fixes and the
// limit that stays.
func TestReleaseNotes0322NameTheFixes(t *testing.T) {
	t.Parallel()
	const note = "docs/releases/v0.32.2.md"
	body := read(t, note)
	for _, want := range []string{"#1514", "#1586", "gabo update", "gabo init", "## Rollback", "2>/dev/null"} {
		if !strings.Contains(body, want) {
			t.Errorf("%s: missing %q", note, want)
		}
	}
	_, rest, ok := strings.Cut(read(t, "CHANGELOG.md"), "## v0.32.2 ")
	if !ok {
		t.Fatal("CHANGELOG.md has no ## v0.32.2 section")
	}
	sec, _, _ := strings.Cut(rest, "\n## ")
	for _, want := range []string{"#1514", "#1586", note} {
		if !strings.Contains(sec, want) {
			t.Errorf("CHANGELOG.md ## v0.32.2: missing %q", want)
		}
	}
}
