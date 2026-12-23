package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
)

// Issue #1584: the wired init looks for the badge pull request without a
// terminal, and never with CI set. The runner is a fake whose gh always
// fails, so no test reaches the real host.
func TestInitBadgeDependsOnCI(t *testing.T) {
	for _, c := range []struct {
		ci   string
		want bool
	}{{"", true}, {"true", false}} {
		t.Run("CI="+c.ci, func(t *testing.T) {
			project := t.TempDir()
			cfg := "repo:\n  name: o/r\n  integration_branch: dev\nruntimes:\n  coder: opencode\n  reviewer: opencode\n  assistant: opencode\n"
			if err := os.WriteFile(filepath.Join(project, "gabo.yaml"), []byte(cfg), 0o644); err != nil {
				t.Fatal(err)
			}
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_DATA_HOME", t.TempDir())
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			t.Setenv("CI", c.ci)
			t.Chdir(project)
			asked := false
			runner := &kerneltest.Runner{Handle: func(cmd kernel.Command) (kernel.Result, error) {
				if cmd.Name == "gh" && strings.HasPrefix(strings.Join(cmd.Args, " "), "pr list -R o/r") {
					asked = true
				}
				return kernel.Result{}, errors.New("not installed in the test")
			}}
			var out bytes.Buffer
			root := newRootCommand(deps{version: "1.2.3", runner: runner})
			root.SetOut(&out)
			root.SetArgs([]string{"init"})
			if err := root.Execute(); err != nil {
				t.Fatalf("init: %v\n%s", err, out.String())
			}
			if asked != c.want {
				t.Errorf("badge lookup = %v; want %v\n%s", asked, c.want, out.String())
			}
		})
	}
}
