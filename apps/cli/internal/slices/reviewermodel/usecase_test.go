package reviewermodel

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

type fakeEnv struct {
	model   string
	readErr error
	setErr  error
	set     []string
}

func (f *fakeEnv) Model(context.Context) (string, error) { return f.model, f.readErr }

func (f *fakeEnv) SetModel(_ context.Context, model string) error {
	if f.setErr != nil {
		return f.setErr
	}
	f.set = append(f.set, model)
	f.model = model
	return nil
}

type fakeLister struct {
	models []string
	err    error
	calls  int
}

func (f *fakeLister) List(context.Context) ([]string, error) {
	f.calls++
	return f.models, f.err
}

type fakeTester struct {
	report Report
	err    error
	calls  int
}

func (f *fakeTester) Run(context.Context) (Report, error) {
	f.calls++
	return f.report, f.err
}

var listed = []string{"acme/alpha", "acme/beta"}

func fakes(pass bool) (*fakeEnv, *fakeLister, *fakeTester) {
	return &fakeEnv{model: "acme/alpha"}, &fakeLister{models: listed},
		&fakeTester{report: Report{Passed: pass, Output: "isolation test passed"}}
}

func TestSetWritesTheModelAndRunsTheIsolationTest(t *testing.T) {
	t.Parallel()
	env, lister, tester := fakes(true)
	res, err := NewUseCase(env, lister, tester).Set(context.Background(), "acme/beta")
	if err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	if want := []string{"acme/beta"}; !reflect.DeepEqual(env.set, want) {
		t.Fatalf("written models = %v, want %v", env.set, want)
	}
	if tester.calls != 1 {
		t.Fatalf("isolation test runs = %d, want 1", tester.calls)
	}
	if res.Model != "acme/beta" || !res.Test.Passed || res.Test.Output != "isolation test passed" {
		t.Fatalf("result = %+v", res)
	}
}

func TestSetRefusesAModelOutsideTheList(t *testing.T) {
	t.Parallel()
	env, lister, tester := fakes(true)
	_, err := NewUseCase(env, lister, tester).Set(context.Background(), "acme/gamma")
	if err == nil || !strings.Contains(err.Error(), "acme/gamma") {
		t.Fatalf("Set() error = %v, want one naming acme/gamma", err)
	}
	if len(env.set) != 0 || tester.calls != 0 {
		t.Fatalf("refused model wrote %v and ran the test %d times", env.set, tester.calls)
	}
}

func TestSetRefusesAMalformedModelID(t *testing.T) {
	t.Parallel()
	for _, model := range []string{"", "acme/beta;rm", "acme beta", "acme/bé", "acme/beta\nX=1"} {
		env, lister, tester := fakes(true)
		if _, err := NewUseCase(env, lister, tester).Set(context.Background(), model); err == nil {
			t.Fatalf("Set(%q) error = nil, want a refusal", model)
		}
		if len(env.set) != 0 || lister.calls != 0 {
			t.Fatalf("Set(%q) wrote %v or listed %d times", model, env.set, lister.calls)
		}
	}
}

func TestSetKeepsTheModelWhenTheTestFails(t *testing.T) {
	t.Parallel()
	env, lister, tester := fakes(false)
	tester.report.Output = "Error: Model unavailable: acme/beta"
	res, err := NewUseCase(env, lister, tester).Set(context.Background(), "acme/beta")
	if err != nil {
		t.Fatalf("Set() error = %v, want nil: the test result is reported, not returned", err)
	}
	if want := []string{"acme/beta"}; !reflect.DeepEqual(env.set, want) {
		t.Fatalf("written models = %v, want %v", env.set, want)
	}
	if res.Test.Passed || !strings.Contains(res.Test.Output, "Model unavailable") {
		t.Fatalf("result = %+v", res)
	}
}

func TestSetReportsAWriteFailureAndSkipsTheTest(t *testing.T) {
	t.Parallel()
	env, lister, tester := fakes(true)
	env.setErr = errTest
	if _, err := NewUseCase(env, lister, tester).Set(context.Background(), "acme/beta"); err == nil {
		t.Fatal("Set() error = nil, want the write failure")
	}
	if tester.calls != 0 {
		t.Fatalf("isolation test ran %d times after a failed write", tester.calls)
	}
}

func TestCurrentAndListReadThePorts(t *testing.T) {
	t.Parallel()
	env, lister, tester := fakes(true)
	uc := NewUseCase(env, lister, tester)
	cur, err := uc.Current(context.Background())
	if err != nil || cur != "acme/alpha" {
		t.Fatalf("Current() = %q, %v", cur, err)
	}
	models, err := uc.List(context.Background())
	if err != nil || !reflect.DeepEqual(models, listed) {
		t.Fatalf("List() = %v, %v", models, err)
	}
	if len(env.set) != 0 || tester.calls != 0 {
		t.Fatal("reading wrote or tested")
	}
}

func TestParseChoiceAcceptsANumberOrAnExactID(t *testing.T) {
	t.Parallel()
	cases := map[string]string{"1": "acme/alpha", " 2 ": "acme/beta", "acme/beta": "acme/beta"}
	for answer, want := range cases {
		got, err := ParseChoice(listed, answer)
		if err != nil || got != want {
			t.Fatalf("ParseChoice(%q) = %q, %v; want %q", answer, got, err, want)
		}
	}
	for _, answer := range []string{"", "0", "3", "x", "acme/gamma"} {
		if got, err := ParseChoice(listed, answer); err == nil {
			t.Fatalf("ParseChoice(%q) = %q, want an error", answer, got)
		}
	}
}
