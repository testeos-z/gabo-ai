package check

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

// tierTeam maps gabo-coder to the fast tier and fast to haiku on Claude, the
// project config of the Claude drift tests (intent 0047 S5, D4).
const tierTeam = "models:\n  agents:\n    gabo-coder: fast\n  tiers:\n    claude:\n      fast: haiku\n"

// driftLine is the S16 finding of a built agent file whose model differs from
// the value the resolver gives it (intent 0047 S16).
func driftLine(file string) string {
	return "✗ " + file + " model differs from gabo.yaml; next: gabo agents build"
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

// runPiTeam runs gabo check on a built Pi project whose project config is the
// Pi test config plus extra, with an optional project-local layer.
func runPiTeam(t *testing.T, proj fs.FS, extra, local string) Report {
	t.Helper()
	files := configFiles{projectFile: piConfig + extra}
	if local != "" {
		files[localFile] = local
	}
	return run(t, proj, files, Settings{})
}

// editFile replaces old with new in one built file, as a hand edit does.
func editFile(t *testing.T, proj fstest.MapFS, name, old, new string) {
	t.Helper()
	f, ok := proj[name]
	if !ok {
		t.Fatalf("%s is not built", name)
	}
	doc := string(f.Data)
	if !strings.Contains(doc, old) {
		t.Fatalf("%s has no %q", name, old)
	}
	proj[name] = file(strings.Replace(doc, old, new, 1))
}

// probeJSON is .gabo/engines.probe.json with the launch-channel check at status.
func probeJSON(engine, status string) *fstest.MapFile {
	return file(`{"engines":{"` + engine + `":{"version":"1","checks":{"launch_model_channel":"` + status + `","pointer_canary":"pass"}}}}`)
}

// Intent 0047 S8, S16: a Claude agent file reads model: inherit whatever the
// project config says; a tier reaches Claude at launch, never in the file.
func TestCheckReportsClaudeModelDrift(t *testing.T) {
	t.Parallel()
	wantPassed(t, runModels(t, claudeBuilt(t, "1.2.3"), goodUser(), validConfig+tierTeam, ""), PassedLine)

	edited := claudeBuilt(t, "1.2.3")
	editFile(t, edited, ".claude/agents/gabo-coder.md", "model: inherit", "model: haiku")
	rep := runModels(t, edited, goodUser(), validConfig+tierTeam, "")
	wantFailed(t, rep, driftLine(".claude/agents/gabo-coder.md"))
	if n := strings.Count(joined(rep), "model differs"); n != 1 {
		t.Errorf("drift lines = %d, want 1:\n%s", n, joined(rep))
	}
}

// Intent 0047 S8: a Claude agent file that reads anything but model: inherit
// fails, including one with no model key at all.
func TestCheckClaudeFileReadsInheritOnly(t *testing.T) {
	t.Parallel()
	for _, edit := range []struct{ name, old, new string }{
		{"no model key", "model: inherit\n", ""},
		{"a model", "model: inherit", "model: sonnet"},
	} {
		proj := claudeBuilt(t, "1.2.3")
		editFile(t, proj, ".claude/agents/gabo-pm.md", edit.old, edit.new)
		if rep := runModels(t, proj, goodUser(), validConfig, ""); !rep.Failed || !strings.Contains(joined(rep), driftLine(".claude/agents/gabo-pm.md")) {
			t.Errorf("%s: want drift line, got:\n%s", edit.name, joined(rep))
		}
	}
}

// Intent 0047 S8: a Codex agent file carries no model key; the team tier
// reaches Codex at launch.
func TestCheckCodexModelNone(t *testing.T) {
	t.Parallel()
	const team = codexConfig + "models:\n  agents:\n    gabo-coder: fast\n  tiers:\n    codex:\n      fast: gpt-x\n"
	wantPassed(t, runModels(t, codexBuilt(t, "1.2.3"), codexUser(), team, ""), PassedLine)

	edited := codexBuilt(t, "1.2.3")
	edited[".codex/agents/gabo-coder.toml"] = file(string(edited[".codex/agents/gabo-coder.toml"].Data) + "model = \"gpt-x\"\n")
	wantFailed(t, runModels(t, edited, codexUser(), team, ""), driftLine(".codex/agents/gabo-coder.toml"))
}

// Intent 0047 S8, S14: an OpenCode agent file carries the team model only
// where the probe recorded no per-launch model channel; the probe is read from
// .gabo/engines.probe.json, and a team change makes the file stale.
func TestCheckOpencodeModelFollowsProbe(t *testing.T) {
	t.Parallel()
	base := readTestdata(t, "gabo.yaml")
	const extra = "models:\n  agents:\n    gabo-coder: standard\n  tiers:\n    opencode:\n      standard: p/m\n"
	res := opencodeTeamConfig(t, extra)

	built := opencodeBuiltModels(t, "1.2.3", res)
	if !strings.Contains(string(built[".opencode/agents/gabo-coder.md"].Data), "model: p/m") {
		t.Fatalf("fixture lacks model: p/m")
	}
	wantPassed(t, runModels(t, built, goodUser(), base+extra, ""), PassedLine)

	// The probe recorded a passing launch channel: the file must carry no model.
	passed := opencodeBuiltModels(t, "1.2.3", res)
	passed[".gabo/engines.probe.json"] = probeJSON("opencode", "pass")
	wantFailed(t, runModels(t, passed, goodUser(), base+extra, ""), driftLine(".opencode/agents/gabo-coder.md"))

	// No probe at all: the same rule, no model.
	noProbe := opencodeBuiltModels(t, "1.2.3", res)
	delete(noProbe, ".gabo/engines.probe.json")
	wantFailed(t, runModels(t, noProbe, goodUser(), base+extra, ""), driftLine(".opencode/agents/gabo-coder.md"))

	// The team tier changed after the build.
	wantFailed(t, runModels(t, built, goodUser(), base+strings.Replace(extra, "p/m", "p/n", 1), ""),
		driftLine(".opencode/agents/gabo-coder.md"))
}

// Intent 0047 S9, S16: .pi/subagents.json carries a model_profiles entry for
// each agent whose team tier resolves to a model. A gabo entry that differs,
// an entry for an agent at session, or a missing entry fails; a user key is
// never compared.
func TestCheckPiSubagentsModelDrift(t *testing.T) {
	t.Parallel()
	const extra = "models:\n  agents:\n    gabo-coder: fast\n  tiers:\n    pi:\n      fast: opencode-go/x\n"
	const subagents = ".pi/subagents.json"
	const coderWhy = "why: model_profiles.gabo-coder has no model, the resolver gives opencode-go/x"

	built := piBuiltModels(t, "1.2.3", piTeamConfig(t, extra))
	wantPassed(t, runPiTeam(t, built, extra, ""), PassedLine)

	edited := piBuiltModels(t, "1.2.3", piTeamConfig(t, extra))
	editFile(t, edited, subagents, `"opencode-go/x"`, `"opencode-go/y"`)
	wantFailed(t, runPiTeam(t, edited, extra, ""), driftLine(subagents))

	missing := piBuiltModels(t, "1.2.3", nil)
	rep := runPiTeam(t, missing, extra, "")
	wantFailed(t, rep, driftLine(subagents), coderWhy)

	stale := piBuiltModels(t, "1.2.3", piTeamConfig(t, ""))
	editFile(t, stale, subagents, `"model_profiles": {}`, `"model_profiles": {"gabo-pm": {"model": "x"}}`)
	wantFailed(t, runPiTeam(t, stale, "", ""), driftLine(subagents),
		"why: model_profiles.gabo-pm has x, the resolver gives no model")

	user := fstest.MapFS{}
	for name, f := range built {
		user[name] = f
	}
	user[subagents] = file(`{"foo": {"bar": 2}, "model_profiles": {"gabo-coder": {"model": "opencode-go/x"}}}` + "\n")
	wantPassed(t, runPiTeam(t, user, extra, ""), PassedLine)
}

// Intent 0047 S8, S14: only an OpenCode project reads the engines probe, so a
// malformed probe file fails a project with OpenCode and nothing else.
func TestCheckMalformedProbeOnlyFailsAnOpencodeProject(t *testing.T) {
	t.Parallel()
	claude := claudeBuilt(t, "1.2.3")
	claude[".gabo/engines.probe.json"] = file("{not json")
	wantPassed(t, runModels(t, claude, goodUser(), validConfig, ""), PassedLine)

	opencode := opencodeBuilt(t, "1.2.3")
	opencode[".gabo/engines.probe.json"] = file("{not json")
	rep := runModels(t, opencode, goodUser(), readTestdata(t, "gabo.yaml"), "")
	if !rep.Failed || !strings.Contains(joined(rep), "✗ .gabo/engines.probe.json: ") {
		t.Errorf("malformed probe in an OpenCode project: want a failed probe line, got:\n%s", joined(rep))
	}
}

// Intent 0047 S6, S16: a Pi agent file carries no model key; a hand-edited
// model line in .pi/agents fails with the S16 finding for that file.
func TestCheckPiAgentFileHandEditedModelFails(t *testing.T) {
	t.Parallel()
	proj := piBuilt(t, "1.2.3")
	editFile(t, proj, ".pi/agents/gabo-pm.md", "name: gabo-pm\n", "name: gabo-pm\nmodel: opus\n")
	wantFailed(t, runPiTeam(t, proj, "", ""), driftLine(".pi/agents/gabo-pm.md"))
}

// Intent 0047 S16: a hand-edited model prints one finding that names the file
// and the next step; an unchanged build passes.
func TestCheckReportsModelDrift(t *testing.T) {
	t.Parallel()
	wantPassed(t, runModels(t, claudeBuilt(t, "1.2.3"), goodUser(), validConfig, ""), PassedLine)
	edited := claudeBuilt(t, "1.2.3")
	editFile(t, edited, ".claude/agents/gabo-pm.md", "model: inherit", "model: opus")
	rep := runModels(t, edited, goodUser(), validConfig, "")
	wantFailed(t, rep, "✗ .claude/agents/gabo-pm.md model differs from gabo.yaml; next: gabo agents build")
	if n := strings.Count(joined(rep), "model differs"); n != 1 {
		t.Errorf("drift lines = %d, want 1:\n%s", n, joined(rep))
	}
}

// Intent 0047 S8, S9: a user-layer value never reaches a file, so it is never
// compared with one.
func TestCheckUserLayerModelNeverCompared(t *testing.T) {
	t.Parallel()
	const local = "models:\n  agents:\n    gabo-coder: fast\n  tiers:\n    claude:\n      fast: opus\n    opencode:\n      fast: p/m\n    pi:\n      fast: opencode-go/x\n"
	wantPassed(t, runModels(t, claudeBuilt(t, "1.2.3"), goodUser(), validConfig, local), PassedLine)
	wantPassed(t, runModels(t, opencodeBuilt(t, "1.2.3"), goodUser(), readTestdata(t, "gabo.yaml"), local), PassedLine)
	wantPassed(t, runPiTeam(t, piBuilt(t, "1.2.3"), "", local), PassedLine)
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
