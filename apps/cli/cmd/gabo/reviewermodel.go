package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/checkrecord"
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
func reviewerModelCommand(runner kernel.Runner, version string, getenv func(string) string, getwd func() (string, error)) *cobra.Command {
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
	group.AddCommand(reviewerRecordCommand(runner, version, getenv, getwd))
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

// maxRecordOutput is the output a record keeps: its last MiB, as the review keeps its logs.
const maxRecordOutput = 1 << 20

// fullSHA is a full commit SHA; a record takes no other reference, so no option reaches git.
var fullSHA = regexp.MustCompile(`^[0-9a-f]{40}$`)

// reviewerRecordCommand wires `gabo reviewer record` (intent 0049 S14, D6, TRD 9.2). The review
// script calls it once for each check that ran on the merge result. The record goes to the state
// folder of the user, as reviewer; the review never reads it, so a missing or failed record changes
// no verdict, comment or exit code.
func reviewerRecordCommand(runner kernel.Runner, version string, getenv func(string) string, getwd func() (string, error)) *cobra.Command {
	var in recordInput
	cmd := &cobra.Command{
		Use:   "record",
		Short: "keep the record of one review check that ran on a merge result",
		Long: "Keep the record of one review check that ran on a merge result, in the state folder of the user. " +
			"Its identity is the commit tree, the command, the content of its script, this machine, this gabo " +
			"version and the review.check_env names that are set. The values of those names are removed from " +
			"the output kept. Only the review script calls it.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			wd, err := getwd()
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			if ctx == nil {
				ctx = context.Background()
			}
			return recordCheck(ctx, runner, version, getenv, wd, in)
		},
	}
	f := cmd.Flags()
	f.StringVar(&in.Commit, "commit", "", "full SHA of the merge commit the check ran on")
	f.StringVar(&in.Kind, "kind", "", "command or script")
	f.StringVar(&in.Entry, "entry", "", "the review.checks command, or the script of the review plan with its arguments")
	f.StringVar(&in.Script, "script", "", "the base copy of the script that ran, required with --kind script")
	f.IntVar(&in.Exit, "exit", 0, "the exit code of the check")
	f.IntVar(&in.Seconds, "seconds", 0, "the seconds the check ran")
	f.StringVar(&in.Output, "output", "", "file that holds the output of the check")
	f.StringArrayVar(&in.Env, "env", nil, "a review.check_env name passed to the check; its value is never stored")
	for _, name := range []string{"commit", "kind", "entry", "output"} {
		_ = cmd.MarkFlagRequired(name)
	}
	return cmd
}

// recordInput is what the flags of `gabo reviewer record` carry.
type recordInput struct {
	Commit, Kind, Entry, Script, Output string
	Exit, Seconds                       int
	Env                                 []string
}

// recordCheck writes the record of one check. A commit that is not a full SHA, a kind other than
// command or script, a commit without a tree and an unreadable record are errors, and then nothing
// is written.
func recordCheck(ctx context.Context, runner kernel.Runner, version string, getenv func(string) string, wd string, in recordInput) error {
	if !fullSHA.MatchString(in.Commit) {
		return fmt.Errorf("--commit %q is not a full SHA", in.Commit)
	}
	store, err := checkrecord.Default(getenv)
	if err != nil {
		return err
	}
	id := checkrecord.Identity{Machine: checkrecord.Machine(), GaboVersion: version, Env: checkrecord.SetNames(in.Env, getenv)}
	switch in.Kind {
	case "command":
		id.Command = in.Entry
	case "script":
		if in.Script == "" {
			return errors.New("--kind script needs --script")
		}
		body, err := os.ReadFile(in.Script)
		if err != nil {
			return err
		}
		id.Command = "script " + in.Entry
		id.ScriptHash = checkrecord.ContentHash(body)
	default:
		return fmt.Errorf("--kind %q is neither command nor script", in.Kind)
	}
	id.Command = strings.Join(strings.Fields(id.Command), " ")
	if id.Tree, err = commitTree(ctx, runner, wd, in.Commit); err != nil {
		return err
	}
	output, err := os.ReadFile(in.Output)
	if err != nil {
		return err
	}
	var secrets []string
	for _, name := range id.Env {
		secrets = append(secrets, getenv(name))
	}
	kept := checkrecord.Redact(string(output), secrets)
	if len(kept) > maxRecordOutput {
		kept = kept[len(kept)-maxRecordOutput:]
	}
	return store.Put(checkrecord.Record{
		Identity: id,
		Commit:   in.Commit,
		By:       "reviewer",
		Exit:     in.Exit,
		Output:   kept,
		Seconds:  in.Seconds,
		At:       time.Now().UTC().Truncate(time.Second),
	})
}

// commitTree is the full SHA of the tree of a commit: a record keys its result by the content the
// check saw, not by the commit that holds it.
func commitTree(ctx context.Context, runner kernel.Runner, wd, commit string) (string, error) {
	res, err := runner.Run(ctx, kernel.Command{Name: "git", Args: []string{"rev-parse", "--verify", "--quiet", commit + "^{tree}"}, Dir: wd})
	if err != nil {
		return "", err
	}
	tree := strings.TrimSpace(string(res.Stdout))
	if res.ExitCode != 0 || !fullSHA.MatchString(tree) {
		return "", fmt.Errorf("commit %s has no tree in %s", commit, wd)
	}
	return tree, nil
}
