// Package adapters runs the gh CLI for the discoverability ports (intent 0037
// D3, D4). It runs only gh and reports its outcome; it decides nothing.
package adapters

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
)

// GH satisfies discoverability.GHRunner and HostRunner by running gh in Dir.
// A gh that cannot run, and a non-zero exit, are errors.
type GH struct {
	Runner kernel.Runner
	Dir    string
}

// Run runs gh with args and returns its stdout.
func (g GH) Run(ctx context.Context, args ...string) (string, error) {
	res, err := g.Runner.Run(ctx, kernel.Command{Name: "gh", Args: args, Dir: g.Dir})
	if err != nil {
		return "", fmt.Errorf("run gh: %w", err)
	}
	if res.ExitCode != 0 {
		return "", fmt.Errorf("gh exited %d: %s", res.ExitCode, firstLine(res.Stderr))
	}
	return string(res.Stdout), nil
}

func firstLine(b []byte) string {
	line, _, _ := strings.Cut(string(bytes.TrimSpace(b)), "\n")
	return line
}
