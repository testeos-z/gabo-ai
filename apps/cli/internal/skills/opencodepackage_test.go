package skills

import (
	"os"
	"path/filepath"
	"testing"
)

// The npm package @gabo-ai/opencode ships the stage-gate plugin as one source
// with the catalog copy, and carries the release version (intent 0038 S13, S12;
// issue #1113).
const opencodePackageDir = "packages/opencode"

func TestOpenCodePackagePluginIsTheCatalogCopy(t *testing.T) {
	t.Parallel()
	got, err := os.ReadFile(filepath.Join(repoRoot, opencodePackageDir, "gabo-stage-gate.js"))
	if err != nil {
		t.Fatalf("read %s/gabo-stage-gate.js: %v", opencodePackageDir, err)
	}
	if string(got) != string(stageGateSource(t)) {
		t.Fatalf("%s/gabo-stage-gate.js differs from the catalog copy %s; copy the catalog file byte for byte", opencodePackageDir, stageGatePlugin)
	}
}

func TestOpenCodePackageManifest(t *testing.T) {
	t.Parallel()
	pkg := readJSON(t, opencodePackageDir+"/package.json")
	if pkg["name"] != "@gabo-ai/opencode" {
		t.Errorf("%s name %v, want @gabo-ai/opencode", opencodePackageDir, pkg["name"])
	}
	if pkg["version"] != releaseVersion {
		t.Errorf("%s version %v, want the release version %s", opencodePackageDir, pkg["version"], releaseVersion)
	}
}
