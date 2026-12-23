package adapters

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

// codex probes Codex with one `codex exec --json` session. The event stream
// carries no child model, so the evidence is the session rollouts Codex saves
// under CODEX_HOME/sessions (openai/codex: exec/src/exec_events.rs,
// protocol/src/protocol.rs SessionMeta, core/src/agent/role.rs).
type codex struct {
	cli
	home string // CODEX_HOME; read, never written
}

// Trusted reads the saved trust decision the way Codex does: the directory
// first, then its Git root; the first saved decision wins
// (openai/codex: config/src/loader/mod.rs decision_for_dir). An untrusted
// project loads no .codex/agents. It never passes --trust, which would save.
func (d codex) Trusted(_ context.Context, scratch string) (bool, error) {
	b, err := os.ReadFile(filepath.Join(d.home, "config.toml"))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var cfg struct {
		Projects map[string]struct {
			TrustLevel string `toml:"trust_level"`
		} `toml:"projects"`
	}
	if toml.Unmarshal(b, &cfg) != nil {
		return false, errors.New("the Codex config.toml does not parse") // the parser error quotes the file
	}
	dirs := []string{scratch}
	for dir := scratch; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			dirs = append(dirs, dir)
			break
		}
		if dir == filepath.Dir(dir) {
			break
		}
	}
	for _, dir := range dirs {
		keys := []string{dir}
		if real, err := filepath.EvalSymlinks(dir); err == nil {
			keys = append(keys, real)
		}
		for _, k := range keys {
			if p := cfg.Projects[k]; p.TrustLevel != "" {
				return p.TrustLevel == "trusted", nil
			}
		}
	}
	return false, nil
}

// Probe runs the four checks in one read-only session.
func (d codex) Probe(ctx context.Context, scratch string) (enginesprobe.Checks, error) {
	c, err := writeAgents(scratch, d.bin, ".codex/agents", ".toml", func(name, body string) string {
		return fmt.Sprintf("name = %q\ndescription = \"gabo engine probe\"\ndeveloper_instructions = %q\n", name, body)
	})
	if err != nil {
		return enginesprobe.Checks{}, err
	}
	e := evidence{same: equal}
	args := []string{"exec", "--json", "--sandbox", "read-only", "--skip-git-repo-check"}
	if models := d.models(); len(models) > 1 {
		args = append(args, "--model", models[0])
		e.alt = models[1]
	}
	tool := "spawn_agent tool (agent_type is the subagent name, fork_turns is \"none\")"
	start := time.Now()
	out, err := d.run(ctx, kernel.Command{Dir: scratch, Args: append(args, launchPrompt(tool, e.alt, probeAgents...))})
	if err != nil {
		return enginesprobe.Checks{}, err
	}
	var thread string
	eachLine(out, func(ev struct {
		Type     string `json:"type"`
		ThreadID string `json:"thread_id"`
	}) {
		if ev.Type == "thread.started" {
			thread = ev.ThreadID
		}
	})
	if thread == "" {
		return enginesprobe.Checks{}, errors.New("codex exec reported no thread")
	}
	if err := d.collect(&e, thread, start); err != nil {
		return enginesprobe.Checks{}, err
	}
	return e.checks(c), nil
}

// models lists the models Codex offers the user, from its own cache.
func (d codex) models() []string {
	b, err := os.ReadFile(filepath.Join(d.home, "models_cache.json"))
	if err != nil {
		return nil
	}
	var cache struct {
		Models []struct {
			Slug       string `json:"slug"`
			Visibility string `json:"visibility"`
		} `json:"models"`
	}
	if json.Unmarshal(b, &cache) != nil {
		return nil
	}
	var out []string
	for _, m := range cache.Models {
		if m.Visibility == "list" {
			out = append(out, m.Slug)
		}
	}
	return out
}

type rolloutLine struct {
	Type    string `json:"type"`
	Payload struct {
		Type      string          `json:"type"`
		ID        string          `json:"id"`
		Parent    string          `json:"parent_thread_id"`
		Role      string          `json:"agent_role"`
		Model     string          `json:"model"`
		Answer    string          `json:"last_agent_message"`
		CallID    string          `json:"call_id"`
		Input     string          `json:"input"`     // custom_tool_call
		Arguments string          `json:"arguments"` // function_call
		Output    json.RawMessage `json:"output"`
	} `json:"payload"`
}

