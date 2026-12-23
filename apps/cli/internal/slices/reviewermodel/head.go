package reviewermodel

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
)

// HeadRequest is one review request, the same one the coder used to build by
// hand: `PR #<n> head <sha>`, with the session engine form when Engine is set.
type HeadRequest struct {
	PR     int
	SHA    string
	Engine string
}

// HeadOutput is what the user-level reviewer printed and how it ended.
type HeadOutput struct {
	ExitCode int
	Stdout   string
	Stderr   string
}

// HeadRunner runs the user-level reviewer for one request (intent 0047 S11).
type HeadRunner interface {
	RunHead(ctx context.Context, req HeadRequest) (HeadOutput, error)
}

// HeadUseCase validates one review request and runs it once.
type HeadUseCase struct {
	runner HeadRunner
}

// NewHeadUseCase wires the runner port.
func NewHeadUseCase(runner HeadRunner) *HeadUseCase {
	return &HeadUseCase{runner: runner}
}

// Head refuses a malformed request before anything runs, then runs it once.
func (u *HeadUseCase) Head(ctx context.Context, req HeadRequest) (HeadOutput, error) {
	if err := req.Validate(); err != nil {
		return HeadOutput{}, err
	}
	return u.runner.RunHead(ctx, req)
}

var (
	headSHAPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)
	prPattern      = regexp.MustCompile(`^[1-9][0-9]*$`)
	reviewEngines  = []string{"claude", "codex", "pi", "opencode"}
)

// Validate checks the request with the same rules the reviewer script applies:
// a positive PR number, a 40-character lower-case SHA and an optional engine
// from the four review engines.
func (r HeadRequest) Validate() error {
	if r.PR <= 0 {
		return fmt.Errorf("PR number %d is not a positive number", r.PR)
	}
	if !headSHAPattern.MatchString(r.SHA) {
		return fmt.Errorf("head %q is not a 40-character lower-case SHA", r.SHA)
	}
	if r.Engine != "" && !slices.Contains(reviewEngines, r.Engine) {
		return fmt.Errorf("engine %q is not one of claude, codex, pi, opencode", r.Engine)
	}
	return nil
}

// ParseHead reads the arguments after `head`: `<pr> <sha>`, or
// `<pr> <sha> engine <engine>`.
func ParseHead(args []string) (HeadRequest, error) {
	const usage = "usage: gabo reviewer head <pr> <sha> [engine <claude|codex|pi|opencode>]"
	if len(args) != 2 && len(args) != 4 {
		return HeadRequest{}, errors.New(usage)
	}
	if !prPattern.MatchString(args[0]) {
		return HeadRequest{}, fmt.Errorf("PR number %q is not a positive number: %s", args[0], usage)
	}
	pr, err := strconv.Atoi(args[0])
	if err != nil {
		return HeadRequest{}, fmt.Errorf("PR number %q is out of range", args[0])
	}
	req := HeadRequest{PR: pr, SHA: args[1]}
	if len(args) == 4 {
		if args[2] != "engine" || !slices.Contains(reviewEngines, args[3]) {
			return HeadRequest{}, errors.New(usage)
		}
		req.Engine = args[3]
	}
	if err := req.Validate(); err != nil {
		return HeadRequest{}, err
	}
	return req, nil
}
