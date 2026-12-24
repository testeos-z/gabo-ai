// Package stage holds the changes of one run over a project in memory, shows
// the project as it will be, and writes them all or none (intent 0047 S28,
// D20): Commit prepares each new file aside, backs up each file it replaces or
// removes, and restores them all when one write fails or does not read back.
package stage

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// Disk is the project folder. *os.Root satisfies it: every name is relative to
// the project, slash-separated, and never leaves it, not even through a link.
type Disk interface {
	FS() fs.FS
	MkdirAll(name string, perm fs.FileMode) error
	WriteFile(name string, data []byte, perm fs.FileMode) error
	Chmod(name string, perm fs.FileMode) error
	Symlink(target, name string) error
	Rename(from, to string) error
	Remove(name string) error
	RemoveAll(name string) error
}

// filePerm and dirPerm are the modes of the files and folders gabo writes.
const (
	filePerm = 0o644
	dirPerm  = 0o755
)

// maxLinks bounds the links followed in one path.
const maxLinks = 40

// entry is a file (data) or a symlink (link).
type entry struct {
	data []byte
	link string
}

func (e entry) equal(o entry) bool { return e.link == o.link && bytes.Equal(e.data, o.data) }

// Stage is the project with the changes of one run. Its zero value is not
// usable; New returns one. It is not safe for concurrent use.
type Stage struct {
	disk Disk
	base fs.FS
	// put holds the new content by path; gone the removed files and folders,
	// each with everything below it. A path in put wins over gone.
	put  map[string]entry
	gone map[string]bool
	// err is the first change that could not be staged: Commit then writes nothing.
	err error
}

// New returns an empty stage over disk.
func New(disk Disk) *Stage {
	return &Stage{disk: disk, base: disk.FS(), put: map[string]entry{}, gone: map[string]bool{}}
}

// WriteFile stages data as the content of name. A symlink there is replaced.
func (s *Stage) WriteFile(name string, data []byte) error {
	return s.set("write", name, entry{data: append([]byte{}, data...)})
}

// Follow returns the path that name leads to when it is a link inside the
// project, and name itself when it is not.
func (s *Stage) Follow(name string) string {
	if p, err := s.resolve(name, true); err == nil {
		return p
	}
	return name
}

// Symlink stages name as a link to target.
func (s *Stage) Symlink(target, name string) error {
	return s.set("symlink", name, entry{link: target})
}

// RemoveAll stages the removal of name and everything below it; a missing name
// is no error.
func (s *Stage) RemoveAll(name string) error {
	p, err := s.resolve(name, false)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return s.fail(&fs.PathError{Op: "remove", Path: name, Err: err})
	}
	for q := range s.put {
		if within(q, p) {
			delete(s.put, q)
		}
	}
	s.gone[p] = true
	return nil
}

func (s *Stage) set(op, name string, e entry) error {
	p, err := s.resolve(name, false)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return s.fail(&fs.PathError{Op: op, Path: name, Err: err})
	}
	if mode, err := s.lstat(p); err == nil && mode.IsDir() {
		return s.fail(&fs.PathError{Op: op, Path: name, Err: errors.New("is a directory")})
	}
	for d := path.Dir(p); d != "."; d = path.Dir(d) {
		if mode, err := s.lstat(d); err == nil && !mode.IsDir() {
			return s.fail(&fs.PathError{Op: op, Path: name, Err: fmt.Errorf("%s is not a directory", d)})
		}
	}
	s.put[p] = e
	return nil
}

// fail records the first change that could not be staged and returns err.
func (s *Stage) fail(err error) error {
	if s.err == nil {
		s.err = err
	}
	return err
}

// removed reports whether p, or a folder above it, was removed.
func (s *Stage) removed(p string) bool {
	for ; p != "."; p = path.Dir(p) {
		if s.gone[p] {
			return true
		}
	}
	return false
}

// lstat returns the type of a resolved path in the staged project.
func (s *Stage) lstat(p string) (fs.FileMode, error) {
	if e, ok := s.put[p]; ok {
		if e.link != "" {
			return fs.ModeSymlink | 0o777, nil
		}
		return filePerm, nil
	}
	for q := range s.put {
		if q != p && within(q, p) {
			return fs.ModeDir | dirPerm, nil
		}
	}
	if s.removed(p) {
		return 0, fs.ErrNotExist
	}
	info, err := fs.Lstat(s.base, p)
	if err != nil {
		return 0, cause(err)
	}
	return info.Mode(), nil
}

// readlink returns the target of a resolved symlink in the staged project.
func (s *Stage) readlink(p string) (string, error) {
	if e, ok := s.put[p]; ok {
		return e.link, nil
	}
	return fs.ReadLink(s.base, p)
}

