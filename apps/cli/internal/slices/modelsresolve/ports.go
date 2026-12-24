package modelsresolve

import (
	"context"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

// Sources reads what a resolution needs. It is read-only.
type Sources interface {
	// Config returns the layered config; config.ErrNoConfig when no file exists.
	Config(ctx context.Context) (config.Resolution, error)
	// AgentIDs lists the ids of agents.yaml, the main session included.
	AgentIDs(ctx context.Context) ([]string, error)
	// Probe returns the last engine probe results, empty when there is no probe.
	Probe(ctx context.Context) (enginesprobe.Results, error)
}
