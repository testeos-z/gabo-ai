package outcome

import (
	"encoding/json"
	"errors"
	"strings"
)

// CoderAgent is the agent type of a gabo coder subagent (intent 0040 S27 point 4).
const CoderAgent = "gabo-coder"

// stopInput is the part of a Claude Code SubagentStop hook input that the check reads.
type stopInput struct {
	AgentType            string `json:"agent_type"`
	StopHookActive       bool   `json:"stop_hook_active"`
	LastAssistantMessage string `json:"last_assistant_message"`
}

// missingObject is the reason a coder stop is blocked when its final report has no
// outcome object.
const missingObject = "no outcome object in the final report: write the outcome as one fenced toon block, fill gabo outcome new and run gabo outcome validate until it passes"

// StopCheck is the session-end rule for a gabo coder (S27 point 4). It returns nil
// when the stop may go on: the input is not a readable hook input, the stopping agent
// is not a gabo coder (a plugin-namespaced name counts as a coder), the hook already
// blocked once (stop_hook_active, so the check never loops), or the coder's final
// report carries a valid outcome object. Otherwise it returns the reason to block.
// The outcome travels in the final report, so no file, path or environment variable
// is needed.
func StopCheck(input []byte) error {
	var in stopInput
	if json.Unmarshal(input, &in) != nil {
		return nil
	}
	if !isCoder(in.AgentType) || in.StopHookActive {
		return nil
	}
	object, ok := lastFencedTOON(in.LastAssistantMessage)
	if !ok {
		return errors.New(missingObject)
	}
	return Validate([]byte(object))
}

// isCoder reports whether an agent type is the gabo coder, with or without a plugin
// namespace (gabo:gabo-coder).
func isCoder(agent string) bool {
	return agent == CoderAgent || strings.HasSuffix(agent, ":"+CoderAgent)
}

// lastFencedTOON returns the body of the last ```toon fence of text (0041/S1).
func lastFencedTOON(text string) (string, bool) {
	var body []string
	var last string
	found, open := false, false
	for _, line := range strings.Split(text, "\n") {
		switch t := strings.TrimSpace(line); {
		case !open && t == "```toon":
			open, body = true, nil
		case open && t == "```":
			open = false
			last, found = strings.Join(body, "\n"), true
		case open:
			body = append(body, line)
		}
	}
	return last, found
}
