package workers

import (
	"context"
	"io/fs"
)

// Catalog is the project catalog root (.gabo/skills): the read view the spec
// loader validates, and the agents.yaml file the worker commands edit. The
// commands never write the built agent folders of any engine.
type Catalog interface {
	// FS is a read-only view of the catalog root.
	FS() fs.FS
	// ReadAgents returns the bytes of agents.yaml.
	ReadAgents() ([]byte, error)
	// WriteAgents replaces agents.yaml with data.
	WriteAgents(data []byte) error
}

// WaveUse is the open-wave use of one worker profile.
type WaveUse struct {
	// Known is false when no connector reads the use yet; Note then says why.
	Known bool
	// Tasks names the tasks of open waves that use the profile.
	Tasks []string
	// Note is the reason the use is unknown, for example por conectar.
	Note string
}

// OpenWaves reports which tasks of open waves use a worker profile.
type OpenWaves interface {
	Usage(ctx context.Context, profile string) (WaveUse, error)
}
