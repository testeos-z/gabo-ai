package main

import (
	"context"
	"os"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/osfs"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
	buildadapters "github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild/adapters"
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
		return agentsbuild.NewUseCase(os.DirFS(project), buildadapters.Disk{Root: project},
			agentslock.NewFileStore(osfs.FS{}, project), buildadapters.Renderers(), version.NewUseCase(build).Show().Version), nil
	}
}