// rollout is one saved thread.
type rollout struct {
	id, parent, role, model, answer string
	calls, outputs                  map[string]string // by call ID
	shell                           string            // every tool output, in order
}

func parseRollout(b []byte) rollout {
	r := rollout{calls: map[string]string{}, outputs: map[string]string{}}
	eachLine(b, func(l rolloutLine) {
		p := l.Payload
		switch {
		case l.Type == "session_meta" && r.id == "":
			r.id, r.parent, r.role = p.ID, p.Parent, p.Role
		case l.Type == "turn_context":
			r.model = p.Model
		case p.Type == "task_complete":
			r.answer = p.Answer
		case p.Type == "custom_tool_call" || p.Type == "function_call":
			r.calls[p.CallID] = p.Input + p.Arguments
		case p.Type == "custom_tool_call_output" || p.Type == "function_call_output":
			r.outputs[p.CallID] = textOf(p.Output)
			r.shell += r.outputs[p.CallID] + "\n"
		}
	})
	return r
}

// collect reads the rollouts written since start: the session's own and those
// of its children.
func (d codex) collect(e *evidence, thread string, start time.Time) error {
	var parent rollout
	err := filepath.WalkDir(filepath.Join(d.home, "sessions"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".jsonl" {
			return err
		}
		info, err := entry.Info()
		if err != nil || info.ModTime().Before(start.Add(-time.Minute)) {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		switch r := parseRollout(b); {
		case r.id == thread:
			parent = r
		case r.parent == thread:
			e.launches = append(e.launches, launch{agent: r.role, model: r.model, text: r.answer, shell: r.shell})
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("read the codex session rollouts: %w", err)
	}
	e.session = parent.model
	for i := range e.launches {
		l := &e.launches[i]
		for _, call := range parent.calls {
			if !strings.Contains(call, l.agent) {
				continue
			}
			l.prompt += call
			if m := spawnModel(call, l.agent, e.alt); m != "" {
				l.asked = m
			}
		}
	}
	e.launches = append(e.launches, refusedAgents(parent, e.launches, e.alt)...)
	return nil
}

var modelArg = regexp.MustCompile(`\bmodel["']?\s*:\s*["']([^"']+)`)

// spawnModel returns the model a tool call passes to an agent, or "". One call
// may be a script with several spawns, so each spawn is read alone. alt found
// near the agent without a model argument (a loop) counts as passed: the check
// then reads "not run", never a result it did not prove.
func spawnModel(call, agent, alt string) string {
	for _, spawn := range strings.Split(call, "spawn_agent") {
		if !strings.Contains(spawn, agent) {
			continue
		}
		if m := modelArg.FindStringSubmatch(spawn); m != nil {
			return m[1]
		}
		if alt != "" && strings.Contains(spawn, alt) {
			return alt
		}
	}
	return ""
}

// refusedAgents returns the spawns Codex refused. A refused model parameter
// counts even if the session then launched the agent without it. Any other error
// may not name the agent, so it counts only for a call with one childless agent.
func refusedAgents(parent rollout, children []launch, alt string) []launch {
	var out []launch
	for id, call := range parent.calls {
		if !strings.Contains(call, "agent_type") {
			continue // not a spawn
		}
		l := launch{agent: agentLaunch, asked: spawnModel(call, agentLaunch, alt)}
		if l.refuse(parent.outputs[id]); l.noChannel {
			out = append(out, l)
			continue
		}
		var childless []string
		for _, a := range probeAgents {
			if strings.Contains(call, a) && !slices.ContainsFunc(children, func(l launch) bool { return l.agent == a }) {
				childless = append(childless, a)
			}
		}
		if len(childless) != 1 {
			continue
		}
		l = launch{agent: childless[0], asked: spawnModel(call, childless[0], alt)}
		l.refuse(parent.outputs[id])
		out = append(out, l)
	}
	return out
}
