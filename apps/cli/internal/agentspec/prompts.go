package agentspec

import (
	"bytes"
	"errors"
	"io/fs"
	"path"
)

// Capabilities is the engine-neutral vocabulary of the agents.yaml tools
// field (intent 0047 S10): spawn means the agent may launch subagents.
var Capabilities = []string{"read", "search", "edit", "shell", "git", "tracker", "repository-host", "memory", "web", "skills", "spawn"}

// PromptsDir is the project directory of the canonical prompts (intent 0047
// S1, D11): outside .agents/, so no engine discovers them as agents, and
// outside the skill tree, so none loads them as skills.
const PromptsDir = ".gabo/agents"

// Prompt is the canonical prompt file of the agent, relative to PromptsDir:
// named after its template, so an alias reads its target's prompt and the
// profile workers share one.
func (a Agent) Prompt() string { return path.Base(a.Template) }

// Prompt is the canonical prompt file of the main session, relative to
// PromptsDir.
func (m MainSessionEntry) Prompt() string { return path.Base(m.Template) }

// Problems a canonical prompt can have.
const (
	ProblemMissing    = "canonical prompt missing"
	ProblemSlot       = "slot left in canonical prompt"
	ProblemUnreadable = "canonical prompt unreadable"
)

// PromptProblem is one canonical prompt finding: File is relative to
// PromptsDir, Problem one of the Problem constants.
type PromptProblem struct {
	File    string
	Problem string
}

// CheckPrompts requires the canonical prompt of every spec agent and of the
// main session in prompts (rooted at PromptsDir), each checked once in spec
// order, and reports a prompt that still holds a {{ slot or cannot be read.
func CheckPrompts(prompts fs.FS, spec Spec) []PromptProblem {
	var files []string
	for _, a := range spec.Agents {
		files = append(files, a.Prompt())
	}
	if m := spec.MainSession; m != nil {
		files = append(files, m.Prompt())
	}
	var out []PromptProblem
	seen := map[string]bool{}
	for _, f := range files {
		if seen[f] {
			continue
		}
		seen[f] = true
		b, err := fs.ReadFile(prompts, f)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			out = append(out, PromptProblem{File: f, Problem: ProblemMissing})
		case err != nil:
			out = append(out, PromptProblem{File: f, Problem: ProblemUnreadable + ": " + err.Error()})
		case bytes.Contains(b, []byte("{{")):
			out = append(out, PromptProblem{File: f, Problem: ProblemSlot})
		}
	}
	return out
}
