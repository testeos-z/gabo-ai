package status

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/manifest"
)

// fixtureConfig runs claude as coder, codex as reviewer, and claude, codex,
// opencode and pi as assistants: four engines in use.
func fixtureConfig(t *testing.T) config.Config {
	t.Helper()
	src := "version: 1\nmode: auto\nparallelism: 1\nrepo:\n  name: o/r\n  integration_branch: dev\n" +
		"review:\n  checks:\n    - go -C apps/cli test ./...\n  human_only_paths: [.github/]\n" +
		"runtimes:\n  coder: claude\n  reviewer: codex\n  assistant:\n    - claude\n    - codex\n    - opencode\n    - pi\n"
	cfg, err := config.Parse([]byte(src))
	if err != nil {
		t.Fatalf("parse fixture config: %v", err)
	}
	return cfg
}

func fixtureSpec() agentspec.Spec {
	return agentspec.Spec{
		Agents: []agentspec.Agent{
			{ID: "gabo-pm", Role: "pm", Skills: []string{"gabo-pm-skill"}, Template: "pm.md"},
			{ID: "gabo-coder", Role: "coder", Skills: []string{"gabo-coder-skill"}, Template: "coder.md"},
		},
		MainSession: &agentspec.MainSessionEntry{ID: "gabo-assistant", Role: "main", Skills: []string{"gabo-assistant"}, Template: "assistant.md", Block: "block.md"},
	}
}

func fixtureEngines() []manifest.Engine {
	return []manifest.Engine{
		{Name: "claude", AgentDir: ".claude/agents", Ext: ".md", MainSessionFile: true, SharedFiles: nil},
		{Name: "codex", AgentDir: ".codex/agents", Ext: ".toml", MainSessionFiles: []string{"AGENTS.override.md", "AGENTS.md"}},
		{Name: "opencode", AgentDir: ".opencode/agents", Ext: ".md", MainSessionFile: true},
		{Name: "pi", AgentDir: ".pi/agents", Ext: ".md", MainSessionFiles: []string{"AGENTS.override.md", "AGENTS.md", "CLAUDE.md"}, SharedFiles: []string{".pi/subagents.json"}},
	}
}

var fixtureVersions = map[string]string{"claude": "2.1.353", "codex": "0.9.1", "opencode": "2.6.6", "pi": "1.0.0"}

func passing() engineconfig.Checks {
	return engineconfig.Checks{SymlinkedAgent: engineconfig.Pass, NoModelInherits: engineconfig.Pass, LaunchModelChannel: engineconfig.Pass, PointerCanary: engineconfig.Pass}
}

// fullProbe is a probe with every engine at its installed version, all passing.
func fullProbe() engineconfig.Results {
	res := engineconfig.Results{Engines: map[string]engineconfig.EngineResult{}}
	for name, v := range fixtureVersions {
		res.Engines[name] = engineconfig.EngineResult{Version: v, Checks: passing()}
	}
	return res
}

// fixture is a complete project: every expected piece exists, no finding,
// every engine installed and probed at its version.
func fixture(t *testing.T) Input {
	t.Helper()
	return Input{
		Config:     fixtureConfig(t),
		Spec:       fixtureSpec(),
		Catalog:    []string{"gabo-pm-skill", "gabo-coder-skill", "gabo-assistant"},
		Engines:    fixtureEngines(),
		Exists:     func(string) bool { return true },
		Judged:     true,
		Versions:   fixtureVersions,
		Probe:      fullProbe(),
		ProbeFound: true,
	}
}

// without returns the fixture with the paths listed missing from the project.
func without(t *testing.T, paths ...string) Input {
	in := fixture(t)
	in.Exists = func(p string) bool {
		for _, m := range paths {
			if p == m {
				return false
			}
		}
		return true
	}
	return in
}

