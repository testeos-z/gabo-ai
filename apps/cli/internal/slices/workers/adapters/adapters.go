package adapters

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/osfs"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/workers"
)

// Catalog is the project catalog root on disk (.gabo/skills).
type Catalog struct {
	Root string
}

// FS is a read-only view of the catalog root.
func (c Catalog) FS() fs.FS { return os.DirFS(c.Root) }

// ReadAgents reads agents.yaml.
func (c Catalog) ReadAgents() ([]byte, error) {
	return os.ReadFile(filepath.Join(c.Root, agentspec.File))
}

// WriteAgents replaces agents.yaml; the parent directories already exist.
func (c Catalog) WriteAgents(data []byte) error {
	return osfs.FS{}.WriteFile(filepath.Join(c.Root, agentspec.File), data)
}

// Unconnected reports the open-wave use of every profile as unknown: no
// connector reads it yet, so no removal is refused for an open wave (por conectar).
type Unconnected struct{}

// Usage always reports an unknown use.
func (Unconnected) Usage(context.Context, string) (workers.WaveUse, error) {
	return workers.WaveUse{Known: false, Note: "por conectar"}, nil
}
