package initcmd

import (
	"context"
	"io/fs"
)

// Store reads and writes the project files init owns.
type Store interface {
	// ReadFile returns an error matching fs.ErrNotExist for a missing file.
	ReadFile(name string) ([]byte, error)
	// WriteFile creates missing parent directories and writes data.
	WriteFile(name string, data []byte) error
	// RemoveAll removes dir and everything below it; a missing dir is no error.
	RemoveAll(dir string) error
	// ReadTree returns every regular file under dir keyed by its slash-separated
	// path relative to dir; a missing dir reads as no files.
	ReadTree(dir string) (map[string][]byte, error)
	// Lstat returns the mode of name without following a final symlink, or an
	// error matching fs.ErrNotExist.
	Lstat(name string) (fs.FileMode, error)
}

// UserLinks writes the user-level reviewer link of an engine (intent 0047
// S23 c). Its paths are absolute and outside the project; nothing else goes
// through it.
type UserLinks interface {
	// Lstat returns the mode of path without following a final symlink, or an
	// error matching fs.ErrNotExist.
	Lstat(path string) (fs.FileMode, error)
	// Readlink returns the target of the symlink at path.
	Readlink(path string) (string, error)
	// Symlink creates path as a link to target, creating its parent folders.
	Symlink(target, path string) error
}

// Updater replaces the running gabo with exactly version want of a newer
// catalog stamp and re-executes init (TRD 9.4). updated is false when nothing
// changed, with lines that say why; when true the binary was replaced and
// err reports a failed restart.
type Updater interface {
	Update(ctx context.Context, want, have string) (lines []string, updated bool, err error)
}

// PiProbe reads whether a Pi subagent package is installed (intent 0016 S1,
// D1). It runs only `pi list` and a PATH lookup and writes nothing.
type PiProbe interface {
	// PiList returns the output of `pi list` run until ctx ends; ok is false
	// when pi is not on PATH, exits non-zero or the deadline passes.
	PiList(ctx context.Context) (out []byte, ok bool)
	// GentleShellOnPath reports whether gentle-shell is on PATH.
	GentleShellOnPath() bool
}
