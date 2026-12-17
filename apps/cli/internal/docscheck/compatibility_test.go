package docscheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Intent 0038 S7 and S10 (plan T12): docs/compatibility.md names the release
// current on dev, --pre-command, the five deterministic locks, the Pi and
// OpenCode parity merged in the intent, the covered tools per engine and a
// roadmap link that resolves. docs/harness-parity-roadmap.md carries the status.

// fullRow returns the cells of the Full matrix row of an engine, trimmed.
// cells[1] is the engine, cells[9] the post-write hook and cells[10] the pre-write hook.
func fullRow(t *testing.T, body, engine string) []string {
	t.Helper()
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "| "+engine+" | full |") {
			cells := strings.Split(line, "|")
			for i := range cells {
				cells[i] = strings.TrimSpace(cells[i])
			}
			return cells
		}
	}
	t.Fatalf("docs/compatibility.md: no Full matrix row for %s", engine)
	return nil
}

func TestCompatibilityStatusNamesTheReleaseOnDev(t *testing.T) {
	t.Parallel()
	body := read(t, "docs/compatibility.md")
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "Status for gabo ") {
			if !strings.HasPrefix(line, "Status for gabo 0.16.0 (tag `apps/cli/v0.16.0`)") {
				t.Errorf("docs/compatibility.md status line = %q, want the release current on dev, 0.16.0", line)
			}
			return
		}
	}
	t.Error("docs/compatibility.md has no status line")
}

func TestCompatibilityNamesPreCommandAndTheFiveLocks(t *testing.T) {
	t.Parallel()
	body := read(t, "docs/compatibility.md")
	for _, s := range []string{"`--pre-command`", "`shell_guard`", "`release_gate`", "`human_only_paths`", "`credentials`", "`test_files`"} {
		if !strings.Contains(body, s) {
			t.Errorf("docs/compatibility.md: missing %s", s)
		}
	}
}

func TestCompatibilityLinksTheRoadmapAndTheLinkResolves(t *testing.T) {
	t.Parallel()
	body := read(t, "docs/compatibility.md")
	if !strings.Contains(body, "](harness-parity-roadmap.md)") {
		t.Fatal("docs/compatibility.md: no link to harness-parity-roadmap.md")
	}
	if _, err := os.Stat(filepath.Join(repoRoot, "docs", "harness-parity-roadmap.md")); err != nil {
		t.Errorf("the roadmap link does not resolve: %v", err)
	}
}

func TestCompatibilityFullRowsMatchTheCode(t *testing.T) {
	t.Parallel()
	body := read(t, "docs/compatibility.md")
	// Pi: tool_result post-write (S1) and tool_call pre-write and pre-command (S5).
	pi := fullRow(t, body, "Pi")
	if !strings.HasPrefix(pi[9], "yes") {
		t.Errorf("Pi post-write hook cell = %q, want yes (S1: tool_result runs gabo check)", pi[9])
	}
	if !strings.HasPrefix(pi[10], "yes") {
		t.Errorf("Pi pre-write hook cell = %q, want yes", pi[10])
	}
	// OpenCode: execute.after post-write (S2).
	oc := fullRow(t, body, "OpenCode")
	if !strings.HasPrefix(oc[9], "yes") {
		t.Errorf("OpenCode post-write hook cell = %q, want yes (S2: execute.after runs gabo check)", oc[9])
	}
	if !strings.HasPrefix(oc[10], "yes") {
		t.Errorf("OpenCode pre-write hook cell = %q, want yes", oc[10])
	}
}

func TestCompatibilityStatesWhatWorksNowAndWhatIsPending(t *testing.T) {
	t.Parallel()
	body := read(t, "docs/compatibility.md")
	for _, h := range []string{"## Harness parity status", "### Works now", "### Pending"} {
		if !strings.Contains(body, "\n"+h+"\n") {
			t.Errorf("docs/compatibility.md: no %q heading", h)
		}
	}
}

func TestCompatibilityCoversToolsPerEngineWithoutClaimingIsolation(t *testing.T) {
	t.Parallel()
	body := read(t, "docs/compatibility.md")
	for _, s := range []string{
		"a process the agent starts can still read files the hooks do not see",
		"not process isolation",
		"coder sessions",
		"`.env.example`",
		"shell indirection",
		"Codex 0.174.0",
		"until you review them",
		"`tool_result`",
		"`execute.after`",
	} {
		if !strings.Contains(body, s) {
			t.Errorf("docs/compatibility.md: missing %q", s)
		}
	}
}

func TestHarnessParityRoadmapStatesReleaseAndStatusOfEachItem(t *testing.T) {
	t.Parallel()
	body := read(t, "docs/harness-parity-roadmap.md")
	if !strings.Contains(body, "`0.16.0`") {
		t.Error("docs/harness-parity-roadmap.md: version line does not name the release 0.16.0")
	}
	if strings.Contains(body, "Not implemented in") {
		t.Error("docs/harness-parity-roadmap.md: the post-write row still says not implemented")
	}
	if n := strings.Count(body, "**Status:**"); n != 8 {
		t.Errorf("docs/harness-parity-roadmap.md: %d Status lines, want 8 (Track 1 items 1 to 4 and Track 2 items 1 to 4)", n)
	}
}

// Intent 0038 S13 (plan T19): the OpenCode cells name the npm package
// @gabo-ai/opencode at the installed version, gabo init writes its plugins
// entry, the file copy stays only as a fallback, and the package path is pending
// until the owner publishes it.
func TestCompatibilityOpenCodeNamesThePackage(t *testing.T) {
	t.Parallel()
	body := read(t, "docs/compatibility.md")
	for _, s := range []string{"@gabo-ai/opencode@0.16.0", "`plugins`", "`gabo init`", "`gabo-stage-gate.js`", "fallback", "never both", "owner step"} {
		if !strings.Contains(body, s) {
			t.Errorf("docs/compatibility.md: missing %q", s)
		}
	}
	for _, s := range []string{"OpenCode needs no plugin install", "no plugin to install"} {
		if strings.Contains(body, s) {
			t.Errorf("docs/compatibility.md still says %q", s)
		}
	}
}

func TestHarnessParityRoadmapNamesTheOpenCodePackage(t *testing.T) {
	t.Parallel()
	body := read(t, "docs/harness-parity-roadmap.md")
	if !strings.Contains(body, "@gabo-ai/opencode@0.16.0") {
		t.Error("docs/harness-parity-roadmap.md: the OpenCode plugin cell does not name @gabo-ai/opencode@0.16.0")
	}
	if !strings.Contains(body, "owner step") {
		t.Error("docs/harness-parity-roadmap.md: the package path is not marked as an owner step")
	}
}

func TestREADMENamesTheOpenCodePackage(t *testing.T) {
	t.Parallel()
	body := read(t, "README.md")
	if strings.Contains(body, "stage-gate plugin copied into the project by its runtime skill") {
		t.Error("README.md: the OpenCode row still says the plugin is copied by its runtime skill")
	}
	if !strings.Contains(body, "@gabo-ai/opencode@0.16.0") {
		t.Error("README.md: the OpenCode row does not name @gabo-ai/opencode@0.16.0")
	}
}
