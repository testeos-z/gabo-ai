// Package adapters holds the driven adapters of the agents build: the project
// on disk and one renderer per engine.
package adapters

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
)

var renderers []agentsbuild.Renderer

// register adds an engine's renderer. Each engine file calls it from its own
// init, so adding an engine changes no other file.
func register(r agentsbuild.Renderer) { renderers = append(renderers, r) }

// Renderers returns the registered renderers by engine name.
func Renderers() []agentsbuild.Renderer {
	out := slices.Clone(renderers)
	slices.SortFunc(out, func(a, b agentsbuild.Renderer) int { return strings.Compare(a.Engine().Name, b.Engine().Name) })
	return out
}

// inlineBody is the body an engine file gets for a.Body. An inline agent
// (intent 0047 S3, D12) starts with one identity line, the id, role and engine
// and, when the engine does not preload them, the skills, then one blank line
// and the canonical prompt of a.Body byte for byte. A pointer agent is
// returned as it is.
func inlineBody(a agentsbuild.Agent, e agentsbuild.Engine) string {
	if a.Mode != agentslock.Inline {
		return a.Body
	}
	line := fmt.Sprintf("You are %s (%s). Engine: %s.", a.ID, a.Role, e.Name)
	if !e.SkillsInHeader && len(a.Skills) > 0 {
		line += " Skills: " + strings.Join(a.Skills, ", ") + "."
	}
	return line + "\n\n" + a.Body
}

// Disk writes into the project at Root and never outside it, not even through
// a symlinked directory.
type Disk struct{ Root string }

var _ agentsbuild.Writer = Disk{}

// Write replaces the file at name; a symlink there is replaced, not followed.
func (d Disk) Write(name string, data []byte) error {
	return d.replace(name, func(root *os.Root, tmp string) error { return root.WriteFile(tmp, data, 0o644) })
}

// Link replaces name with a symlink to target.
func (d Disk) Link(name, target string) error {
	return d.replace(name, func(root *os.Root, tmp string) error { return root.Symlink(target, tmp) })
}

// Remove deletes the entry at name inside the project. A symlink there is
// removed itself, never its target, and a path out of the project through
// ".." or a symlinked directory is refused.
func (d Disk) Remove(name string) error {
	root, err := os.OpenRoot(d.Root)
	if err != nil {
		return err
	}
	defer root.Close()
	return root.Remove(name)
}

// NewLock returns the lock store of the project at root, confined like Disk.
func NewLock(root string) agentslock.Store {
	return agentslock.NewFileStore(confined{Disk{Root: root}}, "")
}

// confined is Disk as a kernel.FileSystem over project-relative names.
type confined struct{ disk Disk }

func (c confined) ReadFile(name string) ([]byte, error) {
	root, err := os.OpenRoot(c.disk.Root)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.ReadFile(name)
}

func (c confined) WriteFile(name string, data []byte) error {
	return c.disk.Write(filepath.ToSlash(name), data)
}

// replace creates the new entry beside name and renames it into place, so name
// never holds a partial file.
func (d Disk) replace(name string, create func(root *os.Root, tmp string) error) error {
	root, err := os.OpenRoot(d.Root)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := root.MkdirAll(path.Dir(name), 0o755); err != nil {
		return err
	}
	tmp := name + ".gabo-tmp"
	_ = root.Remove(tmp) // left by an interrupted build
	if err := create(root, tmp); err != nil {
		return err
	}
	if err := root.Rename(tmp, name); err != nil {
		_ = root.Remove(tmp)
		return err
	}
	return nil
}
