package adapters

import (
	"context"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/knownprojects"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/update"
)

var _ update.Projects = Projects{}

// Projects reads the known projects of the user (intent 0047 S30).
type Projects struct {
	Getenv func(string) string
	// Dir returns the current directory, whose project is left out.
	Dir    func() (string, error)
	Runner kernel.Runner
}

// Others returns the known projects without the current one.
func (p Projects) Others(ctx context.Context) ([]knownprojects.Project, error) {
	store, err := knownprojects.Default(p.Getenv)
	if err != nil {
		return nil, err
	}
	dir, err := p.Dir()
	if err != nil {
		return nil, err
	}
	return store.Others(config.ProjectRoot(ctx, p.Runner, dir))
}
