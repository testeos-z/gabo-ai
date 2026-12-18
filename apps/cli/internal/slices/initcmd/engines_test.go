package initcmd

import (
	"context"
	"flag"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata/")

const (
	claudeFile = root + "/" + engineconfig.ClaudeSettings
	codexFile  = root + "/" + engineconfig.CodexConfigPath
	piFile     = root + "/" + engineconfig.PiSettings
	stageGate  = root + "/" + engineconfig.OpencodeStageGate
)

// golden compares got with testdata/<name>, or rewrites it with -update.
func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Fatalf("%s differs:\n--- got\n%s\n--- want\n%s", name, got, want)
	}
}

func engineStep(s *memStore, set ...string) engineconfig.Report {
	return NewUseCase(s, catalog, Settings{ProjectDir: root, Version: "0.2.6"}).engineStep(set, nil, "manual", "0.2.6")
}

func sectionOf(t *testing.T, r engineconfig.Report, engine string) engineconfig.Section {
	t.Helper()
	for _, s := range r.Sections {
		if s.Engine == engine {
			return s
		}
	}
	t.Fatalf("no %s section in %+v", engine, r.Sections)
	return engineconfig.Section{}
}

func failures(lines []string) []string {
	var out []string
	for _, l := range lines {
		if strings.HasPrefix(l, engineconfig.FailurePrefix) {
			out = append(out, l)
		}
	}
	return out
}

// All four full-tier engines on an empty project: each engine file is
// written once, inside the project, and the block matches the golden (S9).
func TestEngineStepAllFourEnginesGolden(t *testing.T) {
	t.Parallel()
	s := newStore(map[string]string{})
	r := engineStep(s, engineconfig.Set("pi", "opencode", "codex", "claude")...)
	if r.Failed() {
		t.Fatalf("failed:\n%s", r.Render())
	}
	golden(t, "engines-all.golden", r.Render())
	if want := slices.Sorted(slices.Values([]string{claudeFile, codexFile, piFile, opencodeNew})); !slices.Equal(slices.Sorted(slices.Values(s.Writes)), want) {
		t.Fatalf("writes = %v, want %v", s.Writes, want)
	}
	if _, ok := s.Files[stageGate]; ok {
		t.Fatal("opencode stage gate written")
	}
}

// Only changed files are written: a second run writes nothing and every
// written engine reports unchanged.
func TestEngineStepWritesOnlyChangedFiles(t *testing.T) {
	t.Parallel()
	s := newStore(map[string]string{})
	set := engineconfig.Set("claude", "codex", "pi")
	engineStep(s, set...)
	before := maps.Clone(s.Files)
	s.Writes = nil
	r := engineStep(s, set...)
	if len(s.Writes) != 0 || !maps.Equal(s.Files, before) {
		t.Fatalf("second run wrote %v", s.Writes)
	}
	for _, e := range []string{"claude", "codex", "pi"} {
		if !strings.Contains(strings.Join(sectionOf(t, r, e).Lines, "\n"), "unchanged") {
			t.Fatalf("%s section lacks unchanged:\n%s", e, r.Render())
		}
	}
}

// A flexible-tier engine (S8) gets one line after the full-tier sections,
// no step, no file and no failure; claude is still written.
func TestEngineStepFlexibleTierEngine(t *testing.T) {
	t.Parallel()
	s := newStore(map[string]string{})
	r := engineStep(s, engineconfig.Set("acme", "claude")...)
	if r.Failed() {
		t.Fatalf("failed:\n%s", r.Render())
	}
	if !slices.Equal(s.Writes, []string{claudeFile}) {
		t.Fatalf("writes = %v, want only %s", s.Writes, claudeFile)
	}
	var engines []string
	for _, sec := range r.Sections {
		engines = append(engines, sec.Engine)
	}
	if !slices.Equal(engines, []string{"claude", "acme"}) {
		t.Fatalf("sections = %v, want claude then acme", engines)
	}
	acme := sectionOf(t, r, "acme")
	if !slices.Equal(acme.Lines, []string{"acme: flexible tier: skills and configuration only; nothing written"}) || len(acme.Steps) != 0 {
		t.Fatalf("acme section = %+v", acme)
	}
	if strings.Contains(r.Render(), "- acme:") {
		t.Fatalf("acme step listed:\n%s", r.Render())
	}
}

// The opencode rule sees the stage-gate plugin when it is in the project.
func TestEngineStepLoadsOpencodeStageGate(t *testing.T) {
	t.Parallel()
	s := newStore(map[string]string{stageGate: "export default {}\n", opencodeRootCfg: depthOK})
	r := engineStep(s, "opencode")
	want := []string{"wrote opencode.json: added permissions deny rules", "stage-gate plugin in place (built by gabo-runtime-opencode)", "no @gabo-ai/opencode plugins entry: .opencode/plugins/gabo-stage-gate.js is in place and both would load the stage gate"}
	if got := sectionOf(t, r, "opencode").Lines; !slices.Equal(got, want) {
		t.Fatalf("opencode lines = %q", got)
	}
	// Only the existing config gets the credential rules; the plugin is not written.
	if !slices.Equal(s.Writes, []string{opencodeRootCfg}) {
		t.Fatalf("writes = %v, want only %s", s.Writes, opencodeRootCfg)
	}
}

