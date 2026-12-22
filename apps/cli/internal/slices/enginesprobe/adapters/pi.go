package adapters

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

// pi probes Pi with one `pi --mode json` session (Pi docs/json.md). Pi has no
// subagents of its own: the subagent_run tool and its result details come from
// the gentle-pi package (extensions/gentle-agents.ts). Without that package the
// session launches nothing and every check reads "not run".
type pi struct{ cli }

type piEvent struct {
	Type    string `json:"type"`
	CallID  string `json:"toolCallId"`
	IsError bool   `json:"isError"`
	Message struct {
		Role     string `json:"role"`
		Provider string `json:"provider"`
		Model    string `json:"model"`
	} `json:"message"`
	Args struct {
		Agent string `json:"agent"`
		Task  string `json:"task"`
		Model string `json:"model"`
	} `json:"args"`
	Result struct {
		Content json.RawMessage `json:"content"`
		Details struct {
			Error string `json:"error"`
			Agent struct {
				Status string `json:"status"`
				Model  string `json:"model"`
			} `json:"gentleAgents"`
		} `json:"details"`
	} `json:"result"`
}

// Probe runs the four checks in one session on the user's default model.
// --approve trusts the scratch project for this run only and saves nothing
// (Pi docs/security.md).
func (d pi) Probe(ctx context.Context, scratch string) (enginesprobe.Checks, error) {
	c, err := writeAgents(scratch, d.bin, ".pi/agents", ".md", func(name, body string) string {
		return markdownAgent("name: "+name+"\ndescription: gabo engine probe\ntools:\n  - read\n", body)
	})
	if err != nil {
		return enginesprobe.Checks{}, err
	}
	models, err := d.run(ctx, kernel.Command{Dir: scratch, Args: []string{"--list-models"}})
	if err != nil {
		return enginesprobe.Checks{}, err
	}
	alt := ""
	for line := range strings.Lines(string(models)) {
		if f := strings.Fields(line); len(f) > 1 && f[0] != "provider" {
			alt = f[0] + "/" + f[1]
			break
		}
	}
	out, err := d.run(ctx, kernel.Command{Dir: scratch, Args: []string{"--mode", "json", "--approve",
		launchPrompt("subagent_run tool (mode is \"task\")", alt, probeAgents...)}})
	if err != nil {
		return enginesprobe.Checks{}, err
	}
	e := parsePi(out)
	e.alt = alt
	return e.checks(c), nil
}

func parsePi(out []byte) evidence {
	e := evidence{same: equal}
	index := map[string]int{}
	eachLine(out, func(ev piEvent) {
		switch ev.Type {
		case "message_end":
			if m := ev.Message; e.session == "" && m.Role == "assistant" && m.Model != "" {
				e.session = m.Provider + "/" + m.Model
			}
		case "tool_execution_start":
			if ev.Args.Agent != "" {
				index[ev.CallID] = len(e.launches)
				e.launches = append(e.launches, launch{agent: ev.Args.Agent, prompt: ev.Args.Task, asked: ev.Args.Model})
			}
		case "tool_execution_end":
			i, ok := index[ev.CallID]
			if !ok {
				return
			}
			l, text, child := &e.launches[i], textOf(ev.Result.Content), ev.Result.Details.Agent
			l.unknown = ev.Result.Details.Error == "unknown agent"
			// The tool schema takes no extra property: Pi refuses the call.
			l.noChannel = ev.IsError && l.asked != "" && strings.Contains(text, "Validation failed for tool") && strings.Contains(text, "- model:")
			if child.Model != "default" { // gentle-pi's word for "not reported"
				l.model = child.Model
			}
			if child.Status == "completed" && !strings.Contains(text, "(the subagent returned no text)") {
				l.text = text
			}
		}
	})
	return e
}