// S20: four complete engines print four rows and exit 0.
func TestStatusFourCompleteEnginesExitZero(t *testing.T) {
	t.Parallel()
	rep := Build(fixture(t))
	if len(rep.Engines) != 4 {
		t.Fatalf("want 4 engine rows, got %d:\n%s", len(rep.Engines), rep.Text())
	}
	if rep.Failed() {
		t.Fatalf("complete project fails:\n%s", rep.Text())
	}
	for _, row := range rep.Engines {
		if row.Loads != "pass" {
			t.Fatalf("row %s loads %q, want pass", row.Engine, row.Loads)
		}
	}
}

// S20: one missing OpenCode agent file: its row shows it, exactly one next:
// line, exit 1.
func TestStatusMissingOpenCodeAgentFile(t *testing.T) {
	t.Parallel()
	in := without(t, ".opencode/agents/gabo-pm.md")
	in.Findings = []Finding{{Engine: "opencode", Piece: ".opencode/agents/gabo-pm.md", Class: "missing", Result: "fail",
		Text: "✗ .opencode/agents/gabo-pm.md: lock row for gabo-pm but no file", Next: "next: gabo agents build"}}
	rep := Build(in)
	if !rep.Failed() {
		t.Fatalf("missing file did not fail:\n%s", rep.Text())
	}
	var open Row
	for _, row := range rep.Engines {
		if row.Engine == "opencode" {
			open = row
		}
	}
	// Two agents and the main session: three expected files, two present.
	if open.Agents.Present != 2 || open.Agents.Expected != 3 || open.Agents.Missing == nil || *open.Agents.Missing != 1 {
		t.Fatalf("opencode agents = %+v, want 2 of 3 present with 1 missing", open.Agents)
	}
	text := rep.Text()
	if n := strings.Count(text, "next:"); n != 1 {
		t.Fatalf("want exactly one next: line, got %d:\n%s", n, text)
	}
	if !strings.Contains(text, "opencode: ✗ .opencode/agents/gabo-pm.md: lock row for gabo-pm but no file") {
		t.Fatalf("the OpenCode row does not show the file:\n%s", text)
	}
}

// S20: the output does not depend on the environment: the report is built
// from the Input alone, so no engine variable can change it.
func TestStatusOutputIgnoresEngineEnvironment(t *testing.T) {
	t.Parallel()
	a := Build(fixture(t)).Text()
	b := Build(fixture(t)).Text()
	if a != b {
		t.Fatalf("two builds differ:\n%s\n---\n%s", a, b)
	}
	if strings.Contains(a, "GABO_ENGINE") {
		t.Fatalf("the output names an engine variable:\n%s", a)
	}
}

// S20: the file failures are the check's findings, one per problem.
func TestStatusFailuresEqualCheckFindings(t *testing.T) {
	t.Parallel()
	in := fixture(t)
	in.Findings = []Finding{
		{Engine: "claude", Piece: ".claude/agents/gabo-pm.md", Class: "edited", Result: "fail", Text: "✗ .claude/agents/gabo-pm.md: differs from its lock hash", Next: "next: move the edit into .gabo/agents/gabo-pm.md, delete the file, then gabo init"},
		{Piece: "docs/product/notes.md", Result: "fail", Text: "✗ project piece gone", Next: "next: gabo init"},
	}
	rep := Build(in)
	if len(rep.Problems) != 2 {
		t.Fatalf("want 2 problems, got %d:\n%s", len(rep.Problems), rep.Text())
	}
	if rep.Problems[0].Engine != "claude" || rep.Problems[1].Engine != "" {
		t.Fatalf("problems not attributed: %+v", rep.Problems)
	}
	if !rep.Failed() {
		t.Fatalf("failing findings did not fail")
	}
}

// S20: no probe file reads "not run".
func TestStatusLoadsNotRunWithoutProbe(t *testing.T) {
	t.Parallel()
	in := fixture(t)
	in.ProbeFound = false
	in.Probe = engineconfig.Results{}
	for _, row := range Build(in).Engines {
		if row.Loads != "not run: no probe" {
			t.Fatalf("row %s loads %q without a probe", row.Engine, row.Loads)
		}
	}
}

