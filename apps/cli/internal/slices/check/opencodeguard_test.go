package check

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
)

// Intent 0047 S23 d, D24: a stage-gate copy and a gabo plugins entry in one
// project both load the gate, which check reports once with its next step.
func TestOpencodeGuardLineFailsWhenCopyAndEntryBothLoad(t *testing.T) {
	t.Parallel()
	project := fstest.MapFS{
		engineconfig.OpencodeStageGate: {Data: []byte("// copy\n")},
		"opencode.json":                {Data: []byte(`{"plugins": ["@gabo-ai/opencode@0.2.6"]}`)},
	}
	got := opencodeGuardLine(project)
	if !strings.HasPrefix(got, engineconfig.FailurePrefix+" "+engineconfig.OpencodeStageGate+" and the plugins entry of opencode.json") {
		t.Fatalf("line = %q, want the double-load failure naming both", got)
	}
	if !strings.Contains(got, "run gabo init") {
		t.Errorf("line = %q, want the next step", got)
	}
}

// A copy alone, or an entry alone, loads the gate once: no failure.
func TestOpencodeGuardLineIsSilentWithOneGuard(t *testing.T) {
	t.Parallel()
	copyOnly := fstest.MapFS{engineconfig.OpencodeStageGate: {Data: []byte("// copy\n")}, "opencode.json": {Data: []byte("{}\n")}}
	entryOnly := fstest.MapFS{"opencode.json": {Data: []byte(`{"plugins": ["@gabo-ai/opencode@0.2.6"]}`)}}
	for name, project := range map[string]fstest.MapFS{"copy only": copyOnly, "entry only": entryOnly} {
		if got := opencodeGuardLine(project); got != "" {
			t.Errorf("%s: line = %q, want none", name, got)
		}
	}
}
