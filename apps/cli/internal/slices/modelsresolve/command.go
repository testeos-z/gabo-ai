package modelsresolve

import (
	"fmt"

	"github.com/spf13/cobra"
)

// NewCommand builds the `models` command with its `resolve` subcommand.
func NewCommand(uc *UseCase) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "models",
		Short: "Resolve the model of an agent launch",
	}
	var req Request
	resolve := &cobra.Command{
		Use:   "resolve <id>",
		Short: "Print the model to pass when launching an agent, and how it is applied",
		Long: "Print one line for one agent of agents.yaml on one engine:\n\n" +
			"  <model> launch         pass the model through the engine's launch channel\n" +
			"  <model> file           the engine's own file already carries the team model;\n" +
			"                         launch with no override\n" +
			"  session                launch with no override: the agent inherits the\n" +
			"                         main session's model\n" +
			"  not applied: <reason>  the model cannot be applied; launch with no override\n\n" +
			"The model comes from models.agents and models.tiers in every config layer.\n" +
			"--tier picks a tier for this launch and wins over models.agents. A user-layer\n" +
			"value applies at launch only, never through a file. Nothing is written.\n" +
			"Warnings go to stderr.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req.ID = args[0]
			res, err := uc.Resolve(cmd.Context(), req)
			if err != nil {
				return err
			}
			for _, w := range res.Warnings {
				fmt.Fprintln(cmd.ErrOrStderr(), "! "+w)
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), res.Line())
			return err
		},
	}
	resolve.Flags().StringVar(&req.Engine, "engine", "", "engine that runs the agent (claude, codex, opencode, pi)")
	resolve.Flags().StringVar(&req.Tier, "tier", "", "tier for this launch (fast, standard, deep, session)")
	_ = resolve.MarkFlagRequired("engine")
	cmd.AddCommand(resolve)
	return cmd
}
