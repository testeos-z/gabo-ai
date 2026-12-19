package main

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewermodel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewermodel/adapters"
)

// reviewerModelCommand wires `gabo reviewer model` (issue #1443). The reviewer's
// model is REVIEWER_OPENCODE_MODEL in its private reviewer.env; when that is unset
// the owner's OpenCode default model is used (its "model" setting only).
func reviewerModelCommand(runner kernel.Runner, getenv func(string) string, getwd func() (string, error)) *cobra.Command {
	env := adapters.EnvFile{Locate: func() (string, error) { return reviewerEnvPath(getenv) }}
	owner := adapters.OwnerDefault{Path: func() (string, error) { return openCodeConfigPath(getenv) }}
	binary := getenv("REVIEWER_OPENCODE")
	if binary == "" {
		binary = "opencode"
	}
	uc := reviewermodel.NewUseCase(
		adapters.EffectiveEnv{Env: env, Owner: owner},
		adapters.OpenCodeLister{Runner: runner, Binary: binary, Env: env, DB: openCodeDBPath(getenv)},
		adapters.IsolationTest{
			Runner: runner,
			Root: func() (string, error) {
				wd, err := getwd()
				if err != nil {
					return "", err
				}
				return adapters.ProjectRoot(wd)
			},
			Env:   env,
			Owner: owner,
		},
	)
	return reviewermodel.NewCommand(uc, os.Stdin, func() bool { return term.IsTerminal(int(os.Stdin.Fd())) })
}

// reviewerEnvPath is REVIEWER_ENV_FILE, else ${XDG_CONFIG_HOME:-~/.config}/gabo/reviewer.env.
func reviewerEnvPath(getenv func(string) string) (string, error) {
	if p := getenv("REVIEWER_ENV_FILE"); p != "" {
		return p, nil
	}
	cfg, err := configHome(getenv)
	if err != nil {
		return "", err
	}
	return filepath.Join(cfg, "gabo", "reviewer.env"), nil
}

// openCodeConfigPath is the owner's global OpenCode config, ${XDG_CONFIG_HOME:-~/.config}/opencode/opencode.json.
func openCodeConfigPath(getenv func(string) string) (string, error) {
	cfg, err := configHome(getenv)
	if err != nil {
		return "", err
	}
	return filepath.Join(cfg, "opencode", "opencode.json"), nil
}

// openCodeDBPath is the owner's OpenCode database: OPENCODE_DB, else ${XDG_DATA_HOME:-~/.local/share}/opencode/opencode.db.
// It is handed to the reviewer's run by path only and is never opened here.
func openCodeDBPath(getenv func(string) string) string {
	if p := getenv("OPENCODE_DB"); p != "" {
		return p
	}
	data := getenv("XDG_DATA_HOME")
	if data == "" {
		home := getenv("HOME")
		if !filepath.IsAbs(home) {
			return ""
		}
		data = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(data, "opencode", "opencode.db")
}

func configHome(getenv func(string) string) (string, error) {
	if cfg := getenv("XDG_CONFIG_HOME"); cfg != "" {
		return cfg, nil
	}
	home := getenv("HOME")
	if !filepath.IsAbs(home) {
		return "", errors.New("config dir: set XDG_CONFIG_HOME or HOME to an absolute path")
	}
	return filepath.Join(home, ".config"), nil
}
