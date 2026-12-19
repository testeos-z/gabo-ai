package adapters

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewermodel"
)

const modelVar = "REVIEWER_OPENCODE_MODEL"

// IsolationTest runs the opencode isolation test of the project's
// gabo-reviewer-config skill, from the project root.
type IsolationTest struct {
	Runner kernel.Runner
	Root   func() (string, error)
	Env    EnvFile
	Owner  OwnerDefault
	DB     string
}

// Run runs the isolation test with REVIEWER_OPENCODE_MODEL removed from its
// environment, so the model in reviewer.env is the one tested.
func (t IsolationTest) Run(ctx context.Context) (reviewermodel.Report, error) {
	root, err := t.Root()
	if err != nil {
		return reviewermodel.Report{}, err
	}
	script := filepath.Join(root, ".gabo", "skills", "gabo-reviewer-config", "scripts", "isolation-test.sh")
	if _, err := os.Stat(script); err != nil {
		return reviewermodel.Report{}, fmt.Errorf("isolation test not found at %s: run gabo init", script)
	}
	env := []string{}
	for _, kv := range os.Environ() {
		if kv == modelVar || strings.HasPrefix(kv, modelVar+"=") || strings.HasPrefix(kv, "OPENCODE_DB=") {
			continue
		}
		env = append(env, kv)
	}
	if db := existingFile(t.DB); db != "" {
		env = append(env, "OPENCODE_DB="+db)
	}
	// The reviewer's own setting wins; with none, the owner's OpenCode default is passed as the model.
	own, err := t.Env.Value(modelVar)
	if err != nil {
		return reviewermodel.Report{}, err
	}
	if own == "" {
		owner, err := t.Owner.Model()
		if err != nil {
			return reviewermodel.Report{}, err
		}
		if owner != "" {
			env = append(env, modelVar+"="+owner)
		}
	}
	res, err := t.Runner.Run(ctx, kernel.Command{
		Name: "bash", Args: []string{script, "opencode"}, Dir: root, Env: env, CleanEnv: true,
	})
	if err != nil {
		return reviewermodel.Report{}, err
	}
	out := string(res.Stdout)
	if len(res.Stderr) > 0 {
		out += "\n" + string(res.Stderr)
	}
	if key, kerr := t.Env.Value("OPENCODE_API_KEY"); kerr == nil {
		out = redact(out, key)
	}
	return reviewermodel.Report{Passed: res.ExitCode == 0, Output: strings.TrimSpace(out)}, nil
}

// ProjectRoot returns the nearest directory at or above start that holds gabo.yaml.
func ProjectRoot(start string) (string, error) {
	dir := start
	for {
		if _, err := os.Stat(filepath.Join(dir, "gabo.yaml")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no gabo.yaml at or above " + start + ": run gabo from a project")
		}
		dir = parent
	}
}
