package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/osfs"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild/adapters"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
	probeadapters "github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe/adapters"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/manifest"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/status"
)

// statusFactory wires `gabo status` (intent 0047 S20). Every read is
// read-only: the config layers, the embedded catalog, the findings of
// gabo check, the probe file and the engines' version commands.
func statusFactory(runner kernel.Runner, version string, getenv func(string) string, getwd func() (string, error), home func() (string, error)) status.Factory {
	return func(ctx context.Context) (*status.UseCase, error) {
		return status.NewUseCase(statusSource{
			runner:  runner,
			version: version,
			getenv:  getenv,
			getwd:   getwd,
			home:    home,
		}), nil
	}
}

// statusSource reads the facts of one project for gabo status.
type statusSource struct {
	runner  kernel.Runner
	version string
	getenv  func(string) string
	getwd   func() (string, error)
	home    func() (string, error)
}

// Read gathers the Input of the status report of the current project.
func (s statusSource) Read(ctx context.Context) (status.Input, error) {
	wd, err := s.getwd()
	if err != nil {
		return status.Input{}, err
	}
	home, err := s.home()
	if err != nil {
		return status.Input{}, fmt.Errorf("home directory: %w", err)
	}
	project := config.ProjectRoot(ctx, s.runner, wd)
	res, err := config.LoadLayers(osfs.FS{}, config.LayerPaths(s.getenv, project))
	if err != nil {
		return status.Input{}, err
	}
	spec, err := agentspec.Load(skills.Catalog())
	if err != nil {
		return status.Input{}, fmt.Errorf("embedded agent spec: %w", err)
	}
	catalog, err := statusCatalogNames()
	if err != nil {
		return status.Input{}, err
	}
	findings, judged, err := s.findings(ctx)
	if err != nil {
		return status.Input{}, err
	}
	probe, found, err := enginesprobe.Read(osfs.FS{}, project)
	if err != nil {
		return status.Input{}, err
	}
	return status.Input{
		Config:     res.Config,
		Spec:       spec,
		Catalog:    catalog,
		Engines:    statusEngines(),
		Findings:   findings,
		Exists:     func(p string) bool { _, err := os.Lstat(filepath.Join(project, p)); return err == nil },
		Judged:     judged,
		Versions:   s.versions(ctx, res.Config, home),
		Probe:      probe,
		ProbeFound: found,
	}, nil
}

// findings runs gabo check on the project and copies its findings: the
// status report judges nothing itself (S20). It also returns check's own
// flag of what it judged.
func (s statusSource) findings(ctx context.Context) ([]status.Finding, bool, error) {
	uc, err := checkFactory(s.runner, s.version, s.getenv, s.getwd)(ctx)
	if err != nil {
		return nil, false, err
	}
	rep, err := uc.Run()
	if err != nil {
		return nil, false, err
	}
	out := make([]status.Finding, 0, len(rep.Findings))
	for _, f := range rep.Findings {
		out = append(out, status.Finding{Engine: f.Engine, Piece: f.Piece, Class: f.Class, Result: f.Result, Text: f.Text, Next: f.Next})
	}
	return out, rep.Judged, nil
}

// versions asks each engine in use for its installed version. An engine
// whose version command fails reads as not installed.
func (s statusSource) versions(ctx context.Context, cfg config.Config, home string) map[string]string {
	assistants := make([]string, len(cfg.Runtimes.Assistant))
	for i, a := range cfg.Runtimes.Assistant {
		assistants[i] = string(a)
	}
	inUse := engineconfig.Set(engineconfig.Engines(string(cfg.Runtimes.Coder), string(cfg.Runtimes.Reviewer), assistants)...)
	out := map[string]string{}
	for _, d := range probeadapters.Drivers(s.runner, home, s.getenv) {
		if !slices.Contains(inUse, d.Engine()) {
			continue
		}
		v, ok, err := d.Version(ctx)
		if err == nil && ok {
			out[d.Engine()] = v
		}
	}
	return out
}

// statusEngines maps the renderers the binary registers to the manifest's
// layout (the same mapping the manifest golden test uses).
func statusEngines() []manifest.Engine {
	var out []manifest.Engine
	for _, r := range adapters.Renderers() {
		e := r.Engine()
		out = append(out, manifest.Engine{
			Name:             e.Name,
			AgentDir:         e.AgentDir,
			Ext:              e.Ext,
			MainSessionFile:  e.MainSessionFile,
			MainSessionFiles: e.MainSessionFiles,
			SharedFiles:      e.SharedFiles,
		})
	}
	return out
}

// statusCatalogNames lists the catalog skill directories a project copies;
// the user-level gabo-reviewer is not one of them.
func statusCatalogNames() ([]string, error) {
	entries, err := fs.ReadDir(skills.Catalog(), ".")
	if err != nil {
		return nil, fmt.Errorf("embedded catalog: %w", err)
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() && e.Name() != "gabo-reviewer" {
			out = append(out, e.Name())
		}
	}
	slices.Sort(out)
	return out, nil
}

// statusTable ends an init run with the table of gabo status (intent 0047 S22):
// the same report, read the same way, and its failure is the exit code.
type statusTable struct{ factory status.Factory }

// Table runs the status report of the project and returns its text and failure.
func (s statusTable) Table(ctx context.Context) (string, bool, error) {
	uc, err := s.factory(ctx)
	if err != nil {
		return "", false, err
	}
	rep, err := uc.Run(ctx)
	if err != nil {
		return "", false, err
	}
	return rep.Text(), rep.Failed(), nil
}
