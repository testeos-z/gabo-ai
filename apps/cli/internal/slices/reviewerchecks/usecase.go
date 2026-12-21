// Package reviewerchecks copies the base check scripts of the catalog into a
// project's .gabo/review/checks and lists them (intent 0046 S16). A copy is
// project code from then on: gabo init never overwrites it, and it counts for
// review only after a human merges it and a review profile references it (S5, S17).
package reviewerchecks

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// ChecksDir is the directory of check scripts, relative to the project root.
const ChecksDir = ".gabo/review/checks"

// namePattern is the file name rule of a check script, the one config applies to script: names.
var namePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// Base is one base check script of the catalog.
type Base struct {
	Name string
	Data []byte
}

// Files is the file system the use case reads and writes.
type Files interface {
	Lstat(name string) (fs.FileMode, error)
	ReadTree(dir string) (map[string][]byte, error)
	WriteExecutable(name string, data []byte) error
}

// Listing is what `checks list` prints: the bases in catalog order and the
// scripts of the project, sorted.
type Listing struct {
	Bases   []string
	Scripts []string
}

// UseCase copies a base into the project and lists the bases and the scripts.
type UseCase struct {
	files Files
	root  func() (string, error)
	bases []Base
}

// NewUseCase wires the file system, the project root locator and the catalog bases.
func NewUseCase(files Files, root func() (string, error), bases []Base) *UseCase {
	return &UseCase{files: files, root: root, bases: bases}
}

// New writes an executable copy of the base named from to .gabo/review/checks/<name>.
// It changes nothing when the name is not a file name, the base is unknown, or the
// target exists.
func (u *UseCase) New(name, from string) error {
	if !namePattern.MatchString(name) {
		return fmt.Errorf("check name %q must be a file name: letters, digits, '.', '_' or '-'", name)
	}
	base, ok := u.base(from)
	if !ok {
		return fmt.Errorf("unknown base %q; the bases are: %s", from, strings.Join(u.baseNames(), ", "))
	}
	dir, err := u.checksDir()
	if err != nil {
		return err
	}
	target := filepath.Join(dir, name)
	if _, err := u.files.Lstat(target); err == nil {
		return fmt.Errorf("%s already exists; nothing changed", target)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return u.files.WriteExecutable(target, base.Data)
}

// List returns the bases and the project's check scripts.
func (u *UseCase) List() (Listing, error) {
	dir, err := u.checksDir()
	if err != nil {
		return Listing{}, err
	}
	tree, err := u.files.ReadTree(dir)
	if err != nil {
		return Listing{}, err
	}
	scripts := make([]string, 0, len(tree))
	for name := range tree {
		scripts = append(scripts, name)
	}
	slices.Sort(scripts)
	return Listing{Bases: u.baseNames(), Scripts: scripts}, nil
}

func (u *UseCase) base(name string) (Base, bool) {
	for _, b := range u.bases {
		if b.Name == name {
			return b, true
		}
	}
	return Base{}, false
}

func (u *UseCase) baseNames() []string {
	names := make([]string, 0, len(u.bases))
	for _, b := range u.bases {
		names = append(names, b.Name)
	}
	return names
}

func (u *UseCase) checksDir() (string, error) {
	root, err := u.root()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, filepath.FromSlash(ChecksDir)), nil
}
