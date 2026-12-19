package reviewermodel

import "context"

// Env reads and writes the reviewer's private env file: the REVIEWER_OPENCODE_MODEL
// line only, every other line kept byte-for-byte.
type Env interface {
	// Model returns the REVIEWER_OPENCODE_MODEL value, "" when unset.
	Model(ctx context.Context) (string, error)
	// SetModel writes the REVIEWER_OPENCODE_MODEL line.
	SetModel(ctx context.Context, model string) error
}

// Lister lists the OpenCode models the reviewer can use, under its isolation.
type Lister interface {
	List(ctx context.Context) ([]string, error)
}

// Tester runs the opencode isolation test of the reviewer.
type Tester interface {
	Run(ctx context.Context) (Report, error)
}

// Report is the outcome of the isolation test. Output is its own text, which
// carries the real error when the test failed.
type Report struct {
	Passed bool
	Output string
}
