package adapters

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
)

func init() { register(Claude{}) }

// Claude renders .claude/agents/<id>.md. Its frontmatter keys and tool names
// are those of https://code.claude.com/docs/en/sub-agents.
type Claude struct{}

var _ agentsbuild.Renderer = Claude{}

// claudeRow is one capability and the Claude Code tools that grant it.
type claudeRow struct {
	capability string
	tools      []string
}

// claudeTools is the capability table (S10); an agent's tools line follows its
// order. memory names the MCP server of Engram, the only memory server known
// here: a project with another one needs its own row.
var claudeTools = []claudeRow{
	{"read", []string{"Read"}},
	{"search", []string{"Grep", "Glob"}},
	{"edit", []string{"Edit", "Write"}},
	{"shell", []string{"Bash"}},
	{"git", []string{"Bash"}},
	{"tracker", []string{"Bash"}},
	{"repository-host", []string{"Bash"}},
	{"memory", []string{"mcp__engram__*"}},
	{"web", []string{"WebFetch", "WebSearch"}},
	{"skills", []string{"Skill"}},
	{"spawn", []string{"Agent"}},
}

// claudeHeader is the minimal frontmatter of D3. Model is always "inherit": a
// tier reaches Claude at launch, never in the file (S6, S8).
type claudeHeader struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Model       string   `yaml:"model"`
	Tools       string   `yaml:"tools,omitempty"`
	Skills      []string `yaml:"skills,omitempty"`
}

// Engine returns the paths and traits of Claude Code.
func (Claude) Engine() agentsbuild.Engine {
	return agentsbuild.Engine{Name: "claude", AgentDir: ".claude/agents", Ext: ".md", SkillsInHeader: true, MainSessionFile: true}
}

// Render returns the frontmatter and the body. The main session has no tools
// key, which leaves it every tool.
func (Claude) Render(a agentsbuild.Agent) ([]byte, []string, error) {
	h := claudeHeader{Name: a.ID, Description: a.Role, Model: "inherit", Skills: a.Skills}
	var notes []string
	if !a.Main {
		tools, open, err := claudeGrant(a.Tools)
		if err != nil {
			return nil, nil, err
		}
		h.Tools = strings.Join(tools, ", ")
		for _, c := range open {
			notes = append(notes, "claude cannot restrict "+c)
		}
	}
	var b bytes.Buffer
	b.WriteString("---\n")
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := errors.Join(enc.Encode(h), enc.Close()); err != nil {
		return nil, nil, err
	}
	b.WriteString("---\n" + inlineBody(a, Claude{}.Engine()))
	return b.Bytes(), notes, nil
}

// claudeGrant returns the tools of the capabilities, each once, and the
// capabilities the agent lacks but reaches anyway, because one it has grants
// the same tools: Bash runs git with or without the git capability.
func claudeGrant(capabilities []string) (tools, open []string, err error) {
	// Claude Code gives every tool to an agent file without a tools key.
	if len(capabilities) == 0 {
		return nil, nil, errors.New("no tools: Claude Code would grant all of them")
	}
	for _, c := range capabilities {
		if !slices.ContainsFunc(claudeTools, func(row claudeRow) bool { return row.capability == c }) {
			return nil, nil, fmt.Errorf("capability %q has no Claude Code tool", c)
		}
	}
	for _, row := range claudeTools {
		if !slices.Contains(capabilities, row.capability) {
			continue
		}
		for _, tool := range row.tools {
			if !slices.Contains(tools, tool) {
				tools = append(tools, tool)
			}
		}
	}
	for _, row := range claudeTools {
		granted := !slices.ContainsFunc(row.tools, func(tool string) bool { return !slices.Contains(tools, tool) })
		if granted && !slices.Contains(capabilities, row.capability) {
			open = append(open, row.capability)
		}
	}
	return tools, open, nil
}
