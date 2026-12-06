package docscheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The README and the setup prompt page are the first entries of a newcomer (intent 0037 S1, S15):
// one pitch, both install ways with the version pin, a quickstart, the demo and the links.

const (
	goInstallLine = "go install github.com/testeos-z/gabo-ai/apps/cli/cmd/gabo@"
	curlInstall   = "curl -fsSL https://raw.githubusercontent.com/testeos-z/gabo-ai/main/install.sh | sh"
	demoCast      = "docs/assets/gabo-wave.cast"
)

var (
	pitchLine        = regexp.MustCompile(`(?m)^\*\*[^\n*]{40,}\*\*$`)
	tagForm          = regexp.MustCompile(`apps/cli/v\d+\.\d+\.\d+|apps/cli/vX\.Y\.Z`)
	staleLimitations = regexp.MustCompile(`(?i)no curl installer|without signed releases|no signed release`)
)

// requireSection fails when a level-2 heading is missing and returns its text.
func requireSection(t *testing.T, body, file, heading string) string {
	t.Helper()
	s, ok := section(body, heading)
	if !ok {
		t.Fatalf("%s has no %q heading", file, heading)
	}
	return s
}

// requireAll fails for each expected fragment missing from text.
func requireAll(t *testing.T, text, where string, fragments ...string) {
	t.Helper()
	for _, f := range fragments {
		if !strings.Contains(text, f) {
			t.Errorf("%s has no %q", where, f)
		}
	}
}

func TestReadmeHasPitchInstallQuickstartDemoAndLinks(t *testing.T) {
	body := read(t, "README.md")
	intro, _, ok := strings.Cut(body, "\n## ")
	if !ok {
		t.Fatalf("README.md has no level-2 section")
	}
	if !pitchLine.MatchString(intro) {
		t.Errorf("README.md has no one-paragraph pitch before its first section")
	}
	for _, h := range []string{"## Install", "## Quickstart", "## Demo", "## Compatibility", "## Documentation", "## Known limitations"} {
		requireSection(t, body, "README.md", h)
	}
	install := requireSection(t, body, "README.md", "## Install")
	requireAll(t, install, "README.md ## Install", goInstallLine, curlInstall, "--version")
	if !tagForm.MatchString(install) {
		t.Errorf("README.md ## Install names no tag form apps/cli/vX.Y.Z")
	}
	requireAll(t, requireSection(t, body, "README.md", "## Quickstart"), "README.md ## Quickstart", "gabo init", "gabo check")
	demo := requireSection(t, body, "README.md", "## Demo")
	requireAll(t, demo, "README.md ## Demo", demoCast)
	if _, err := os.Stat(filepath.Join(repoRoot, demoCast)); err != nil {
		t.Errorf("demo cast %s missing: %v", demoCast, err)
	}
	requireAll(t, body, "README.md",
		"](docs/feature-matrix.md)", "](CHANGELOG.md)", "](docs/setup-prompt.md)", "](docs/product/PRD.md)", "](docs/product/TRD.md)")
	if s := requireSection(t, body, "README.md", "## Known limitations"); staleLimitations.MatchString(s) {
		t.Errorf("README.md ## Known limitations still says there is no curl installer or no signed release")
	}
}

func TestSetupPromptPageDocumentsBothInstallWays(t *testing.T) {
	body := read(t, "docs/setup-prompt.md")
	install := requireSection(t, body, "docs/setup-prompt.md", "## Install the CLI")
	requireAll(t, install, "docs/setup-prompt.md ## Install the CLI", goInstallLine, curlInstall, "--version")
	if !tagForm.MatchString(install) {
		t.Errorf("docs/setup-prompt.md ## Install the CLI names no tag form apps/cli/vX.Y.Z")
	}
}
