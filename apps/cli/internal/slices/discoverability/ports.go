package discoverability

import "context"

// GHRunner runs the gh CLI with args and returns its stdout. An error covers a
// missing gh, a missing login and a failed call; the caller then prints the
// repository link and writes nothing (S11).
type GHRunner interface {
	Run(ctx context.Context, args ...string) (stdout string, err error)
}

// HostRunner runs the repository host's CLI for pull request operations (D4).
// An error covers a missing or unauthenticated host CLI and a failed call.
type HostRunner interface {
	Run(ctx context.Context, args ...string) (stdout string, err error)
}
