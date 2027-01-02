package check

import (
	"errors"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// humanWithAgents is validConfig with .claude/agents/ human-only too.
func humanWithAgents() config.Reader {
	return configFiles{projectFile: strings.Replace(validConfig, "human_only_paths: [.github/]", "human_only_paths: [.github/, .claude/agents/]", 1)}
}

// judgeSessionShell judges one shell call of a session with the project at /proj.
func judgeSessionShell(t *testing.T, engine, session, agentID, workDir, command string) ShellVerdict {
	t.Helper()
	s := Settings{Root: "/proj", Layers: layers(), Engine: engine, Session: session}
	v, err := NewUseCase(project(), humanWithAgents(), goodUser(), s).JudgeShell(ShellCall{Command: command, AgentID: agentID, WorkDir: workDir})
	if err != nil {
		t.Fatalf("JudgeShell() error = %v", err)
	}
	return v
}

// judgeSessionWrite judges one file-tool write of a session with the project at /proj.
func judgeSessionWrite(t *testing.T, engine, session, path string) WriteVerdict {
	t.Helper()
	s := Settings{Root: "/proj", Layers: layers(), Engine: engine, Session: session}
	return NewUseCase(project(), humanWithAgents(), goodUser(), s).JudgeWrites([]string{path}, WriteCall{Engine: engine, Session: session, CanAsk: true})
}

// A1 (issue #1514): only an OpenCode main session, which the plugin declares
// with GABO_SESSION=main, is judged as the main session; every other reading
// stays a coder's.
func TestCoderSessionOpenCodeMainOnlyWhenDeclared(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		agentID string
		engine  string
		session string
		want    bool
	}{
		{name: "opencode main", engine: "opencode", session: "main", want: false},
		{name: "opencode child", engine: "opencode", session: "child", want: true},
		{name: "opencode unset", engine: "opencode", want: true},
		{name: "opencode MAIN is not main", engine: "opencode", session: "MAIN", want: true},
		{name: "opencode main with agent id", agentID: "a1", engine: "opencode", session: "main", want: true},
		{name: "pi main", engine: "pi", session: "main", want: false},
		{name: "pi child", engine: "pi", session: "child", want: true},
		{name: "pi unset", engine: "pi", want: true},
		{name: "pi MAIN is not main", engine: "pi", session: "MAIN", want: true},
		{name: "pi main with agent id", agentID: "a1", engine: "pi", session: "main", want: true},
		{name: "unnamed engine main", session: "main", want: true},
		{name: "claude main unchanged", engine: "claude", want: false},
		{name: "claude child unchanged", engine: "claude", session: "child", want: false},
		{name: "codex main unchanged", engine: "codex", session: "main", want: false},
		{name: "claude subagent", agentID: "a1", engine: "claude", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := CoderSession(tt.agentID, tt.engine, tt.session); got != tt.want {
				t.Fatalf("CoderSession(%q, %q, %q) = %v, want %v", tt.agentID, tt.engine, tt.session, got, tt.want)
			}
		})
	}
}

