package adapters

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
)

// ownerNamed writes a stub owner config named name under <config>/opencode (empty content: no file).
func ownerNamed(t *testing.T, name, content string) OwnerDefault {
	t.Helper()
	dir := t.TempDir()
	if content != "" {
		writeMode(t, filepath.Join(dir, "opencode", name), content, 0o644)
	}
	return OwnerDefault{Dir: func() (string, error) { return dir, nil }}
}

// ownerAt writes a stub owner opencode.json (empty content: no file).
func ownerAt(t *testing.T, content string) OwnerDefault {
	t.Helper()
	return ownerNamed(t, "opencode.json", content)
}

func emptyEnv(t *testing.T) EnvFile {
	t.Helper()
	env, _ := envAt(t, "reviewer.env")
	return env
}

func TestOwnerDefaultReadsOnlyTheModelSetting(t *testing.T) {
	t.Parallel()
	owner := ownerAt(t, `{"model":"acme/owner","theme":"dark","provider":{"acme":{"options":{"apiKey":"KEY_FAKE"}}}}`)
	got, err := owner.Model()
	if err != nil || got != "acme/owner" {
		t.Fatalf("Model() = %q, %v", got, err)
	}
}

func TestOwnerDefaultReadsJSONCWithCommentsAndTrailingCommas(t *testing.T) {
	t.Parallel()
	owner := ownerNamed(t, "opencode.jsonc", "// owner\n{\n  /* default */\n  \"model\": \"acme/owner\", // why\n}\n")
	got, err := owner.Model()
	if err != nil || got != "acme/owner" {
		t.Fatalf("Model() = %q, %v", got, err)
	}
}

func TestOwnerDefaultPrefersJSONCOverJSON(t *testing.T) {
	t.Parallel()
	owner := ownerNamed(t, "opencode.jsonc", `{"model":"acme/jsonc",}`)
	dir, _ := owner.Dir()
	writeMode(t, filepath.Join(dir, "opencode", "opencode.json"), `{"model":"acme/json"}`, 0o644)
	got, err := owner.Model()
	if err != nil || got != "acme/jsonc" {
		t.Fatalf("Model() = %q, %v; want the jsonc file", got, err)
	}
}

func TestOwnerDefaultIsEmptyWhenNothingIsSet(t *testing.T) {
	t.Parallel()
	got, err := ownerAt(t, "").Model()
	if err != nil || got != "" {
		t.Fatalf("Model() = %q, %v", got, err)
	}
}

func TestOwnerDefaultRefusesAConfigItCannotRead(t *testing.T) {
	t.Parallel()
	if _, err := ownerAt(t, "{not json").Model(); err == nil {
		t.Fatal("Model() error = nil, want a refusal")
	}
}

func TestEffectiveEnvFallsBackToTheOwnerDefault(t *testing.T) {
	t.Parallel()
	eff := EffectiveEnv{Env: emptyEnv(t), Owner: ownerAt(t, `{"model":"acme/owner"}`)}
	got, err := eff.Model(context.Background())
	if err != nil || got != "acme/owner" {
		t.Fatalf("Model() = %q, %v", got, err)
	}
}

func TestEffectiveEnvPrefersTheReviewerSetting(t *testing.T) {
	t.Parallel()
	env, path := envAt(t, "reviewer.env")
	writeMode(t, path, "REVIEWER_OPENCODE_MODEL=acme/alpha\n", 0o600)
	eff := EffectiveEnv{Env: env, Owner: ownerAt(t, `{"model":"acme/owner"}`)}
	got, err := eff.Model(context.Background())
	if err != nil || got != "acme/alpha" {
		t.Fatalf("Model() = %q, %v", got, err)
	}
}

func TestEffectiveEnvIsEmptyWhenNothingIsSet(t *testing.T) {
	t.Parallel()
	eff := EffectiveEnv{Env: emptyEnv(t), Owner: ownerAt(t, "")}
	got, err := eff.Model(context.Background())
	if err != nil || got != "" {
		t.Fatalf("Model() = %q, %v", got, err)
	}
}

func okRun(kernel.Command) (kernel.Result, error) {
	return kernel.Result{Stdout: []byte("isolation test passed\n")}, nil
}

func TestIsolationTestUsesTheOwnerDefaultWhenUnset(t *testing.T) {
	root := projectWithScript(t)
	runner := &kerneltest.Runner{Handle: okRun}
	it := IsolationTest{Runner: runner, Root: func() (string, error) { return root, nil },
		Env: emptyEnv(t), Owner: ownerAt(t, `{"model":"acme/owner"}`)}
	if _, err := it.Run(context.Background()); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if env := runner.Calls[0].Command.Env; !slices.Contains(env, "REVIEWER_OPENCODE_MODEL=acme/owner") {
		t.Fatalf("env lacks the owner default model: %v", env)
	}
}

func TestIsolationTestKeepsTheReviewerSettingOverTheOwnerDefault(t *testing.T) {
	root := projectWithScript(t)
	env, path := envAt(t, "reviewer.env")
	writeMode(t, path, "REVIEWER_OPENCODE_MODEL=acme/alpha\n", 0o600)
	runner := &kerneltest.Runner{Handle: okRun}
	it := IsolationTest{Runner: runner, Root: func() (string, error) { return root, nil },
		Env: env, Owner: ownerAt(t, `{"model":"acme/owner"}`)}
	if _, err := it.Run(context.Background()); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	for _, kv := range runner.Calls[0].Command.Env {
		if kv == "REVIEWER_OPENCODE_MODEL=acme/owner" {
			t.Fatal("owner default overrode the reviewer setting")
		}
	}
}