// S5: a symlinked or wrong-kind engine file or engine directory is left
// untouched with one ✗ line; the other engines still run.
func TestEngineStepRefusesSymlinksAndWrongKinds(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		files  map[string]string
		modes  map[string]fs.FileMode
		engine string
		target string
		reason string
	}{
		{"claude file symlink", map[string]string{claudeFile: "{}"}, map[string]fs.FileMode{claudeFile: fs.ModeSymlink}, "claude", claudeFile, "symlink"},
		{"claude file a directory", nil, map[string]fs.FileMode{root + "/.claude": fs.ModeDir, claudeFile: fs.ModeDir}, "claude", claudeFile, "not a regular file"},
		{"claude file a fifo", nil, map[string]fs.FileMode{root + "/.claude": fs.ModeDir, claudeFile: fs.ModeNamedPipe}, "claude", claudeFile, "not a regular file"},
		{".claude symlink", nil, map[string]fs.FileMode{root + "/.claude": fs.ModeSymlink | fs.ModeDir}, "claude", claudeFile, ".claude is a symlink"},
		{".claude a file", nil, map[string]fs.FileMode{root + "/.claude": 0}, "claude", claudeFile, ".claude is not a directory"},
		{".codex symlink", nil, map[string]fs.FileMode{root + "/.codex": fs.ModeSymlink}, "codex", codexFile, ".codex is a symlink"},
		{".pi symlink", nil, map[string]fs.FileMode{root + "/.pi": fs.ModeSymlink}, "pi", piFile, ".pi is a symlink"},
		{"invalid json", map[string]string{claudeFile: "{"}, nil, "claude", claudeFile, "fix it"},
		{"invalid toml", map[string]string{codexFile: "[x"}, nil, "codex", codexFile, "invalid TOML"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			files := maps.Clone(tt.files)
			if files == nil {
				files = map[string]string{}
			}
			s := newStore(files)
			s.Modes = tt.modes
			before, had := s.Files[tt.target]
			r := engineStep(s, engineconfig.Set("claude", "codex", "pi")...)
			if after, ok := s.Files[tt.target]; ok != had || after != before || slices.Contains(s.Writes, tt.target) {
				t.Fatalf("%s touched: %q → %q, writes %v", tt.target, before, after, s.Writes)
			}
			got := failures(sectionOf(t, r, tt.engine).Lines)
			rel := strings.TrimPrefix(tt.target, root+"/")
			if len(got) != 1 || !strings.HasPrefix(got[0], "✗ "+rel+": ") || !strings.Contains(got[0], tt.reason) {
				t.Fatalf("✗ lines = %q, want one for %s naming %q", got, rel, tt.reason)
			}
			if !r.Failed() {
				t.Fatal("Failed() = false")
			}
			for _, other := range []string{claudeFile, codexFile, piFile} {
				if other != tt.target && !slices.Contains(s.Writes, other) {
					t.Fatalf("%s not written; writes %v", other, s.Writes)
				}
			}
		})
	}
}

// Engine step writes stay inside the project and never reach a user-level
// engine directory (S2, S3, S7).
func TestEngineStepWritesOnlyInsideTheProject(t *testing.T) {
	t.Parallel()
	s := newStore(map[string]string{})
	engineStep(s, engineconfig.Set("claude", "codex", "opencode", "pi")...)
	for _, w := range s.Writes {
		if !strings.HasPrefix(w, root+"/") {
			t.Fatalf("write outside the project: %s", w)
		}
	}
}