// S20: a probe from another engine version reads "not run for <installed version>".
func TestStatusLoadsNotRunForOtherVersion(t *testing.T) {
	t.Parallel()
	in := fixture(t)
	in.Probe.Engines["opencode"] = engineconfig.EngineResult{Version: "2.5.0", Checks: passing()}
	for _, row := range Build(in).Engines {
		if row.Engine == "opencode" && row.Loads != "not run for 2.6.6" {
			t.Fatalf("opencode loads %q, want not run for 2.6.6", row.Loads)
		}
	}
}

// D15: loading comes from the probe only; a file that is present does not make
// an engine load.
func TestStatusLoadsOnlyFromProbe(t *testing.T) {
	t.Parallel()
	in := fixture(t)
	in.Probe = engineconfig.Results{}
	in.ProbeFound = true
	for _, row := range Build(in).Engines {
		if strings.HasPrefix(row.Loads, "pass") {
			t.Fatalf("row %s reads pass with no probe entry: %q", row.Engine, row.Loads)
		}
	}
}

// D16: a warning (an engine not installed here) keeps the exit code 0.
func TestStatusWarningsKeepExitZero(t *testing.T) {
	t.Parallel()
	in := fixture(t)
	in.Versions = map[string]string{"claude": "2.1.353", "codex": "0.9.1", "pi": "1.0.0"}
	rep := Build(in)
	if rep.Failed() {
		t.Fatalf("a warning failed the status:\n%s", rep.Text())
	}
	var open Row
	for _, row := range rep.Engines {
		if row.Engine == "opencode" {
			open = row
		}
	}
	if open.Version != "not installed" || open.Loads != "not run: not installed" {
		t.Fatalf("opencode row = %+v", open)
	}
	// The engine is printed once, by the row prefix; the text says what is wrong.
	if !strings.Contains(rep.Text(), "opencode: ! not installed on this machine") {
		t.Fatalf("no warning line:\n%s", rep.Text())
	}
	if strings.Contains(rep.Text(), "opencode is not installed") || strings.Contains(rep.Text(), "opencode: ! opencode") {
		t.Fatalf("the engine name is printed twice:\n%s", rep.Text())
	}
}

// S20: a finding on a piece that several engines read is one problem with one
// next step, naming the engines it belongs to, and it counts once per engine.
func TestStatusSharedPieceFindingIsOneProblem(t *testing.T) {
	t.Parallel()
	in := fixture(t)
	in.Findings = []Finding{{Piece: ".agents/skills/gabo-pm-skill", Class: "link", Result: "fail",
		Text: "✗ skill link .agents/skills/gabo-pm-skill missing", Next: "next: gabo init"}}
	rep := Build(in)
	if len(rep.Problems) != len(in.Findings) {
		t.Fatalf("want %d problem for %d finding, got %d:\n%s", len(in.Findings), len(in.Findings), len(rep.Problems), rep.Text())
	}
	if got := rep.Problems[0].Engine; got != "codex, opencode, pi" {
		t.Fatalf("problem engine = %q, want codex, opencode, pi", got)
	}
	for _, row := range rep.Engines {
		want := "ok"
		if row.Engine == "codex" || row.Engine == "opencode" || row.Engine == "pi" {
			want = "1 failing"
		}
		if row.Links != want {
			t.Fatalf("row %s links = %q, want %q", row.Engine, row.Links, want)
		}
	}
	if n := strings.Count(rep.Text(), "next:"); n != 1 {
		t.Fatalf("want one next: line, got %d:\n%s", n, rep.Text())
	}
}

