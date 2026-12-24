package reviewermodel

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

const headSHA = "0123456789abcdef0123456789abcdef01234567"

type fakeHeadRunner struct {
	out   HeadOutput
	err   error
	calls []HeadRequest
}

func (f *fakeHeadRunner) RunHead(_ context.Context, req HeadRequest) (HeadOutput, error) {
	f.calls = append(f.calls, req)
	return f.out, f.err
}

func TestParseHeadAcceptsTheRequestForms(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		args []string
		want HeadRequest
	}{
		{"fixed reviewer", []string{"12", headSHA}, HeadRequest{PR: 12, SHA: headSHA}},
		{"session engine", []string{"12", headSHA, "engine", "opencode"}, HeadRequest{PR: 12, SHA: headSHA, Engine: "opencode"}},
	}
	for _, c := range cases {
		got, err := ParseHead(c.args)
		if err != nil {
			t.Fatalf("%s: ParseHead() error = %v", c.name, err)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("%s: ParseHead() = %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestParseHeadRefusesMalformedRequests(t *testing.T) {
	t.Parallel()
	bad := map[string][]string{
		"pr zero":          {"0", headSHA},
		"pr leading zero":  {"012", headSHA},
		"pr not a number":  {"x", headSHA},
		"sha upper case":   {"12", strings.ToUpper(headSHA)},
		"sha short":        {"12", headSHA[:39]},
		"no sha":           {"12"},
		"engine no value":  {"12", headSHA, "engine"},
		"unknown engine":   {"12", headSHA, "engine", "emacs"},
		"wrong keyword":    {"12", headSHA, "model", "opencode"},
		"extra arguments":  {"12", headSHA, "engine", "opencode", "extra"},
		"nothing at all":   {},
		"only the keyword": {"12", headSHA, "engine", ""},
	}
	for name, args := range bad {
		if _, err := ParseHead(args); err == nil {
			t.Errorf("%s: ParseHead(%q) accepted a malformed request", name, args)
		}
	}
}

func TestHeadUseCaseRunsTheRequestOnce(t *testing.T) {
	t.Parallel()
	runner := &fakeHeadRunner{out: HeadOutput{Stdout: "VERDICT PR #12 head " + headSHA + " verdict=clean merge=merged\n"}}
	uc := NewHeadUseCase(runner)
	req := HeadRequest{PR: 12, SHA: headSHA, Engine: "codex"}
	got, err := uc.Head(context.Background(), req)
	if err != nil {
		t.Fatalf("Head() error = %v", err)
	}
	if !reflect.DeepEqual(runner.calls, []HeadRequest{req}) {
		t.Fatalf("runner calls = %+v, want one call with %+v", runner.calls, req)
	}
	if got.Stdout != runner.out.Stdout {
		t.Fatalf("Head() stdout = %q, want the runner output", got.Stdout)
	}
}

func TestHeadUseCaseRefusesAnInvalidRequestBeforeRunning(t *testing.T) {
	t.Parallel()
	runner := &fakeHeadRunner{}
	uc := NewHeadUseCase(runner)
	if _, err := uc.Head(context.Background(), HeadRequest{PR: 0, SHA: headSHA}); err == nil {
		t.Fatal("Head() accepted PR 0")
	}
	if _, err := uc.Head(context.Background(), HeadRequest{PR: 12, SHA: "xyz"}); err == nil {
		t.Fatal("Head() accepted a short SHA")
	}
	if len(runner.calls) != 0 {
		t.Fatalf("runner ran for an invalid request: %+v", runner.calls)
	}
}
