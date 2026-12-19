package adapters

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
)

func envAt(t *testing.T, name string) (EnvFile, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "gabo", name)
	return EnvFile{Locate: func() (string, error) { return path, nil }}, path
}

func writeMode(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

func permOf(t *testing.T, path string) os.FileMode {
	t.Helper()
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return fi.Mode().Perm()
}

func TestSetModelCreatesTheFileWithMode600(t *testing.T) {
	t.Parallel()
	env, path := envAt(t, "reviewer.env")
	if err := env.SetModel(context.Background(), "acme/beta"); err != nil {
		t.Fatalf("SetModel() error = %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "REVIEWER_OPENCODE_MODEL=acme/beta\n" {
		t.Fatalf("content = %q", raw)
	}
	if p := permOf(t, path); p != 0o600 {
		t.Fatalf("mode = %v, want 0600", p)
	}
}

func TestSetModelKeepsOtherLinesAndMode(t *testing.T) {
	t.Parallel()
	env, path := envAt(t, "reviewer.env")
	writeMode(t, path, "# keep\nOPENCODE_API_KEY=KEY_FAKE\nREVIEWER_OPENCODE_MODEL=acme/alpha\n", 0o600)
	if err := env.SetModel(context.Background(), "acme/beta"); err != nil {
		t.Fatalf("SetModel() error = %v", err)
	}
	raw, _ := os.ReadFile(path)
	if want := "# keep\nOPENCODE_API_KEY=KEY_FAKE\nREVIEWER_OPENCODE_MODEL=acme/beta\n"; string(raw) != want {
		t.Fatalf("content = %q, want %q", raw, want)
	}
	if p := permOf(t, path); p != 0o600 {
		t.Fatalf("mode = %v, want 0600", p)
	}
}

func TestSetModelRefusesAFileThatIsNotMode600(t *testing.T) {
	t.Parallel()
	env, path := envAt(t, "reviewer.env")
	writeMode(t, path, "OPENCODE_API_KEY=KEY_FAKE\n", 0o644)
	if err := env.SetModel(context.Background(), "acme/beta"); err == nil {
		t.Fatal("SetModel() error = nil, want a refusal")
	}
	raw, _ := os.ReadFile(path)
	if string(raw) != "OPENCODE_API_KEY=KEY_FAKE\n" {
		t.Fatalf("refused file was changed: %q", raw)
	}
}

func TestModelReadsTheModelLine(t *testing.T) {
	t.Parallel()
	env, path := envAt(t, "reviewer.env")
	writeMode(t, path, "REVIEWER_OPENCODE_MODEL=acme/alpha\n", 0o600)
	got, err := env.Model(context.Background())
	if err != nil || got != "acme/alpha" {
		t.Fatalf("Model() = %q, %v", got, err)
	}
}

func listerWith(t *testing.T, envContent string, handle func(kernel.Command) (kernel.Result, error)) (OpenCodeLister, *kerneltest.Runner) {
	t.Helper()
	env, path := envAt(t, "reviewer.env")
	if envContent != "" {
		writeMode(t, path, envContent, 0o600)
	}
	runner := &kerneltest.Runner{Handle: handle}
	return OpenCodeLister{Runner: runner, Binary: "opencode", Env: env, DB: filepath.Join(t.TempDir(), "opencode.db")}, runner
}

func TestListerRunsOpenCodeIsolatedAndParsesModels(t *testing.T) {
	t.Parallel()
	lister, runner := listerWith(t, "OPENCODE_API_KEY=KEY_FAKE\n", func(kernel.Command) (kernel.Result, error) {
		return kernel.Result{Stdout: []byte("Models:\nacme/alpha\nacme/beta\nnot a model\n")}, nil
	})
	models, err := lister.List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if want := []string{"acme/alpha", "acme/beta"}; !reflect.DeepEqual(models, want) {
		t.Fatalf("models = %v, want %v", models, want)
	}
	if len(runner.Calls) != 1 {
		t.Fatalf("runs = %d", len(runner.Calls))
	}
	cmd := runner.Calls[0].Command
	if !cmd.CleanEnv || cmd.Name != "opencode" || !reflect.DeepEqual(cmd.Args, []string{"models", "--standalone"}) {
		t.Fatalf("command = %+v", cmd)
	}
	var home string
	hasKey := false
	for _, kv := range cmd.Env {
		if strings.HasPrefix(kv, "HOME=") {
			home = strings.TrimPrefix(kv, "HOME=")
		}
		if kv == "OPENCODE_API_KEY=KEY_FAKE" {
			hasKey = true
		}
	}
	if !hasKey || home == "" || home == os.Getenv("HOME") {
		t.Fatalf("env lacks the key or an own HOME: home=%q", home)
	}
}

func TestListerUsesTheOwnerLoginWithoutAKey(t *testing.T) {
	t.Parallel()
	lister, runner := listerWith(t, "REVIEWER_OPENCODE_MODEL=acme/alpha\n", func(kernel.Command) (kernel.Result, error) {
		return kernel.Result{Stdout: []byte("acme/alpha\n")}, nil
	})
	writeMode(t, lister.DB, "", 0o600)
	if _, err := lister.List(context.Background()); err != nil {
		t.Fatalf("List() error = %v, want a run with the owner login and no key", err)
	}
	env := runner.Calls[0].Command.Env
	if !slices.Contains(env, "OPENCODE_DB="+lister.DB) {
		t.Fatalf("env lacks OPENCODE_DB=%s: %v", lister.DB, env)
	}
	for _, kv := range env {
		if strings.HasPrefix(kv, "OPENCODE_API_KEY=") {
			t.Fatalf("key passed although unset: %s", kv)
		}
	}
}

func TestKeyNeverPrinted(t *testing.T) {
	t.Parallel()
	lister, _ := listerWith(t, "OPENCODE_API_KEY=KEY_FAKE\n", func(kernel.Command) (kernel.Result, error) {
		return kernel.Result{Stderr: []byte("auth failed for KEY_FAKE"), ExitCode: 1}, nil
	})
	_, err := lister.List(context.Background())
	if err == nil {
		t.Fatal("List() error = nil, want the failed run")
	}
	if strings.Contains(err.Error(), "KEY_FAKE") {
		t.Fatalf("error prints the key: %v", err)
	}
}

func projectWithScript(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	script := filepath.Join(root, ".gabo", "skills", "gabo-reviewer-config", "scripts", "isolation-test.sh")
	writeMode(t, script, "#!/usr/bin/env bash\n", 0o755)
	return root
}

func TestIsolationTestRunsTheScriptWithoutTheModelVariable(t *testing.T) {
	t.Setenv("REVIEWER_OPENCODE_MODEL", "acme/env")
	root := projectWithScript(t)
	runner := &kerneltest.Runner{Handle: func(kernel.Command) (kernel.Result, error) {
		return kernel.Result{Stdout: []byte("isolation test passed (1.0; model: acme/beta)\n")}, nil
	}}
	report, err := IsolationTest{Runner: runner, Root: func() (string, error) { return root, nil }, Env: emptyEnv(t), Owner: ownerAt(t, "")}.Run(context.Background())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !report.Passed || !strings.Contains(report.Output, "isolation test passed") {
		t.Fatalf("report = %+v", report)
	}
	cmd := runner.Calls[0].Command
	script := filepath.Join(root, ".gabo", "skills", "gabo-reviewer-config", "scripts", "isolation-test.sh")
	if cmd.Name != "bash" || !reflect.DeepEqual(cmd.Args, []string{script, "opencode"}) || cmd.Dir != root {
		t.Fatalf("command = %+v", cmd)
	}
	for _, kv := range cmd.Env {
		if strings.HasPrefix(kv, "REVIEWER_OPENCODE_MODEL=") {
			t.Fatalf("env still carries the model variable: %s", kv)
		}
	}
}

func TestIsolationTestReportsTheRealError(t *testing.T) {
	t.Parallel()
	root := projectWithScript(t)
	runner := &kerneltest.Runner{Handle: func(kernel.Command) (kernel.Result, error) {
		return kernel.Result{Stderr: []byte("Error: Model unavailable: acme/beta\n"), ExitCode: 1}, nil
	}}
	report, err := IsolationTest{Runner: runner, Root: func() (string, error) { return root, nil }, Env: emptyEnv(t), Owner: ownerAt(t, "")}.Run(context.Background())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if report.Passed || !strings.Contains(report.Output, "Model unavailable: acme/beta") {
		t.Fatalf("report = %+v", report)
	}
}

func TestIsolationTestNeedsTheScript(t *testing.T) {
	t.Parallel()
	runner := &kerneltest.Runner{}
	_, err := IsolationTest{Runner: runner, Root: func() (string, error) { return t.TempDir(), nil }}.Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "gabo init") {
		t.Fatalf("Run() error = %v, want a hint to run gabo init", err)
	}
	if len(runner.Calls) != 0 {
		t.Fatal("ran a missing script")
	}
}

func TestProjectRootFindsTheNearestGaboYaml(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeMode(t, filepath.Join(root, "gabo.yaml"), "version: 1\n", 0o644)
	nested := filepath.Join(root, "apps", "cli")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := ProjectRoot(nested)
	if err != nil || got != root {
		t.Fatalf("ProjectRoot() = %q, %v; want %q", got, err, root)
	}
}
