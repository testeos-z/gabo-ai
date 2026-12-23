package enginesprobe

import (
	"context"
	"errors"
)

// ErrUnconnected is returned by a driver whose engine has no probe driver
// yet; the engine is recorded as "not run: por conectar", never as a result.
var ErrUnconnected = errors.New("probe driver por conectar")

// Driver probes one engine (intent 0047 S14). The use case calls Version, then
// prepares the scratch project, then Trusted, then Probe; Probe runs only when
// the engine is installed and trusts the scratch project. A driver never
// writes outside the scratch project and never edits the user's engine config.
type Driver interface {
	// Engine is the engine name used in gabo.yaml runtimes (claude, opencode, codex, pi).
	Engine() string
	// Version reports the installed engine version; ok is false when the
	// engine is not installed.
	Version(ctx context.Context) (version string, ok bool, err error)
	// Trusted reports whether the engine will run a live check in scratch.
	// Only Codex can answer false; it reads the user's trust state, never writes it.
	Trusted(ctx context.Context, scratch string) (bool, error)
	// Probe runs the four checks in the scratch project.
	Probe(ctx context.Context, scratch string) (Checks, error)
}

// Scratch prepares the scratch project directory of one engine.
type Scratch interface {
	Prepare(dir string) error
}