// The init slice runs no process and looks for no engine on the machine
// (S1, D1): no source imports os/exec or takes a kernel.Runner.
func TestInitSourcesRunNoProcess(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		checked++
		for _, bad := range []string{`"os/exec"`, "kernel.Runner", "exec.LookPath", "UserHomeDir"} {
			if strings.Contains(string(src), bad) {
				t.Errorf("%s contains %s", f, bad)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no source checked")
	}
}

func engineStepAs(s *memStore, assistant string, set ...string) engineconfig.Report {
	return engineStepList(s, []string{assistant}, set...)
}

// engineStepList runs the engine step with runtimes.assistant listing
// assistants (intent 0013 S3).
func engineStepList(s *memStore, assistants []string, set ...string) engineconfig.Report {
	return NewUseCase(s, catalog, Settings{ProjectDir: root, Version: "0.2.6"}).engineStep(set, assistants, "manual", "0.2.6")
}

const (
	claudeAgent      = root + "/" + engineconfig.ClaudeAgentFile
	integrationOnly  = "{\n  \"enabledPlugins\": {\n    \"gabo@gabo-ai\": true\n  },\n  \"extraKnownMarketplaces\": {\n    \"gabo-ai\": {\n      \"source\": {\n        \"source\": \"github\",\n        \"repo\": \"testeos-z/gabo-ai\"\n      }\n    }\n  },\n  \"permissions\": {\n    \"deny\": [\n      \"Read(**/.env)\",\n      \"Edit(**/.env)\",\n      \"Read(**/.env.*)\",\n      \"Edit(**/.env.*)\",\n      \"Read(**/*.pem)\",\n      \"Edit(**/*.pem)\",\n      \"Read(**/*.key)\",\n      \"Edit(**/*.key)\",\n      \"Read(**/secrets/**)\",\n      \"Edit(**/secrets/**)\",\n      \"Read(~/.ssh/**)\",\n      \"Edit(~/.ssh/**)\",\n      \"Read(~/.aws/credentials)\",\n      \"Edit(~/.aws/credentials)\",\n      \"Read(~/.config/gh/hosts.yml)\",\n      \"Edit(~/.config/gh/hosts.yml)\",\n      \"Read(~/Library/Keychains/**)\",\n      \"Edit(~/Library/Keychains/**)\",\n      \"Read(~/.credentials/**)\",\n      \"Edit(~/.credentials/**)\"\n    ]\n  }\n}\n"
	withGaboAgent    = "{\n  \"enabledPlugins\": {\n    \"gabo@gabo-ai\": true\n  },\n  \"extraKnownMarketplaces\": {\n    \"gabo-ai\": {\n      \"source\": {\n        \"source\": \"github\",\n        \"repo\": \"testeos-z/gabo-ai\"\n      }\n    }\n  },\n  \"permissions\": {\n    \"deny\": [\n      \"Read(**/.env)\",\n      \"Edit(**/.env)\",\n      \"Read(**/.env.*)\",\n      \"Edit(**/.env.*)\",\n      \"Read(**/*.pem)\",\n      \"Edit(**/*.pem)\",\n      \"Read(**/*.key)\",\n      \"Edit(**/*.key)\",\n      \"Read(**/secrets/**)\",\n      \"Edit(**/secrets/**)\",\n      \"Read(~/.ssh/**)\",\n      \"Edit(~/.ssh/**)\",\n      \"Read(~/.aws/credentials)\",\n      \"Edit(~/.aws/credentials)\",\n      \"Read(~/.config/gh/hosts.yml)\",\n      \"Edit(~/.config/gh/hosts.yml)\",\n      \"Read(~/Library/Keychains/**)\",\n      \"Edit(~/Library/Keychains/**)\",\n      \"Read(~/.credentials/**)\",\n      \"Edit(~/.credentials/**)\"\n    ]\n  },\n  \"agent\": \"gabo-assistant\"\n}\n"
	buildAgentStep   = "  - claude: ask your agent to build the agents (the main session needs .claude/agents/gabo-assistant.md)\n"
	removedGaboAgent = `removed .claude/settings.json agent: "gabo-assistant" (runtimes.assistant is codex)`
)

// Intent 0010 S1, S8: with Claude Code as the assistant a fresh project gets
// the agent key with the integration keys, and the report names agent and
// the build step while the agent file is missing.
func TestEngineStepClaudeAssistantGolden(t *testing.T) {
	t.Parallel()
	s := newStore(map[string]string{})
	r := engineStepAs(s, "claude", engineconfig.Set("codex", "claude", "claude")...)
	if r.Failed() {
		t.Fatalf("failed:\n%s", r.Render())
	}
	golden(t, "engines-claude-assistant.golden", r.Render())
	if !strings.Contains(s.Files[claudeFile], `"agent": "gabo-assistant"`) {
		t.Fatalf("%s =\n%s", claudeFile, s.Files[claudeFile])
	}
	// Once the agent is built, the next run changes nothing and drops the step.
	s.Files[claudeAgent] = "---\nname: gabo-assistant\n---\n"
	s.Writes = nil
	again := engineStepAs(s, "claude", engineconfig.Set("codex", "claude")...)
	if len(s.Writes) != 0 || strings.Contains(again.Render(), "main session needs") {
		t.Fatalf("second run wrote %v:\n%s", s.Writes, again.Render())
	}
}

// Intent 0010 S1: the existing integration keys keep every byte, the user's
// own agent is kept and reported, and an unreadable or symlinked file is
// refused with one ✗ line.
func TestEngineStepClaudeAgentKey(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		files  map[string]string
		modes  map[string]fs.FileMode
		want   string // the file after the run
		lines  []string
		failed bool
	}{
		{"adds agent", map[string]string{claudeFile: integrationOnly}, nil, withGaboAgent,
			[]string{"wrote .claude/settings.json: added agent"}, false},
		{"already set", map[string]string{claudeFile: withGaboAgent}, nil, withGaboAgent,
			[]string{"unchanged .claude/settings.json"}, false},
		{"user's agent", map[string]string{claudeFile: strings.Replace(withGaboAgent, "gabo-assistant", "my-agent", 1)}, nil,
			strings.Replace(withGaboAgent, "gabo-assistant", "my-agent", 1),
			[]string{`kept .claude/settings.json agent: "my-agent" (your setting; gabo leaves it)`}, false},
		{"invalid JSON", map[string]string{claudeFile: `{"agent": `}, nil, `{"agent": `,
			[]string{"✗ .claude/settings.json: invalid JSON (unexpected end of JSON input); fix it and run gabo init again"}, true},
		{"top level not an object", map[string]string{claudeFile: `[]`}, nil, `[]`,
			[]string{"✗ .claude/settings.json: the top level is not a JSON object; fix it and run gabo init again"}, true},
		{"symlink", map[string]string{claudeFile: integrationOnly}, map[string]fs.FileMode{claudeFile: fs.ModeSymlink}, integrationOnly,
			[]string{"✗ .claude/settings.json: it is a symlink; gabo init writes only inside the project, so replace it with a real file and run gabo init again"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newStore(maps.Clone(tt.files))
			s.Modes = tt.modes
			r := engineStepAs(s, "claude", "claude")
			if got := s.Files[claudeFile]; got != tt.want {
				t.Fatalf("%s =\n%s\nwant\n%s", claudeFile, got, tt.want)
			}
			if got := sectionOf(t, r, "claude").Lines; !slices.Equal(got, tt.lines) {
				t.Fatalf("lines = %q, want %q", got, tt.lines)
			}
			if r.Failed() != tt.failed {
				t.Fatalf("Failed() = %v, want %v", r.Failed(), tt.failed)
			}
		})
	}
}

// Intent 0010 S4, D2: another assistant engine removes only the gabo value
// and its comma, also when claude is no longer in runtimes.*; the user's own
// agent stays; a file of an engine outside the set that gabo cannot read is
// left alone without a ✗ line.
func TestEngineStepRemovesTheGaboAgent(t *testing.T) {
	t.Parallel()
	t.Run("claude still in runtimes", func(t *testing.T) {
		t.Parallel()
		s := newStore(map[string]string{claudeFile: withGaboAgent})
		r := engineStepAs(s, "codex", engineconfig.Set("claude", "codex")...)
		if s.Files[claudeFile] != integrationOnly {
			t.Fatalf("%s =\n%s", claudeFile, s.Files[claudeFile])
		}
		if got := sectionOf(t, r, "claude").Lines; !slices.Equal(got, []string{removedGaboAgent}) {
			t.Fatalf("lines = %q", got)
		}
	})
	t.Run("claude no longer in runtimes", func(t *testing.T) {
		t.Parallel()
		s := newStore(map[string]string{claudeFile: withGaboAgent})
		r := engineStepAs(s, "codex", "codex")
		if s.Files[claudeFile] != integrationOnly {
			t.Fatalf("%s =\n%s", claudeFile, s.Files[claudeFile])
		}
		golden(t, "engines-agent-removed.golden", r.Render())
		if r.Failed() {
			t.Fatal("Failed() = true")
		}
		s.Writes = nil
		again := engineStepAs(s, "codex", "codex")
		if slices.Contains(s.Writes, claudeFile) || strings.Contains(again.Render(), "claude") {
			t.Fatalf("second run wrote %v:\n%s", s.Writes, again.Render())
		}
	})
	for name, tt := range map[string]struct {
		file  string
		modes map[string]fs.FileMode
	}{
		"user's agent stays":  {strings.Replace(withGaboAgent, "gabo-assistant", "my-agent", 1), nil},
		"invalid JSON stays":  {`{"agent": "gabo-assistant"`, nil},
		"symlink is not read": {withGaboAgent, map[string]fs.FileMode{claudeFile: fs.ModeSymlink}},
		".claude symlink":     {withGaboAgent, map[string]fs.FileMode{root + "/.claude": fs.ModeSymlink | fs.ModeDir}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := newStore(map[string]string{claudeFile: tt.file})
			s.Modes = tt.modes
			r := engineStepAs(s, "codex", "codex")
			if s.Files[claudeFile] != tt.file || slices.Contains(s.Writes, claudeFile) {
				t.Fatalf("%s touched: %q, writes %v", claudeFile, s.Files[claudeFile], s.Writes)
			}
			if r.Failed() || strings.Contains(r.Render(), "claude") {
				t.Fatalf("report:\n%s", r.Render())
			}
		})
	}
}

