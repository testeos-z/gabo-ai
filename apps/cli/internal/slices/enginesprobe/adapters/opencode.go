package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

// opencode probes OpenCode with `opencode run --format json`. Subagents run in
// child sessions, so the child's model and answer come from the session API
// (anomalyco/opencode: packages/cli/src/run/noninteractive.ts,
// packages/core/src/tool/plugin/subagent.ts, packages/protocol/src/groups/session.ts).
type opencode struct{ cli }

type opencodeEvent struct {
	Type      string `json:"type"`
	SessionID string `json:"sessionID"`
	Part      struct {
		Tool  string `json:"tool"`
		State struct {
			Input struct {
				Agent  string `json:"agent"`
				Model  string `json:"model"`
				Prompt string `json:"prompt"`
			} `json:"input"`
			Metadata struct {
				SessionID string `json:"sessionID"`
			} `json:"metadata"`
		} `json:"state"`
	} `json:"part"`
}

// Probe launches three agents in the user's default model, then continues the
// session with the per-launch agent: its model is another one of the same
// provider, known only once the session model is.
func (d opencode) Probe(ctx context.Context, scratch string) (enginesprobe.Checks, error) {
	c, err := writeAgents(scratch, d.bin, ".opencode/agents", ".md", func(_, body string) string {
		return markdownAgent("description: gabo engine probe\nmode: subagent\npermissions:\n"+
			"  - {action: \"*\", resource: \"*\", effect: deny}\n  - {action: read, resource: \"*\", effect: allow}\n", body)
	})
	if err != nil {
		return enginesprobe.Checks{}, err
	}
	// The launching agent can only launch, so it never sees a canary itself.
	main := markdownAgent("description: gabo engine probe\nmode: primary\npermissions:\n"+
		"  - {action: \"*\", resource: \"*\", effect: deny}\n  - {action: subagent, resource: \"gabo-probe-*\", effect: allow}\n",
		"Launch the subagents the user names, exactly as asked.")
	if err := writeFile(scratch+"/.opencode/agents/"+agentMain+".md", main); err != nil {
		return enginesprobe.Checks{}, err
	}
	e := evidence{same: equal}
	if e.loaded, err = d.agents(ctx, scratch); err != nil {
		return enginesprobe.Checks{}, err
	}
	if !slices.ContainsFunc(e.loaded, func(a string) bool { return slices.Contains(probeAgents, a) }) {
		return e.checks(c), nil
	}
	parent, err := d.session(ctx, scratch, &e, launchPrompt("subagent tool", "", agentSymlink, agentInherit, agentPointer))
	if err != nil {
		return enginesprobe.Checks{}, err
	}
	if e.session, err = d.model(ctx, scratch, parent); err != nil {
		return enginesprobe.Checks{}, err
	}
	models, err := d.run(ctx, kernel.Command{Dir: scratch, Args: []string{"models"}})
	if err != nil {
		return enginesprobe.Checks{}, err
	}
	provider, _, _ := strings.Cut(e.session, "/")
	for _, m := range strings.Fields(string(models)) {
		if strings.HasPrefix(m, provider+"/") && m != e.session {
			e.alt = m
			break
		}
	}
	if e.alt != "" {
		if _, err := d.session(ctx, scratch, &e, launchPrompt("subagent tool", e.alt, agentLaunch), "--session", parent); err != nil {
			return enginesprobe.Checks{}, err
		}
	}
	return e.checks(c), nil
}

func (d opencode) agents(ctx context.Context, scratch string) ([]string, error) {
	out, err := d.run(ctx, kernel.Command{Dir: scratch, Args: []string{"debug", "agents"}})
	if err != nil {
		return nil, err
	}
	var list []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(out, &list); err != nil {
		return nil, fmt.Errorf("parse opencode debug agents: %w", err)
	}
	ids := make([]string, 0, len(list))
	for _, a := range list {
		ids = append(ids, a.ID)
	}
	return ids, nil
}

// session runs one prompt, adds its launches to e and returns the session ID.
func (d opencode) session(ctx context.Context, scratch string, e *evidence, prompt string, flags ...string) (string, error) {
	args := slices.Concat([]string{"run", "--format", "json", "--agent", agentMain}, flags, []string{prompt})
	out, err := d.run(ctx, kernel.Command{Dir: scratch, Args: args})
	if err != nil {
		return "", err
	}
	var id string
	var children []string
	first := len(e.launches)
	eachLine(out, func(ev opencodeEvent) {
		if id == "" {
			id = ev.SessionID
		}
		if s := ev.Part.State; ev.Type == "tool_use" && ev.Part.Tool == "subagent" {
			e.launches = append(e.launches, launch{agent: s.Input.Agent, prompt: s.Input.Prompt, asked: s.Input.Model})
			children = append(children, s.Metadata.SessionID)
		}
	})
	if id == "" {
		return "", fmt.Errorf("opencode run reported no session")
	}
	for i, child := range children {
		if child == "" {
			continue // the launch was refused
		}
		l := &e.launches[first+i]
		if l.model, err = d.model(ctx, scratch, child); err != nil {
			return "", err
		}
		if l.text, err = d.answer(ctx, scratch, child); err != nil {
			return "", err
		}
	}
	return id, nil
}

// api reads one session operation into v.
func (d opencode) api(ctx context.Context, scratch, operation, session string, v any) error {
	out, err := d.run(ctx, kernel.Command{Dir: scratch, Args: []string{"api", operation, "--param", "sessionID=" + session}})
	if err != nil {
		return err
	}
	if err := json.Unmarshal(out, v); err != nil {
		return fmt.Errorf("parse opencode %s: %w", operation, err)
	}
	return nil
}

// model returns the session's model as provider/model, or "" when unset.
func (d opencode) model(ctx context.Context, scratch, session string) (string, error) {
	var r struct {
		Data struct {
			Model struct {
				ID       string `json:"id"`
				Provider string `json:"providerID"`
			} `json:"model"`
		} `json:"data"`
	}
	if err := d.api(ctx, scratch, "session.get", session, &r); err != nil || r.Data.Model.ID == "" {
		return "", err
	}
	return r.Data.Model.Provider + "/" + r.Data.Model.ID, nil
}

// answer returns the assistant text of a session.
func (d opencode) answer(ctx context.Context, scratch, session string) (string, error) {
	var r struct {
		Data []struct {
			Type    string          `json:"type"`
			Content json.RawMessage `json:"content"`
		} `json:"data"`
	}
	if err := d.api(ctx, scratch, "session.message.list", session, &r); err != nil {
		return "", err
	}
	var parts []string
	for _, m := range r.Data {
		if m.Type == "assistant" {
			parts = append(parts, textOf(m.Content))
		}
	}
	return strings.Join(parts, "\n"), nil
}
