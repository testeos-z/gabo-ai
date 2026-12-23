package adapters

import (
	"errors"
	"slices"
	"unicode/utf8"

	"github.com/pelletier/go-toml/v2"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
)

func init() { register(Codex{}) }

// Codex renders .codex/agents/<id>.toml, the custom agent file of Codex.
type Codex struct{}

var _ agentsbuild.Renderer = Codex{}

// codexUnrestricted is the capability table (S10): the capabilities the keys
// of D3 cannot withhold from an agent, which are all of them.
var codexUnrestricted = []string{
	"read", "search", "edit", "shell", "git", "tracker", "repository-host", "memory", "web", "skills", "spawn",
}

// codexFile is the whole file (D3). It has no model: a tier reaches Codex at
// launch, never in the file (S6, S8).
type codexFile struct {
	Name         string `toml:"name"`
	Description  string `toml:"description"`
	Instructions string `toml:"developer_instructions,multiline"`
}

// Engine returns the paths of Codex. Its main session reads AGENTS.md, so it
// has no agent file. MainSessionFiles mirrors metadata.main_session.files
// of gabo-runtime-codex exactly; the core writes the one shared block.
func (Codex) Engine() agentsbuild.Engine {
	return agentsbuild.Engine{Name: "codex", AgentDir: ".codex/agents", Ext: ".toml",
		MainSessionFiles: []string{"AGENTS.override.md", "AGENTS.md"}}
}

// Render returns the TOML file, and a note for each capability the agent lacks
// but reaches anyway.
func (Codex) Render(a agentsbuild.Agent) ([]byte, []string, error) {
	// The encoder would write other bytes as different characters.
	if !utf8.ValidString(a.Role) || !utf8.ValidString(a.Body) {
		return nil, nil, errors.New("the role or the prompt is not valid UTF-8")
	}
	data, err := toml.Marshal(codexFile{Name: a.ID, Description: a.Role, Instructions: inlineBody(a, Codex{}.Engine())})
	if err != nil {
		return nil, nil, err
	}
	var notes []string
	for _, c := range codexUnrestricted {
		if !slices.Contains(a.Tools, c) {
			notes = append(notes, "codex cannot restrict "+c)
		}
	}
	return data, notes, nil
}