const (
	opencodeAgent   = root + "/" + engineconfig.OpencodeAgentFile
	opencodeNew     = root + "/.opencode/opencode.json"
	opencodeRootCfg = root + "/opencode.json"
	opencodeJSONC   = root + "/opencode.jsonc"
	gaboDefault     = "{\n  \"experimental\": {\"subagent_depth\": 3},\n  \"model\": \"x\", // pinned\n  \"default_agent\": \"gabo-assistant\"\n}\n"
	noDefault       = "{\n  \"experimental\": {\"subagent_depth\": 3},\n  \"model\": \"x\" // pinned\n}\n"
	depthOK         = "{\"experimental\": {\"subagent_depth\": 3}}\n"
)

// Intent 0010 S2, S8: with OpenCode as the assistant a fresh project gets a
// new .opencode/opencode.json with default_agent, and the report names
// default_agent and the build step while the agent file is missing.
func TestEngineStepOpencodeAssistantGolden(t *testing.T) {
	t.Parallel()
	s := newStore(map[string]string{})
	r := engineStepAs(s, "opencode", engineconfig.Set("claude", "opencode")...)
	if r.Failed() {
		t.Fatalf("failed:\n%s", r.Render())
	}
	golden(t, "engines-opencode-assistant.golden", r.Render())
	if got := s.Files[opencodeNew]; !strings.HasPrefix(got, "{\n  \"default_agent\": \"gabo-assistant\",\n  \"permissions\": [") {
		t.Fatalf("%s =\n%s", opencodeNew, got)
	}
	s.Files[opencodeAgent] = "---\nname: gabo-assistant\n---\n"
	s.Writes = nil
	again := engineStepAs(s, "opencode", engineconfig.Set("claude", "opencode")...)
	if len(s.Writes) != 0 || strings.Contains(again.Render(), "main session needs") {
		t.Fatalf("second run wrote %v:\n%s", s.Writes, again.Render())
	}
}

// Intent 0010 S2: initcmd reads the OpenCode configs: the first existing one
// gains only the key, comments kept; the user's own value is kept; a
// symlinked target or .opencode directory writes nothing and prints one ✗.
func TestEngineStepOpencodeDefaultAgent(t *testing.T) {
	t.Parallel()
	jsonc := "{\n  // mine\n  \"model\": \"x\" /* pinned */\n}\n"
	tests := []struct {
		name   string
		files  map[string]string
		modes  map[string]fs.FileMode
		target string
		want   string
		lines  []string
		failed bool
	}{
		{"jsonc with comments", map[string]string{opencodeJSONC: jsonc, opencodeNew: "{}\n"}, nil, opencodeJSONC,
			"{\n  // mine\n  \"model\": \"x\", /* pinned */\n  \"default_agent\": \"gabo-assistant\"\n}\n",
			[]string{"wrote opencode.jsonc: added default_agent; added permissions deny rules", "no .opencode/plugins/gabo-stage-gate.js yet", "wrote opencode.jsonc: added plugins entry @gabo-ai/opencode@0.2.6"}, false},
		{"user's value", map[string]string{opencodeRootCfg: `{"default_agent": "gentle-orchestrator", "experimental": {"subagent_depth": 3}}`}, nil, opencodeRootCfg,
			`{"default_agent": "gentle-orchestrator", "experimental": {"subagent_depth": 3}}`,
			[]string{"wrote opencode.json: added permissions deny rules", `kept opencode.json default_agent: "gentle-orchestrator" (your setting; gabo leaves it)`, "no .opencode/plugins/gabo-stage-gate.js yet", "wrote opencode.json: added plugins entry @gabo-ai/opencode@0.2.6"}, false},
		{"symlinked target", map[string]string{opencodeRootCfg: "{}"}, map[string]fs.FileMode{opencodeRootCfg: fs.ModeSymlink}, opencodeRootCfg, "{}",
			[]string{"✗ opencode.json: it is a symlink; gabo init writes only inside the project, so replace it with a real file and run gabo init again"}, true},
		{"symlinked .opencode", nil, map[string]fs.FileMode{root + "/.opencode": fs.ModeSymlink | fs.ModeDir}, opencodeNew, "",
			[]string{"✗ .opencode/opencode.json: .opencode is a symlink; gabo init writes only inside the project, so replace it with a real directory and run gabo init again"}, true},
		{"unparsable", map[string]string{opencodeRootCfg: "{,}"}, nil, opencodeRootCfg, "{,}",
			[]string{"✗ opencode.json: invalid JSONC (invalid character ',' looking for beginning of object key string); fix it and run gabo init again", "no .opencode/plugins/gabo-stage-gate.js yet"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			files := maps.Clone(tt.files)
			if files == nil {
				files = map[string]string{}
			}
			s := newStore(files)
			s.Modes = tt.modes
			r := engineStepAs(s, "opencode", "opencode")
			// The default_agent member is pinned here; the credential rules
			// (intent 0028 S8) may be added to the same file.
			got := s.Files[tt.target]
			if m := defaultAgentMember.FindString(tt.want); m != "" {
				if !strings.Contains(got, m) {
					t.Fatalf("%s =\n%s\nwant %s", tt.target, got, m)
				}
			} else if got != tt.want {
				t.Fatalf("%s =\n%s\nwant\n%s", tt.target, got, tt.want)
			}
			for _, w := range s.Writes {
				if w != tt.target || tt.failed {
					t.Fatalf("writes = %v", s.Writes)
				}
			}
			if got := sectionOf(t, r, "opencode").Lines; !slices.Equal(got, tt.lines) {
				t.Fatalf("lines =\n%q\nwant\n%q", got, tt.lines)
			}
			if r.Failed() != tt.failed {
				t.Fatalf("Failed() = %v", r.Failed())
			}
		})
	}
}

