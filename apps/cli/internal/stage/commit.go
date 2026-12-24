package stage

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"syscall"
)

// Options place the work folder of a Commit and order its last writes.
type Options struct {
	// WorkDir holds the prepared files (new/) and the backups (old/) while
	// Commit runs, and a .gitignore that keeps them all out of git. It is removed at the end, except when a restore failed.
	WorkDir string
	// Last are the paths written after every other one, in this order, so an
	// interrupted run is seen as not finished.
	Last []string
}

// NotRestored is one path a failed Commit could not put back.
type NotRestored struct {
	Path string
	// Backup is the copy of the old file; empty for a path the run created.
	Backup string
	Err    error
}

// CommitError is a Commit that failed. The project is as it was before,
// except for the paths in NotRestored.
type CommitError struct {
	Err         error
	NotRestored []NotRestored
}

func (e *CommitError) Error() string { return e.Err.Error() }

func (e *CommitError) Unwrap() error { return e.Err }

// Commit writes every staged change or none. Any error is a *CommitError. It
// returns the work folder when that could not be removed after a good run.
func (s *Stage) Commit(o Options) (leftover string, err error) {
	list, err := s.changes()
	if err != nil {
		return "", &CommitError{Err: err}
	}
	if len(list) == 0 {
		return "", nil
	}
	rank := func(c change) int { return slices.Index(o.Last, c.Path) }
	slices.SortStableFunc(list, func(a, b change) int {
		// Removals go first: a folder may take the place of a removed file.
		if x, y := a.Kind == Remove, b.Kind == Remove; x != y {
			if x {
				return -1
			}
			return 1
		}
		return rank(a) - rank(b)
	})
	if _, err := fs.Lstat(s.base, o.WorkDir); !errors.Is(err, fs.ErrNotExist) {
		return "", &CommitError{Err: fmt.Errorf("%s is already there; move it away", o.WorkDir)}
	}
	c := &commit{s: s, work: o.WorkDir}
	if err := c.prepare(list); err != nil {
		return "", c.undo(nil, err)
	}
	for i, ch := range list {
		if err := c.apply(ch); err != nil {
			return "", c.undo(list[:i+1], err)
		}
	}
	if err := c.pruneRemoved(); err != nil {
		return "", c.undo(list, err)
	}
	if err := c.cleanWork(); err != nil {
		return o.WorkDir, nil
	}
	return "", nil
}

// commit is the state of one Commit.
type commit struct {
	s    *Stage
	work string
	// madeDirs are the folders this run created, parents first; cutDirs the
	// folders it removed because nothing is left in them.
	madeDirs, cutDirs []string
}

func (c *commit) newPath(p string) string { return path.Join(c.work, "new", p) }
func (c *commit) oldPath(p string) string { return path.Join(c.work, "old", p) }

// prepare writes every new file and every backup into the work folder and
// reads each one back; no project file changes before it ends.
func (c *commit) prepare(list []change) error {
	// The copies may hold files that git ignores in their own place, and a
	// killed run leaves them behind: the folder ignores itself from the start.
	if err := c.create(path.Join(c.work, ".gitignore"), entry{data: []byte("*\n")}, filePerm); err != nil {
		return fmt.Errorf("prepare %s: %w", c.work, err)
	}
	for _, ch := range list {
		if ch.Kind != Create {
			if err := c.create(c.oldPath(ch.Path), ch.old, ch.oldPerm); err != nil {
				return fmt.Errorf("back up %s: %w", ch.Path, err)
			}
		}
		if ch.Kind != Remove {
			if err := c.create(c.newPath(ch.Path), ch.new, filePerm); err != nil {
				return fmt.Errorf("prepare %s: %w", ch.Path, err)
			}
		}
	}
	return nil
}

// create writes e at p, with its folders, and reads it back.
func (c *commit) create(p string, e entry, perm fs.FileMode) error {
	if err := c.mkdirs(path.Dir(p)); err != nil {
		return err
	}
	var err error
	if e.link != "" {
		err = c.s.disk.Symlink(e.link, p)
	} else {
		// The umask cuts the mode of a new file, so it is set again.
		if err = c.s.disk.WriteFile(p, e.data, perm); err == nil {
			err = c.s.disk.Chmod(p, perm)
		}
	}
	if err != nil {
		return err
	}
	return c.verify(p, e)
}

// mkdirs creates dir and records each folder that did not exist.
func (c *commit) mkdirs(dir string) error {
	var missing []string
	for d := dir; d != "."; d = path.Dir(d) {
		if _, err := fs.Stat(c.s.base, d); err == nil {
			break
		}
		missing = append(missing, d)
	}
	if len(missing) == 0 {
		return nil
	}
	slices.Reverse(missing)
	c.madeDirs = append(c.madeDirs, missing...)
	return c.s.disk.MkdirAll(dir, dirPerm)
}

// verify checks that p holds e.
func (c *commit) verify(p string, e entry) error {
	got, _, err := c.s.onDisk(p)
	if err != nil {
		return fmt.Errorf("read back: %w", err)
	}
	if !got.equal(e) {
		return errors.New("read back: it does not hold what was written")
	}
	return nil
}

