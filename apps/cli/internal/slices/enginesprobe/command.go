package enginesprobe

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

// Factory builds the probe lazily, so help never touches the filesystem.
type Factory func(ctx context.Context) (*UseCase, error)

// NewCommand builds the `engines` command with its `probe` subcommand.
func NewCommand(factory Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "engines",
		Short: "Probe the installed engines",
	}
	var engine string
	probe := &cobra.Command{
		Use:   "probe",
		Short: "Check each installed engine and record the results in " + ResultsPath,
		Long: "Check each installed engine in a scratch project under your home\n" +
			"(~/.local/share/gabo/probe/<engine>) and record, with the engine version:\n" +
			"  symlinked_agent       (a) a symlinked agent file loads\n" +
			"  no_model_inherits     (b) an agent with no model inherits the session model\n" +
			"  launch_model_channel  (c) the per-launch model channel exists for subagents\n" +
			"  pointer_canary        (d) a thin-pointer agent reads its canonical prompt\n" +
			"Each check is pass, fail or \"not run: <reason>\". Codex runs only in a scratch\n" +
			"project you trust; otherwise the probe prints the step and exits 0. gabo never\n" +
			"edits your engine config. " + ResultsPath + " is committed team data: rerun\n" +
			"the probe after an engine upgrade. --engine probes one engine and keeps the\n" +
			"last results of the others.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			uc, err := factory(cmd.Context())
			if err != nil {
				return err
			}
			lines, err := uc.Run(cmd.Context(), engine)
			if err != nil {
				return err
			}
			for _, l := range lines {
				fmt.Fprintln(cmd.OutOrStdout(), l)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "wrote "+ResultsPath)
			return nil
		},
	}
	probe.Flags().StringVar(&engine, "engine", "", "probe only this engine (claude, opencode, codex, pi)")
	cmd.AddCommand(probe)
	return cmd
}
