// Package knownprojects keeps the list of the projects the user ran gabo init
// in, in one file of the user (intent 0047 S30, D21). gabo never scans the
// disk, never writes in a listed project and sends the list nowhere. Deleting
// the file loses only the list.
package knownprojects

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Entry is one project of the list. Its gabo version is not stored: it is read
// from the project.
type Entry struct {
	Path     string    `json:"path"`
	LastSeen time.Time `json:"last_seen"`
}

// Project is an entry as it is on disk now.
type Project struct {
	Path string
	// Version is the content of .gabo/VERSION; empty when there is none.
	Version string
	// Gone is true when the folder no longer exists. Its entry stays, so a
	// project that was moved is not lost without a notice.
	Gone bool
	// Err is why the version could not be read.
	Err error
}

// file is the shape of projects.json.
type file struct {
	Schema   int     `json:"schema"`
	Projects []Entry `json:"projects"`
}

const schema = 1

// Store is the list in one file.
type Store struct{ Path string }

// Default returns the store at ${XDG_STATE_HOME:-~/.local/state}/gabo/projects.json.
func Default(getenv func(string) string) (Store, error) {
	state := getenv("XDG_STATE_HOME")
	if state == "" {
		home := getenv("HOME")
		if home == "" {
			return Store{}, errors.New("HOME is not set")
		}
		state = filepath.Join(home, ".local", "state")
	}
	if !filepath.IsAbs(state) {
		return Store{}, fmt.Errorf("%s is not an absolute path", state)
	}
	return Store{Path: filepath.Join(state, "gabo", "projects.json")}, nil
}

// Load returns the entries, sorted by path. A missing file is an empty list.
func (s Store) Load() ([]Entry, error) {
	b, err := os.ReadFile(s.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var f file
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s is not a list of projects: %w", s.Path, err)
	}
	if f.Schema != schema {
		return nil, fmt.Errorf("%s has schema %d; this gabo reads %d", s.Path, f.Schema, schema)
	}
	slices.SortFunc(f.Projects, func(a, b Entry) int { return strings.Compare(a.Path, b.Path) })
	return f.Projects, nil
}

// Record adds the project at dir, or updates when it was last seen. A linked
// git worktree is not a project of its own and is skipped. A list that cannot
// be read is never overwritten. Two runs at the same moment may lose one entry,
// which the next gabo init of that project adds again.
func (s Store) Record(dir string, now time.Time) error {
	if !filepath.IsAbs(dir) {
		return fmt.Errorf("%s is not an absolute path", dir)
	}
	dir = filepath.Clean(dir)
	if linkedWorktree(dir) {
		return nil
	}
	list, err := s.Load()
	if err != nil {
		return err
	}
	list = slices.DeleteFunc(list, func(e Entry) bool { return e.Path == dir })
	list = append(list, Entry{Path: dir, LastSeen: now.UTC().Truncate(time.Second)})
	slices.SortFunc(list, func(a, b Entry) int { return strings.Compare(a.Path, b.Path) })
	b, err := json.MarshalIndent(file{Schema: schema, Projects: list}, "", "  ")
	if err != nil {
		return err
	}
	return s.write(append(b, '\n'))
}

// write replaces the file in one rename; only the user can read it.
func (s Store) write(b []byte) error {
	folder := filepath.Dir(s.Path)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(folder, ".projects-*") // mode 0600
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(b)
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.Path)
}

// Others returns every listed project except the one at current, sorted by
// path. It only reads.
func (s Store) Others(current string) ([]Project, error) {
	list, err := s.Load()
	if err != nil {
		return nil, err
	}
	var out []Project
	for _, e := range list {
		if e.Path == filepath.Clean(current) {
			continue
		}
		p := Project{Path: e.Path}
		if info, err := os.Stat(e.Path); errors.Is(err, fs.ErrNotExist) || err == nil && !info.IsDir() {
			p.Gone = true
			out = append(out, p)
			continue
		}
		b, err := os.ReadFile(filepath.Join(e.Path, ".gabo", "VERSION"))
		switch {
		case err == nil:
			p.Version = strings.TrimSpace(string(b))
		case !errors.Is(err, fs.ErrNotExist):
			p.Err = err
		}
		out = append(out, p)
	}
	return out, nil
}

// worktreeGitDir matches the .git file of a linked worktree; the one of a
// submodule points into modules/ instead.
var worktreeGitDir = regexp.MustCompile(`^gitdir: .*[/\\]worktrees[/\\][^/\\]+\s*$`)

func linkedWorktree(dir string) bool {
	p := filepath.Join(dir, ".git")
	if info, err := os.Lstat(p); err != nil || !info.Mode().IsRegular() {
		return false
	}
	b, err := os.ReadFile(p)
	return err == nil && worktreeGitDir.Match(b)
}