// apply makes one change and reads it back.
func (c *commit) apply(ch change) error {
	if ch.Kind == Remove {
		if err := c.s.disk.Remove(ch.Path); err != nil {
			return fmt.Errorf("remove %s: %w", ch.Path, err)
		}
		if _, err := fs.Lstat(c.s.base, ch.Path); !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("remove %s: it is still there", ch.Path)
		}
		return nil
	}
	if err := c.clearFolder(ch.Path); err != nil {
		return fmt.Errorf("write %s: %w", ch.Path, err)
	}
	if err := c.mkdirs(path.Dir(ch.Path)); err != nil {
		return fmt.Errorf("write %s: %w", ch.Path, err)
	}
	if err := c.s.disk.Rename(c.newPath(ch.Path), ch.Path); err != nil {
		return fmt.Errorf("write %s: %w", ch.Path, err)
	}
	if err := c.verify(ch.Path, ch.new); err != nil {
		return fmt.Errorf("write %s: %w", ch.Path, err)
	}
	return nil
}

// clearFolder removes the empty folders at p when a file takes its place.
func (c *commit) clearFolder(p string) error {
	info, err := fs.Lstat(c.s.base, p)
	if err != nil || !info.IsDir() {
		return nil
	}
	return c.cutEmpty(p)
}

// pruneRemoved removes the folders the stage removed that hold nothing now.
func (c *commit) pruneRemoved() error {
	dirs := make([]string, 0, len(c.s.gone))
	for d := range c.s.gone {
		dirs = append(dirs, d)
	}
	slices.Sort(dirs)
	for _, d := range dirs {
		if info, err := fs.Lstat(c.s.base, d); err != nil || !info.IsDir() {
			continue
		}
		if err := c.cutEmpty(d); err != nil {
			return err
		}
	}
	return nil
}

// cutEmpty removes the folders at and below dir that hold no file, deepest first.
func (c *commit) cutEmpty(dir string) error {
	var dirs []string
	err := fs.WalkDir(c.s.base, dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			dirs = append(dirs, p)
		}
		return err
	})
	if err != nil {
		return fmt.Errorf("read %s: %w", dir, err)
	}
	slices.Reverse(dirs)
	for _, d := range dirs {
		left, err := fs.ReadDir(c.s.base, d)
		if err != nil {
			return fmt.Errorf("read %s: %w", d, err)
		}
		if len(left) > 0 {
			continue
		}
		if err := c.s.disk.Remove(d); err != nil {
			return fmt.Errorf("remove %s: %w", d, err)
		}
		if _, err := fs.Lstat(c.s.base, d); !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("remove %s: it is still there", d)
		}
		c.cutDirs = append(c.cutDirs, d)
	}
	return nil
}

// undo puts back every path of done, newest first, and returns the error of
// the run. The work folder stays when a path could not be put back.
func (c *commit) undo(done []change, cause error) error {
	out := &CommitError{Err: cause}
	for _, ch := range slices.Backward(done) {
		if err := c.restore(ch); err != nil {
			n := NotRestored{Path: ch.Path, Err: err}
			if ch.Kind != Create {
				n.Backup = c.oldPath(ch.Path)
			}
			out.NotRestored = append(out.NotRestored, n)
		}
	}
	for _, d := range slices.Backward(c.cutDirs) {
		_ = c.s.disk.MkdirAll(d, dirPerm) // an empty folder: no file is lost
	}
	if len(out.NotRestored) == 0 {
		_ = c.s.disk.RemoveAll(c.work)
	}
	c.dropMade(".")
	return out
}

// dropMade removes the folders at and below dir that this run created. A
// folder that still holds something is refused by the disk, so only empty ones
// go, and a file that is back in the place of one stays.
func (c *commit) dropMade(dir string) {
	for _, d := range slices.Backward(c.madeDirs) {
		if info, err := fs.Lstat(c.s.base, d); err == nil && info.IsDir() && within(d, dir) {
			_ = c.s.disk.Remove(d)
		}
	}
}

// restore puts one path back to what it was and checks it.
func (c *commit) restore(ch change) error {
	if ch.Kind == Create {
		info, err := fs.Lstat(c.s.base, ch.Path)
		switch {
		case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
			return nil // never created, or a folder of the path is still the old file
		case err != nil:
			return err
		case info.IsDir():
			return nil // the old folder is still there
		}
		return c.s.disk.Remove(ch.Path)
	}
	if c.verify(ch.Path, ch.old) == nil {
		return nil // the change never reached the disk
	}
	// A folder of this run may stand where the old file was.
	c.dropMade(ch.Path)
	if dir := path.Dir(ch.Path); dir != "." {
		if err := c.s.disk.MkdirAll(dir, dirPerm); err != nil {
			return err
		}
	}
	// A copy is renamed into place, so the backup stays until all is well.
	tmp := path.Join(c.work, "restore")
	_ = c.s.disk.Remove(tmp)
	if err := c.create(tmp, ch.old, ch.oldPerm); err != nil {
		return err
	}
	if err := c.s.disk.Rename(tmp, ch.Path); err != nil {
		return err
	}
	return c.verify(ch.Path, ch.old)
}

// cleanWork removes the work folder and the folders above it that this run
// created and left empty.
func (c *commit) cleanWork() error {
	if err := c.s.disk.RemoveAll(c.work); err != nil {
		return err
	}
	for d := path.Dir(c.work); d != "." && slices.Contains(c.madeDirs, d); d = path.Dir(d) {
		if left, err := fs.ReadDir(c.s.base, d); err != nil || len(left) > 0 {
			break
		}
		if err := c.s.disk.Remove(d); err != nil {
			return err
		}
	}
	return nil
}

// Lines tells the user what a failed Commit left behind, one line per path
// that could not be put back.
func (e *CommitError) Lines() []string {
	var out []string
	for _, n := range e.NotRestored {
		line := n.Path + " was not restored (" + cause(n.Err).Error() + "); "
		if n.Backup == "" {
			line += "this run created it: delete it by hand"
		} else {
			line += "its old copy is in " + n.Backup
		}
		out = append(out, strings.TrimSpace(line))
	}
	return out
}
