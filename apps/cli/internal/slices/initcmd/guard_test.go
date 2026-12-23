package initcmd

import (
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
)

// guardNow is the stage-gate copy the catalog of this binary holds.
const guardNow = "// current stage gate\n"

// guardCatalog is the catalog plus the stage-gate copy of this binary.
func guardCatalog() []File {
	return append(slices.Clone(catalog), File{Path: "gabo-runtime-opencode/plugins/gabo-stage-gate.js", Data: []byte(guardNow)})
}

// guardStep runs the engine step of set over store s with the guard catalog.
func guardStep(s Store, set ...string) engineconfig.Report {
	return NewUseCase(s, guardCatalog(), Settings{ProjectDir: root, Version: "0.2.6"}).engineStep(set, nil, "manual", "0.2.6")
}

// Intent 0047 S23 d, D24: an untouched copy is removed in a release build, and
// the plugins entry is written in the same run.
func TestEngineStepRemovesUntouchedGuardCopy(t *testing.T) {
	t.Parallel()
	s := newStore(map[string]string{stageGate: guardNow, opencodeRootCfg: "{}\n"})
	r := guardStep(s, "opencode")
	if !slices.Contains(s.Removed, stageGate) {
		t.Fatalf("removed = %v, want %s", s.Removed, stageGate)
	}
	if _, ok := s.Files[stageGate]; ok {
		t.Fatal("the untouched copy is still in the project")
	}
	if got := s.Files[opencodeRootCfg]; !strings.Contains(got, "@gabo-ai/opencode@0.2.6") {
		t.Errorf("config = %q, want the plugins entry", got)
	}
	if lines := sectionOf(t, r, "opencode").Lines; !slices.ContainsFunc(lines, func(l string) bool { return strings.HasPrefix(l, "removed "+engineconfig.OpencodeStageGate) }) {
		t.Errorf("lines = %q, want the removal line", lines)
	}
}

// failRemoval refuses to remove the stage-gate copy.
type failRemoval struct{ *memStore }

func (f failRemoval) RemoveAll(dir string) error {
	if dir == stageGate {
		return errors.New("disk full")
	}
	return f.memStore.RemoveAll(dir)
}

// D24: a removal that fails writes no entry of the engine, so the copy and the
// entry never both load: the run reports the copy and changes no config.
func TestEngineStepKeepsEntryWhenRemovalFails(t *testing.T) {
	t.Parallel()
	mem := newStore(map[string]string{stageGate: guardNow, opencodeRootCfg: "{}\n"})
	r := guardStep(failRemoval{mem}, "opencode")
	if got := mem.Files[opencodeRootCfg]; got != "{}\n" {
		t.Errorf("config = %q, want it unchanged after the failed removal", got)
	}
	lines := sectionOf(t, r, "opencode").Lines
	if f := failures(lines); len(f) == 0 || !strings.Contains(f[0], engineconfig.OpencodeStageGate) {
		t.Errorf("failures = %q, want one naming %s", f, engineconfig.OpencodeStageGate)
	}
	// Nothing of the engine is written, so the report claims no write either.
	if w := slices.DeleteFunc(slices.Clone(lines), func(l string) bool { return !strings.HasPrefix(l, "wrote ") && !strings.HasPrefix(l, "added ") }); len(w) != 0 {
		t.Errorf("lines = %q, want no write line after the failed removal", w)
	}
}

// noReadLink fails the test if the link at the stage-gate path is read.
type noReadLink struct {
	*memStore
	t *testing.T
}

func (n noReadLink) ReadFile(name string) ([]byte, error) {
	if name == stageGate {
		n.t.Errorf("the link %s was read", name)
	}
	return n.memStore.ReadFile(name)
}

// A copy that is a link is never read (it may lead out of the project): it is
// kept as an unproven copy and blocks the entry.
func TestEngineStepDoesNotReadLinkGuardCopy(t *testing.T) {
	t.Parallel()
	mem := newStore(map[string]string{stageGate: guardNow, opencodeRootCfg: "{}\n"})
	mem.Modes = map[string]fs.FileMode{stageGate: fs.ModeSymlink}
	guardStep(noReadLink{mem, t}, "opencode")
	if slices.Contains(mem.Removed, stageGate) {
		t.Errorf("the link was removed")
	}
	if got := mem.Files[opencodeRootCfg]; strings.Contains(got, "@gabo-ai/opencode") {
		t.Errorf("config = %q, want no plugins entry while the link stands", got)
	}
}

// A development build refreshes an untouched former copy to the current render
// on disk (the rule's write reaches the project).
func TestEngineStepRefreshesCopyInDevelopmentBuild(t *testing.T) {
	t.Parallel()
	former, err := os.ReadFile("../../engineconfig/testdata/opencode-guard/bdb747db13841ee2e0b94e80d0cf8cb0577f3314093c55da38fe867d5cfc08a2.js")
	if err != nil {
		t.Fatal(err)
	}
	s := newStore(map[string]string{stageGate: string(former)})
	NewUseCase(s, guardCatalog(), Settings{ProjectDir: root, Version: "dev"}).engineStep([]string{"opencode"}, nil, "manual", "dev")
	if got := s.Files[stageGate]; got != guardNow {
		t.Fatalf("copy after a development build = %q, want the current render", got)
	}
	if slices.Contains(s.Removed, stageGate) {
		t.Errorf("the refreshed copy was removed")
	}
}
