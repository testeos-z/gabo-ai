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
	changelog := read(t, "CHANGELOG.md")
	unreleased, ok := section(changelog, "## Unreleased")
	if !ok {
		t.Fatalf("CHANGELOG.md has no ## Unreleased section")
	}
	if !strings.Contains(unreleased, "`gabo update`") {
		t.Errorf("CHANGELOG.md ## Unreleased does not name `gabo update`")
	}
	if strings.Index(changelog, "## Unreleased") > strings.Index(changelog, "## v") {
		t.Errorf("CHANGELOG.md ## Unreleased is not the first release section")
	}
}
