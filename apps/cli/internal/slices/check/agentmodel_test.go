package check

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// driftLine is the line of a built agent whose model differs from the team
// value (intent 0035 S9, T13).
func driftLine(id string) string {
	return "✗ agent " + id + " model differs from gabo.yaml; next: rebuild the agents"
}

// runModels runs gabo check on proj with the user, project and project-local
// layers; local, when set, is the gabo.local.yaml text.
func runModels(t *testing.T, proj fs.FS, user UserFS, team, local string) Report {
	t.Helper()
	files := configFiles{projectFile: team}
	if local != "" {
		files[localFile] = local
	}
	rep, err := NewUseCase(proj, files, user,
		Settings{Version: "1.2.3", Layers: threeLayers(), Getenv: env("HOME", home), ReviewerDir: reviewerDir}).Run()
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	return rep
}

func noDrift(t *testing.T, r Report) {
	t.Helper()
	for _, l := range r.Lines {
		if strings.Contains(l, "model differs") {
			t.Fatalf("unexpected drift line %q:\n%s", l, joined(r))
		}
	}
}

// Intent 0035 S9, T13: a Claude agent file built with model m1 fails once the
// team value is m2, passes when the team value is unchanged, and a change in
// gabo.local.yaml alone reports nothing.
func TestCheckReportsClaudeModelDrift(t *testing.T) {
	t.Parallel()
	built := claudeBuiltModels(t, "1.2.3", teamConfig(t, "models:\n  claude:\n    coder: m1\n"))
	same := validConfig + "models:\n  claude:\n    coder: m1\n"
	changed := validConfig + "models:\n  claude:\n    coder: m2\n"

	rep := runModels(t, built, goodUser(), changed, "")
	wantFailed(t, rep, driftLine("gabo-coder"), driftLine("gabo-worker-coder"))
	if n := strings.Count(joined(rep), "model differs"); n != 2 {
		t.Errorf("drift lines = %d, want 2 (gabo-coder and its worker)", n)
	}

	wantPassed(t, runModels(t, built, goodUser(), same, ""), PassedLine)
	rep = runModels(t, built, goodUser(), same, "models:\n  claude:\n    coder: m2\n")
	wantPassed(t, rep, PassedLine)
	noDrift(t, rep)
}

// An unset team value compares equal to an agent file with no model key; a
// file that still carries a model after the team value was removed differs.
func TestCheckUnsetTeamModelEqualsNoKey(t *testing.T) {
	t.Parallel()
	wantPassed(t, runModels(t, claudeBuilt(t, "1.2.3"), goodUser(), validConfig, ""), PassedLine)
	built := claudeBuiltModels(t, "1.2.3", teamConfig(t, "models:\n  claude:\n    coder: m1\n"))
	wantFailed(t, runModels(t, built, goodUser(), validConfig, ""), driftLine("gabo-coder"))
	// The team default reaches roles with no value of their own.
	def := validConfig + "models:\n  claude:\n    default: d\n"
	wantFailed(t, runModels(t, claudeBuilt(t, "1.2.3"), goodUser(), def, ""), driftLine("gabo-pm"))
}

// Codex reads its model from the TOML key of the native-key table.
func TestCheckReportsCodexModelDrift(t *testing.T) {
	t.Parallel()
	res, err := config.LoadFile(fstest.MapFS{"gabo.yaml": file(codexConfig + "models:\n  codex:\n    coder: m1\n")}, "gabo.yaml")
	if err != nil {
		t.Fatal(err)
	}
	built := codexBuiltModels(t, "1.2.3", &res)
	wantPassed(t, runModels(t, built, codexUser(), codexConfig+"models:\n  codex:\n    coder: m1\n", ""), PassedLine)
	rep := runModels(t, built, codexUser(), codexConfig+"models:\n  codex:\n    coder: m2\n", "")
	wantFailed(t, rep, driftLine("gabo-coder"))
}

// OpenCode compares provider/model#variant: the provider is joined from
// provider.opencode.<role> and the effort as the variant.
func TestCheckReportsOpencodeModelDrift(t *testing.T) {
	t.Parallel()
	base := readTestdata(t, "gabo.yaml")
	team := base + "models:\n  opencode:\n    coder: m\nprovider:\n  opencode:\n    coder: p1\neffort:\n  opencode:\n    coder: high\n"
	built := opencodeBuiltModels(t, "1.2.3", opencodeTeamConfig(t, "models:\n  opencode:\n    coder: m\nprovider:\n  opencode:\n    coder: p1\neffort:\n  opencode:\n    coder: high\n"))
	if !strings.Contains(string(built[".opencode/agents/gabo-coder.md"].Data), "model: p1/m#high") {
		t.Fatalf("fixture lacks model: p1/m#high")
	}
	wantPassed(t, runModels(t, built, goodUser(), team, ""), PassedLine)
	for name, changed := range map[string]string{
		"effort":   strings.Replace(team, "coder: high", "coder: low", 1),
		"provider": strings.Replace(team, "coder: p1", "coder: p2", 1),
		"model":    strings.Replace(team, "coder: m\n", "coder: n\n", 1),
	} {
		rep := runModels(t, built, goodUser(), changed, "")
		if !rep.Failed || !strings.Contains(joined(rep), driftLine("gabo-coder")) {
			t.Errorf("%s change: want drift line, got:\n%s", name, joined(rep))
		}
	}
}

// Intent 0035 A1.2: effort.claude.<role> outside low..max fails naming the key.
func TestCheckClaudeEffortVocabulary(t *testing.T) {
	t.Parallel()
	for _, v := range []string{"low", "medium", "high", "xhigh", "max"} {
		rep := runModels(t, project(), goodUser(), validConfig+"effort:\n  claude:\n    coder: "+v+"\n", "")
		wantPassed(t, rep, PassedLine)
	}
	rep := runModels(t, project(), goodUser(), validConfig+"effort:\n  claude:\n    coder: turbo\n", "")
	wantFailed(t, rep, "✗ effort.claude.coder: \"turbo\" is not one of low, medium, high, xhigh, max")
	rep = runModels(t, project(), goodUser(), validConfig+"effort:\n  claude:\n    default: turbo\n", "")
	wantFailed(t, rep, "✗ effort.claude.default: \"turbo\" is not one of low, medium, high, xhigh, max")
}

// Intent 0035 A1.4: a bare OpenCode model with no provider from the value or
// from provider.opencode.<role> fails naming the key.
func TestCheckOpencodeModelNeedsProvider(t *testing.T) {
	t.Parallel()
	base := readTestdata(t, "gabo.yaml")
	rep := runModels(t, opencodeBuilt(t, "1.2.3"), goodUser(), base+"models:\n  opencode:\n    coder: m\n", "")
	wantFailed(t, rep, "✗ models.opencode.coder: \"m\" has no provider, and OpenCode drops an agent file whose model has none",
		"next: write provider/model, or set provider.opencode.coder, then rerun gabo check")
	for name, extra := range map[string]string{
		"in the value":      "models:\n  opencode:\n    coder: p/m\n",
		"from the provider": "models:\n  opencode:\n    coder: m\nprovider:\n  opencode:\n    coder: p\n",
	} {
		rep := runModels(t, opencodeBuilt(t, "1.2.3"), goodUser(), base+extra, "")
		for _, l := range rep.Lines {
			if strings.Contains(l, "has no provider") {
				t.Errorf("%s: unexpected %q", name, l)
			}
		}
	}
}
