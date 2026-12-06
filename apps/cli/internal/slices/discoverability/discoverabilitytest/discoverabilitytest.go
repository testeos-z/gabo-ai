// Package discoverabilitytest holds fakes of the discoverability ports.
package discoverabilitytest

import (
	"context"
	"sync"
)

// Runner satisfies discoverability.GHRunner and HostRunner. It records every
// call and answers with the scripted Stdout and Err.
type Runner struct {
	Stdout string
	Err    error

	mu    sync.Mutex
	calls [][]string
}

// Run records args and returns the scripted result.
func (r *Runner) Run(_ context.Context, args ...string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, append([]string(nil), args...))
	return r.Stdout, r.Err
}

// Calls returns a copy of the recorded argument lists, in call order.
func (r *Runner) Calls() [][]string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([][]string, len(r.calls))
	for i, c := range r.calls {
		out[i] = append([]string(nil), c...)
	}
	return out
}
