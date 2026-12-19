// Package update implements gabo update: it compares the running gabo with the
// latest published release and, when that is newer, updates it through the
// selfupdate slice (the same signed release check as gabo init).
package update

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/selfupdate"
)

// restartHint tells the owner what a standalone update leaves to do.
const restartHint = "run gabo init in each project to refresh its catalog"

// Output is what the command prints, one line each.
type Output struct {
	Lines []string
}

// UseCase runs one gabo update.
type UseCase struct {
	latest  Latest
	updater Updater
	have    string
}

// NewUseCase wires the use case; have is the running version.
func NewUseCase(latest Latest, updater Updater, have string) *UseCase {
	return &UseCase{latest: latest, updater: updater, have: have}
}

// Run returns the lines to print. Lookup failures, a build without a release
// version and failed downloads are errors, and nothing changed in any of them.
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
		return Output{Lines: []string{"gabo " + have.String() + " is up to date"}}, nil
	}
	lines, updated, err := u.updater.Update(ctx, want.String(), have.String())
	if err != nil {
		return Output{Lines: lines}, err
	}
	if updated {
		return Output{Lines: []string{restartHint}}, nil
	}
	for _, l := range lines {
		if strings.HasPrefix(l, selfupdate.FailedPrefix) {
			return Output{Lines: lines}, errors.New("gabo update failed")
		}
	}
	return Output{Lines: lines}, nil
}
