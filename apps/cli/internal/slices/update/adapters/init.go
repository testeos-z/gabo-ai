package adapters

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/selfupdate"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/update"
)

var _ update.Init = Init{}

// Init finds the gabo project of the current directory and restarts the
// installed gabo as gabo init in it. The restart goes through the same Exec
// port as the init path, with the opt-out variable set so the restarted init
// offers no second update (intent 0047 D19).
type Init struct {
	Binary selfupdate.Binary
	// Dir returns the current directory, the project the restart runs in.
	Dir func() (string, error)
	// Runner asks git for the top level, the project root gabo init uses.
	Runner kernel.Runner
}

// InProject reports whether the project root of the current directory holds
// .gabo/VERSION or the project config. The root is the git top level, or the
// directory outside a repository, exactly as gabo init resolves it. It only reads.
func (i Init) InProject(ctx context.Context) bool {
	dir, err := i.Dir()
	if err != nil {
		return false
	}
	root := config.ProjectRoot(ctx, i.Runner, dir)
	for _, rel := range []string{filepath.Join(".gabo", "VERSION"), "gabo.yaml"} {
		if info, err := os.Stat(filepath.Join(root, rel)); err == nil && info.Mode().IsRegular() {
			return true
		}
	}
	return false
}

// Restart replaces the process with the installed gabo running gabo init. It
// returns only when the exec fails.
func (i Init) Restart(_ context.Context) error {
	if i.Binary == nil {
		return errors.New("no installed gabo to restart")
	}
	exe, err := i.Binary.Executable()
	if err != nil {
		return err
	}
	return i.Binary.Exec(exe, []string{"gabo", "init"}, []string{selfupdate.OptOutEnv + "=1"})
}
