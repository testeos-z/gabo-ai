// Package reviewerprofiles adds, edits and removes review.profiles in gabo.yaml
// (intent 0046 S12). The file is edited as text, line by line, so every byte
// outside the touched profile block stays identical, comments included.
package reviewerprofiles

import (
	"fmt"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
)

// Check is one check entry of a profile: a command, or a script with its timeout.
type Check struct {
	Command string
	Script  string
	Timeout int
}

// Spec is a whole profile as written to gabo.yaml. Checks is nil for a profile
// that sets full: true, and non-nil (possibly empty) for one that lists checks.
type Spec struct {
	Name    string
	Paths   []string
	Exclude []string
	Rubric  string
	Full    bool
	Checks  []Check
}

// Patch holds the fields an edit replaces; a nil field keeps the profile's value.
type Patch struct {
	Paths   *[]string
	Exclude *[]string
	Rubric  *string
	Checks  *[]Check
	Full    *bool
}

// UseCase edits review.profiles in the project's gabo.yaml. Nothing is written
// unless the result passes the config and schema validation of gabo check.
type UseCase struct {
	fs     kernel.FileSystem
	locate func() (string, error)
}

// NewUseCase wires the file system and the locator of gabo.yaml.
func NewUseCase(fs kernel.FileSystem, locate func() (string, error)) *UseCase {
	return &UseCase{fs: fs, locate: locate}
}

// Add appends the profile to review.profiles.
func (u *UseCase) Add(s Spec) error {
	return u.apply(func(src []byte) ([]byte, error) { return AddProfile(src, s) })
}

// Edit replaces the fields of the named profile that the patch sets.
func (u *UseCase) Edit(name string, p Patch) error {
	return u.apply(func(src []byte) ([]byte, error) { return EditProfile(src, name, p) })
}

// Remove deletes the named profile.
func (u *UseCase) Remove(name string) error {
	return u.apply(func(src []byte) ([]byte, error) { return RemoveProfile(src, name) })
}

func (u *UseCase) apply(edit func([]byte) ([]byte, error)) error {
	path, err := u.locate()
	if err != nil {
		return err
	}
	src, err := u.fs.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	out, err := edit(src)
	if err != nil {
		return err
	}
	return u.fs.WriteFile(path, out)
}
