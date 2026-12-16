package outcome

import (
	"encoding/json"
	"errors"
	"strings"
)

// CoderAgents are the agent types of a gabo coder subagent (intent 0040 S27 point 4):
// the code worker (intent 0041 S9) and its alias gabo-coder for one minor release.
var CoderAgents = []string{"gabo-worker-coder", "gabo-coder"}

// PluginNamespace is the Claude Code plugin that ships the gabo coder agent: its coder
// agent type is gabo:gabo-coder.
const PluginNamespace = "gabo"

// stopInput is the part of a Claude Code SubagentStop hook input that the check reads.
// LastAssistantMessage is a pointer so that a missing field is told apart from an
// empty report.
type stopInput struct {
	AgentType            string  `json:"agent_type"`
	StopHookActive       bool    `json:"stop_hook_active"`
	LastAssistantMessage *string `json:"last_assistant_message"`
}

// missingObject is the reason a coder stop is blocked when its final report has no
// outcome object.
const missingObject = "no outcome object in the final report: write the outcome as one fenced toon block, fill gabo outcome new and run gabo outcome validate until it passes"

// missingMessage is the reason a coder stop is blocked when the hook input carries no
// final report to read.
const missingMessage = "the hook input has no last_assistant_message field, so the final report cannot be read"

// Decision is the verdict of one SubagentStop stop.
type Decision struct {
	// Block refuses the stop when it is non-nil.
	Block error
	// Notice is set when the stop goes on although the coder's outcome is still invalid:
	// a second stop after a block (stop_hook_active) is never blocked twice, but it is
	// not passed silently either.
	Notice string
}

// Decide is the session-end rule for a gabo coder (S27 point 4). A stop goes on, with
// no decision, when the input is not a readable hook input, the stopping agent is not
// a gabo coder, or the coder's final report carries a valid outcome object. Otherwise
// the stop is blocked, unless the hook already blocked it once (stop_hook_active): then
// it goes on with a notice, so the check never loops and never passes silently. The
// outcome travels in the final report, so no file, path or environment variable is
// needed.
func Decide(input []byte) Decision {
	var in stopInput
	if json.Unmarshal(input, &in) != nil || !isCoder(in.AgentType) {
		return Decision{}
	}
	reason := invalidReason(in.LastAssistantMessage)
	if reason == "" {
		return Decision{}
	}
	if in.StopHookActive {
		return Decision{Notice: "gabo outcome stop: the coder outcome is still invalid, the stop goes on (stop_hook_active): " + reason}
	}
	return Decision{Block: errors.New(reason)}
}

// StopCheck returns the block of Decide: nil lets the stop go on.
func StopCheck(input []byte) error {
	return Decide(input).Block
}

// invalidReason returns why the final report is not a valid outcome, or "" when it is.
func invalidReason(message *string) string {
	if message == nil {
		return missingMessage
	}
	object, ok := lastFencedTOON(*message)
	if !ok {
		return missingObject
	}
	if err := Validate([]byte(object)); err != nil {
		return err.Error()
	}
	return ""
}

// isCoder reports whether an agent type is the gabo coder, bare or in the gabo plugin's
// namespace (gabo:gabo-coder); another plugin's agent of the same name is not a coder.
func isCoder(agent string) bool {
	for _, c := range CoderAgents {
		if agent == c || agent == PluginNamespace+":"+c {
			return true
		}
	}
	return false
}

// lastFencedTOON returns the body of the last toon fence of text (0041/S1). The fence
// word is matched in any case (```TOON counts).
func lastFencedTOON(text string) (string, bool) {
	var body []string
	var last string
	found, open := false, false
	for _, line := range strings.Split(text, "\n") {
		switch t := strings.TrimSpace(line); {
		case !open && strings.EqualFold(t, "```toon"):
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
