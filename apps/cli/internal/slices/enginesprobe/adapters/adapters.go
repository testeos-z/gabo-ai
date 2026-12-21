// Package adapters holds the driven adapters of the engines probe: the scratch
// project on disk and the engine drivers.
package adapters

import (
	"context"
	"os"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

// Engines lists the engines the probe knows, in output order.
var Engines = []string{"claude", "opencode", "codex", "pi"}

// OSScratch creates scratch project directories on disk.
type OSScratch struct{}

// Prepare creates dir and its parents.
func (OSScratch) Prepare(dir string) error { return os.MkdirAll(dir, 0o755) }

// Unconnected is the driver of an engine whose probe driver is not written
// yet (intent 0047 T4): it records the engine as "not run: por conectar".
type Unconnected struct{ Name string }

// Engine returns the engine name.
func (u Unconnected) Engine() string { return u.Name }

// Version reports that no driver is connected.
func (Unconnected) Version(context.Context) (string, bool, error) {
	return "", false, enginesprobe.ErrUnconnected
}

// Trusted is never reached.
func (Unconnected) Trusted(context.Context, string) (bool, error) { return false, nil }

// Probe is never reached.
func (Unconnected) Probe(context.Context, string) (enginesprobe.Checks, error) {
	return enginesprobe.Checks{}, enginesprobe.ErrUnconnected
}

// UnconnectedDrivers returns one Unconnected driver per known engine.
func UnconnectedDrivers() []enginesprobe.Driver {
	out := make([]enginesprobe.Driver, 0, len(Engines))
	for _, e := range Engines {
		out = append(out, Unconnected{Name: e})
	}
	return out
}
