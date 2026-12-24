// Package update implements gabo update: it compares the running gabo with the
// latest published release and, when that is newer, updates it through the
// selfupdate slice (the same signed release check as gabo init). Then it runs
// gabo init of the installed binary in the current project (intent 0047 S26).
package update

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/selfupdate"
)

// refusedCommand tells the owner how to get the update a refused run skipped
// because of a terminal, CI or the opt-out.
const refusedCommand = "to update, run gabo update from a terminal with CI and GABO_NO_SELF_UPDATE unset"

// installCommand is the route for a build that cannot replace itself; the
// release version is appended.
const installCommand = "to update, install it with: go install github.com/testeos-z/gabo-ai/apps/cli/cmd/gabo@v"

// Output is what the command prints, one line each, and what it does next.
type Output struct {
	Lines []string
	// Restart is true when gabo init of the installed binary must run in the
	// current project, after Lines are printed: a successful restart replaces
	// the process and does not return.
	Restart bool
	// Replaced is true when this run replaced the binary.
	Replaced bool
}

// UseCase runs one gabo update.
type UseCase struct {
	latest  Latest
	updater Updater
	init    Init
	have    string
	// projects is nil when no list is wired.
	projects Projects
}

// NewUseCase wires the use case; have is the running version.
func NewUseCase(latest Latest, updater Updater, have string) *UseCase {
	return &UseCase{latest: latest, updater: updater, have: have}
}

// WithInit wires the project check and the restart of gabo init. Without it no
// project is found and nothing restarts.
func (u *UseCase) WithInit(i Init) *UseCase {
	u.init = i
	return u
}

// AssumeYes is gabo update --yes (intent 0047 S32): the update needs no
// terminal and asks nothing. Every other check stays.
func (u *UseCase) AssumeYes() {
	if u.updater != nil {
		u.updater.AssumeYes()
	}
}

// Run returns the lines to print. Lookup failures, a build without a release
// version and failed downloads are errors, and nothing changed in any of them.
// A refused update (no terminal, CI, opt-out, package manager) changes nothing
// and is an error too.
func (u *UseCase) Run(ctx context.Context) (Output, error) {
	if u.updater == nil {
		return Output{}, errors.New("gabo update: self-update is not wired into this build")
	}
	have, ok := parseVersion(u.have)
	if !ok {
		return Output{}, fmt.Errorf("gabo %s has no release version to compare with the latest release; install a release with go install github.com/testeos-z/gabo-ai/apps/cli/cmd/gabo@vX.Y.Z; nothing changed", u.have)
	}
	latest, err := u.latest.Latest(ctx)
	if err != nil {
		return Output{}, fmt.Errorf("cannot find the latest gabo release: %w; nothing changed", err)
	}
	want, ok := parseVersion(latest)
	if !ok {
		return Output{}, fmt.Errorf("latest gabo release %q is not x.y.z; nothing changed", latest)
	}
	if want.compare(have) <= 0 {
		return Output{Lines: append([]string{"gabo " + have.String() + " is up to date"}, u.otherProjects(ctx, have)...), Restart: u.inProject(ctx)}, nil
	}
	lines, updated, err := u.updater.Update(ctx, want.String(), have.String())
	if err != nil {
		return Output{Lines: lines}, err
	}
	if updated {
		return Output{Lines: u.otherProjects(ctx, want), Restart: u.inProject(ctx), Replaced: true}, nil
	}
	for _, l := range lines {
		if strings.HasPrefix(l, selfupdate.FailedPrefix) {
			return Output{Lines: lines}, errors.New("gabo update failed")
		}
	}
	if refused(lines) {
		return Output{Lines: withCommand(lines, want.String())}, errors.New("gabo update: nothing changed")
	}
	return Output{Lines: lines}, nil
}

// Restart runs gabo init of the installed binary in the current project. It
// returns only when the restart fails; replaced says whether the binary is new,
// so the failure names what did and did not change.
func (u *UseCase) Restart(ctx context.Context, replaced bool) (Output, error) {
	err := u.init.Restart(ctx)
	if err == nil {
		return Output{}, nil
	}
	line := "this project is not updated: run gabo init in it"
	if replaced {
		line = "gabo binary is new but " + line
	}
	return Output{Lines: []string{line}}, fmt.Errorf("gabo update: restart gabo init: %w", err)
}

// inProject reports whether the current directory is a gabo project.
func (u *UseCase) inProject(ctx context.Context) bool {
	return u.init != nil && u.init.InProject(ctx)
}

// refused reports whether selfupdate skipped or could not run the update.
func refused(lines []string) bool {
	for _, l := range lines {
		if strings.HasPrefix(l, selfupdate.SkippedPrefix) || strings.HasPrefix(l, selfupdate.UnavailablePrefix) || strings.HasPrefix(l, selfupdate.ManagedPrefix) {
			return true
		}
	}
	return false
}

// withCommand adds the command that gets the update: the terminal run for a
// skip, the install of the release for an unavailable self-update. A package
// manager's reason line already names its upgrade command.
func withCommand(lines []string, want string) []string {
	out := slices.Clone(lines)
	for _, l := range lines {
		switch {
		case strings.HasPrefix(l, selfupdate.SkippedPrefix):
			return append(out, refusedCommand)
		case strings.HasPrefix(l, selfupdate.UnavailablePrefix):
			return append(out, installCommand+want)
		}
	}
	return out
}
