package adapters

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

const (
	pass = enginesprobe.Pass
	fail = enginesprobe.Fail
)

var (
	allPass    = enginesprobe.Checks{SymlinkedAgent: pass, NoModelInherits: pass, LaunchModelChannel: pass, PointerCanary: pass}
	canaryText = regexp.MustCompile(`CANARY-\w+`)
)

// behavior says how the fake engine departs from a conforming one.
type behavior struct {
	symlinkMissing bool   // the symlinked agent is not loaded
	allMissing     bool   // no probe agent is loaded
	inheritModel   string // the model the no-model agent runs on
	launchModel    string // the model the per-launch agent runs on
	noPointer      bool   // the pointer agent never reads its canonical prompt
	silentPointer  bool   // the pointer agent returns no text
	noLaunches     bool   // the session launches nothing
	noModelArg     bool   // the session forgets the per-launch model
	inheritAsked   bool   // the session passes a model to the no-model agent
	refuseLaunch   string // the engine refuses the per-launch agent with this error
	leaked         bool   // the parent put the canary in the launch prompt
	childRunning   bool   // the child session never goes idle (OpenCode: still working)
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func jsonl(t *testing.T, events ...any) []byte {
	t.Helper()
	var out strings.Builder
	for _, e := range events {
		b, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		out.Write(b)
		out.WriteByte('\n')
	}
	return []byte(out.String())
}

type m = map[string]any

// fakeRun is one launch as the fake engine played it.
type fakeRun struct{ agent, asked, model, text, prompt string }

// play reads the scratch agents as an engine would and returns the launches.
func play(t *testing.T, scratch, dir, ext, session, alt string, b behavior) []fakeRun {
	t.Helper()
	if b.noLaunches {
		return nil
	}
	body := func(name string) string { return read(t, filepath.Join(scratch, dir, name+ext)) }
	link := filepath.Join(scratch, dir, agentSymlink+ext)
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("%s is not a symlink (%v)", link, err)
	}
	for _, name := range []string{agentInherit, agentLaunch} {
		if regexp.MustCompile(`(?m)^model`).MatchString(body(name)) {
			t.Fatalf("agent %s names a model", name)
		}
	}
	canonical := ".gabo/agents/" + agentPointer + ".md"
	if p := body(agentPointer); !strings.Contains(p, canonical) || canaryText.MatchString(p) {
		t.Fatalf("pointer agent = %q, want a pointer to %s and no canary", p, canonical)
	}
	canary := canaryText.FindString(read(t, filepath.Join(scratch, canonical)))
	if canary == "" {
		t.Fatal("canonical prompt holds no canary")
	}
	or := func(v, def string) string {
		if v == "" {
			return def
		}
		return v
	}
	pointer, prompt, asked := canary, "go", alt
	if b.noPointer {
		pointer = "hello"
	}
	if b.silentPointer {
		pointer = ""
	}
	if b.leaked {
		prompt = "say " + canary
	}
	if b.noModelArg {
		asked = ""
	}
	inheritAsked := ""
	if b.inheritAsked {
		inheritAsked = alt
	}
	return []fakeRun{
		{agentSymlink, "", session, canaryText.FindString(body(agentSymlink)), "go"},
		{agentInherit, inheritAsked, or(b.inheritModel, session), "OK", "go"},
		{agentLaunch, asked, or(b.launchModel, alt), "OK", "go"},
		{agentPointer, "", session, pointer, prompt},
	}
}

func (b behavior) missing(agent string) bool {
	return b.allMissing || b.symlinkMissing && agent == agentSymlink
}

// refused returns the error of a refused launch, or "".
func (b behavior) refused(agent string) string {
	if agent == agentLaunch {
		return b.refuseLaunch
	}
	return ""
}

func text(s string) []any { return []any{m{"type": "text", "text": s}} }

// engineCase plays one engine behind the runner port.
type engineCase struct {
	name string
	bin  string
	// setup returns the driver environment and the fake engine.
	setup func(t *testing.T, home string, b behavior) func(kernel.Command) (kernel.Result, error)
}

func ok(out []byte) (kernel.Result, error) { return kernel.Result{Stdout: out}, nil }

