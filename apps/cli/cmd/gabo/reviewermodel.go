package main

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/osfs"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewerchecks"
	checksadapters "github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewerchecks/adapters"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewermodel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewermodel/adapters"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewerprofiles"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewplan"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewplan/adapters/gitrepo"
)

// reviewerModelCommand wires `gabo reviewer model` (issue #1443). The reviewer's
// model is REVIEWER_OPENCODE_MODEL in its private reviewer.env; when that is unset
// the owner's OpenCode default model is used (its "model" setting only).
func reviewerModelCommand(runner kernel.Runner, getenv func(string) string, getwd func() (string, error)) *cobra.Command {
	env := adapters.EnvFile{Locate: func() (string, error) { return reviewerEnvPath(getenv) }}
	owner := adapters.OwnerDefault{Dir: func() (string, error) { return configHome(getenv) }}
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
			DB:    openCodeDBPath(getenv),
		},
	)
	group := reviewermodel.NewCommand(uc, os.Stdin, func() bool { return term.IsTerminal(int(os.Stdin.Fd())) })
	group.AddCommand(reviewerprofiles.NewCommand(reviewerProfilesUseCase(getwd)))
	group.AddCommand(reviewerprofiles.NewExplainCommand(reviewerProfilesUseCase(getwd)))
	group.AddCommand(reviewermodel.NewPlanCommand(reviewplan.Reader{Repo: gitrepo.Git{Runner: runner}}))
	group.AddCommand(reviewerchecks.NewCommand(reviewerChecksUseCase(getwd)))
	group.AddCommand(reviewermodel.NewHeadCommand(reviewermodel.NewHeadUseCase(adapters.HeadScript{
		Runner: runner,
		Locate: func() (string, error) {
			return adapters.ReviewerScriptPath(getenv, adapters.FileExists)
		},
	})))
	return group
}

// reviewerChecksUseCase copies base check scripts into .gabo/review/checks of the
// project that holds the working directory (intent 0046 S16).
func reviewerChecksUseCase(getwd func() (string, error)) *reviewerchecks.UseCase {
	return reviewerchecks.NewUseCase(checksadapters.Disk{}, func() (string, error) {
		wd, err := getwd()
		if err != nil {
			return "", err
		}
		return adapters.ProjectRoot(wd)
	}, reviewerchecks.Catalog())
}

// reviewerProfilesUseCase edits review.profiles in the gabo.yaml of the project
// that holds the working directory (intent 0046 S12).
func reviewerProfilesUseCase(getwd func() (string, error)) *reviewerprofiles.UseCase {
	return reviewerprofiles.NewUseCase(osfs.FS{}, func() (string, error) {
		wd, err := getwd()
		if err != nil {
			return "", err
		}
		root, err := adapters.ProjectRoot(wd)
		if err != nil {
			return "", err
		}
		return filepath.Join(root, "gabo.yaml"), nil
	})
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
