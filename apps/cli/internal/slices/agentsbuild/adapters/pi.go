package adapters

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"gopkg.in/yaml.v3"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
)

func init() { register(Pi{}) }

// Pi renders .pi/agents/<id>.md and keeps the gabo entries of
// .pi/subagents.json (intent 0047 S6, S9, S10, D3, D6, D7). The agent file
// carries only the keys the subagent package reads (name, description,
// tools) and no model: Pi has no per-launch model channel, so a resolved
// team model reaches it through model_profiles instead.
type Pi struct{}

var _ agentsbuild.Renderer = Pi{}
var _ agentsbuild.SharedRenderer = Pi{}

// piSubagentsPath is the one file Pi shares with the user (S9).
const piSubagentsPath = ".pi/subagents.json"

// piRow is one capability and the Pi tools that grant it.
type piRow struct {
	capability string
	tools      []string
}

// piTools is the capability table (S10); an agent's tools list follows its
// order. memory names the Engram extension tools of the files gabo built
// before this intent: a project with another memory server needs its own
// row. spawn grants nothing: a file of .pi/agents runs as a subagent, and
// no subagent ever has a subagent_* tool (the gabo-runtime-pi table of
// intent 0013: no capability row names one).
var piTools = []piRow{
	{"read", []string{"read"}},
	{"search", []string{"grep", "find", "ls"}},
	{"edit", []string{"edit", "write"}},
	{"shell", []string{"bash"}},
	{"git", []string{"bash"}},
	{"tracker", []string{"bash"}},
	{"repository-host", []string{"bash"}},
	{"memory", []string{"mem_search", "mem_save", "mem_update", "mem_get_observation"}},
	{"web", []string{"web_search", "fetch_content"}},
	{"skills", []string{"read"}},
	{"spawn", nil},
}

// piHeader is the minimal frontmatter of D3. There is no model key (S6)
// and no skills key: the pointer line names the skills (D3).
type piHeader struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Tools       []string `yaml:"tools,omitempty"`
}

// Engine returns the paths and traits of Pi. Its main session reads an
// instructions file, so it has no main-session agent file. MainSessionFiles
// mirrors metadata.main_session.files of gabo-runtime-pi exactly; the core
// writes the one block it shares with Codex (intent 0047 T14).
func (Pi) Engine() agentsbuild.Engine {
	return agentsbuild.Engine{Name: "pi", AgentDir: ".pi/agents", Ext: ".md", SharedFiles: []string{piSubagentsPath},
		MainSessionFiles: []string{"AGENTS.override.md", "AGENTS.md", "CLAUDE.md"}}
}

// Render returns the frontmatter and the body. The main session has no
// tools key, which leaves it every tool.
func (Pi) Render(a agentsbuild.Agent) ([]byte, []string, error) {
	h := piHeader{Name: a.ID, Description: a.Role}
	var notes []string
	if !a.Main {
		tools, open, err := piGrant(a.Tools)
		if err != nil {
			return nil, nil, err
		}
		h.Tools = tools
		notes = append(notes, open...)
		if slices.Contains(a.Tools, "spawn") {
			notes = append(notes, "pi cannot grant spawn to a subagent")
		}
	}
	var b bytes.Buffer
	b.WriteString("---\n")
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := errors.Join(enc.Encode(h), enc.Close()); err != nil {
		return nil, nil, err
	}
	b.WriteString("---\n" + inlineBody(a, Pi{}.Engine()))
	return b.Bytes(), notes, nil
}

// piGrant returns the tools of the capabilities, each once, and the
// capabilities the agent lacks but reaches anyway, because one it has
// grants the same tools: bash runs git with or without the git capability,
// and read reads a skill file with or without the skills capability.
func piGrant(capabilities []string) (tools, open []string, err error) {
	// Pi gives every tool to an agent file without a tools key.
	if len(capabilities) == 0 {
		return nil, nil, errors.New("no tools: Pi would grant all of them")
	}
	for _, c := range capabilities {
		if !slices.ContainsFunc(piTools, func(row piRow) bool { return row.capability == c }) {
			return nil, nil, fmt.Errorf("capability %q has no Pi tool", c)
		}
	}
	for _, row := range piTools {
		if !slices.Contains(capabilities, row.capability) {
			continue
		}
		for _, tool := range row.tools {
			if !slices.Contains(tools, tool) {
				tools = append(tools, tool)
			}
		}
	}
	// A capability list that maps to no tool (spawn alone) would omit the
	// tools key, and Pi would grant every tool instead: refuse it too.
	if len(tools) == 0 {
		return nil, nil, errors.New("no tools: Pi would grant all of them")
	}
	for _, row := range piTools {
		if len(row.tools) == 0 || slices.Contains(capabilities, row.capability) {
			continue
		}
		if slices.ContainsFunc(row.tools, func(tool string) bool { return !slices.Contains(tools, tool) }) {
			continue
		}
		open = append(open, "pi cannot restrict "+row.capability)
	}
	return tools, open, nil
}

