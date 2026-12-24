package agentsbuild

import (
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
)

// Engine is what the core needs to know about one engine. AgentDir, Ext and
// SharedFiles are the only paths its renderer can reach (S2, D3).
type Engine struct {
	// Name is the engine name used in gabo.yaml (claude, codex, opencode, pi).
	Name string
	// AgentDir and Ext make an agent's path: <AgentDir>/<id><Ext>, relative to
	// the project root and slash-separated.
	AgentDir string
	Ext      string
	// SkillsInHeader is set when the engine preloads skills from the agent
	// file's header; otherwise the pointer line names them (D3).
	SkillsInHeader bool
	// MainSessionFile is set when the main session is an agent file of the
	// engine (spec F5); it is rendered only for a runtimes.assistant engine.
	MainSessionFile bool
	// MainSessionFiles is the instructions-file order of a block main
	// session (spec F5): metadata.main_session.files of the engine's
	// runtime skill, mirrored exactly (gabo-runtime-codex and
	// gabo-runtime-pi). Empty for a file engine. Engines that share a
	// file (Codex and Pi) receive one shared block file from the core,
	// never one per renderer.
	MainSessionFiles []string
	// SharedFiles are the files a SharedRenderer writes gabo entries into.
	SharedFiles []string
}

// Agent is one agent as an engine renderer receives it.
type Agent struct {
	ID   string
	Role string
	// Skills are the catalog skills of the row, then the fixed-name slot
	// adapters its canonical prompt uses (gabo-tasks and so on).
	Skills []string
	// Tools are the engine-neutral capabilities; empty for the main session.
	Tools []string
	// Main marks the main-session agent.
	Main bool
	// Body is the finished prompt text, ending in a newline: a renderer puts
	// it in the engine's format and never changes it.
	Body string
	Mode agentslock.BodyMode
	// Model is the agent's tier resolved from the team layer (S5). A renderer
	// writes it only where S8 says so.
	Model config.TierResolution
	// LaunchChannel is the recorded probe check (c); empty without a probe.
	LaunchChannel engineconfig.Status
}

// Renderer turns agents into one engine's agent files. It is pure: no I/O,
// and the same agent always gives the same bytes.
type Renderer interface {
	Engine() Engine
	// Render returns the file of one agent, and notes for the user without
	// their "! " prefix; the build prints equal notes once.
	Render(a Agent) (data []byte, notes []string, err error)
}

// SharedRenderer is a Renderer that also keeps gabo entries in files that
// hold user content, such as .pi/subagents.json (S9).
type SharedRenderer interface {
	Renderer
	// RenderShared returns the whole new content of the engine's SharedFiles.
	// current holds the declared files that exist; lock holds the rows of the
	// last build, which tell a gabo part from a local one. A file it does not
	// return is left alone.
	RenderShared(agents []Agent, current map[string]Node, lock []agentslock.Row) (files []SharedFile, notes []string, err error)
}

// SharedFile is the new content of a file gabo shares with the user.
type SharedFile struct {
	Path string
	Data []byte
	// Entries are the gabo parts of Data: one lock row each.
	Entries []Entry
}

// Entry is one agent's part of a shared file; the lock hashes its Data.
type Entry struct {
	Agent string
	Data  []byte
}

// Node is what a project path holds: file bytes, the target of a symlink,
// or a directory (Dir).
type Node struct {
	Data []byte
	Link string
	Dir  bool
}

// hash is the sha256 the lock records: of the bytes, or of a link's target.
func (n Node) hash() string {
	if n.Link != "" {
		return agentslock.Hash([]byte(n.Link))
	}
	return agentslock.Hash(n.Data)
}

// canonical returns what the lock hashes for a file of engine: its bytes
// without the engine's local lines (intent 0047 S9), and those lines. A link
// or a directory is returned as it is, with no local lines.
func (n Node) canonical(engine string) (Node, []byte) {
	if n.Link != "" || n.Dir {
		return n, nil
	}
	canon, locals := agentslock.Canonical(engine, n.Data)
	return Node{Data: canon}, locals
}

// Writer changes the project. Paths are slash-separated and relative to the
// project root; an implementation never writes outside it.
type Writer interface {
	// Write replaces the file at path, creating its parents. A symlink at path
	// is replaced, never followed.
	Write(path string, data []byte) error
	// Link replaces path with a symlink holding target as given.
	Link(path, target string) error
	// Remove deletes the entry at path: a file or a symlink, never a
	// directory. The build removes only pieces whose lock row and bytes prove
	// gabo owns them (S23).
	Remove(path string) error
	// Read returns what path holds, as Load reads it: a symlink is its target
	// and is never followed. Apply reads back every write through it (S12).
	Read(path string) (Node, error)
}
