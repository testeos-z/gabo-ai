package reviewermodel

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// UseCase shows, lists and sets the reviewer's OpenCode model. It never sees the key.
type UseCase struct {
	env    Env
	lister Lister
	tester Tester
}

// Result is the outcome of Set: the model written and the isolation test report.
type Result struct {
	Model string
	Test  Report
}

// NewUseCase wires the ports.
func NewUseCase(env Env, lister Lister, tester Tester) *UseCase {
	return &UseCase{env: env, lister: lister, tester: tester}
}

var modelPattern = regexp.MustCompile(`^[A-Za-z0-9._:@/#-]+$`)

// ValidModel reports whether the model id has the reviewer's allowed charset.
func ValidModel(model string) bool { return modelPattern.MatchString(model) }

// Current returns the model in the reviewer env file, "" when unset.
func (u *UseCase) Current(ctx context.Context) (string, error) { return u.env.Model(ctx) }

// List returns the models the reviewer can use.
func (u *UseCase) List(ctx context.Context) ([]string, error) { return u.lister.List(ctx) }

// Set refuses a malformed model or one outside the list, writes the model line
// and then runs the isolation test. A failed test is reported in the result: the
// model stays written so the owner can read the real error and choose again.
func (u *UseCase) Set(ctx context.Context, model string) (Result, error) {
	if !ValidModel(model) {
		return Result{}, fmt.Errorf("invalid model %q: use provider/model with letters, digits and . _ : @ / # -", model)
	}
	models, err := u.lister.List(ctx)
	if err != nil {
		return Result{}, err
	}
	if !slices.Contains(models, model) {
		return Result{}, fmt.Errorf("model %q is not in the list the reviewer can use (gabo reviewer model --list)", model)
	}
	if err := u.env.SetModel(ctx, model); err != nil {
		return Result{}, err
	}
	report, err := u.tester.Run(ctx)
	if err != nil {
		return Result{Model: model}, err
	}
	return Result{Model: model, Test: report}, nil
}

// ParseChoice maps an answer to one listed model: a 1-based number or an exact model id.
func ParseChoice(models []string, answer string) (string, error) {
	a := strings.TrimSpace(answer)
	if n, err := strconv.Atoi(a); err == nil {
		if n < 1 || n > len(models) {
			return "", fmt.Errorf("choice %d is not in 1..%d", n, len(models))
		}
		return models[n-1], nil
	}
	if slices.Contains(models, a) {
		return a, nil
	}
	return "", fmt.Errorf("%q is neither a number from 1 to %d nor a listed model", a, len(models))
}
