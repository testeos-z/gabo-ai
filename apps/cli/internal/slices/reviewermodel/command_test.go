package reviewermodel

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func runCommand(t *testing.T, uc *UseCase, stdin string, terminal bool, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := NewCommand(uc, strings.NewReader(stdin), func() bool { return terminal })
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestCommandListPrintsTheModelsAndChangesNothing(t *testing.T) {
	t.Parallel()
	env, lister, tester := fakes(true)
	out, err := runCommand(t, NewUseCase(env, lister, tester), "", false, "model", "--list")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if out != "acme/alpha\nacme/beta\n" {
		t.Fatalf("output = %q", out)
	}
	if len(env.set) != 0 || tester.calls != 0 {
		t.Fatal("--list wrote or tested")
	}
}

func TestCommandModelArgSetsAndReportsTheTest(t *testing.T) {
	t.Parallel()
	env, lister, tester := fakes(true)
	out, err := runCommand(t, NewUseCase(env, lister, tester), "", false, "model", "acme/beta")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !reflect.DeepEqual(env.set, []string{"acme/beta"}) {
		t.Fatalf("written = %v", env.set)
	}
	if !strings.Contains(out, "acme/beta") || !strings.Contains(out, "isolation test passed") {
		t.Fatalf("output = %q", out)
	}
}

func TestCommandModelArgRefusesAnUnlistedModel(t *testing.T) {
	t.Parallel()
	env, lister, tester := fakes(true)
	_, err := runCommand(t, NewUseCase(env, lister, tester), "", false, "model", "acme/gamma")
	if err == nil || !strings.Contains(err.Error(), "acme/gamma") {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(env.set) != 0 {
		t.Fatalf("written = %v", env.set)
	}
}

func TestCommandModelArgFailsWhenTheTestFails(t *testing.T) {
	t.Parallel()
	env, lister, tester := fakes(false)
	tester.report.Output = "Error: Model unavailable: acme/beta"
	out, err := runCommand(t, NewUseCase(env, lister, tester), "", false, "model", "acme/beta")
	if err == nil {
		t.Fatal("Execute() error = nil, want the failed isolation test")
	}
	if !strings.Contains(out, "Error: Model unavailable: acme/beta") {
		t.Fatalf("output does not carry the real error: %q", out)
	}
	if !reflect.DeepEqual(env.set, []string{"acme/beta"}) {
		t.Fatalf("written = %v", env.set)
	}
}

func TestCommandInteractivePicksByNumber(t *testing.T) {
	t.Parallel()
	env, lister, tester := fakes(true)
	out, err := runCommand(t, NewUseCase(env, lister, tester), "2\n", true, "model")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	for _, want := range []string{"Current model: acme/alpha", "1. acme/alpha", "2. acme/beta", "Pick a model by number:"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output lacks %q:\n%s", want, out)
		}
	}
	if !reflect.DeepEqual(env.set, []string{"acme/beta"}) {
		t.Fatalf("written = %v", env.set)
	}
}

func TestCommandInteractiveRefusesABadChoice(t *testing.T) {
	t.Parallel()
	env, lister, tester := fakes(true)
	if _, err := runCommand(t, NewUseCase(env, lister, tester), "9\n", true, "model"); err == nil {
		t.Fatal("Execute() error = nil, want a refusal of choice 9")
	}
	if len(env.set) != 0 || tester.calls != 0 {
		t.Fatalf("bad choice wrote %v or tested", env.set)
	}
}

func TestCommandWithoutATerminalNeedsAModelOrList(t *testing.T) {
	t.Parallel()
	env, lister, tester := fakes(true)
	_, err := runCommand(t, NewUseCase(env, lister, tester), "2\n", false, "model")
	if err == nil || !strings.Contains(err.Error(), "--list") {
		t.Fatalf("Execute() error = %v, want a hint naming --list", err)
	}
	if len(env.set) != 0 || lister.calls != 0 {
		t.Fatal("no-terminal call wrote or listed")
	}
}