// Intent 0010 S4, D2: with another assistant engine each of the four OpenCode
// configs holding the gabo default_agent loses only that member, reported,
// also when opencode is no longer in runtimes.*; a symlinked file of an
// engine outside the set is left alone without a line.
func TestEngineStepRemovesTheGaboDefaultAgent(t *testing.T) {
	t.Parallel()
	all := func() map[string]string {
		files := map[string]string{}
		for _, p := range engineconfig.OpencodeConfigs {
			files[root+"/"+p] = gaboDefault
		}
		return files
	}
	t.Run("opencode no longer in runtimes", func(t *testing.T) {
		t.Parallel()
		s := newStore(all())
		r := engineStepAs(s, "claude", "claude")
		if r.Failed() {
			t.Fatalf("failed:\n%s", r.Render())
		}
		golden(t, "engines-default-agent-removed.golden", r.Render())
		for _, p := range engineconfig.OpencodeConfigs {
			if got := s.Files[root+"/"+p]; !noDefaultAgent(got) {
				t.Fatalf("%s =\n%s", p, got)
			}
		}
		s.Writes = nil
		again := engineStepAs(s, "claude", "claude")
		if len(s.Writes) != 0 || strings.Contains(again.Render(), "opencode") {
			t.Fatalf("second run wrote %v:\n%s", s.Writes, again.Render())
		}
	})
	t.Run("opencode still in runtimes", func(t *testing.T) {
		t.Parallel()
		s := newStore(all())
		r := engineStepAs(s, "claude", engineconfig.Set("claude", "opencode")...)
		lines := sectionOf(t, r, "opencode").Lines
		if len(lines) != 7 || lines[0] != "wrote opencode.json: added permissions deny rules" || lines[1] != `removed opencode.json default_agent: "gabo-assistant" (runtimes.assistant is claude)` || lines[6] != "wrote opencode.json: added plugins entry @gabo-ai/opencode@0.2.6" || len(failures(lines)) != 0 {
			t.Fatalf("lines = %q", lines)
		}
		for _, p := range engineconfig.OpencodeConfigs {
			if got := s.Files[root+"/"+p]; !noDefaultAgent(got) {
				t.Fatalf("%s =\n%s", p, got)
			}
		}
	})
	t.Run("symlink outside the set is not read", func(t *testing.T) {
		t.Parallel()
		s := newStore(map[string]string{opencodeRootCfg: gaboDefault})
		s.Modes = map[string]fs.FileMode{opencodeRootCfg: fs.ModeSymlink}
		r := engineStepAs(s, "claude", "claude")
		if s.Files[opencodeRootCfg] != gaboDefault || slices.Contains(s.Writes, opencodeRootCfg) || strings.Contains(r.Render(), "opencode") || r.Failed() {
			t.Fatalf("writes %v:\n%s", s.Writes, r.Render())
		}
	})
}

// Intent 0015 S8, D6: gabo init neither writes nor requires
// experimental.subagent_depth. With OpenCode a listed assistant engine the
// config gains only default_agent and the report has no depth line; with
// OpenCode not listed and no config file none is created; a file holding
// the key, whatever its value, is byte-identical and gets no line and no
// refusal for it; a second run writes nothing.
func TestEngineStepOpencodeLeavesSubagentDepthAlone(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		files      map[string]string
		assistants []string
		target     string
		want       string // "" with a missing file means none is created
		writes     bool
	}{
		{"new file holds only default_agent", map[string]string{}, []string{"opencode"}, opencodeNew,
			"{\n  \"default_agent\": \"gabo-assistant\"\n}\n", true},
		{"OpenCode not listed writes the plugins entry and the deny list", map[string]string{}, []string{"claude"}, opencodeNew, "", true},
		{"3 is byte-identical", map[string]string{opencodeRootCfg: `{"default_agent": "gabo-assistant", "experimental": {"subagent_depth": 3}}`}, []string{"opencode"}, opencodeRootCfg,
			`{"default_agent": "gabo-assistant", "experimental": {"subagent_depth": 3}}`, true},
		{"1 is byte-identical", map[string]string{opencodeRootCfg: `{"experimental": {"subagent_depth": 1}}`}, []string{"claude"}, opencodeRootCfg,
			`{"experimental": {"subagent_depth": 1}}`, true},
		{"a value that is not a number is byte-identical", map[string]string{opencodeRootCfg: `{"experimental": {"subagent_depth": "deep"}}`}, []string{"claude"}, opencodeRootCfg,
			`{"experimental": {"subagent_depth": "deep"}}`, true},
		{"1 beside a new default_agent is kept", map[string]string{opencodeJSONC: "{\n  \"experimental\": {\"subagent_depth\": 1}\n}\n"}, []string{"opencode"}, opencodeJSONC,
			"{\n  \"experimental\": {\"subagent_depth\": 1},\n  \"default_agent\": \"gabo-assistant\"\n}\n", true},
		{"experimental not an object is no refusal", map[string]string{opencodeRootCfg: `{"default_agent": "gabo-assistant", "experimental": 3}`}, []string{"opencode"}, opencodeRootCfg,
			`{"default_agent": "gabo-assistant", "experimental": 3}`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			files := maps.Clone(tt.files)
			s := newStore(files)
			r := engineStepList(s, tt.assistants, engineconfig.Set("claude", "opencode")...)
			got, exists := s.Files[tt.target]
			// The depth member keeps its bytes; the credential rules (intent 0028
			// S8) may be added around it.
			keep := depthMember.FindString(tt.want)
			if tt.want == "" && exists && strings.Contains(got, "default_agent") || tt.want != "" && !strings.Contains(got, keep) {
				t.Fatalf("%s = %q (exists %v), want %q", tt.target, got, exists, tt.want)
			}
			if wrote := slices.Contains(s.Writes, tt.target); wrote != tt.writes {
				t.Fatalf("wrote %s = %v, writes %v", tt.target, wrote, s.Writes)
			}
			if r.Failed() || strings.Contains(r.Render(), "subagent_depth") {
				t.Fatalf("report:\n%s", r.Render())
			}
			s.Writes = nil
			again := engineStepList(s, tt.assistants, engineconfig.Set("claude", "opencode")...)
			if len(s.Writes) != 0 || again.Failed() || s.Files[tt.target] != got {
				t.Fatalf("second run writes %v:\n%s", s.Writes, again.Render())
			}
		})
	}
}

