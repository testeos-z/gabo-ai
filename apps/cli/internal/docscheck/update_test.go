package docscheck

import (
	"strings"
	"testing"
)

// Owner request on #1440: gabo update is listed with the commands, documented
// for engines' upgrade path, and announced under an Unreleased CHANGELOG section.
func TestUpdateCommandIsDocumented(t *testing.T) {
	t.Parallel()
	commands, ok := section(read(t, "README.md"), "## Commands")
	if !ok {
		t.Fatalf("README.md has no ## Commands section")
	}
	if !strings.Contains(commands, "| `gabo update` |") {
		t.Errorf("README.md ## Commands has no row for `gabo update`")
	}
	if !strings.Contains(read(t, "docs/compatibility.md"), "`gabo update`") {
		t.Errorf("docs/compatibility.md does not mention `gabo update`")
	}
	// Since release 0.22.2 the line lives in that release's section.
	_, rest, ok := strings.Cut(read(t, "CHANGELOG.md"), "## v0.22.2 ")
	if !ok {
		t.Fatalf("CHANGELOG.md has no ## v0.22.2 section")
	}
	if sec, _, _ := strings.Cut(rest, "\n## "); !strings.Contains(sec, "`gabo update`") {
		t.Errorf("CHANGELOG.md ## v0.22.2 does not name `gabo update`")
	}
}
