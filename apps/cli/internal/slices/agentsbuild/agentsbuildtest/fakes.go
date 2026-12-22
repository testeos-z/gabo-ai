// Package agentsbuildtest holds the in-memory fakes of the agentsbuild ports.
package agentsbuildtest

import (
	"fmt"
	"io/fs"
	"strings"
	"testing/fstest"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
)

// Renderer is a fake engine renderer: its header names the agent, and the
// body the core built follows.
type Renderer struct {
	Traits agentsbuild.Engine
	Notes  []string
	Err    error
}

var _ agentsbuild.Renderer = Renderer{}

// NewRenderer returns a fake that owns .<engine>/agents/<id>.md.
func NewRenderer(engine string) Renderer {
	return Renderer{Traits: agentsbuild.Engine{Name: engine, AgentDir: "." + engine + "/agents", Ext: ".md"}}
}

// Engine returns the configured traits.
func (r Renderer) Engine() agentsbuild.Engine { return r.Traits }

// Render writes a header with the agent fields a real renderer reads.
func (r Renderer) Render(a agentsbuild.Agent) ([]byte, []string, error) {
	if r.Err != nil {
		return nil, nil, r.Err
	}
	head := fmt.Sprintf("---\nname: %s\nskills: %s\nmodel: %s\n---\n", a.ID, strings.Join(a.Skills, " "), a.Model.Model)
	return []byte(head + a.Body), r.Notes, nil
}

// Project is a fake agentsbuild.Writer over an in-memory project tree, which
// a test also passes to agentsbuild.Load.
type Project struct {
	Tree fstest.MapFS
	// FailOn is a path whose write fails.
	FailOn string
	// Writes lists the written and linked paths in order.
	Writes []string
	// Removals lists the removed paths in order.
	Removals []string
}

var _ agentsbuild.Writer = (*Project)(nil)

// Write stores data as a regular file.
func (p *Project) Write(path string, data []byte) error {
	return p.put(path, &fstest.MapFile{Data: data, Mode: 0o644})
}

// Link stores a symlink.
func (p *Project) Link(path, target string) error {
	return p.put(path, &fstest.MapFile{Data: []byte(target), Mode: fs.ModeSymlink | 0o777})
}

// Remove deletes path from the tree.
func (p *Project) Remove(path string) error {
	if path == p.FailOn {
		return fmt.Errorf("remove %s: refused by the fake", path)
	}
	p.Removals = append(p.Removals, path)
	delete(p.Tree, path)
	return nil
}

func (p *Project) put(path string, f *fstest.MapFile) error {
	if path == p.FailOn {
		return fmt.Errorf("write %s: refused by the fake", path)
	}
	p.Writes = append(p.Writes, path)
	p.Tree[path] = f
	return nil
}