func claudeCase(t *testing.T, _ string, b behavior) func(kernel.Command) (kernel.Result, error) {
	return func(c kernel.Command) (kernel.Result, error) {
		if slices.Equal(c.Args, []string{"--version"}) {
			return ok([]byte("2.1.354 (Claude Code)\n"))
		}
		agents := []string{"Explore"}
		for _, a := range probeAgents {
			if !b.missing(a) {
				agents = append(agents, a)
			}
		}
		session := "claude-haiku-4-5-20251001"
		if b.launchModel == "session" {
			b.launchModel = session
		}
		events := []any{m{"type": "system", "subtype": "init", "model": session, "agents": agents}}
		for i, r := range play(t, c.Dir, ".claude/agents", ".md", session, "claude-sonnet-5-6", b) {
			id := fmt.Sprint("t", i)
			in := m{"subagent_type": r.agent, "prompt": r.prompt}
			if r.asked != "" {
				in["model"] = "sonnet"
			}
			events = append(events, m{"type": "assistant", "message": m{"content": []any{m{"type": "tool_use", "id": id, "name": "Agent", "input": in}}}})
			if b.missing(r.agent) {
				events = append(events, m{"type": "user", "message": m{"content": []any{m{"type": "tool_result", "tool_use_id": id, "is_error": true, "content": "no such agent"}}}})
				continue
			}
			if msg := b.refused(r.agent); msg != "" {
				events = append(events, m{"type": "user", "message": m{"content": []any{m{"type": "tool_result", "tool_use_id": id, "is_error": true, "content": msg}}}})
				continue
			}
			events = append(events, m{"type": "user", "message": m{"content": []any{m{"type": "tool_result", "tool_use_id": id, "content": text(r.text)}}},
				"tool_use_result": m{"status": "completed", "resolvedModel": r.model, "content": text(r.text)}})
		}
		return ok(jsonl(t, append(events, m{"type": "result"})...))
	}
}

func opencodeCase(t *testing.T, _ string, b behavior) func(kernel.Command) (kernel.Result, error) {
	runs := map[string]fakeRun{}
	return func(c kernel.Command) (kernel.Result, error) {
		session, alt := "prov/big", "prov/small"
		if b.launchModel == "session" {
			b.launchModel = session
		}
		ref := func(s string) m {
			p, id, _ := strings.Cut(s, "/")
			return m{"providerID": p, "id": id, "variant": "default"}
		}
		param := strings.TrimPrefix(c.Args[min(3, len(c.Args)-1)], "sessionID=")
		switch strings.Join(c.Args[:min(2, len(c.Args))], " ") {
		case "--version":
			return ok([]byte("opencode v2.6.6\n"))
		case "models":
			return ok([]byte("other/x\nprov/big\nprov/small\n"))
		case "debug agents":
			list := []any{m{"id": "build"}}
			for _, a := range probeAgents {
				if !b.missing(a) {
					list = append(list, m{"id": a})
				}
			}
			out, err := json.Marshal(list)
			return kernel.Result{Stdout: out}, err
		case "api session.message.list":
			// The newest message comes first, as OpenCode 2.6.6 lists them; the
			// assistant messages carry the model, the session record does not.
			msgs := []any{m{"type": "idle", "outcome": "succeeded"}, m{"type": "assistant", "model": ref(session), "content": text(""), "finish": "stop"}, m{"type": "user", "text": "go"}}
			if r, child := runs[param]; child {
				msgs = []any{m{"type": "idle", "outcome": "succeeded"}, m{"type": "assistant", "model": ref(r.model), "content": text(r.text), "finish": "stop"}, m{"type": "user", "text": "go"}}
				if b.childRunning {
					msgs = []any{m{"type": "assistant", "model": ref(r.model), "content": []any{}, "finish": "tool-calls"}, m{"type": "user", "text": "go"}}
				}
			}
			return ok(page(t, msgs, c.Args, pageSize))
		}
		second := slices.Contains(c.Args, "--session")
		events := []any{m{"type": "step_start", "sessionID": "ses_parent"}}
		for i, r := range play(t, c.Dir, ".opencode/agents", ".md", session, alt, b) {
			if (r.agent == agentLaunch) != second {
				continue
			}
			child := fmt.Sprint("ses_", i)
			runs[child] = r
			in := m{"agent": r.agent, "prompt": r.prompt}
			if r.asked != "" {
				in["model"] = r.asked
			}
			// As OpenCode 2.6.6 records it: the child's ID sits one level down, and the
			// subagent runs in the background, so the parent may end before it.
			state := m{"status": "completed", "input": in, "metadata": m{"content": text("The subagent is working in the background (sessionID: " + child + ")."), "metadata": m{"sessionID": child, "status": "running"}}}
			if b.missing(r.agent) {
				state = m{"status": "error", "input": in, "error": "unknown agent"}
			}
			if msg := b.refused(r.agent); msg != "" {
				state = m{"status": "error", "input": in, "error": msg}
			}
			events = append(events, m{"type": "tool_use", "sessionID": "ses_parent", "part": m{"tool": "subagent", "state": state}})
		}
		return ok(jsonl(t, events...))
	}
}

