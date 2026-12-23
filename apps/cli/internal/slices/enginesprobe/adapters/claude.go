package adapters

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

// claude probes Claude Code with one `claude -p` session in stream-json: the
// init event lists the loaded agents and the session model, and each Agent
// result carries the child's resolvedModel (code.claude.com/docs: sub-agents,
// agent-sdk/typescript AgentOutput, cli-reference).
type claude struct{ cli }

// The Agent tool takes an alias, never a full model ID.
const claudeSession, claudeAlt = "haiku", "sonnet"

var claudeSuffix = regexp.MustCompile(`(\[\w+\]|-\d{8})+$`)

// sameClaudeModel compares model IDs without date or context suffix; an alias
// matches every ID of its family.
func sameClaudeModel(a, b string) bool {
	a, b = claudeSuffix.ReplaceAllString(a, ""), claudeSuffix.ReplaceAllString(b, "")
	return a == b || b == claudeAlt && strings.Contains(a, claudeAlt)
}

type claudeEvent struct {
	Type    string   `json:"type"`
	Subtype string   `json:"subtype"`
	Model   string   `json:"model"`
	Agents  []string `json:"agents"`
	Message struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
	Result json.RawMessage `json:"tool_use_result"`
}

type claudeBlock struct {
	Type  string `json:"type"`
	ID    string `json:"id"`
	Input struct {
		Agent  string `json:"subagent_type"`
		Model  string `json:"model"`
		Prompt string `json:"prompt"`
	} `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	IsError   bool            `json:"is_error"`
	Content   json.RawMessage `json:"content"`
}

// Probe runs the four checks in one session. User settings, hooks and MCP
// servers stay out (--setting-sources project, --strict-mcp-config), so the
// committed result does not depend on who ran it.
func (d claude) Probe(ctx context.Context, scratch string) (enginesprobe.Checks, error) {
	c, err := writeAgents(scratch, d.bin, ".claude/agents", ".md", func(name, body string) string {
		return markdownAgent("name: "+name+"\ndescription: gabo engine probe\ntools: Read\n", body)
	})
	if err != nil {
		return enginesprobe.Checks{}, err
	}
	out, err := d.run(ctx, kernel.Command{
		Dir: scratch,
		Args: []string{"-p", "--output-format", "stream-json", "--verbose", "--setting-sources", "project", "--strict-mcp-config",
			"--no-session-persistence", "--permission-mode", "dontAsk", "--model", claudeSession,
			"--tools", "Agent,Read", "--allowedTools", "Agent,Read"},
		// The session waits for its subagents, and no user default model
		// stands in for the inherited one.
		Env:   []string{"CLAUDE_CODE_DISABLE_BACKGROUND_TASKS=1", "CLAUDE_CODE_SUBAGENT_MODEL=inherit", "CLAUDE_CODE_SUBAGENT_MODEL_FORCE="},
		Stdin: strings.NewReader(launchPrompt("Agent tool", claudeAlt, probeAgents...)),
	})
	if err != nil {
		return enginesprobe.Checks{}, err
	}
	return parseClaude(out).checks(c), nil
}

func parseClaude(out []byte) evidence {
	e := evidence{alt: claudeAlt, same: sameClaudeModel}
	index := map[string]int{}
	eachLine(out, func(ev claudeEvent) {
		if ev.Type == "system" && ev.Subtype == "init" {
			e.session, e.loaded = ev.Model, ev.Agents
			return
		}
		var blocks []claudeBlock
		if json.Unmarshal(ev.Message.Content, &blocks) != nil {
			return
		}
		for _, b := range blocks {
			if b.Type == "tool_use" && b.Input.Agent != "" {
				index[b.ID] = len(e.launches)
				e.launches = append(e.launches, launch{agent: b.Input.Agent, prompt: b.Input.Prompt, asked: b.Input.Model})
			}
			i, ok := index[b.ToolUseID]
			if b.Type != "tool_result" || !ok {
				continue
			}
			if b.IsError {
				e.launches[i].refuse(textOf(b.Content))
				continue
			}
			var r struct {
				Status  string          `json:"status"`
				Model   string          `json:"resolvedModel"`
				Content json.RawMessage `json:"content"`
			}
			if json.Unmarshal(ev.Result, &r) != nil || r.Content == nil && r.Status != "async_launched" {
				r.Content = b.Content
			}
			e.launches[i].model, e.launches[i].text = r.Model, textOf(r.Content)
		}
	})
	return e
}