// A1: the same reading through JudgeShell (a shell call) and JudgeWrites (an
// edit of .claude/agents/x.md): the main session runs, a coder is blocked.
func TestOpenCodeMainSessionRebuildsAgentsCoderIsBlocked(t *testing.T) {
	t.Parallel()
	const command = "echo x > .claude/agents/x.md"
	if v := judgeSessionShell(t, "opencode", "main", "", "", command); v.Exit != 0 {
		t.Errorf("shell main session exit = %d, want 0: %s", v.Exit, v.Out)
	}
	if v := judgeSessionShell(t, "opencode", "child", "", "", command); v.Exit != ExitFailed {
		t.Errorf("shell child session exit = %d, want %d", v.Exit, ExitFailed)
	}
	if v := judgeSessionShell(t, "opencode", "", "", "", command); v.Exit != ExitFailed {
		t.Errorf("shell unset session exit = %d, want %d", v.Exit, ExitFailed)
	}
	if v := judgeSessionShell(t, "opencode", "main", "a1", "", command); v.Exit != ExitFailed {
		t.Errorf("shell main session with an agent id exit = %d, want %d", v.Exit, ExitFailed)
	}
	if v := judgeSessionShell(t, "pi", "main", "", "", command); v.Exit != 0 {
		t.Errorf("pi main shell exit = %d, want 0: %s", v.Exit, v.Out)
	}
	if v := judgeSessionShell(t, "pi", "child", "", "", command); v.Exit != ExitFailed {
		t.Errorf("pi child shell exit = %d, want %d", v.Exit, ExitFailed)
	}
	if v := judgeSessionShell(t, "claude", "", "", "", command); v.Exit != 0 {
		t.Errorf("claude main shell exit = %d, want 0 (unchanged)", v.Exit)
	}
	if v := judgeSessionWrite(t, "opencode", "main", ".claude/agents/x.md"); v.Exit != 0 {
		t.Errorf("write main session exit = %d, want 0: %s", v.Exit, v.Out)
	}
	if v := judgeSessionWrite(t, "opencode", "child", ".claude/agents/x.md"); v.Exit != ExitFailed {
		t.Errorf("write child session exit = %d, want %d", v.Exit, ExitFailed)
	}
	if v := judgeSessionWrite(t, "opencode", "", ".claude/agents/x.md"); v.Exit != ExitFailed {
		t.Errorf("write unset session exit = %d, want %d", v.Exit, ExitFailed)
	}
	if v := judgeSessionWrite(t, "pi", "main", ".claude/agents/x.md"); v.Exit != 0 {
		t.Errorf("pi main write exit = %d, want 0: %s", v.Exit, v.Out)
	}
	if v := judgeSessionWrite(t, "pi", "child", ".claude/agents/x.md"); v.Exit != ExitFailed {
		t.Errorf("pi child write exit = %d, want %d", v.Exit, ExitFailed)
	}
}

// Point 2 of issue #1514: the call's workdir starts the relative paths of
// the command; ParseShellCall reads it and a non-string is a usage error.
func TestParseShellCallWorkDir(t *testing.T) {
	t.Parallel()
	got, err := ParseShellCall([]byte(`{"tool_input":{"command":"rm x.md","workdir":"/tmp"}}`))
	if err != nil || got.WorkDir != "/tmp" || got.Command != "rm x.md" {
		t.Fatalf("ParseShellCall(workdir) = %+v, %v; want WorkDir /tmp", got, err)
	}
	got, err = ParseShellCall([]byte(`{"tool_input":{"command":"rm x.md"}}`))
	if err != nil || got.WorkDir != "" {
		t.Fatalf("ParseShellCall(no workdir) = %+v, %v; want no WorkDir", got, err)
	}
	for _, in := range []string{`{"tool_input":{"command":"ls","workdir":5}}`, `{"tool_input":{"command":"ls","workdir":["/tmp"]}}`} {
		if _, err := ParseShellCall([]byte(in)); !errors.Is(err, ErrPreCommandUsage) {
			t.Errorf("ParseShellCall(%s) error = %v, want a usage error", in, err)
		}
	}
}

// Point 2 of issue #1514 (A3): a relative write is judged from the call's
// workdir: outside the repository it is not human-only, inside it is, and an
// unreadable workdir fails closed.
func TestShellWorkDirJudgesRelativePaths(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		workDir string
		command string
		exit    int
	}{
		{name: "outside the repository passes", workDir: "/tmp", command: "echo x > .claude/agents/x.md", exit: 0},
		{name: "relative workdir inside the agents folder blocks rm", workDir: ".claude/agents", command: "rm x.md", exit: ExitFailed},
		{name: "absolute workdir inside the repository blocks", workDir: "/proj/.claude/agents", command: "rm x.md", exit: ExitFailed},
		{name: "unreadable workdir blocks a relative write", workDir: "$X", command: "echo x > a.md", exit: ExitFailed},
		{name: "ordinary folder passes", workDir: "src", command: "echo x > a.md", exit: 0},
		{name: "no workdir keeps the root reading", command: "echo x > .claude/agents/x.md", exit: ExitFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if v := judgeSessionShell(t, "opencode", "child", "", tt.workDir, tt.command); v.Exit != tt.exit {
				t.Fatalf("exit = %d, want %d: %s", v.Exit, tt.exit, v.Out)
			}
		})
	}
}

// humanOnlyRoute names the next step (issue #1514, point 4).
func TestHumanOnlyRouteNamesTheMainSession(t *testing.T) {
	t.Parallel()
	const want = "a human edits this path, or the owner's main session of Claude Code, Codex, OpenCode or Pi does"
	if humanOnlyRoute != want {
		t.Fatalf("humanOnlyRoute = %q, want %q", humanOnlyRoute, want)
	}
}
