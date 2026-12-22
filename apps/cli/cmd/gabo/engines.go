package main

import (
	"context"
	"os"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/osfs"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
	probeadapters "github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe/adapters"
)

// enginesProbeFactory wires `gabo engines probe` (intent 0047 S14). The engine
// drivers are por conectar until intent 0047 T4 lands them.
func enginesProbeFactory(runner kernel.Runner, getwd func() (string, error), home func() (string, error)) enginesprobe.Factory {
	return func(ctx context.Context) (*enginesprobe.UseCase, error) {
		wd, err := getwd()
		if err != nil {
			return nil, err
		}
		h, err := home()
		if err != nil {
			return nil, err
		}
		opts := enginesprobe.Options{Project: config.ProjectRoot(ctx, runner, wd), Home: h, TempDir: os.TempDir()}
		return enginesprobe.NewUseCase(osfs.FS{}, probeadapters.OSScratch{}, probeadapters.UnconnectedDrivers(), opts), nil
	}
}
