// Package stagetest holds test helpers for code that writes through a stage.
package stagetest

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/stage"
)

// ErrInjected is the error of a failed write.
var ErrInjected = errors.New("injected failure")

// Disk is a project folder that fails chosen writes. Every call that changes
// the disk counts as one write, the first is number 1.
type Disk struct {
	*os.Root
	// Fail reports whether write number n fails; op is the method name.
	Fail func(n int, op, name string) bool
	// Lie reports whether write number n does nothing and says it worked.
	Lie    func(n int, op, name string) bool
	Writes int
}

var _ stage.Disk = (*Disk)(nil)

// Open returns the folder dir as a Disk that fails nothing.
func Open(t testing.TB, dir string) *Disk {
	t.Helper()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	return &Disk{Root: root}
}

func (d *Disk) do(op, name string, write func() error) error {
	d.Writes++
	if d.Fail != nil && d.Fail(d.Writes, op, name) {
		return &fs.PathError{Op: op, Path: name, Err: ErrInjected}
	}
	if d.Lie != nil && d.Lie(d.Writes, op, name) {
		return nil
	}
	return write()
}

// MkdirAll counts as one write.
func (d *Disk) MkdirAll(name string, perm fs.FileMode) error {
	return d.do("MkdirAll", name, func() error { return d.Root.MkdirAll(name, perm) })
}

// WriteFile counts as one write.
func (d *Disk) WriteFile(name string, data []byte, perm fs.FileMode) error {
	return d.do("WriteFile", name, func() error { return d.Root.WriteFile(name, data, perm) })
}

// Chmod counts as one write.
func (d *Disk) Chmod(name string, perm fs.FileMode) error {
	return d.do("Chmod", name, func() error { return d.Root.Chmod(name, perm) })
}

// Symlink counts as one write.
func (d *Disk) Symlink(target, name string) error {
	return d.do("Symlink", name, func() error { return d.Root.Symlink(target, name) })
}

// Rename counts as one write, named by its destination.
func (d *Disk) Rename(from, to string) error {
	return d.do("Rename", to, func() error { return d.Root.Rename(from, to) })
}

// Remove counts as one write.
func (d *Disk) Remove(name string) error {
	return d.do("Remove", name, func() error { return d.Root.Remove(name) })
}

// RemoveAll counts as one write.
func (d *Disk) RemoveAll(name string) error {
	return d.do("RemoveAll", name, func() error { return d.Root.RemoveAll(name) })
}

// Snapshot returns every entry under dir: the mode and bytes of a file, the
// target of a link, and each folder.
func Snapshot(t testing.TB, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			out[rel] = "dir"
		case info.Mode()&fs.ModeSymlink != 0:
			target, err := os.Readlink(p)
			out[rel] = "link " + target
			return err
		default:
			b, err := os.ReadFile(p)
			out[rel] = fmt.Sprintf("%v %s", info.Mode().Perm(), b)
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
