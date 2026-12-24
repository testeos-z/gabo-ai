package adapters

import (
	"bytes"
	"errors"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
)

func init() { register(OpenCode{}) }

// OpenCode renders .opencode/agents/<id>.md. Its frontmatter keys are those of
// https://opencode.ai/docs/agents, its permission actions those of
// https://opencode.ai/docs/permissions.
type OpenCode struct{}

var _ agentsbuild.Renderer = OpenCode{}

// openCodeRow is one capability and the permission actions that cover it.
type openCodeRow struct {
	capability string
	actions    []string
}

// openCodeActions is the capability table (S10); an agent's rules follow its
// order. memory names the MCP server of Engram, the only memory server known
// here: a project with another one needs its own row.
var openCodeActions = []openCodeRow{
	{"read", []string{"read"}},
	{"search", []string{"grep", "glob"}},
	{"edit", []string{"edit"}},
	{"shell", []string{"shell"}},
	{"git", []string{"shell"}},
	{"tracker", []string{"shell"}},
	{"repository-host", []string{"shell"}},
	{"memory", []string{"engram_*"}},
	{"web", []string{"webfetch", "websearch"}},
	{"skills", []string{"skill"}},
	{"spawn", []string{"subagent"}},
}

// openCodeHeader is the minimal frontmatter of D3, plus the model of S8.
type openCodeHeader struct {
	Description string         `yaml:"description"`
	Mode        string         `yaml:"mode"`
	Model       string         `yaml:"model,omitempty"`
	Permissions []openCodeRule `yaml:"permissions"`
}

// openCodeRule is one permission rule, written on one line.
type openCodeRule struct{ Action, Resource, Effect string }

// MarshalYAML implements yaml.Marshaler.
func (r openCodeRule) MarshalYAML() (any, error) {
	type plain openCodeRule
	var n yaml.Node
	err := n.Encode(plain(r))
	n.Style = yaml.FlowStyle
	return &n, err
}

// Engine returns the paths and traits of OpenCode.
func (OpenCode) Engine() agentsbuild.Engine {
	return agentsbuild.Engine{Name: "opencode", AgentDir: ".opencode/agents", Ext: ".md", MainSessionFile: true}
}

// Render returns the frontmatter and the body.
func (OpenCode) Render(a agentsbuild.Agent) ([]byte, []string, error) {
	h := openCodeHeader{Description: a.Role, Mode: "subagent"}
	var notes []string
	if a.Main {
		h.Mode = "primary"
	} else {
		h.Permissions, notes = openCodeDeny(a.Tools)
	}
	// A reviewer skill found outside the project never starts a second review
	// (TRD D20). The last matching rule wins, so this one stays last.
	h.Permissions = append(h.Permissions, openCodeRule{"skill", "gabo-reviewer", "deny"})

	// The launch carries the model unless the probe recorded that it cannot (S8).
	if a.LaunchChannel == engineconfig.Fail && a.Model.Model != config.TierSession {
		if strings.Contains(a.Model.Model, "/") {
			h.Model = a.Model.Model
		} else {
			// OpenCode drops an agent whose model has no provider (intent 0035).
			notes = append(notes, "opencode model "+a.Model.Model+" names no provider; not written")
		}
	}

	var b bytes.Buffer
	b.WriteString("---\n")
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := errors.Join(enc.Encode(h), enc.Close()); err != nil {
		return nil, nil, err
	}
	b.WriteString("---\n" + inlineBody(a, OpenCode{}.Engine()))
	return b.Bytes(), notes, nil
}

// openCodeDeny returns a deny rule for each action no capability grants, since
// OpenCode allows by default, and a note for each capability the agent lacks
// but reaches anyway: shell runs git with or without the git capability.
func openCodeDeny(capabilities []string) (rules []openCodeRule, notes []string) {
	var granted []string
	for _, row := range openCodeActions {
		if slices.Contains(capabilities, row.capability) {
			granted = append(granted, row.actions...)
		}
	}
	for _, row := range openCodeActions {
		if slices.Contains(capabilities, row.capability) {
			continue
		}
		for _, action := range row.actions {
			if slices.Contains(granted, action) {
				notes = append(notes, "opencode cannot restrict "+row.capability)
				continue
			}
			if rule := (openCodeRule{action, "*", "deny"}); !slices.Contains(rules, rule) {
				rules = append(rules, rule)
			}
		}
	}
	return rules, notes
}