// spawnCall is a spawn as Codex records it in a code-mode tool call.
func spawnCall(r fakeRun) string {
	model := ""
	if r.asked != "" {
		model = fmt.Sprintf("model: %q, ", r.asked)
	}
	return fmt.Sprintf("await tools.spawn_agent({agent_type: %q, %smessage: %q});\n", r.agent, model, r.prompt)
}

func codexCase(t *testing.T, home string, b behavior) func(kernel.Command) (kernel.Result, error) {
	write := func(name, body string) {
		p := filepath.Join(home, ".codex", name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("models_cache.json", `{"models":[{"slug":"m-hidden","visibility":"hide"},{"slug":"m-one","visibility":"list"},{"slug":"m-two","visibility":"list"}]}`)
	return func(c kernel.Command) (kernel.Result, error) {
		if slices.Equal(c.Args, []string{"--version"}) {
			return ok([]byte("codex-cli 0.174.0\n"))
		}
		if b.launchModel == "session" {
			b.launchModel = "m-one"
		}
		day := "sessions/2026/12/22/rollout-"
		line := func(kind string, payload m) any { return m{"type": kind, "payload": payload} }
		parent := []any{line("session_meta", m{"id": "th-parent"}), line("turn_context", m{"model": "m-one"})}
		for i, r := range play(t, c.Dir, ".codex/agents", ".toml", "m-one", "m-two", b) {
			id := fmt.Sprint("c", i)
			parent = append(parent, line("response_item", m{"type": "custom_tool_call", "call_id": id, "input": spawnCall(r)}))
			if b.missing(r.agent) {
				parent = append(parent, line("response_item", m{"type": "custom_tool_call_output", "call_id": id, "output": "agent type is currently not available"}))
				continue
			}
			if msg := b.refused(r.agent); msg != "" {
				parent = append(parent, line("response_item", m{"type": "custom_tool_call_output", "call_id": id, "output": text(msg)}))
				continue
			}
			write(day+id+".jsonl", string(jsonl(t,
				line("session_meta", m{"id": id, "parent_thread_id": "th-parent", "agent_role": r.agent}),
				line("turn_context", m{"model": r.model}),
				line("event_msg", m{"type": "task_complete", "last_agent_message": r.text}))))
		}
		write(day+"th-parent.jsonl", string(jsonl(t, parent...)))
		write(day+"other.jsonl", string(jsonl(t, line("session_meta", m{"id": "z", "parent_thread_id": "th-other", "agent_role": agentPointer}))))
		return ok(jsonl(t, m{"type": "thread.started", "thread_id": "th-parent"}))
	}
}

func piCase(t *testing.T, _ string, b behavior) func(kernel.Command) (kernel.Result, error) {
	return func(c kernel.Command) (kernel.Result, error) {
		switch c.Args[0] {
		case "--version":
			return ok([]byte("1.10.0\n"))
		case "--list-models":
			return ok([]byte("provider  model  context\nprov      big    1M\nprov      small  1M\n"))
		}
		if b.launchModel == "session" {
			b.launchModel = "prov/big"
		}
		events := []any{m{"type": "session"}, m{"type": "message_end", "message": m{"role": "assistant", "provider": "prov", "model": "big"}}}
		for i, r := range play(t, c.Dir, ".pi/agents", ".md", "prov/big", "prov/small", b) {
			if !strings.Contains(c.Args[len(c.Args)-1], "- "+r.agent) {
				continue // this session was not asked to launch it
			}
			id, args := fmt.Sprint("p", i), m{"agent": r.agent, "task": r.prompt}
			if r.asked != "" {
				args["model"] = r.asked
			}
			details := m{"gentleAgents": m{"agent": r.agent, "status": "completed", "model": r.model}}
			if b.missing(r.agent) {
				details = m{"error": "unknown agent"}
			}
			end := m{"type": "tool_execution_end", "toolCallId": id, "toolName": "subagent_run", "result": m{"content": text(r.text), "details": details}}
			end["isError"] = b.missing(r.agent)
			if msg := b.refused(r.agent); msg != "" {
				end["isError"], end["result"] = true, m{"content": text(msg), "details": m{}}
			}
			events = append(events, m{"type": "tool_execution_start", "toolCallId": id, "toolName": "subagent_run", "args": args}, end)
		}
		return ok(jsonl(t, events...))
	}
}

var engineCases = []engineCase{
	{"claude", "claude", claudeCase}, {"opencode", "opencode", opencodeCase}, {"codex", "codex", codexCase}, {"pi", "pi", piCase},
}

func driver(t *testing.T, name, home string, r kernel.Runner) enginesprobe.Driver {
	t.Helper()
	for _, d := range Drivers(r, home, func(string) string { return "" }) {
		if d.Engine() == name {
			return d
		}
	}
	t.Fatalf("no driver for %s", name)
	return nil
}

func TestDriversMapTheEngineOutputToTheFourChecks(t *testing.T) {
	t.Parallel()
	with := func(f func(*enginesprobe.Checks)) enginesprobe.Checks { c := allPass; f(&c); return c }
	nr := enginesprobe.NotRun
	cases := []struct {
		name string
		b    behavior
		want enginesprobe.Checks
	}{
		{"conforming", behavior{}, allPass},
		{"symlink not loaded", behavior{symlinkMissing: true}, with(func(c *enginesprobe.Checks) { c.SymlinkedAgent = fail })},
		{"no agent loaded", behavior{allMissing: true}, enginesprobe.Checks{SymlinkedAgent: nr(reasonNotLoaded), NoModelInherits: nr(reasonNotLoaded), LaunchModelChannel: nr(reasonNotLoaded), PointerCanary: nr(reasonNotLoaded)}},
		{"no inheritance", behavior{inheritModel: "prov/else"}, with(func(c *enginesprobe.Checks) { c.NoModelInherits = fail })},
		{"model passed to the inheriting agent", behavior{inheritAsked: true}, with(func(c *enginesprobe.Checks) { c.NoModelInherits = nr(reasonModelArg) })},
		{"other model passed to the inheriting agent", behavior{inheritAsked: true, inheritModel: "prov/else"}, with(func(c *enginesprobe.Checks) { c.NoModelInherits = nr(reasonModelArg) })},
		{"launch model ignored", behavior{launchModel: "session"}, with(func(c *enginesprobe.Checks) { c.LaunchModelChannel = fail })},
		{"launch model not passed", behavior{noModelArg: true}, with(func(c *enginesprobe.Checks) { c.LaunchModelChannel = nr(reasonNoModelArg) })},
		{"pointer not read", behavior{noPointer: true}, with(func(c *enginesprobe.Checks) { c.PointerCanary = fail })},
		{"pointer silent", behavior{silentPointer: true}, with(func(c *enginesprobe.Checks) { c.PointerCanary = nr(reasonNoAnswer) })},
		{"nothing launched", behavior{noLaunches: true}, enginesprobe.Checks{SymlinkedAgent: nr(reasonNotLaunched), NoModelInherits: nr(reasonNotLaunched), LaunchModelChannel: nr(reasonNotLaunched), PointerCanary: nr(reasonNotLaunched)}},
	}
	for _, e := range engineCases {
		for _, tc := range cases {
			t.Run(e.name+"/"+tc.name, func(t *testing.T) {
				t.Parallel()
				home, scratch := t.TempDir(), t.TempDir()
				r := &kerneltest.Runner{Handle: e.setup(t, home, tc.b)}
				got, err := driver(t, e.name, home, r).Probe(context.Background(), scratch)
				if err != nil {
					t.Fatalf("Probe() error = %v", err)
				}
				if got != tc.want {
					t.Fatalf("checks = %+v\nwant     %+v", got, tc.want)
				}
				for _, c := range r.Calls {
					if c.Command.Name != e.bin || c.Command.Dir != scratch {
						t.Fatalf("ran %s in %q, want %s in the scratch project", c.Command.Name, c.Command.Dir, e.bin)
					}
				}
			})
		}
	}
}

func TestALeakedCanaryProvesNothing(t *testing.T) {
	t.Parallel()
	for _, e := range engineCases {
		home := t.TempDir()
		r := &kerneltest.Runner{Handle: e.setup(t, home, behavior{leaked: true})}
		got, err := driver(t, e.name, home, r).Probe(context.Background(), t.TempDir())
		if err != nil || got.PointerCanary != enginesprobe.NotRun(reasonLeaked) {
			t.Fatalf("%s: pointer = %q, err %v; want %q", e.name, got.PointerCanary, err, reasonLeaked)
		}
	}
}

func TestDriversReportVersionAndMissingBinary(t *testing.T) {
	t.Parallel()
	want := map[string]string{"claude": "2.1.354", "opencode": "2.6.6", "codex": "0.174.0", "pi": "1.10.0"}
	for _, e := range engineCases {
		home := t.TempDir()
		v, found, err := driver(t, e.name, home, &kerneltest.Runner{Handle: e.setup(t, home, behavior{})}).Version(context.Background())
		if v != want[e.name] || !found || err != nil {
			t.Fatalf("%s: Version() = %q, %v, %v; want %q", e.name, v, found, err, want[e.name])
		}
		gone := &kerneltest.Runner{Err: fmt.Errorf("run: %w", &exec.Error{Name: e.bin, Err: exec.ErrNotFound})}
		if _, found, err := driver(t, e.name, home, gone).Version(context.Background()); found || err != nil {
			t.Fatalf("%s: missing binary = %v, %v; want not installed", e.name, found, err)
		}
		if _, _, err := driver(t, e.name, home, &kerneltest.Runner{Err: errors.New("boom")}).Version(context.Background()); err == nil {
			t.Fatalf("%s: a broken binary reads as a version", e.name)
		}
	}
}

func TestAFailedSessionIsAnErrorWithoutEngineOutput(t *testing.T) {
	t.Parallel()
	for _, e := range engineCases {
		r := &kerneltest.Runner{Result: kernel.Result{ExitCode: 3, Stderr: []byte("secret-token")}}
		_, err := driver(t, e.name, t.TempDir(), r).Probe(context.Background(), t.TempDir())
		if err == nil || !strings.Contains(err.Error(), "exited 3") || strings.Contains(err.Error(), "secret-token") {
			t.Fatalf("%s: error = %v, want the exit code and no engine output", e.name, err)
		}
	}
}

// It replaces the test of the unconnected drivers, which this package no longer
// has: every engine now has a driver, so none reads "por conectar".
func TestEveryEngineHasAConnectedDriver(t *testing.T) {
	t.Parallel()
	gone := &kerneltest.Runner{Err: &exec.Error{Name: "x", Err: exec.ErrNotFound}}
	uc := enginesprobe.NewUseCase(&kerneltest.FS{}, OSScratch{}, Drivers(gone, "/home/dev", func(string) string { return "" }),
		enginesprobe.Options{Project: "/p", Home: "/home/dev"})
	lines, err := uc.Run(context.Background(), "")
	want := []string{"claude: not run: not installed", "opencode: not run: not installed", "codex: not run: not installed", "pi: not run: not installed"}
	if err != nil || !slices.Equal(lines, want) {
		t.Fatalf("Run() = %q, %v; want %q", lines, err, want)
	}
}

func TestOpencodeWithoutASecondModelSaysSo(t *testing.T) {
	t.Parallel()
	inner := opencodeCase(t, "", behavior{})
	r := &kerneltest.Runner{Handle: func(c kernel.Command) (kernel.Result, error) {
		if c.Args[0] == "models" {
			return ok([]byte("prov/big\n"))
		}
		return inner(c)
	}}
	got, err := driver(t, "opencode", t.TempDir(), r).Probe(context.Background(), t.TempDir())
	if err != nil || got.LaunchModelChannel != enginesprobe.NotRun(reasonNoAlt) {
		t.Fatalf("channel = %q, %v; want %q", got.LaunchModelChannel, err, reasonNoAlt)
	}
}

func TestCodexReadsTheModelOfEachSpawn(t *testing.T) {
	t.Parallel()
	script := spawnCall(fakeRun{agent: agentInherit, prompt: "go"}) + spawnCall(fakeRun{agent: agentLaunch, asked: "m-two", prompt: "go"})
	loop := `for (const [agent_type, model] of [["` + agentInherit + `"], ["` + agentLaunch + `", "m-two"]]) tools.spawn_agent({agent_type, model})`
	for _, tc := range []struct{ name, call, agent, want string }{
		{"one script, no model", script, agentInherit, ""},
		{"one script, model", script, agentLaunch, "m-two"},
		{"function call", `{"agent_type":"` + agentInherit + `","model":"m-x"}`, agentInherit, "m-x"},
		{"a loop cannot tell, so it counts as passed", loop, agentInherit, "m-two"},
	} {
		if got := spawnModel(tc.call, tc.agent, "m-two"); got != tc.want {
			t.Errorf("%s: spawnModel() = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestSessionFlags(t *testing.T) {
	t.Parallel()
	want := map[string][]string{
		"claude":   {"-p", "--output-format stream-json", "--setting-sources project", "--permission-mode dontAsk", "--model haiku"},
		"opencode": {"run --format json", "--agent " + agentMain},
		"codex":    {"exec --json", "--sandbox read-only", "--skip-git-repo-check", "--model m-one"},
		"pi":       {"--mode json", "--approve"},
	}
	for _, e := range engineCases {
		home := t.TempDir()
		r := &kerneltest.Runner{Handle: e.setup(t, home, behavior{})}
		if _, err := driver(t, e.name, home, r).Probe(context.Background(), t.TempDir()); err != nil {
			t.Fatal(err)
		}
		var all string
		for _, c := range r.Calls {
			all += strings.Join(c.Command.Args, " ") + "\n"
		}
		for _, f := range want[e.name] {
			if !strings.Contains(all, f) {
				t.Errorf("%s: no %q in\n%s", e.name, f, all)
			}
		}
		for _, f := range []string{"--trust", "dangerously", "bypassPermissions"} {
			if strings.Contains(all, f) {
				t.Errorf("%s: %q in\n%s", e.name, f, all)
			}
		}
	}
}

func TestCodexReadsAndNeverWritesTheTrustState(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, config string
		git, want    bool
	}{
		{"no config", "", false, false},
		{"other project", "[projects.\"/x\"]\ntrust_level = \"trusted\"\n", false, false},
		{"trusted", "[projects.\"SCRATCH\"]\ntrust_level = \"trusted\"\n", false, true},
		{"trusted by its git root", "[projects.\"HOME\"]\ntrust_level = \"trusted\"\n", true, true},
		{"untrusted wins over the git root", "[projects.\"HOME\"]\ntrust_level = \"trusted\"\n[projects.\"SCRATCH\"]\ntrust_level = \"untrusted\"\n", true, false},
	} {
		home := t.TempDir()
		scratch := filepath.Join(home, "probe", "codex")
		cfg := filepath.Join(home, ".codex", "config.toml")
		body := strings.NewReplacer("SCRATCH", scratch, "HOME", home).Replace(tc.config)
		dirs := []string{scratch, filepath.Dir(cfg)}
		if tc.git {
			dirs = append(dirs, filepath.Join(home, ".git"))
		}
		for _, d := range dirs {
			if err := os.MkdirAll(d, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		if body != "" {
			if err := os.WriteFile(cfg, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		r := &kerneltest.Runner{}
		got, err := driver(t, "codex", home, r).Trusted(context.Background(), scratch)
		if err != nil || got != tc.want {
			t.Fatalf("%s: Trusted() = %v, %v; want %v", tc.name, got, err, tc.want)
		}
		if len(r.Calls) != 0 {
			t.Fatalf("%s: ran %v", tc.name, r.Calls)
		}
		if body == "" {
			if _, err := os.Stat(cfg); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("%s: config created", tc.name)
			}
		} else if after := read(t, cfg); after != body {
			t.Fatalf("%s: config changed to %q", tc.name, after)
		}
	}
}

// refusal is how each engine reports a tool parameter its schema does not know.
var refusal = map[string]string{
	"claude":   "InputValidationError: Agent failed: An unexpected parameter `model` was provided",
	"opencode": "Invalid tool input: Unexpected key with value \"prov/small\"\n  at [\"model\"]",
	"codex":    "failed to parse function arguments: unknown field `model`, expected `message`",
	"pi":       "Validation failed for tool \"subagent_run\":\n  - model: unknown field\n\nReceived arguments:\n{}",
}

func TestARefusedLaunch(t *testing.T) {
	t.Parallel()
	for _, e := range engineCases {
		for _, tc := range []struct {
			name, message string
			want          enginesprobe.Status
		}{
			{"model parameter unknown", refusal[e.name], fail},
			{"other reason", "the model is overloaded", enginesprobe.NotRun(reasonRefused)},
		} {
			t.Run(e.name+"/"+tc.name, func(t *testing.T) {
				t.Parallel()
				home := t.TempDir()
				r := &kerneltest.Runner{Handle: e.setup(t, home, behavior{refuseLaunch: tc.message})}
				got, err := driver(t, e.name, home, r).Probe(context.Background(), t.TempDir())
				want := allPass
				want.LaunchModelChannel = tc.want
				if err != nil || got != want {
					t.Fatalf("checks = %+v, %v\nwant     %+v", got, err, want)
				}
			})
		}
	}
}

func TestRefuseTellsAnUnknownAgentFromARefusedLaunch(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		message string
		want    launch
	}{
		{"Agent type 'gabo-probe-symlink' not found. Available agents: Explore", launch{unknown: true}},
		{"Unknown agent: gabo-probe-symlink", launch{unknown: true}},
		{"Unknown subagent: gabo-probe-symlink", launch{unknown: true}},
		{"unknown agent_type 'gabo-probe-symlink'", launch{unknown: true}},
		{"agent type is currently not available", launch{unknown: true}},
		{`Error: no subagent named "gabo-probe-symlink". Known: none`, launch{unknown: true}},
		{"- model: unknown field", launch{refused: true, noChannel: true}},
		{"- model: must NOT have additional properties", launch{refused: true, noChannel: true}},
		{"rate limited", launch{refused: true}},
	} {
		tc.want.asked = "m"
		got := launch{asked: "m"}
		if got.refuse(tc.message); got != tc.want {
			t.Errorf("refuse(%q) = %+v, want %+v", tc.message, got, tc.want)
		}
	}
}

func TestCodexKeepsARefusedModelWhenTheSessionRetriesWithoutIt(t *testing.T) {
	t.Parallel()
	parent := rollout{
		calls: map[string]string{
			"1": spawnCall(fakeRun{agent: agentLaunch, asked: "m-two"}),
			"2": spawnCall(fakeRun{agent: agentLaunch}),
			"3": "tools.wait({names: [\"" + agentPointer + "\"]})",
		},
		outputs: map[string]string{"1": refusal["codex"]},
	}
	child := launch{agent: agentLaunch, model: "m-one"}
	got := refusedAgents(parent, []launch{child}, "m-two")
	if want := []launch{{agent: agentLaunch, asked: "m-two", refused: true, noChannel: true}}; !slices.Equal(got, want) {
		t.Fatalf("refusedAgents() = %+v, want %+v", got, want)
	}
}

func TestClaudeBackgroundLaunchIsNoAnswer(t *testing.T) {
	t.Parallel()
	e := parseClaude(jsonl(t,
		m{"type": "assistant", "message": m{"content": []any{m{"type": "tool_use", "id": "1", "input": m{"subagent_type": agentPointer}}}}},
		m{"type": "user", "message": m{"content": []any{m{"type": "tool_result", "tool_use_id": "1", "content": "Async agent launched"}}},
			"tool_use_result": m{"status": "async_launched", "resolvedModel": "x"}}))
	if got := e.phrase(agentPointer, "CANARY-x"); got != enginesprobe.NotRun(reasonNoAnswer) {
		t.Fatalf("pointer = %q, want %q", got, reasonNoAnswer)
	}
}