// S20: the JSON object holds the same facts and the schema number.
func TestStatusJSONSchema(t *testing.T) {
	t.Parallel()
	b, err := Build(fixture(t)).JSON()
	if err != nil {
		t.Fatalf("JSON: %v", err)
	}
	var got struct {
		Schema  int   `json:"schema"`
		Engines []Row `json:"engines"`
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("parse JSON: %v\n%s", err, b)
	}
	if got.Schema != 1 || len(got.Engines) != 4 {
		t.Fatalf("JSON schema %d with %d rows:\n%s", got.Schema, len(got.Engines), b)
	}
}

// D17: the expected pieces come from manifest.Compute, so a piece the
// manifest does not hold is not counted.
func TestStatusPiecesFromManifest(t *testing.T) {
	t.Parallel()
	in := fixture(t)
	in.Engines = fixtureEngines()[:1] // only claude has a renderer
	rep := Build(in)
	for _, row := range rep.Engines {
		if row.Engine == "claude" && row.Agents.Expected != 3 {
			t.Fatalf("claude expects %d agent files, want 3 (two agents and the main session)", row.Agents.Expected)
		}
	}
}

// S20: an agent file built with another gabo version counts as stale in its
// engine's row, and the stale problem names its next step.
func TestStatusStaleCountsOtherVersionBuilds(t *testing.T) {
	t.Parallel()
	in := fixture(t)
	in.Findings = []Finding{{Engine: "claude", Piece: ".claude/agents/gabo-pm.md", Class: "stale", Result: "fail",
		Text: "✗ agent gabo-pm built with 0.16.0, catalog is 0.20.0: ask your agent to rebuild", Next: "next: ask your agent to rebuild the agents, then rerun gabo check"}}
	rep := Build(in)
	for _, row := range rep.Engines {
		want := 0
		if row.Engine == "claude" {
			want = 1
		}
		if row.Agents.Stale == nil || *row.Agents.Stale != want {
			t.Fatalf("row %s stale = %v, want %d", row.Engine, row.Agents.Stale, want)
		}
	}
	if !strings.Contains(rep.Text(), "claude: ✗ agent gabo-pm built with 0.16.0") {
		t.Fatalf("the claude row does not show its stale file:\n%s", rep.Text())
	}
}

// S20: when check did not judge the project, agents, links and settings read
// "not judged" and their counts and stale are null, never ok or 0.
func TestStatusNotJudgedByCheckReadsNotJudged(t *testing.T) {
	t.Parallel()
	in := fixture(t)
	in.Judged = false
	in.Findings = nil
	rep := Build(in)
	for _, row := range rep.Engines {
		if row.Links != "not judged" || row.Settings != "not judged" {
			t.Fatalf("row %s links %q settings %q, want not judged", row.Engine, row.Links, row.Settings)
		}
		if row.Agents.Missing != nil || row.Agents.Edited != nil || row.Agents.Stale != nil {
			t.Fatalf("row %s counts are not null: %+v", row.Engine, row.Agents)
		}
	}
	if !strings.Contains(rep.Text(), "not judged") {
		t.Fatalf("text does not say not judged:\n%s", rep.Text())
	}
	b, err := rep.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"links": "not judged"`) {
		t.Fatalf("JSON does not say links not judged:\n%s", b)
	}
}

// S20: a finding on a real project link path (a Claude skill link) is
// attributed to its engine through the manifest piece, and counts in its row.
func TestStatusLinkFindingOnRealLinkPath(t *testing.T) {
	t.Parallel()
	in := fixture(t)
	in.Findings = []Finding{{Piece: ".claude/skills/gabo-pm-skill", Class: "link", Result: "fail",
		Text: "✗ skill link .claude/skills/gabo-pm-skill missing", Next: "next: gabo init"}}
	rep := Build(in)
	if len(rep.Problems) != 1 || rep.Problems[0].Engine != "claude" {
		t.Fatalf("problems = %+v, want one claude problem", rep.Problems)
	}
	for _, row := range rep.Engines {
		want := "ok"
		if row.Engine == "claude" {
			want = "1 failing"
		}
		if row.Links != want {
			t.Fatalf("row %s links = %q, want %q", row.Engine, row.Links, want)
		}
	}
}

// S20: a stale count is not judged without a valid catalog stamp: it reads
// "not judged" in the text and null in the JSON, never 0.
func TestStatusStaleNotJudgedWithoutStamp(t *testing.T) {
	t.Parallel()
	in := fixture(t)
	in.Findings = []Finding{{Piece: "", Class: "not-compared", Result: "fail",
		Text: "✗ agent versions not compared: no valid catalog stamp", Next: "next: run gabo init"}}
	rep := Build(in)
	for _, row := range rep.Engines {
		if row.Agents.Stale != nil {
			t.Fatalf("row %s stale = %d, want not judged", row.Engine, *row.Agents.Stale)
		}
	}
	if !strings.Contains(rep.Text(), "stale not judged") {
		t.Fatalf("text does not say stale is not judged:\n%s", rep.Text())
	}
	b, err := rep.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"stale": null`) {
		t.Fatalf("JSON does not hold null for a stale count not judged:\n%s", b)
	}
}

