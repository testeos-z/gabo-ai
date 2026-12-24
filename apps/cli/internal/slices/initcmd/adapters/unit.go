// Package adapters holds the driven adapter of an init run over the project on
// disk: one unit that writes all of its changes or none (intent 0047 S28).
package adapters

import (
	"errors"
	"io/fs"
	"path"
	"path/filepath"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/initcmd"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/stage"
)

// Unit is one init run over the project at dir.
type Unit struct {
	dir   string
	stage *stage.Stage
}

var _ initcmd.Unit = (*Unit)(nil)

// NewUnit returns the unit of one run; disk is the folder at dir.
func NewUnit(dir string, disk stage.Disk) *Unit {
	return &Unit{dir: filepath.Clean(dir), stage: stage.New(disk)}
}

// Tree is the project with the changes of the run.
func (u *Unit) Tree() fs.FS { return u.stage.Tree() }

// Lock is the agents.lock of the project.
func (u *Unit) Lock() agentslock.Store { return agentslock.NewFileStore(u, "") }

// rel returns name relative to the project: the store passes absolute names,
// the agents build relative ones. A name outside the project stays invalid.
func (u *Unit) rel(name string) string {
	if filepath.IsAbs(name) {
		r, err := filepath.Rel(u.dir, name)
		if err != nil {
			return name
		}
		name = r
	}
	return path.Clean(filepath.ToSlash(name))
}

// ReadFile returns the content of name, following links inside the project.
func (u *Unit) ReadFile(name string) ([]byte, error) { return fs.ReadFile(u.Tree(), u.rel(name)) }

// WriteFile stages the content of name; a link inside the project stays and
// the file it leads to is written.
func (u *Unit) WriteFile(name string, data []byte) error {
	return u.stage.WriteFile(u.stage.Follow(u.rel(name)), data)
}

// RemoveAll stages the removal of dir and everything below it.
func (u *Unit) RemoveAll(dir string) error { return u.stage.RemoveAll(u.rel(dir)) }

// Lstat returns the mode of name without following a final link.
func (u *Unit) Lstat(name string) (fs.FileMode, error) {
	info, err := fs.Lstat(u.Tree(), u.rel(name))
	if err != nil {
		return 0, err
	}
	return info.Mode(), nil
}

// ReadTree returns every regular file under dir by its path relative to dir.
func (u *Unit) ReadTree(dir string) (map[string][]byte, error) {
	root, tree := u.rel(dir), u.Tree()
	out := map[string][]byte{}
	err := fs.WalkDir(tree, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == root && errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		data, err := fs.ReadFile(tree, p)
		out[strings.TrimPrefix(p, root+"/")] = data
		return err
	})
	return out, err
}

// Write stages the content of a file of the agents build; it replaces a link.
func (u *Unit) Write(name string, data []byte) error { return u.stage.WriteFile(u.rel(name), data) }

// Link stages name as a symlink to target.
func (u *Unit) Link(name, target string) error { return u.stage.Symlink(target, u.rel(name)) }

// Remove stages the removal of one file or link; a folder is refused.
func (u *Unit) Remove(name string) error {
	mode, err := u.Lstat(name)
	if err != nil {
		return err
	}
	if mode.IsDir() {
		return &fs.PathError{Op: "remove", Path: name, Err: errors.New("is a directory; the build removes files and links only")}
	}
	return u.RemoveAll(name)
}

// Read returns what name holds; a link is its target.
func (u *Unit) Read(name string) (agentsbuild.Node, error) {
	mode, err := u.Lstat(name)
	switch {
	case err != nil:
		return agentsbuild.Node{}, err
	case mode&fs.ModeSymlink != 0:
		target, err := fs.ReadLink(u.Tree(), u.rel(name))
		return agentsbuild.Node{Link: target}, err
	case mode.IsDir():
		return agentsbuild.Node{Dir: true}, nil
	}
	data, err := u.ReadFile(name)
	return agentsbuild.Node{Data: data}, err
}

// lastWrites end a run: a stopped one keeps the old lock or version stamp, so
// the next gabo init completes it.
var lastWrites = []string{agentslock.Path, initcmd.HashFile, initcmd.StampFile}

// WorkDir is the folder a run prepares its files and backups in.
func WorkDir(stamp string) string { return ".gabo/backup/init-" + stamp }

var verbs = map[stage.Kind]initcmd.Verb{
	stage.Create: initcmd.Create, stage.Replace: initcmd.Replace, stage.Remove: initcmd.Remove,
}

// Changes returns what Commit would do.
func (u *Unit) Changes() ([]initcmd.Change, error) {
	list, err := u.stage.Changes()
	out := make([]initcmd.Change, len(list))
	for i, c := range list {
		out[i] = initcmd.Change{Path: c.Path, Verb: verbs[c.Kind]}
	}
	return out, err
}

// Commit writes the changes of the run, or puts every file back.
func (u *Unit) Commit(stamp string) ([]string, error) {
	leftover, err := u.stage.Commit(stage.Options{WorkDir: WorkDir(stamp), Last: lastWrites})
	var failed *stage.CommitError
	if errors.As(err, &failed) {
		return failed.Lines(), err
	}
	if leftover != "" {
		return []string{"! " + leftover + " could not be removed; delete it by hand"}, nil
	}
	return nil, nil
}
