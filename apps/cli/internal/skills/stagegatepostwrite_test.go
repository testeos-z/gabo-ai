package skills

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// stageGatePostDriver loads the plugin like OpenCode does and calls its
// execute.after hook once with the event shape probed on OpenCode 2.4.5
// (intent 0038 findings, "OpenCode execute.after contract"). The hook may
// append to event.result.content; the driver prints the event after the call.
const stageGatePostDriver = `
const [pluginPath, eventJSON] = process.argv.slice(2);
const event = JSON.parse(eventJSON);
const warnings = [];
console.warn = (...a) => warnings.push(a.join(" "));
const mod = await import(pluginPath);
const def = mod.default;
const handlers = {};
const ctx = { location: { directory: process.env.SESSION_DIR }, tool: { hook(name, fn) { handlers[name] = fn; } } };
await def.setup(ctx);
const out = { hooks: Object.keys(handlers), threw: false, message: "", warnings };
const hook = handlers["execute.after"];
if (hook) {
  try {
    await hook(event);
  } catch (e) {
    out.threw = true;
    out.message = String(e && e.message);
  }
}
out.event = event;
process.stdout.write(JSON.stringify(out));
`

type postOpts struct {
	version  bool   // .gabo/VERSION exists in the session directory
	withGabo bool   // a fake gabo is on PATH
	exit     string // the fake gabo's exit status, or "killed"
	out      string // the fake gabo's output
}

type postWriteRun struct {
	Hooks    []string `json:"hooks"`
	Threw    bool     `json:"threw"`
	Message  string   `json:"message"`
	Warnings []string `json:"warnings"`
	Event    struct {
		Result struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
	} `json:"event"`
	session string
	calls   [][]string
	cwds    []string
	engines []string
}

