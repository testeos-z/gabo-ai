// Package adapters holds the os-backed driven adapters of the init slice.
package adapters

import (
	"io/fs"
	"os"
	"path/filepath"
)

// UserLinks is the os adapter of initcmd.UserLinks: absolute paths, no
// following of a final symlink, parent folders created on a write.
type UserLinks struct{}

// Lstat returns the mode of path without following a final symlink.
func (UserLinks) Lstat(path string) (fs.FileMode, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return 0, err
	}
	return info.Mode(), nil
}

// Readlink returns the target of the symlink at path.
func (UserLinks) Readlink(path string) (string, error) { return os.Readlink(path) }

// Symlink creates path as a link to target, creating its parent folders.
func (UserLinks) Symlink(target, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.Symlink(target, path)
}
