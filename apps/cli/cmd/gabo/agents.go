package main

import (
	"context"
	"os"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/osfs"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
	buildadapters "github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild/adapters"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/initcmd"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/version"
)

// agentsBuildFactory wires `gabo agents build` (intent 0047 S2). An engine is
// por conectar until its renderer lands (intent 0047 T9 to T12).
func agentsBuildFactory(runner kernel.Runner, build string, getwd func() (string, error)) agentsbuild.Factory {
	return func(ctx context.Context) (*agentsbuild.UseCase, error) {
		wd, err := getwd()
		if err != nil {
			return nil, err
		}
		project := config.ProjectRoot(ctx, runner, wd)
		// The tree is read through a root, as init reads it, so a link inside
		// the project never leads out of it (intent 0047 S15, D18).
		tree, err := os.OpenRoot(project)
		if err != nil {
			return nil, err
		}
		uc := agentsbuild.NewUseCase(tree.FS(), buildadapters.Disk{Root: project},
			buildadapters.NewLock(project), buildadapters.Renderers(), version.NewUseCase(build).Show().Version)
		return uc.WithOptions(agentsbuild.Options{Ignore: func(entry string) error {
			_, err := initcmd.AddGitignoreLine(osfs.FS{}, project, entry)
			return err
		}}), nil
	}
}
