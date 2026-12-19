package adapters

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
)

// Like the shell resolve_opencode_model: an empty or invalid model in the first file falls through to the next.
func twoOwnerFiles(t *testing.T, jsonc, json string) OwnerDefault {
	t.Helper()
	owner := ownerNamed(t, "opencode.jsonc", jsonc)
	dir, _ := owner.Dir()
	writeMode(t, filepath.Join(dir, "opencode", "opencode.json"), json, 0o644)
	return owner
}

func TestOwnerDefaultFallsThroughToJSONWhenJSONCHasNoModel(t *testing.T) {
	t.Parallel()
	got, err := twoOwnerFiles(t, `{"theme":"dark"}`, `{"model":"p/json-model"}`).Model()
	if err != nil || got != "p/json-model" {
		t.Fatalf("Model() = %q, %v; want p/json-model from opencode.json", got, err)
	}
}

func TestOwnerDefaultFallsThroughWhenTheModelFailsTheCharset(t *testing.T) {
	t.Parallel()
	got, err := twoOwnerFiles(t, `{"model":"bad model!"}`, `{"model":"p/json-model"}`).Model()
	if err != nil || got != "p/json-model" {
		t.Fatalf("Model() = %q, %v; want p/json-model from opencode.json", got, err)
	}
}

// OPENCODE_DB is passed only when the file exists: OpenCode must never create an empty database in the owner data dir.
func okModels(kernel.Command) (kernel.Result, error) {
	return kernel.Result{Stdout: []byte("acme/alpha\n")}, nil
}

func TestListerOmitsOpenCodeDBWhenMissing(t *testing.T) {
	t.Parallel()
	lister, runner := listerWith(t, "OPENCODE_API_KEY=KEY_FAKE\n", okModels)
	if _, err := lister.List(context.Background()); err != nil {
		t.Fatalf("List() error = %v", err)
	}
	for _, kv := range runner.Calls[0].Command.Env {
		if len(kv) >= len("OPENCODE_DB=") && kv[:len("OPENCODE_DB=")] == "OPENCODE_DB=" {
			t.Fatalf("missing database passed to opencode: %s", kv)
		}
	}
}

func TestIsolationTestPassesOpenCodeDBOnlyWhenItExists(t *testing.T) {
	root := projectWithScript(t)
	t.Setenv("OPENCODE_DB", filepath.Join(t.TempDir(), "owner-missing.db"))
	db := filepath.Join(t.TempDir(), "opencode.db")
	runner := &kerneltest.Runner{Handle: okRun}
	it := IsolationTest{Runner: runner, Root: func() (string, error) { return root, nil },
		Env: emptyEnv(t), Owner: ownerAt(t, ""), DB: db}
	if _, err := it.Run(context.Background()); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if env := runner.Calls[0].Command.Env; slices.Contains(env, "OPENCODE_DB="+db) || hasEnvPrefix(env, "OPENCODE_DB=") {
		t.Fatalf("missing database passed to the isolation run: %v", env)
	}
	if err := os.WriteFile(db, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := it.Run(context.Background()); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if env := runner.Calls[1].Command.Env; !slices.Contains(env, "OPENCODE_DB="+db) {
		t.Fatalf("existing database not passed to the isolation run: %v", env)
	}
}

func hasEnvPrefix(env []string, prefix string) bool {
	for _, kv := range env {
		if len(kv) >= len(prefix) && kv[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}