// engineSet reads runtimes.assistant as one engine or a list (intent 0013
// S2, S3): the set is engineconfig.Engines of the roles, in the fixed order
// of engineconfig.Set; session adds no engine. Every listed engine is an
// assistant engine.
func TestEngineSetReadsTheAssistantList(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, runtimes string
		set            []string
		assistants     []string
	}{
		{"flow list", "  coder: session\n  reviewer: opencode\n  assistant: [claude, pi]\n", []string{"claude", "opencode", "pi"}, []string{"claude", "pi"}},
		{"block list", "  coder: session\n  reviewer: opencode\n  assistant:\n    - claude\n    - pi\n", []string{"claude", "opencode", "pi"}, []string{"claude", "pi"}},
		{"session reviewer", "  coder: claude\n  reviewer: session\n  assistant: [pi]\n", []string{"claude", "pi"}, []string{"pi"}},
		{"single values", "  coder: pi\n  reviewer: claude\n  assistant: claude\n", []string{"claude", "pi"}, []string{"claude"}},
		{"no assistant", "  coder: codex\n  reviewer: claude\n", []string{"claude", "codex"}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			set, assistants, err := engineSet([]byte("runtimes:\n" + c.runtimes))
			if err != nil {
				t.Fatalf("engineSet error = %v", err)
			}
			if !slices.Equal(set, c.set) || !slices.Equal(assistants, c.assistants) {
				t.Fatalf("engineSet = %q, %q; want %q, %q", set, assistants, c.set, c.assistants)
			}
		})
	}
}

// Intent 0013 S3: with runtimes.assistant: [claude, opencode] a fresh
// project gets both main-session keys, agent and default_agent, and once
// the agents are built a second run is byte-identical.
func TestEngineStepAssistantListGolden(t *testing.T) {
	t.Parallel()
	assistants := []string{"claude", "opencode"}
	set := engineconfig.Set(engineconfig.Engines("", "", assistants)...)
	s := newStore(map[string]string{})
	r := engineStepList(s, assistants, set...)
	if r.Failed() {
		t.Fatalf("failed:\n%s", r.Render())
	}
	golden(t, "engines-assistant-list.golden", r.Render())
	if !strings.Contains(s.Files[claudeFile], `"agent": "gabo-assistant"`) || !strings.Contains(s.Files[opencodeNew], `"default_agent": "gabo-assistant"`) {
		t.Fatalf("%s =\n%s\n%s =\n%s", claudeFile, s.Files[claudeFile], opencodeNew, s.Files[opencodeNew])
	}
	s.Files[claudeAgent] = "---\nname: gabo-assistant\n---\n"
	s.Files[opencodeAgent] = "---\nname: gabo-assistant\n---\n"
	before := maps.Clone(s.Files)
	s.Writes = nil
	again := engineStepList(s, assistants, set...)
	if len(s.Writes) != 0 || !maps.Equal(s.Files, before) || strings.Contains(again.Render(), "main session needs") {
		t.Fatalf("second run wrote %v:\n%s", s.Writes, again.Render())
	}
}

// Intent 0013 S3, D7: with runtimes.assistant: [claude, pi] an unlisted
// OpenCode's default_agent: "gabo-assistant" is the only member removed, the
// line names the list, and the listed Claude Code keeps its gabo agent.
func TestEngineStepAssistantListRemovesOnlyTheUnlisted(t *testing.T) {
	t.Parallel()
	assistants := []string{"claude", "pi"}
	set := engineconfig.Set(engineconfig.Engines("", "", assistants)...)
	s := newStore(map[string]string{claudeFile: withGaboAgent, opencodeRootCfg: gaboDefault})
	r := engineStepList(s, assistants, set...)
	if r.Failed() {
		t.Fatalf("failed:\n%s", r.Render())
	}
	golden(t, "engines-list-default-agent-removed.golden", r.Render())
	if got := s.Files[opencodeRootCfg]; !noDefaultAgent(got) {
		t.Fatalf("%s =\n%s", opencodeRootCfg, got)
	}
	if got := s.Files[claudeFile]; got != withGaboAgent {
		t.Fatalf("%s =\n%s", claudeFile, got)
	}
	if want := `removed opencode.json default_agent: "gabo-assistant" (runtimes.assistant is claude, pi)`; !slices.Equal(sectionOf(t, r, "opencode").Lines, []string{want}) {
		t.Fatalf("opencode lines = %q, want %q", sectionOf(t, r, "opencode").Lines, want)
	}
}

// Through Run, a listed assistant integrates every engine of the set and
// does not fail on the list (intent 0013 S2).
func TestInitIntegratesEveryListedAssistant(t *testing.T) {
	t.Parallel()
	cfg := "runtimes:\n  coder: session\n  reviewer: opencode\n  assistant: [claude, pi]\n"
	s := newStore(map[string]string{config: cfg, stamp: "1.2.2\n"})
	out, err := run(t, s, "1.2.3")
	if err != nil {
		t.Fatalf("err = %v\n%s", err, joined(out))
	}
	text := joined(out)
	for _, e := range []string{"claude", "opencode", "pi"} {
		if !strings.Contains(text, "\n  "+e+":") {
			t.Fatalf("no %s section:\n%s", e, text)
		}
	}
	if strings.Contains(text, "\n  session:") {
		t.Fatalf("session reported as an engine:\n%s", text)
	}
	if !slices.Contains(s.Writes, claudeFile) || !slices.Contains(s.Writes, piFile) {
		t.Fatalf("writes = %v", s.Writes)
	}
	// OpenCode is a role engine but not listed: its new config holds the
	// plugins entry alone, no default_agent (intent 0038 S13, intent 0015 S8).
	if !slices.Contains(s.Writes, opencodeNew) || !strings.Contains(s.Files[opencodeNew], "@gabo-ai/opencode@1.2.3") || strings.Contains(s.Files[opencodeNew], "default_agent") {
		t.Fatalf("%s = %q, writes = %v", opencodeNew, s.Files[opencodeNew], s.Writes)
	}
	// claude is listed, so its main-session key is written (intent 0013 S3).
	if !strings.Contains(s.Files[claudeFile], `"agent": "gabo-assistant"`) {
		t.Fatalf("%s =\n%s", claudeFile, s.Files[claudeFile])
	}
}

