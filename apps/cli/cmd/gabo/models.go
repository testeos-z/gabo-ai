package main

import (
	"context"
	"os"
	"path/filepath"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/osfs"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/initcmd"
)

// modelSources reads the project at the working directory for `gabo models
// resolve` (intent 0047 S7): the config layers, the project's agents.yaml and
// the committed probe results. It reads files only.
type modelSources struct {
	runner kernel.Runner
	getenv func(string) string
	getwd  func() (string, error)
}

func (s modelSources) project(ctx context.Context) (string, error) {
	wd, err := s.getwd()
	if err != nil {
		return "", err
	}
	return config.ProjectRoot(ctx, s.runner, wd), nil
}

// Config returns the layered config.
func (s modelSources) Config(ctx context.Context) (config.Resolution, error) {
	return configLoader(s.runner, s.getenv, s.getwd)(ctx)
}

// AgentIDs lists the ids of the project's agents.yaml and its main session.
func (s modelSources) AgentIDs(ctx context.Context) ([]string, error) {
	project, err := s.project(ctx)
	if err != nil {
		return nil, err
	}
	spec, err := agentspec.Load(os.DirFS(filepath.Join(project, initcmd.CatalogDir)))
	if err != nil {
		return nil, err
	}
	ids := spec.IDs()
	if spec.MainSession != nil {
		ids = append(ids, spec.MainSession.ID)
	}
	return ids, nil
}

// Probe returns the last probe results; a missing file has none.
func (s modelSources) Probe(ctx context.Context) (enginesprobe.Results, error) {
	project, err := s.project(ctx)
	if err != nil {
		return enginesprobe.Results{}, err
	}
	res, _, err := enginesprobe.Read(osfs.FS{}, project)
	return res, err
}