// agentCount returns the count field of an agents cell for a class, or nil
// when the cell has no count for that class.
func agentCount(a Agents, class string) *int {
	switch class {
	case "edited":
		return a.Edited
	case "pre-lock":
		return a.PreLock
	case "missing":
		return a.Missing
	case "orphan":
		return a.Orphan
	case "no-row":
		return a.NoRow
	case "model":
		return a.Model
	case "stale":
		return a.Stale
	case "unstamped":
		return a.Unstamped
	case "invalid":
		return a.Invalid
	}
	return nil
}

// S20: every class in CountedClasses reaches a cell: a failing finding of that
// class shows as one failing in the cell of its engine row, never as nothing.
func TestEveryCountedClassReachesACell(t *testing.T) {
	t.Parallel()
	for _, class := range CountedClasses {
		if class == "not-compared" {
			continue // it reads the stale cell as not judged; see TestStatusStaleNotJudgedWithoutStamp
		}
		in := fixture(t)
		in.Findings = []Finding{{Engine: "claude", Piece: "CLAUDE.md", Class: class, Result: "fail",
			Text: "✗ one " + class, Next: "next: fix it"}}
		rep := Build(in)
		var row Row
		for _, r := range rep.Engines {
			if r.Engine == "claude" {
				row = r
			}
		}
		var shown bool
		switch class {
		case "link":
			shown = row.Links == "1 failing"
		case "settings", "main-session":
			shown = row.Settings == "1 failing"
		case "guard":
			shown = row.Guard == "1 failing"
		default:
			p := agentCount(row.Agents, class)
			shown = p != nil && *p == 1
		}
		if !shown {
			t.Fatalf("class %q reaches no cell: row %+v\n%s", class, row, rep.Text())
		}
		if strings.Contains(rep.Problems[0].Next, "no cell") {
			t.Fatalf("class %q is reported as having no cell", class)
		}
	}
}

// S20: a failing finding whose class status does not count is not dropped: it
// stays a failing problem and says that status has no cell for it.
func TestUnknownClassIsNotDropped(t *testing.T) {
	t.Parallel()
	in := fixture(t)
	in.Findings = []Finding{{Engine: "claude", Piece: "CLAUDE.md", Class: "bogus", Result: "fail",
		Text: "✗ one bogus", Next: "next: fix it"}}
	rep := Build(in)
	if !rep.Failed() {
		t.Fatalf("a failing finding of an unknown class does not fail the report:\n%s", rep.Text())
	}
	if !strings.Contains(rep.Problems[0].Next, `no cell for class "bogus"`) {
		t.Fatalf("the unknown class is not named in the next line: %q", rep.Problems[0].Next)
	}
}