// RenderShared returns the whole new .pi/subagents.json. An entry of
// model_profiles is a gabo default only while its bytes are the ones the lock
// recorded for that agent (intent 0047 S9, owner answer L8): then the team
// model of the agent replaces it, or removes it when the agent is at session.
// Any other entry is local: it is kept byte for byte, and the team model only
// fills an agent with no entry. Every other key and every non-gabo entry keeps
// its exact bytes. One lock entry per gabo entry written.
func (Pi) RenderShared(agents []agentsbuild.Agent, current map[string]agentsbuild.Node, lock []agentslock.Row) ([]agentsbuild.SharedFile, []string, error) {
	top := map[string]json.RawMessage{}
	profiles := map[string]json.RawMessage{}
	if node, ok := current[piSubagentsPath]; ok {
		if node.Link != "" {
			return nil, nil, fmt.Errorf("%s is a symlink to %q; replace it with a regular file gabo can merge", piSubagentsPath, node.Link)
		}
		trimmed := bytes.TrimSpace(node.Data)
		if len(trimmed) > 0 {
			if trimmed[0] != '{' {
				return nil, nil, fmt.Errorf("%s: top level is not a JSON object", piSubagentsPath)
			}
			if err := json.Unmarshal(trimmed, &top); err != nil {
				return nil, nil, fmt.Errorf("%s: %w", piSubagentsPath, err)
			}
		}
		if raw, ok := top[piSubagentsPathKey]; ok {
			if value := bytes.TrimSpace(raw); len(value) == 0 || value[0] != '{' {
				return nil, nil, fmt.Errorf("%s: model_profiles is not a JSON object", piSubagentsPath)
			}
			if err := json.Unmarshal(raw, &profiles); err != nil {
				return nil, nil, fmt.Errorf("%s: model_profiles: %w", piSubagentsPath, err)
			}
			delete(top, piSubagentsPathKey)
		}
	}
	// The lock hash of each gabo entry of the last build, by agent id.
	written := map[string]string{}
	for _, r := range lock {
		if r.Path == piSubagentsPath && r.Engine == "pi" {
			written[r.Agent] = r.SHA256
		}
	}
	// An entry the lock does not vouch for is local (S9): it is never changed
	// or removed, and the team model does not replace it. With no lock row
	// nothing is vouched for, so a pre-lock entry is kept too.
	gabo := func(id string) bool {
		raw, ok := profiles[id]
		hash, vouched := written[id]
		return ok && vouched && agentslock.Hash(raw) == hash
	}
	// Entries are built in agent order, so lock rows follow the spec.
	modeled := map[string][]byte{}
	for _, a := range agents {
		if _, ok := profiles[a.ID]; ok && !gabo(a.ID) {
			continue
		}
		if a.Model.Model == "" || a.Model.Model == config.TierSession {
			delete(profiles, a.ID)
			continue
		}
		modeled[a.ID] = piProfileEntry(a.Model.Model)
	}
	for id, raw := range modeled {
		profiles[id] = raw
	}
	var entries []agentsbuild.Entry
	for _, a := range agents {
		if raw, ok := modeled[a.ID]; ok {
			entries = append(entries, agentsbuild.Entry{Agent: a.ID, Data: raw})
		}
	}
	file := agentsbuild.SharedFile{Path: piSubagentsPath, Entries: entries}
	file.Data = marshalSubagents(top, profiles)
	return []agentsbuild.SharedFile{file}, nil, nil
}

// piSubagentsPathKey is the top-level key of the profiles object.
const piSubagentsPathKey = "model_profiles"

// piProfileEntry is the entry of one modeled agent, written at the
// indentation it holds under model_profiles.
func piProfileEntry(model string) []byte {
	quoted, err := json.Marshal(model)
	if err != nil { // a string always marshals
		panic(err)
	}
	return []byte("{\n      \"model\": " + string(quoted) + "\n    }")
}

// marshalSubagents writes top and profiles with two-space indent and
// sorted keys, inserting every kept value as the raw bytes it already
// holds: a user entry is never re-marshaled, so its bytes survive the
// merge unchanged (S9). An empty profiles object is omitted.
func marshalSubagents(top, profiles map[string]json.RawMessage) []byte {
	keys := make([]string, 0, len(top)+1)
	for k := range top {
		keys = append(keys, k)
	}
	if len(profiles) > 0 {
		keys = append(keys, piSubagentsPathKey)
	}
	if len(keys) == 0 {
		return []byte("{}\n")
	}
	slices.Sort(keys)
	var b bytes.Buffer
	b.WriteString("{\n")
	for i, k := range keys {
		if i > 0 {
			b.WriteString(",\n")
		}
		key, _ := json.Marshal(k)
		b.WriteString("  " + string(key) + ": ")
		if k != piSubagentsPathKey {
			b.Write(top[k])
			continue
		}
		ids := make([]string, 0, len(profiles))
		for id := range profiles {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		b.WriteString("{\n")
		for j, id := range ids {
			if j > 0 {
				b.WriteString(",\n")
			}
			quoted, _ := json.Marshal(id)
			b.WriteString("    " + string(quoted) + ": ")
			b.Write(profiles[id])
		}
		b.WriteString("\n  }")
	}
	b.WriteString("\n}\n")
	return b.Bytes()
}
