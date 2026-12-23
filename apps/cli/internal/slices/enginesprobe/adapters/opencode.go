package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

// opencode probes OpenCode with `opencode run --format json`. Subagents run in
// child sessions, so the child's model and answer come from its messages
// (anomalyco/opencode: packages/cli/src/run/noninteractive.ts,
// packages/core/src/tool/plugin/subagent.ts, packages/protocol/src/groups/session.ts).
//
// Surface as OpenCode 2.6.6 records it (live probe, intent 0047 T21): the child
// session ID is at state.metadata.metadata.sessionID; the model is on each
// assistant message (session.get carries none); messages list newest first in
// pages (cursor.next, limit); a background subagent may still run when run exits,
// and its newest message is "idle" once it has finished.
type opencode struct{ cli }

type opencodeEvent struct {
	Type      string `json:"type"`
	SessionID string `json:"sessionID"`
	Part      struct {
		Tool  string `json:"tool"`
		State struct {
			Status string `json:"status"`
			Error  string `json:"error"`
			Input  struct {
				Agent  string `json:"agent"`
				Model  string `json:"model"`
				Prompt string `json:"prompt"`
			} `json:"input"`
			Metadata struct {
				Metadata struct {
					SessionID string `json:"sessionID"`
				} `json:"metadata"`
			} `json:"metadata"`
		} `json:"state"`
	} `json:"part"`
}

// ocMessage is one message of session.message.list.
type ocMessage struct {
	Type   string `json:"type"`
	Finish string `json:"finish"`
	Model  struct {
		ID       string `json:"id"`
		Provider string `json:"providerID"`
	} `json:"model"`
	Content json.RawMessage `json:"content"`
}

var (
	// childWait bounds how long a probe waits for a background subagent after
	// its parent session ended.
	childWait = 3 * time.Minute
)

const (
	messagePage = 100 // messages asked per page
	maxPages    = 50  // a safety bound on the cursor walk
)

// Probe launches three agents in the user's default model, then continues the
// session with the per-launch agent: its model must differ from the
// session model, known only then.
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
	e.alt = otherModel(strings.Fields(string(models)), e.session)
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
			l := launch{agent: s.Input.Agent, prompt: s.Input.Prompt, asked: s.Input.Model}
			if s.Status == "error" {
				l.refuse(s.Error)
			}
			e.launches = append(e.launches, l)
			children = append(children, s.Metadata.Metadata.SessionID)
		}
	})
	if id == "" {
		return "", fmt.Errorf("opencode run reported no session")
	}
	wait, cancel := context.WithTimeout(ctx, childWait)
	defer cancel()
	for i, child := range children {
		if child == "" {
			continue // the launch was refused
		}
		l := &e.launches[first+i]
		msgs, unsettled, err := d.settle(ctx, wait, scratch, child)
		if err != nil {
			return "", err
		}
		switch {
		case unsettled != "":
			l.unsettled = unsettled
		case failed(msgs):
			l.errored = true
		default:
			l.model = sessionModel(msgs)
			l.text = answerOf(msgs)
		}
	}
	return id, nil
}

// messages returns every message of a session, newest first, walking the cursor.
func (d opencode) messages(ctx context.Context, scratch, session string) ([]ocMessage, error) {
	var all []ocMessage
	cursor := ""
	for range maxPages {
		args := []string{"api", "session.message.list", "--param", "sessionID=" + session, "--param", "limit=" + strconv.Itoa(messagePage)}
		if cursor != "" {
			args = append(args, "--param", "cursor="+cursor)
		}
		out, err := d.run(ctx, kernel.Command{Dir: scratch, Args: args})
		if err != nil {
			return nil, err
		}
		var r struct {
			Data   []ocMessage `json:"data"`
			Cursor struct {
				Next string `json:"next"`
			} `json:"cursor"`
		}
		if err := json.Unmarshal(out, &r); err != nil {
			return nil, fmt.Errorf("parse opencode session.message.list: %w", err)
		}
		all = append(all, r.Data...)
		if r.Cursor.Next == "" || len(r.Data) == 0 {
			break
		}
		cursor = r.Cursor.Next
	}
	return all, nil
}

// settle waits once for a child to finish, through OpenCode's own blocking
// wait (experimental.session.wait: it returns at once when the session is
// idle). wait carries the probe's one budget for all children (childWait), so
// the total wait cannot stack. After a finished wait the child's messages are
// read once. A failed or timed-out wait returns the reason the child is not read.
func (d opencode) settle(ctx, wait context.Context, scratch, session string) ([]ocMessage, string, error) {
	_, err := d.run(wait, kernel.Command{Dir: scratch, Args: []string{"api", "experimental.session.wait", "--param", "sessionID=" + session}})
	switch {
	case wait.Err() == context.DeadlineExceeded:
		return nil, reasonTimedOut, nil
	case err != nil || wait.Err() != nil || ctx.Err() != nil:
		return nil, reasonWaitFailed, nil
	}
	msgs, err := d.messages(ctx, scratch, session)
	if err != nil {
		return nil, "", err
	}
	return msgs, "", nil
}

// failed reports whether the newest assistant message of a child ended in error.
func failed(msgs []ocMessage) bool {
	for _, m := range msgs {
		if m.Type == "assistant" {
			return m.Finish == "error"
		}
	}
	return false
}

// sessionModel returns the model of the newest assistant message as
// provider/model, or "" when none names one.
func sessionModel(msgs []ocMessage) string {
	for _, m := range msgs {
		if m.Type == "assistant" && m.Model.ID != "" {
			return m.Model.Provider + "/" + m.Model.ID
		}
	}
	return ""
}

// answerOf returns the text of the assistant messages, oldest first.
func answerOf(msgs []ocMessage) string {
	var parts []string
	for i := len(msgs) - 1; i >= 0; i-- {
		if m := msgs[i]; m.Type == "assistant" {
			if t := textOf(m.Content); t != "" {
				parts = append(parts, t)
			}
		}
	}
	return strings.Join(parts, "\n")
}

// model returns the session's model as provider/model, or "" when unset.
func (d opencode) model(ctx context.Context, scratch, session string) (string, error) {
	msgs, err := d.messages(ctx, scratch, session)
	if err != nil {
		return "", err
	}
	return sessionModel(msgs), nil
}

// answer returns the assistant text of a session.
func (d opencode) answer(ctx context.Context, scratch, session string) (string, error) {
	msgs, err := d.messages(ctx, scratch, session)
	if err != nil {
		return "", err
	}
	return answerOf(msgs), nil
}