// fakePi is a hand-written PiProbe: list is the output of `pi list` when
// listed is true; shell is the gentle-shell PATH lookup; block makes
// `pi list` wait until its deadline passes. calls counts the `pi list` runs.
type fakePi struct {
	list   []byte
	listed bool
	shell  bool
	block  bool
	calls  int
}

func (f *fakePi) PiList(ctx context.Context) ([]byte, bool) {
	f.calls++
	if f.block {
		<-ctx.Done()
		return nil, false
	}
	return f.list, f.listed
}

func (f *fakePi) GentleShellOnPath() bool { return f.shell }

// engineStepPi runs the engine step with probe as the Pi probe (intent 0016
// S1, S2).
func engineStepPi(s *memStore, probe PiProbe, set ...string) engineconfig.Report {
	return NewUseCase(s, catalog, Settings{ProjectDir: root, Version: "0.2.6", Pi: probe}).engineStep(set, nil, "manual", "0.2.6")
}

// piRefusalLines are the three lines today's Pi section prints without a
// subagent package (S2, issue #463).
var piRefusalLines = []string{"gabo refuses to build on Pi without a subagent package:", engineconfig.SubagentRefusal, "install a subagent package (see the refusal above)"}

// S1: a subagent package found by `pi list` (npm:gentle-pi with or without a
// version, or a git: source of gentle-pi), or gentle-shell on PATH, prints no
// refusal and keeps the trust step.
func TestEngineStepPiPackagePresentPrintsNoRefusal(t *testing.T) {
	cases := []struct {
		name  string
		probe *fakePi
	}{
		{"npm", &fakePi{list: []byte("npm:gentle-pi\n"), listed: true}},
		{"npm with version", &fakePi{list: []byte("npm:gentle-pi@1.2.3\n"), listed: true}},
		{"git source", &fakePi{list: []byte("git:github.com/someone/gentle-pi\n"), listed: true}},
		{"gentle-shell only", &fakePi{list: []byte("npm:@gabo-ai/pi\n"), listed: true, shell: true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newStore(map[string]string{})
			sec := sectionOf(t, engineStepPi(s, c.probe, engineconfig.Pi), engineconfig.Pi)
			for _, l := range piRefusalLines[:2] {
				if slices.Contains(sec.Lines, l) {
					t.Errorf("refusal line %q with a package present: %v", l, sec.Lines)
				}
			}
			for _, step := range sec.Steps {
				if strings.Contains(step, "install a subagent package") {
					t.Errorf("install step with a package present: %v", sec.Steps)
				}
			}
			if !slices.ContainsFunc(sec.Steps, func(step string) bool { return strings.HasPrefix(step, "trust the project in Pi") }) {
				t.Errorf("trust step missing: %v", sec.Steps)
			}
		})
	}
}

// piProbeLines are the lines a failed `pi list` probe prints (issue #905):
// still no build, but the install paragraph is replaced by the probe cause.
var piProbeLines = []string{"gabo refuses to build on Pi: the subagent-package check could not run (`pi list` failed or timed out), so no package could be confirmed", "run `pi list` until it exits 0, then rerun gabo init"}

// S2, PD4, D1: a `pi list` that exits 0 with no marker prints today's three
// lines exactly.
func TestEngineStepPiNoPackagePrintsTodaysRefusal(t *testing.T) {
	cases := []struct {
		name  string
		probe *fakePi
	}{
		{"no package", &fakePi{list: []byte("npm:@gabo-ai/pi\n"), listed: true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newStore(map[string]string{})
			var probe PiProbe
			if c.probe != nil {
				probe = c.probe
			}
			sec := sectionOf(t, engineStepPi(s, probe, engineconfig.Pi), engineconfig.Pi)
			if got := sec.Lines[len(sec.Lines)-2:]; !slices.Equal(got, piRefusalLines[:2]) {
				t.Errorf("refusal lines = %q", got)
			}
			if got := sec.Steps[len(sec.Steps)-1]; got != piRefusalLines[2] {
				t.Errorf("last step = %q", got)
			}
		})
	}
}

// Issue #905: a probe that could not run (`pi` missing, `pi list` failing,
// or no probe) still refuses to build, but names the probe failure instead
// of the install paragraph.
func TestEngineStepPiProbeFailureNamesItsCause(t *testing.T) {
	cases := []struct {
		name  string
		probe *fakePi
	}{
		{"pi not on PATH", &fakePi{}},
		{"pi list exits 1", &fakePi{list: []byte("npm:gentle-pi\n")}},
		{"pi not on PATH with gentle-shell", &fakePi{shell: true}},
		{"pi list exits 1 with gentle-shell", &fakePi{list: []byte("npm:gentle-pi\n"), shell: true}},
		{"no probe", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newStore(map[string]string{})
			var probe PiProbe
			if c.probe != nil {
				probe = c.probe
			}
			sec := sectionOf(t, engineStepPi(s, probe, engineconfig.Pi), engineconfig.Pi)
			if got := sec.Lines[len(sec.Lines)-1]; got != piProbeLines[0] {
				t.Errorf("last line = %q, want %q", got, piProbeLines[0])
			}
			for _, l := range sec.Lines {
				if l == piRefusalLines[0] || l == engineconfig.SubagentRefusal {
					t.Errorf("install-paragraph line with a failed probe: %q", l)
				}
			}
			if got := sec.Steps[len(sec.Steps)-1]; got != piProbeLines[1] {
				t.Errorf("last step = %q, want %q", got, piProbeLines[1])
			}
		})
	}
}