// runStageGatePostWrite runs the execute.after hook once for one event with a
// fake gabo on PATH (or none) and a session directory that may hold .gabo/VERSION.
func runStageGatePostWrite(t *testing.T, node string, event map[string]any, o postOpts) postWriteRun {
	t.Helper()
	dir := t.TempDir()
	plugin := filepath.Join(dir, "gabo-stage-gate.mjs")
	if err := os.WriteFile(plugin, stageGateSource(t), 0o644); err != nil {
		t.Fatal(err)
	}
	driver := filepath.Join(dir, "driver.mjs")
	if err := os.WriteFile(driver, []byte(stageGatePostDriver), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if o.withGabo {
		if err := os.WriteFile(filepath.Join(bin, "gabo"), []byte(fakeGabo), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	session := filepath.Join(dir, "session")
	if err := os.MkdirAll(session, 0o755); err != nil {
		t.Fatal(err)
	}
	if o.version {
		if err := os.MkdirAll(filepath.Join(session, ".gabo"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(session, ".gabo", "VERSION"), []byte("1\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	log := filepath.Join(dir, "argv.log")
	eventJSON, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, driver, plugin, string(eventJSON))
	cmd.WaitDelay = 5 * time.Second
	cmd.Dir = dir
	cmd.Env = []string{"SESSION_DIR=" + session, "PATH=" + bin, "HOME=" + dir, "GABO_ENGINE=claude", "FAKE_GABO_LOG=" + log, "FAKE_GABO_EXIT=" + o.exit, "FAKE_GABO_OUT=" + o.out}
	stdout, err := cmd.Output()
	if ctx.Err() != nil {
		t.Fatalf("node driver timed out after 60s")
	}
	if err != nil {
		var stderr string
		if ee, ok := err.(*exec.ExitError); ok {
			stderr = string(ee.Stderr)
		}
		t.Fatalf("node driver: %v\n%s", err, stderr)
	}
	var r postWriteRun
	if err := json.Unmarshal(stdout, &r); err != nil {
		t.Fatalf("driver output %q: %v", stdout, err)
	}
	r.session = session
	if b, err := os.ReadFile(log); err == nil {
		var cur []string
		for _, l := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
			switch {
			case l == "--":
				r.calls = append(r.calls, cur)
				cur = nil
			case strings.HasPrefix(l, "cwd="):
				r.cwds = append(r.cwds, strings.TrimPrefix(l, "cwd="))
			case strings.HasPrefix(l, "engine="):
				r.engines = append(r.engines, strings.TrimPrefix(l, "engine="))
			case strings.HasPrefix(l, "task="), strings.HasPrefix(l, "outcome="):
			default:
				cur = append(cur, l)
			}
		}
	}
	return r
}

func postWriteEvent(tool string, input map[string]any, status string) map[string]any {
	ev := map[string]any{"tool": tool, "status": status, "input": input, "sessionID": "s", "messageID": "m", "id": "c"}
	if status == "completed" {
		ev["result"] = map[string]any{"output": "ok", "content": []any{map[string]any{"type": "text", "text": "ok"}}}
	} else {
		ev["result"] = nil
		ev["error"] = "File not found"
	}
	return ev
}

func writeEvent(path string) map[string]any {
	return postWriteEvent("write", map[string]any{"path": path, "content": "x\n"}, "completed")
}

const postWriteGabo = "docs/product/intents/0001-x/notes.md"

// The post-write check of an OpenCode write, edit or patch (intent 0038 S2,
// S3, D3; plan T8): after a successful call that touches a gabo path, gabo
// check runs once from execute.after in the session directory; exit 1 appends
// its lines to the result content; any other exit or a signal appends one
// skipped warning; a failed call, a read, a foreign path or a project without
// .gabo/VERSION runs nothing.
func TestStageGatePostWriteCheck(t *testing.T) {
	t.Parallel()
	node := requireNode(t)
	const patch = "*** Begin Patch\n*** Add File: .claude/skills/x/SKILL.md\n+hi\n*** Update File: src/main.go\n@@\n-x\n+y\n*** Update File: gabo.yaml\n@@\n-a\n+b\n*** End Patch"
	cases := []struct {
		name     string
		event    map[string]any
		opts     postOpts
		calls    int
		wantText []string
		forbid   []string
	}{
		{
			name:  "successful write to a gabo path runs gabo check once and leaves the result as it was",
			event: writeEvent(postWriteGabo),
			opts:  postOpts{version: true, withGabo: true, exit: "0"},
			calls: 1,
		},
		{
			name:     "exit 1 appends the failing lines to the result, naming the write",
			event:    postWriteEvent("edit", map[string]any{"path": "gabo.yaml", "oldString": "a", "newString": "b"}, "completed"),
			opts:     postOpts{version: true, withGabo: true, exit: "1", out: "rule R1 failed\nline 2"},
			calls:    1,
			wantText: []string{"gabo check (run after this write) reported problems:", "rule R1 failed", "line 2"},
			forbid:   []string{"revert", "blocked", "undone", "rolled back"},
		},
		{
			name:     "exit 1 with no output says so",
			event:    writeEvent(postWriteGabo),
			opts:     postOpts{version: true, withGabo: true, exit: "1"},
			calls:    1,
			wantText: []string{"gabo check (run after this write) exited 1 with no message"},
			forbid:   []string{"revert", "blocked", "undone", "rolled back"},
		},
		{
			name:     "patch touching several gabo files runs gabo check once",
			event:    postWriteEvent("patch", map[string]any{"patchText": patch}, "completed"),
			opts:     postOpts{version: true, withGabo: true, exit: "1", out: "problem"},
			calls:    1,
			wantText: []string{"problem"},
		},
		{
			name:     "exit 2 appends one skipped warning and never says the write was undone",
			event:    writeEvent(postWriteGabo),
			opts:     postOpts{version: true, withGabo: true, exit: "2", out: "boom"},
			calls:    1,
			wantText: []string{"post-write check skipped", "exit 2", "The write already happened."},
			forbid:   []string{"revert", "blocked", "undone", "rolled back"},
		},
		{
			name:     "a killed gabo is a skipped warning",
			event:    writeEvent(postWriteGabo),
			opts:     postOpts{version: true, withGabo: true, exit: "killed"},
			calls:    1,
			wantText: []string{"post-write check skipped", "killed"},
		},
		{
			name:     "patch deleting a gabo path runs gabo check once",
			event:    postWriteEvent("patch", map[string]any{"patchText": "*** Begin Patch\n*** Delete File: docs/product/intents/0001-x/old.md\n*** Delete File: src/gone.go\n*** End Patch"}, "completed"),
			opts:     postOpts{version: true, withGabo: true, exit: "1", out: "deleted-problem"},
			calls:    1,
			wantText: []string{"deleted-problem"},
		},
		{
			name:  "patch deleting only foreign paths runs nothing",
			event: postWriteEvent("patch", map[string]any{"patchText": "*** Begin Patch\n*** Delete File: src/gone.go\n*** End Patch"}, "completed"),
			opts:  postOpts{version: true, withGabo: true, exit: "1", out: "should not run"},
			calls: 0,
		},
		{
			name:  "a failed call runs nothing",
			event: postWriteEvent("edit", map[string]any{"path": "gabo.yaml", "oldString": "a", "newString": "b"}, "error"),
			opts:  postOpts{version: true, withGabo: true, exit: "1", out: "should not run"},
			calls: 0,
		},
		{
			name:  "a foreign path runs nothing",
			event: writeEvent("src/main.go"),
			opts:  postOpts{version: true, withGabo: true, exit: "1", out: "should not run"},
			calls: 0,
		},
		{
			name:  "an absolute path outside the project runs nothing",
			event: writeEvent("/etc/hosts"),
			opts:  postOpts{version: true, withGabo: true, exit: "1", out: "should not run"},
			calls: 0,
		},
		{
			name:  "a read runs nothing",
			event: postWriteEvent("read", map[string]any{"path": "gabo.yaml"}, "completed"),
			opts:  postOpts{version: true, withGabo: true, exit: "1", out: "should not run"},
			calls: 0,
		},
		{
			name:  "a project without the version marker runs nothing",
			event: writeEvent(postWriteGabo),
			opts:  postOpts{version: false, withGabo: true, exit: "1", out: "should not run"},
			calls: 0,
		},
		{
			name:  "gabo not on PATH runs nothing and adds nothing",
			event: writeEvent(postWriteGabo),
			opts:  postOpts{version: true, withGabo: false},
			calls: 0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := runStageGatePostWrite(t, node, tc.event, tc.opts)
			if !slices.Contains(r.Hooks, "execute.after") {
				t.Fatalf("%s registers hooks %q, want execute.after", stageGatePlugin, r.Hooks)
			}
			if r.Threw {
				t.Fatalf("execute.after threw: %s", r.Message)
			}
			if len(r.calls) != tc.calls {
				t.Fatalf("gabo ran %d times, want %d: %q", len(r.calls), tc.calls, r.calls)
			}
			for i, c := range r.calls {
				if !slices.Equal(c, []string{"check"}) {
					t.Errorf("call %d args %q, want [check]", i, c)
				}
			}
			for i, e := range r.engines {
				if e != "opencode" {
					t.Errorf("call %d GABO_ENGINE %q, want opencode", i, e)
				}
			}
			for i, cwd := range r.cwds {
				want, _ := filepath.EvalSymlinks(r.session)
				got, _ := filepath.EvalSymlinks(cwd)
				if got != want {
					t.Errorf("call %d cwd %q, want the session directory %q", i, got, want)
				}
			}
			content := r.Event.Result.Content
			added := []string{}
			for _, c := range content[min(1, len(content)):] {
				added = append(added, c.Text)
			}
			if len(tc.wantText) == 0 {
				if len(added) != 0 {
					t.Fatalf("result gained %q, want nothing", added)
				}
				return
			}
			if len(added) != 1 {
				t.Fatalf("result gained %d items %q, want one diagnostic", len(added), added)
			}
			for _, want := range tc.wantText {
				if !strings.Contains(added[0], want) {
					t.Errorf("diagnostic %q lacks %q", added[0], want)
				}
			}
			for _, bad := range tc.forbid {
				if strings.Contains(added[0], bad) {
					t.Errorf("diagnostic %q says %q: the write is never reverted or blocked here", added[0], bad)
				}
			}
		})
	}
}