// resolve returns name with every symlinked folder followed, and the last
// element too when follow is set. The error matches fs.ErrNotExist when an
// element is missing; the path is then still the one a write would use. A link
// out of the project is an error.
func (s *Stage) resolve(name string, follow bool) (string, error) {
	if !fs.ValidPath(name) {
		return name, fs.ErrInvalid
	}
	if name == "." {
		return name, nil
	}
	done, todo := ".", strings.Split(name, "/")
	for links := 0; len(todo) > 0; {
		next := path.Join(done, todo[0])
		todo = todo[1:]
		mode, err := s.lstat(next)
		if errors.Is(err, fs.ErrNotExist) {
			return path.Join(append([]string{next}, todo...)...), fs.ErrNotExist
		}
		if err != nil {
			return next, err
		}
		if mode&fs.ModeSymlink == 0 || (len(todo) == 0 && !follow) {
			done = next
			continue
		}
		if links++; links > maxLinks {
			return next, errors.New("too many links")
		}
		target, err := s.readlink(next)
		if err != nil {
			return next, err
		}
		to := path.Join(done, target)
		if path.IsAbs(target) || !fs.ValidPath(to) {
			return next, fmt.Errorf("%s is a link out of the project", next)
		}
		done = "."
		if to != "." {
			todo = append(strings.Split(to, "/"), todo...)
		}
	}
	return done, nil
}

// within reports whether p is dir or below it.
func within(p, dir string) bool { return p == dir || dir == "." || strings.HasPrefix(p, dir+"/") }

// cause drops the path of a *fs.PathError, which the caller adds again.
func cause(err error) error {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err
	}
	return err
}

// Kind is what a change does to a path.
type Kind int

// The kinds of a change.
const (
	Create Kind = iota
	Replace
	Remove
)

// Change is one file or link that Commit creates, replaces or removes.
type Change struct {
	Path string
	Kind Kind
}

// change is a Change with both contents.
type change struct {
	Change
	new, old entry
	oldPerm  fs.FileMode
}

// Changes returns what Commit would do, sorted by path. A path whose staged
// content is already on disk is no change.
func (s *Stage) Changes() ([]Change, error) {
	list, err := s.changes()
	if err != nil {
		return nil, err
	}
	out := make([]Change, len(list))
	for i, c := range list {
		out[i] = c.Change
	}
	return out, nil
}

func (s *Stage) changes() ([]change, error) {
	if s.err != nil {
		return nil, s.err
	}
	var out []change
	for p, e := range s.put {
		old, perm, err := s.onDisk(p)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			out = append(out, change{Change: Change{p, Create}, new: e})
		case err != nil:
			return nil, fmt.Errorf("read %s: %w", p, err)
		case !old.equal(e):
			out = append(out, change{Change: Change{p, Replace}, new: e, old: old, oldPerm: perm})
		}
	}
	seen := map[string]bool{}
	remove := func(p string) error {
		if _, ok := s.put[p]; ok || seen[p] {
			return nil
		}
		seen[p] = true
		old, perm, err := s.onDisk(p)
		if err != nil {
			return fmt.Errorf("read %s: %w", p, err)
		}
		out = append(out, change{Change: Change{p, Remove}, old: old, oldPerm: perm})
		return nil
	}
	for dir := range s.gone {
		info, err := fs.Lstat(s.base, dir)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			continue
		case err == nil && !info.IsDir(): // a file, or a link that is never followed
			err = remove(dir)
		case err == nil:
			err = fs.WalkDir(s.base, dir, func(p string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				return remove(p)
			})
		}
		if err != nil {
			return nil, err
		}
	}
	slices.SortFunc(out, func(a, b change) int { return strings.Compare(a.Path, b.Path) })
	return out, nil
}

// onDisk reads the file or link at p from the disk.
func (s *Stage) onDisk(p string) (entry, fs.FileMode, error) {
	info, err := fs.Lstat(s.base, p)
	if err != nil {
		// A file where a folder is needed: the path itself does not exist.
		if s.removedParentFile(p) {
			return entry{}, 0, fs.ErrNotExist
		}
		return entry{}, 0, err
	}
	switch {
	case info.Mode()&fs.ModeSymlink != 0:
		target, err := fs.ReadLink(s.base, p)
		return entry{link: target}, info.Mode().Perm(), err
	case info.Mode().IsRegular():
		data, err := fs.ReadFile(s.base, p)
		return entry{data: data}, info.Mode().Perm(), err
	case info.IsDir() && s.removed(p):
		return entry{}, 0, fs.ErrNotExist // a file takes the place of a removed folder
	}
	return entry{}, 0, errors.New("not a regular file or a link")
}

// removedParentFile reports whether a folder of p is a file on disk that this
// stage removes.
func (s *Stage) removedParentFile(p string) bool {
	for d := path.Dir(p); d != "."; d = path.Dir(d) {
		if info, err := fs.Lstat(s.base, d); err == nil {
			return !info.IsDir() && s.removed(d)
		}
	}
	return false
}