// S2 PD3, issue #905: a `pi list` that outlives the deadline is a probe
// failure, not a confirmed absence: no build, and the report names the
// probe instead of the install paragraph.
func TestEngineStepPiListTimeoutNamesProbeFailure(t *testing.T) {
	saved := piListDeadline
	piListDeadline = 20 * time.Millisecond
	t.Cleanup(func() { piListDeadline = saved })
	s := newStore(map[string]string{})
	for _, shell := range []bool{false, true} {
		probe := &fakePi{block: true, shell: shell}
		sec := sectionOf(t, engineStepPi(s, probe, engineconfig.Pi), engineconfig.Pi)
		if got := sec.Lines[len(sec.Lines)-1]; got != piProbeLines[0] {
			t.Errorf("last line after a timeout (gentle-shell %v) = %q, want %q", shell, got, piProbeLines[0])
		}
		if got := sec.Steps[len(sec.Steps)-1]; got != piProbeLines[1] {
			t.Errorf("last step after a timeout (gentle-shell %v) = %q, want %q", shell, got, piProbeLines[1])
		}
		if probe.calls != 1 {
			t.Errorf("pi list ran %d times, want once", probe.calls)
		}
	}
}

// PD2, S3: pi list runs once per run, when pi is in the engine set, and
// never when it is not; the check writes no project file of its own.
func TestEngineStepPiListRunsOnlyForAPiSet(t *testing.T) {
	t.Parallel()
	s := newStore(map[string]string{})
	probe := &fakePi{list: []byte("npm:gentle-pi\n"), listed: true}
	engineStepPi(s, probe, engineconfig.Claude, engineconfig.Pi)
	if probe.calls != 1 {
		t.Errorf("pi list ran %d times with pi in the set, want once", probe.calls)
	}
	none := &fakePi{list: []byte("npm:gentle-pi\n"), listed: true}
	engineStepPi(newStore(map[string]string{}), none, engineconfig.Claude, engineconfig.Codex)
	if none.calls != 0 {
		t.Errorf("pi list ran %d times without pi in the set, want none", none.calls)
	}
	for _, w := range s.Writes {
		if !strings.HasPrefix(w, root+"/") || strings.Contains(w, "gentle-pi") {
			t.Errorf("unexpected write %s", w)
		}
	}
}

// depthMember is the experimental.subagent_depth member of an OpenCode config
// in the test fixtures; the depth tests pin its bytes, not the whole file.
var depthMember = regexp.MustCompile(`"experimental": (\{[^}]*\}|[^,}\n]+)`)

// defaultAgentMember is the default_agent member of an OpenCode config fixture.
var defaultAgentMember = regexp.MustCompile(`"default_agent": "[^"]*"`)

// noDefaultAgent reports whether an OpenCode config holds no default_agent and
// keeps the model and depth members of the fixture (intent 0013 D7 removal).
func noDefaultAgent(got string) bool {
	return !strings.Contains(got, "default_agent") && strings.Contains(got, `"model": "x"`)
}

// S2 (intent 0045): with a package present the Pi section of the init report
// prints one memory capability line naming the four tools, no product, and no
// refusal.
func TestEngineStepPiPackagePrintsTheMemoryCapability(t *testing.T) {
	s := newStore(map[string]string{})
	sec := sectionOf(t, engineStepPi(s, &fakePi{list: []byte("npm:gentle-pi\n"), listed: true}, engineconfig.Pi), engineconfig.Pi)
	var memory []string
	for _, l := range sec.Lines {
		if strings.Contains(l, "mem_search") {
			memory = append(memory, l)
		}
	}
	if len(memory) != 1 {
		t.Fatalf("memory lines = %q, want exactly one: %v", memory, sec.Lines)
	}
	for _, tool := range []string{"mem_search", "mem_save", "mem_update", "mem_get_observation"} {
		if !strings.Contains(memory[0], tool) {
			t.Errorf("memory line lacks %s: %q", tool, memory[0])
		}
	}
	if strings.Contains(strings.ToLower(memory[0]), "gentle") {
		t.Errorf("memory line names a product: %q", memory[0])
	}
	if strings.Contains(strings.Join(sec.Lines, "\n"), "refuses to build") {
		t.Errorf("refusal with a package present: %v", sec.Lines)
	}
}

// S3, D3 (intent 0045): `pi list` exits 0 and names a package gabo does not
// recognize: no refusal and no install step; the report asks the user to
// confirm the subagents. gentle-shell on PATH still counts as present.
func TestEngineStepPiUnrecognizedPackageAsksToConfirm(t *testing.T) {
	const asked = "gabo cannot confirm that Pi has subagents; confirm them"
	cases := []struct {
		name  string
		probe *fakePi
		asks  bool
	}{
		{"unrecognized npm package", &fakePi{list: []byte("npm:pi-subagents-x@1.0.0\n"), listed: true}, true},
		{"unrecognized git source", &fakePi{list: []byte("git:github.com/someone/subagents\n"), listed: true}, true},
		{"unrecognized with gentle-shell", &fakePi{list: []byte("npm:pi-subagents-x\n"), listed: true, shell: true}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newStore(map[string]string{})
			sec := sectionOf(t, engineStepPi(s, c.probe, engineconfig.Pi), engineconfig.Pi)
			for _, l := range piRefusalLines[:2] {
				if slices.Contains(sec.Lines, l) {
					t.Errorf("refusal line %q with an unrecognized package: %v", l, sec.Lines)
				}
			}
			if got := slices.ContainsFunc(sec.Lines, func(l string) bool { return strings.HasPrefix(l, asked) }); got != c.asks {
				t.Errorf("confirmation line present = %v, want %v: %v", got, c.asks, sec.Lines)
			}
			for _, step := range sec.Steps {
				if strings.Contains(step, "install a subagent package") {
					t.Errorf("install step with an unrecognized package: %v", sec.Steps)
				}
			}
			if !slices.ContainsFunc(sec.Steps, func(step string) bool { return strings.HasPrefix(step, "trust the project in Pi") }) {
				t.Errorf("trust step missing: %v", sec.Steps)
			}
			if !slices.ContainsFunc(s.Writes, func(w string) bool { return strings.HasSuffix(w, engineconfig.PiSettings) }) {
				t.Errorf("pi settings not written: %v", s.Writes)
			}
		})
	}
}
