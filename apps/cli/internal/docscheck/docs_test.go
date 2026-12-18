package docscheck

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// repoRoot is the repository checkout, four levels above this package.
const repoRoot = "../../../../"

func read(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot, rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(b)
}

// releaseVersions lists the versions of docs/releases, newest first.
func releaseVersions(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(repoRoot, "docs/releases"))
	if err != nil {
		t.Fatalf("read docs/releases: %v", err)
	}
	var versions []string
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, "v") && strings.HasSuffix(name, ".md") {
			versions = append(versions, strings.TrimSuffix(name, ".md"))
		}
	}
	slices.SortFunc(versions, func(a, b string) int {
		pa, pb := versionParts(a), versionParts(b)
		for i := range pa {
			if pa[i] != pb[i] {
				return pb[i] - pa[i]
			}
		}
		return 0
	})
	return versions
}

func versionParts(v string) [3]int {
	var out [3]int
	for i, s := range strings.Split(strings.TrimPrefix(v, "v"), ".") {
		out[i], _ = strconv.Atoi(s)
	}
	return out
}

// section returns the text of a level-2 section from its heading to the next level-2 heading.
func section(body, heading string) (string, bool) {
	start := strings.Index(body, "\n"+heading+"\n")
	if start < 0 {
		return "", false
	}
	rest := body[start+1:]
	end := strings.Index(rest[len(heading):], "\n## ")
	if end < 0 {
		return rest, true
	}
	return rest[:len(heading)+end], true
}

var changelogHeading = regexp.MustCompile(`(?m)^## v(\d+\.\d+\.\d+) - \d{4}-\d{2}-\d{2}$`)

func TestChangelogHasOneSectionPerReleaseNewestFirst(t *testing.T) {
	want := releaseVersions(t)
	body := read(t, "CHANGELOG.md")
	heads := changelogHeading.FindAllStringSubmatchIndex(body, -1)
	var got []string
	for _, h := range heads {
		got = append(got, "v"+body[h[2]:h[3]])
	}
	if !slices.Equal(got, want) {
		t.Fatalf("CHANGELOG.md versions = %v, want the docs/releases files newest first = %v", got, want)
	}
	for i, h := range heads {
		end := len(body)
		if i+1 < len(heads) {
			end = heads[i+1][0]
		}
		if link := "(docs/releases/" + got[i] + ".md)"; !strings.Contains(body[h[0]:end], link) {
			t.Errorf("CHANGELOG.md section %s has no link to its notes %s", got[i], link)
		}
	}
}

func TestContributingStatesIntentSpecPlanPRFlowAndDevRule(t *testing.T) {
	body := read(t, "CONTRIBUTING.md")
	for _, h := range []string{"## Intent", "## Spec", "## Plan", "## Pull request flow", "## Branches"} {
		if _, ok := section(body, h); !ok {
			t.Errorf("CONTRIBUTING.md has no %q heading", h)
		}
	}
	if s, ok := section(body, "## Branches"); ok && !(strings.Contains(s, "`dev`") && strings.Contains(s, "`main`")) {
		t.Errorf("CONTRIBUTING.md ## Branches must state the dev branch rule and name main")
	}
}

func TestSecurityHasReportingAndSupportedVersions(t *testing.T) {
	body := read(t, "SECURITY.md")
	for _, h := range []string{"## Reporting a vulnerability", "## Supported versions"} {
		if _, ok := section(body, h); !ok {
			t.Errorf("SECURITY.md has no %q heading", h)
		}
	}
}

func rowFor(body, id string) string {
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "| ["+id+"](") {
			return line
		}
	}
	return ""
}

var (
	issueCell = regexp.MustCompile(`^\[#\d+\]\(https://github\.com/testeos-z/gabo-ai/issues/\d+\)$`)
)

func TestIntentsIndexHasRowsForPinnedIntents(t *testing.T) {
	body := read(t, "docs/product/intents/README.md")
	for _, id := range []string{"0033", "0034", "0035", "0037", "0038"} {
		row := rowFor(body, id)
		if row == "" {
			t.Errorf("intents index has no row for %s", id)
			continue
		}
		// leading and trailing empty cells come from the outer pipes: intent, title, issue, spec, release
		cells := strings.Split(row, "|")
		if len(cells) != 7 {
			t.Errorf("row %s has %d cells, want the 5 columns of the index", id, len(cells)-2)
			continue
		}
		title, issue, spec, release := strings.TrimSpace(cells[2]), strings.TrimSpace(cells[3]), strings.TrimSpace(cells[4]), strings.TrimSpace(cells[5])
		if title == "" {
			t.Errorf("row %s has no title", id)
		}
		if !issueCell.MatchString(issue) {
			t.Errorf("row %s issue cell %q is not an issue link", id, issue)
		}
		specRe := regexp.MustCompile(`\[spec\]\(` + id + `-[^)]+/spec\.md\).*accepted`)
		if !specRe.MatchString(spec) {
			t.Errorf("row %s spec cell %q has no spec link with its acceptance", id, spec)
		}
		// Rows 0033 to 0037 shipped in release 0.8.0; intent 0038 ships in 0.10.0 (T13, S12);
		// intent 0040 ships in 0.14.0 (T35, S25).
		want := "0.8.0"
		if id == "0038" {
			want = "0.10.0"
		}
		if id == "0040" {
			want = "0.14.0"
		}
		if release != want {
			t.Errorf("row %s release cell = %q, want %s", id, release, want)
		}
	}
}
